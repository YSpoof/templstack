package transpile

import (
	"go/ast"
	"go/token"
	"go/types"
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
