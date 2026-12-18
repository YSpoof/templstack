package transpile

import (
	"go/ast"
	"go/types"
	"strconv"
)

// The input and the instances of forms in a render the browser makes
// (design-universal-forms 1.2): f.Values(initial) and f.At(key), as a
// universal template writes them.

// formValues translates f.Values(initial): $.formValues(f, initial, TYPE),
// the input of the failed submission of f that the page shows, decoded as a
// TYPE, else initial. Its file and stored file fields do not travel, and a
// read of one stops (leftOutRead). An input with no JavaScript form is
// refused: its initial values come from a resource.
func (t *translator) formValues(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	typ := t.info.TypeOf(c)
	if !travels(typ) {
		t.fail(c.Pos(), types.ExprString(sel)+" of "+typeName(typ)+", whose input has no JavaScript form: read the initial values from a resource")
		return ""
	}
	return "$.formValues(" + t.procReceiver(sel.X) + ", " + t.expr(c.Args[0]) + ", " + strconv.Quote(descriptor(typ)) + ")"
}

// formAt translates f.At(key) as the whole expression, the binding of an
// instance outside every expression ({{ rf := f.At(key) }}):
// $.formAt(f, key), which panics for a key ui.Form.At refuses.
func (t *translator) formAt(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	return "$.formAt(" + t.procReceiver(sel.X) + ", " + t.expr(c.Args[0]) + ")"
}
