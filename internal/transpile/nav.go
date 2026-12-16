package transpile

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"

	"github.com/yspoof/templstack/internal/render"
)

// navCall translates ui.Go(to), ui.Replace(to), ui.Back(), ui.BackOr(to)
// and ui.RefreshPage() to calls of the helper module's go, back, backOr and
// refreshPage, or returns false for any other call.
// They start a navigation in the browser and return, so they need no
// capture and no await. They run only in a handler or the function of an
// Effect, the expressions whose root is a function literal; a reactive value
// would navigate whenever it is computed. A constant destination is checked
// against the form of the destination rule here, and a constant absolute
// URL gets the third argument true, the only way the browser loads one from
// a handler: a value computed in the browser has to be a path.
func (t *translator) navCall(c *ast.CallExpr, obj types.Object) (string, bool) {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Signature().Recv() != nil || !(inPackage(fn, uiPath, "Go") || inPackage(fn, uiPath, "Replace") || inPackage(fn, uiPath, "Back") || inPackage(fn, uiPath, "BackOr") || inPackage(fn, uiPath, "RefreshPage")) {
		return "", false
	}
	if t.current() != nil {
		t.reject(c.Pos(), "navigating")
		return "", true
	}
	if _, ok := ast.Unparen(t.root).(*ast.FuncLit); !ok {
		t.reject(c.Pos(), "navigating outside a handler")
		return "", true
	}
	switch fn.Name() {
	case "Back":
		return "$.back()", true
	case "RefreshPage":
		return "$.refreshPage()", true
	}
	replace := strconv.FormatBool(fn.Name() == "Replace")
	arg := c.Args[0]
	external := ""
	if v := t.info.Types[arg].Value; v != nil && v.Kind() == constant.String {
		to := constant.StringVal(v)
		switch form, _ := render.RedirectForm(to); form {
		case render.Refused:
			t.fail(arg.Pos(), "ui."+fn.Name()+" to "+strconv.Quote(to)+
				`: a destination is a path that starts with exactly one "/" or an absolute http or https URL, in printable ASCII`)
			return "", true
		case render.Absolute:
			external = ", true"
		}
	}
	if fn.Name() == "BackOr" {
		return "$.backOr(" + t.expr(arg) + external + ")", true
	}
	return "$.go(" + t.expr(arg) + ", " + replace + external + ")", true
}
