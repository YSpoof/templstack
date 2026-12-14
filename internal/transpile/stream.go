package transpile

import "go/ast"

// streamEach translates s.Each(args..., func(v V) { ... }), a stream read,
// where a procedure's Call may stand (procCall): only in the root literal,
// which becomes async, since the browser awaits the end of the stream; the
// statements after Each run when it has ended. The last argument is a
// function literal, translated as a nested literal: it may not call a
// procedure or a stream, and it runs once per value.
func (t *translator) streamEach(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	if _, ok := ast.Unparen(t.root).(*ast.FuncLit); !ok {
		t.reject(c.Pos(), "calling a procedure outside a handler")
		return ""
	}
	if t.literals > 1 {
		t.reject(c.Pos(), "calling a procedure in a nested function literal")
		return ""
	}
	last := ast.Unparen(c.Args[len(c.Args)-1])
	if _, ok := last.(*ast.FuncLit); !ok {
		t.fail(last.Pos(), "the last argument of Each must be a function literal, func(v V) { ... }")
		return ""
	}
	t.async = true
	return "(await " + t.procReceiver(sel.X) + ".each(" + t.args(c.Args) + "))"
}
