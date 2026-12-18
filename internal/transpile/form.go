package transpile

import (
	"go/ast"
	"go/types"
	"strings"
)

// isForm reports a form of package ui (ui.Form[T]).
func isForm(t types.Type) bool { return isNamed(t, uiPath, "Form") }

// formCall translates f.Error(x), f.Progress(), f.Sent() and f.Total() of
// a form, reactive reads of the page's form state, and f.Reset() and
// f.Cancel(), statements of a handler only, f.Name(r, i, x), the name of a
// row's field, f.Values(initial) and, as the whole expression, f.At(key)
// (formvalues.go), and rejects Attrs, which runs on the server only, and At
// inside an expression, whose instance is bound outside it; Pending and
// Failed are procState's. It returns false for any other call.
func (t *translator) formCall(c *ast.CallExpr, sel *ast.SelectorExpr) (string, bool) {
	switch method := t.method(sel, isForm); method {
	case "Error":
		t.reactive = true
		return t.procReceiver(sel.X) + ".error(" + t.args(c.Args) + ")", true
	case "Progress", "Sent", "Total":
		t.reactive = true
		return t.procReceiver(sel.X) + "." + strings.ToLower(method) + "()", true
	case "Reset", "Cancel":
		// It changes the page's state: an Effect function or a reactive
		// value would clear the errors, or stop a submission, whenever it
		// runs.
		if root := t.rootLit(); root == nil || !t.isHandler(root) {
			t.fail(c.Pos(), types.ExprString(sel)+": "+method+" belongs in a handler")
			return "", true
		}
		return t.procReceiver(sel.X) + "." + strings.ToLower(method) + "()", true
	case "Name":
		// The name the server's Name gives, which checks it there: the
		// generator checks its constant parts, the render of the same
		// expression on the server the rest.
		return "(" + t.expr(c.Args[0]) + ` + "." + $.itoa(` + t.expr(c.Args[1]) + `) + "." + ` + t.expr(c.Args[2]) + ")", true
	case "Values":
		return t.formValues(c, sel), true
	case "Attrs":
		t.reject(c.Pos(), types.ExprString(sel)+", which runs on the server only,")
		return "", true
	case "At":
		if ast.Unparen(t.root) == c {
			return t.formAt(c, sel), true
		}
		// An instance is a value the expression captures.
		t.fail(c.Pos(), types.ExprString(c)+" in a reactive expression: bind the instance outside it, {{ rf := "+types.ExprString(c)+" }}, and read rf")
		return "", true
	}
	return "", false
}
