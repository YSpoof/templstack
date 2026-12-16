package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// preventDefault translates e.PreventDefault() to a call on the handler's
// event view, which reaches the live event. The event is handled once the
// handler first waits, so the call stands only in the handler's own body,
// before its first procedure call, stream read or call of a shared function
// that waits, and not in a loop that waits: a later pass would come after a
// wait. A nested literal may run at
// any time. Go accepts it only as a statement, as it has no result.
func (t *translator) preventDefault(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	late := types.ExprString(c) + " would run after the event was handled: "
	root, ok := ast.Unparen(t.root).(*ast.FuncLit)
	if !ok || t.literals > 1 {
		t.fail(c.Pos(), late+"a nested function literal may run at any time; call it in the handler's own body")
		return ""
	}
	if wait := t.waitsBefore(root, c.Pos()); wait != nil {
		if f := t.sharedCallee(wait, root); f != nil {
			t.fail(c.Pos(), late+f.Name()+", called before it, waits for a procedure call, a stream, ui.CopyText or a resource read; call it first")
		} else {
			t.fail(c.Pos(), late+"the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it; call it first")
		}
		return ""
	}
	if wait := t.waitingLoop(root, c.Pos()); wait != nil {
		if f := t.sharedCallee(wait, root); f != nil {
			t.fail(c.Pos(), late+f.Name()+", called in the loop around it, waits for a procedure call, a stream, ui.CopyText or a resource read; call it before the loop")
		} else {
			t.fail(c.Pos(), late+"the loop around it waits for a procedure call, a stream, ui.CopyText or a resource read, so a later pass comes after the wait; call it before the loop")
		}
		return ""
	}
	t.prevents = true
	return t.eventReceiver(sel.X) + ".preventDefault()"
}

// waits reports a call the browser awaits: a procedure's Call, a stream's
// Each, ui.CopyText, a resource's Get in a handler, or a call of a shared
// function that waits.
func (t *translator) waits(n ast.Node) bool {
	if f := t.sharedCallee(n, t.root); f != nil && t.sharedWaits(f) {
		return true
	}
	return t.waitsHere(n)
}

// waitsHere reports a procedure's Call, a stream's Each, ui.CopyText or a
// resource's Get in a handler.
func (t *translator) waitsHere(n ast.Node) bool {
	c, ok := n.(*ast.CallExpr)
	if !ok {
		return false
	}
	if t.isCopyText(c) {
		// Also written CopyText, with ui imported with a dot.
		return true
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	return ok && (t.isProcCall(sel) || t.method(sel, isProc) == "Each" || t.isResourceFetch(sel))
}

// waitsBefore returns the first call of root that waits and starts before
// pos, or nil.
func (t *translator) waitsBefore(root *ast.FuncLit, pos token.Pos) ast.Node {
	var found ast.Node
	ast.Inspect(root.Body, func(n ast.Node) bool {
		if found == nil && n != nil && n.Pos() < pos && t.waits(n) {
			found = n
		}
		return found == nil
	})
	return found
}

// waitingLoop returns a call that waits in a loop of root around pos, or
// nil.
func (t *translator) waitingLoop(root *ast.FuncLit, pos token.Pos) ast.Node {
	var found ast.Node
	ast.Inspect(root.Body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			if within(pos, n) {
				ast.Inspect(n, func(m ast.Node) bool {
					if found == nil && t.waits(m) {
						found = m
					}
					return found == nil
				})
			}
		}
		return found == nil
	})
	return found
}

// lateWrite records c, a Set of a signal captured from outside the root
// literal, when it may run after the root literal waited: a wait that
// starts before c ends (in c's argument too), or one in a loop around c,
// reaches c (reaches). Where the translator cannot tell, it records
// nothing.
func (t *translator) lateWrite(c *ast.CallExpr, sel *ast.SelectorExpr) {
	root, ok := ast.Unparen(t.root).(*ast.FuncLit)
	id, named := ast.Unparen(sel.X).(*ast.Ident)
	if !ok || !named || t.current() != nil {
		return
	}
	v, ok := t.info.Uses[id].(*types.Var)
	if !ok || t.inside(v) {
		return
	}
	late := false
	ast.Inspect(root.Body, func(n ast.Node) bool {
		if !late && n != nil && t.waits(n) && (n.Pos() < c.End() || t.loopAround(root, n, c)) && reaches(root, n, c) {
			late = true
		}
		return !late
	})
	if late {
		t.lateWrites = append(t.lateWrites, LateWrite{Pos: c.Pos(), Signal: v})
	}
}

// loopAround reports whether a loop of root holds both wait and c, so that
// a later pass runs c after wait.
func (t *translator) loopAround(root *ast.FuncLit, wait, c ast.Node) bool {
	found := false
	ast.Inspect(root.Body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			found = found || within(wait.Pos(), n) && within(c.Pos(), n)
		}
		return !found
	})
	return found
}

// reaches reports whether control can go from wait on to c, as far as the
// syntax tells: not when wait is in a nested function literal, which runs
// at another time; nor when wait and c stand in two branches of one if or
// switch; nor when c is not in root's body (a shared function called from
// it); nor when the statement list wait stands in, apart from c, ends
// with a return or a branch statement (break, continue, goto), which leaves
// it before c.
func reaches(root *ast.FuncLit, wait, c ast.Node) bool {
	wp, cp := pathTo(root.Body, wait), pathTo(root.Body, c)
	if wp == nil || cp == nil {
		return false // c in a shared function's body: cannot tell
	}
	i := 0
	for i < len(wp) && i < len(cp) && wp[i] == cp[i] {
		i++
	}
	if i == len(cp) || i == len(wp) {
		return true // one holds the other: wait in c's argument
	}
	switch common := wp[i-1].(type) {
	case *ast.IfStmt:
		branch := func(n ast.Node) bool { return n == common.Body || n == common.Else }
		if branch(wp[i]) && branch(cp[i]) {
			return false
		}
	case *ast.BlockStmt:
		_, waitCase := wp[i].(*ast.CaseClause)
		_, writeCase := cp[i].(*ast.CaseClause)
		if waitCase && writeCase {
			return false
		}
	}
	for _, n := range wp[i:] {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			if leaves(n.List) {
				return false
			}
		case *ast.CaseClause:
			if leaves(n.Body) {
				return false
			}
		}
	}
	return true
}

// leaves reports whether list ends with a return or a branch statement.
func leaves(list []ast.Stmt) bool {
	if len(list) == 0 {
		return false
	}
	switch list[len(list)-1].(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	}
	return false
}

// pathTo returns the nodes from root down to n, both included, or nil.
func pathTo(root, n ast.Node) []ast.Node {
	var stack, found []ast.Node
	ast.Inspect(root, func(m ast.Node) bool {
		switch {
		case found != nil:
			return false
		case m == nil:
			stack = stack[:len(stack)-1]
			return false
		}
		stack = append(stack, m)
		if m == n {
			found = slices.Clone(stack)
		}
		return true
	})
	return found
}
