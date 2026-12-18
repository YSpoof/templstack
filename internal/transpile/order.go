package transpile

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// checkOrder rejects code whose outcome depends on an evaluation order Go
// leaves unspecified. In `a + f()`, where f assigns a, the Go compiler calls
// f first while JavaScript reads a first; in `10/d + f()` with d zero, Go
// runs f before it panics while JavaScript throws first. Only a call of a
// function value can run a function literal, and only a literal can change a
// variable or a signal in the middle of an expression.
//
// root is the expression, or the declaration of a called function, whose
// statements are checked one by one: its body runs only at its calls, so it
// is no unit of the expression.
func (t *translator) checkOrder(root ast.Node) {
	written := t.closureWritten(root)
	if e, ok := root.(ast.Expr); ok {
		t.checkUnit(written, e)
	}
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ExprStmt:
			t.checkUnit(written, n.X)
		case *ast.AssignStmt:
			if n.Tok == token.ASSIGN || n.Tok == token.DEFINE {
				t.checkUnit(written, n.Rhs...)
			} else {
				// x op= e reads x in the same expression as e.
				t.checkUnit(written, slices.Concat(n.Lhs, n.Rhs)...)
			}
		case *ast.ReturnStmt:
			t.checkUnit(written, n.Results...)
		case *ast.IfStmt:
			t.checkUnit(written, n.Cond)
		case *ast.ForStmt:
			t.checkUnit(written, n.Cond)
		case *ast.RangeStmt:
			t.checkUnit(written, n.X)
		case *ast.SwitchStmt:
			t.checkUnit(written, n.Tag)
		case *ast.CaseClause:
			// Each value is compared alone, after the ones before it.
			for _, e := range n.List {
				t.checkUnit(written, e)
			}
		case *ast.ValueSpec:
			t.checkUnit(written, n.Values...)
		}
		return true
	})
}

// closureWritten returns the variables assigned inside a function literal
// nested in the one that declares them. A called function's declaration
// counts as the outermost literal.
func (t *translator) closureWritten(root ast.Node) map[*types.Var]bool {
	var lits []*ast.FuncLit
	var targets []ast.Expr
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			lits = append(lits, n)
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				targets = append(targets, n.Lhs...)
			}
		case *ast.IncDecStmt:
			targets = append(targets, n.X)
		}
		return true
	})
	written := map[*types.Var]bool{}
	for _, target := range targets {
		// A field assignment writes the variable it starts from.
		for sel, ok := ast.Unparen(target).(*ast.SelectorExpr); ok; sel, ok = ast.Unparen(target).(*ast.SelectorExpr) {
			target = sel.X
		}
		id, ok := ast.Unparen(target).(*ast.Ident)
		if !ok {
			continue
		}
		v, ok := t.info.Uses[id].(*types.Var)
		if !ok {
			continue
		}
		// Inspect lists outer literals before inner ones, so the last
		// literal holding the assignment is the innermost.
		var inner *ast.FuncLit
		for _, lit := range lits {
			if within(id.Pos(), lit) {
				inner = lit
			}
		}
		if inner != nil && !within(v.Pos(), inner) {
			written[v] = true
		}
	}
	return written
}

// checkUnit checks one maximal expression. Nested function literal bodies
// are skipped: they run later, at their own calls.
func (t *translator) checkUnit(written map[*types.Var]bool, exprs ...ast.Expr) {
	exprs = slices.DeleteFunc(slices.Clone(exprs), func(e ast.Expr) bool { return e == nil })
	var reads []*ast.Ident
	var calls []ast.Node // calls that may run a function literal
	for _, e := range exprs {
		ast.Inspect(e, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.Ident:
				if v, ok := t.info.Uses[n].(*types.Var); ok && written[v] {
					reads = append(reads, n)
				}
			case *ast.CallExpr:
				if t.valueCall(n) {
					calls = append(calls, n)
				}
			}
			return true
		})
	}
	t.checkPanicOrder(exprs)
	for _, read := range reads {
		// A read inside the call, as an argument, happens before it.
		if slices.ContainsFunc(calls, func(call ast.Node) bool { return !within(read.Pos(), call) }) {
			t.reject(read.Pos(), "reading "+read.Name+" next to a call that may change it")
		}
	}
}

// checkPanicOrder rejects an index or a division that the Go compiler runs
// in another order than JavaScript, relative to another one or to a call
// that may panic or change state. JavaScript runs everything left to right,
// operands before their operation. Go's compiler moves every call ahead of
// the rest of its expression, together with its arguments, and so it does
// with && and ||; the remaining operations run left to right. The
// specification leaves this open; TestGoOrderOfPanics measures it and
// coherence cases pin it. Two divisions panic alike, so their order cannot
// be seen.
func (t *translator) checkPanicOrder(exprs []ast.Expr) {
	goOrder := t.goOrder(exprs...)
	rank := map[ast.Node]int{}
	for i, n := range goOrder {
		rank[n] = i
	}
	jsOrder := slices.Clone(goOrder)
	sortLeftToRight(jsOrder)
	rejected := map[ast.Node]bool{}
	for i, a := range jsOrder {
		for _, b := range jsOrder[i+1:] {
			if rank[b] > rank[a] || (t.isDivision(a) && t.isDivision(b)) {
				continue
			}
			at := a
			if _, ok := a.(*ast.CallExpr); ok {
				at = b
			}
			if !rejected[at] {
				rejected[at] = true
				t.rejectPanicPoint(at)
			}
		}
	}
}

func (t *translator) rejectPanicPoint(n ast.Node) {
	if b, ok := n.(*ast.BinaryExpr); ok {
		t.reject(b.OpPos, "integer division beside a call, && or || that Go runs first")
		return
	}
	t.reject(n.(*ast.IndexExpr).Lbrack, "indexing beside a call, && or || that Go runs first")
}

// goOrder lists the operations of exprs whose order can be seen, in the
// order the Go compiler runs them: first the calls, && and || of the
// expression in source order, each with its own operands ordered in the
// same way, then the remaining operations left to right.
func (t *translator) goOrder(exprs ...ast.Expr) []ast.Node {
	var ahead, rest []ast.Node
	for _, e := range exprs {
		ast.Inspect(e, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				if t.realCall(n) {
					ahead = append(ahead, n)
					return false
				}
			case *ast.BinaryExpr:
				if n.Op == token.LAND || n.Op == token.LOR {
					ahead = append(ahead, n)
					return false
				}
			}
			if n != nil && t.seen(n) {
				rest = append(rest, n)
			}
			return true
		})
	}
	var order []ast.Node
	for _, n := range ahead {
		switch n := n.(type) {
		case *ast.CallExpr:
			order = append(order, t.goOrder(append([]ast.Expr{n.Fun}, n.Args...)...)...)
			if t.seen(n) {
				order = append(order, n)
			}
		case *ast.BinaryExpr:
			// The right operand runs only after the left one.
			order = append(order, t.goOrder(n.X)...)
			order = append(order, t.goOrder(n.Y)...)
		}
	}
	sortLeftToRight(rest)
	return append(order, rest...)
}

// seen reports an operation whose order can be seen: an index or a
// division, which may panic, and a call that may panic or change state.
func (t *translator) seen(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.IndexExpr:
		return kindOf(t.typeOf(n.X)) == sliceKind
	case *ast.BinaryExpr:
		return t.isDivision(n)
	case *ast.CallExpr:
		return t.valueCall(n) || t.panickingHelper(n) || t.panickingFunc(n)
	}
	return false
}

// panickingFunc reports a call of a package function that can panic: its
// body, a literal in it, or a function it calls holds a slice index, an
// integer division whose divisor is not a constant, a panicking helper
// (panickingHelper) or a call of a parameter of a function type. It cannot
// change a variable of the caller, which takes only values.
func (t *translator) panickingFunc(c *ast.CallExpr) bool {
	fn, ok := t.callee(ast.Unparen(c.Fun)).(*types.Func)
	if !ok {
		return false
	}
	d, ok := t.declOf(fn)
	if !ok || d.decl == nil || d.decl.Body == nil {
		return false
	}
	fn = d.fn
	if can, ok := t.panics[fn]; ok {
		return can
	}
	if t.panics == nil {
		t.panics = map[*types.Func]bool{}
	}
	// In progress counts as "cannot panic", so a recursive pair, which is
	// rejected anyway, ends here.
	t.panics[fn] = false
	defer t.enter(d)()
	can := false
	ast.Inspect(d.decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IndexExpr:
			can = can || t.seen(n)
		case *ast.BinaryExpr:
			can = can || t.isDivision(n) && t.info.Types[n.Y].Value == nil
		case *ast.CallExpr:
			can = can || t.panickingHelper(n) || t.panickingFunc(n) || t.paramCall(n)
		}
		return !can
	})
	t.panics[fn] = can
	return can
}

// isDivision reports an integer division or remainder that is not folded
// to a constant, which panics when the divisor is zero.
func (t *translator) isDivision(n ast.Node) bool {
	e, ok := n.(*ast.BinaryExpr)
	if !ok || (e.Op != token.QUO && e.Op != token.REM) {
		return false
	}
	tv := t.info.Types[e]
	return tv.Value == nil && kindOf(tv.Type) == intKind
}

// realCall reports a call of a function or method, which Go's compiler
// moves ahead; a conversion or a builtin such as len stays in place.
func (t *translator) realCall(c *ast.CallExpr) bool {
	tv := t.info.Types[c.Fun]
	return !tv.IsType() && !tv.IsBuiltin()
}

// sortLeftToRight puts operations in JavaScript's order: an operation runs
// after its operands, so by end position, and the inner one first when two
// end together, as in 10/s[i].
func sortLeftToRight(nodes []ast.Node) {
	slices.SortStableFunc(nodes, func(a, b ast.Node) int {
		if c := cmp.Compare(a.End(), b.End()); c != 0 {
			return c
		}
		return cmp.Compare(b.Pos(), a.Pos())
	})
}

// valueCall reports a call that may run a function literal: a call of a
// variable, of a literal in place, or of a call result; and a procedure
// call, a shard's or a resource's Refresh, a resource's Get in a handler and
// ui.CopyText, which the spec treats the same: other handlers run while the
// browser waits. A resource's Get elsewhere reads like a signal's.
func (t *translator) valueCall(c *ast.CallExpr) bool {
	if t.info.Types[c.Fun].IsType() {
		return false
	}
	if t.isCopyText(c) {
		// Also written CopyText, with ui imported with a dot.
		return true
	}
	switch f := ast.Unparen(c.Fun).(type) {
	case *ast.FuncLit, *ast.CallExpr:
		return true
	case *ast.Ident:
		v, ok := t.info.Uses[f].(*types.Var)
		return ok && isFunc(v.Type())
	case *ast.SelectorExpr:
		return t.isProcCall(f) || t.isShardRefresh(f) || t.isResourceFetch(f) || t.method(f, IsResource) == "Refresh"
	}
	return false
}

// panickingHelper reports a call of rx.With or rx.Without, which panic on a
// bad index, of make with a length or capacity that is not constant, which
// panics on a negative one, and of panic.
func (t *translator) panickingHelper(c *ast.CallExpr) bool {
	if b, ok := t.callee(ast.Unparen(c.Fun)).(*types.Builtin); ok {
		switch b.Name() {
		case "make":
			return slices.ContainsFunc(c.Args[1:], func(a ast.Expr) bool { return t.info.Types[a].Value == nil })
		case "panic":
			return true
		}
	}
	fn, ok := t.callee(ast.Unparen(c.Fun)).(*types.Func)
	return ok && inPackage(fn, rxPath, "With", "Without")
}

// paramCall reports a call of a parameter of a function type: the value
// given (funcvalue.go) may panic.
func (t *translator) paramCall(c *ast.CallExpr) bool {
	id, ok := ast.Unparen(c.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := t.info.Uses[id].(*types.Var)
	return ok && v.Kind() == types.ParamVar && isFunc(v.Type())
}

func within(pos token.Pos, n ast.Node) bool {
	return n.Pos() <= pos && pos < n.End()
}
