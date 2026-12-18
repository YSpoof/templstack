package transpile

import "go/ast"

// Optimistic values (add-optimistic): browser/testdata/optimistic.json pins
// the method and the run's parameter for both sides.
const (
	optimisticMethod = "optimistic"
	runParam         = "run$"
)

// isSetOptimistic reports a SetOptimistic on a signal.
func (t *translator) isSetOptimistic(sel *ast.SelectorExpr) bool {
	return t.method(sel, isSignal) == "SetOptimistic"
}

// setOptimistic translates x.SetOptimistic(v) to x.optimistic(v, run$),
// not awaited. run$ is the run the runtime passes to the root literal after
// its arguments (funcLit declares it), so only the root literal of a
// handler, a trigger or an Effect function, which has no result, may set
// one. It has no value: it stands only as a statement.
func (t *translator) setOptimistic(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	if !t.handlerRoot() || t.literals > 1 {
		t.reject(c.Pos(), "setting an optimistic value outside a handler")
		return ""
	}
	t.run = true
	return t.expr(sel.X) + "." + optimisticMethod + "(" + t.args(c.Args) + ", " + runParam + ")"
}
