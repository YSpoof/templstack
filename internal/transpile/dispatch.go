package transpile

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// dispatchCall translates rx.Dispatch(name) and rx.Dispatch(name, detail)
// to $.dispatch(EV, name, detail), or returns false for any other call. EV
// is the handler's event view, which knows the element the handler is on;
// a handler that declares no event parameter gets one (eventParam). In
// another root literal without a result, the function of an Effect or of a
// trigger with values (on.SizeChange), EV is the run, which the runtime
// gives the element the Effect's marker stands in or the trigger's own. A
// reactive value has no element.
// The name is a constant that passes the application event name rule,
// checked here, so a page never dispatches an event the browser would take
// for its own.
func (t *translator) dispatchCall(c *ast.CallExpr, obj types.Object) (string, bool) {
	fn, ok := obj.(*types.Func)
	if !ok || !inPackage(fn, rxPath, "Dispatch") {
		return "", false
	}
	if t.current() != nil {
		t.reject(c.Pos(), "dispatching")
		return "", true
	}
	if t.valueHandler {
		t.fail(c.Pos(), "rx.Dispatch needs the event of an element; on.Flash and on.Failure have none")
		return "", true
	}
	root, ok := ast.Unparen(t.root).(*ast.FuncLit)
	if !ok || t.typeOf(root).(*types.Signature).Results().Len() > 0 {
		t.reject(c.Pos(), "dispatching outside a handler")
		return "", true
	}
	if c.Ellipsis.IsValid() || len(c.Args) > 2 {
		t.fail(c.Pos(), "rx.Dispatch takes a name and at most one detail, not a slice of details")
		return "", true
	}
	v := t.info.Types[c.Args[0]].Value
	if v == nil || v.Kind() != constant.String {
		t.fail(c.Args[0].Pos(), "the event name of rx.Dispatch must be a constant")
		return "", true
	}
	if name := constant.StringVal(v); !render.ValidAppEvent(name) {
		t.fail(c.Args[0].Pos(), "rx.Dispatch of "+strconv.Quote(name)+": "+render.AppEventRule)
		return "", true
	}
	if !t.isHandler(root) {
		t.run = true
		return "$.dispatch(" + runParam + ", " + t.args(c.Args) + ")", true
	}
	return "$.dispatch(" + t.eventParam() + ", " + t.args(c.Args) + ")", true
}

// isHandler reports whether lit, the root literal, is an event handler: no
// result, and no parameter or one rx.Event, or the handler of on.Flash or
// on.Failure (ValueHandler). An Effect function takes a value; a derived
// value's function returns one.
func (t *translator) isHandler(lit *ast.FuncLit) bool {
	if t.valueHandler {
		return true
	}
	sig, ok := t.typeOf(lit).(*types.Signature)
	if !ok || sig.Results().Len() > 0 {
		return false
	}
	params := sig.Params()
	return params.Len() == 0 || params.Len() == 1 && isEvent(params.At(0).Type())
}

// eventParam names the handler's event parameter: the one it declares, or
// one the root literal gets when it declares none (funcLit adds it).
func (t *translator) eventParam() string {
	if t.event == "" {
		t.event = t.fresh("e$")
	}
	return t.event
}

// targetRead translates e.TargetMatches(selector) and e.TargetData(selector,
// name), named by method, to the view's targetMatches and targetData. The
// selector is a constant string that is not empty; the name a constant of
// lower-case letters, digits and hyphens, so only a data-* attribute is read.
func (t *translator) targetRead(c *ast.CallExpr, sel *ast.SelectorExpr, method string) string {
	example := `e.TargetMatches("button, a")`
	if method == "TargetData" {
		example = `e.TargetData("li", "key")`
	}
	if !t.constSelector(c.Args[0], method, example) {
		return ""
	}
	if method == "TargetData" {
		if v := t.info.Types[c.Args[1]].Value; v == nil || v.Kind() != constant.String || !dataName.MatchString(constant.StringVal(v)) {
			t.fail(c.Args[1].Pos(), `the name of TargetData is a constant of lower-case letters, digits and hyphens, as e.TargetData("li", "track-id") for data-track-id`)
			return ""
		}
		if name := constant.StringVal(t.info.Types[c.Args[1]].Value); strings.HasPrefix(name, "ts-") || strings.HasPrefix(name, "templstack-") {
			// data-ts-* and data-templstack-* hold the framework's markers,
			// with the page's token: never application state.
			t.fail(c.Args[1].Pos(), "the name of TargetData may not start with ts- or templstack-: those attributes are the framework's markers")
			return ""
		}
	}
	return t.eventReceiver(sel.X) + "." + strings.ToLower(method[:1]) + method[1:] + "(" + t.args(c.Args) + ")"
}

// constSelector reports whether arg, the selector of method, is a constant
// string that is not empty; otherwise it reports the error, with example.
func (t *translator) constSelector(arg ast.Expr, method, example string) bool {
	if v := t.info.Types[arg].Value; v == nil || v.Kind() != constant.String || constant.StringVal(v) == "" {
		t.fail(arg.Pos(), "the selector of "+method+" is a constant string that is not empty, as "+example)
		return false
	}
	return true
}

// dataName is the name of a data-* attribute after data-, as TargetData
// takes it.
var dataName = regexp.MustCompile(`^[a-z0-9-]+$`)
