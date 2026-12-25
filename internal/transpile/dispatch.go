package transpile

import (
	"go/ast"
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
// for its own. The detail is one value of a type that travels, which the
// runtime turns into plain data.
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
	if !t.handlerRoot() {
		t.reject(c.Pos(), "dispatching outside a handler")
		return "", true
	}
	if c.Ellipsis.IsValid() || len(c.Args) > 2 {
		t.fail(c.Pos(), "rx.Dispatch takes a name and at most one detail, not a slice of details")
		return "", true
	}
	name, ok := constString(t.info, c.Args[0])
	if !ok {
		t.fail(c.Args[0].Pos(), "the event name of rx.Dispatch must be a constant")
		return "", true
	}
	if !render.ValidAppEvent(name) {
		t.fail(c.Args[0].Pos(), "rx.Dispatch of "+strconv.Quote(name)+": "+render.AppEventRule)
		return "", true
	}
	if len(c.Args) == 2 && !travels(t.typeOf(c.Args[1])) {
		t.rejectType(c.Args[1].Pos(), "rx.Dispatch with a detail of type ", t.typeOf(c.Args[1]))
		return "", true
	}
	if !t.isHandler(t.rootLit()) {
		t.run = true
		return "$.dispatch(" + runParam + ", " + t.args(c.Args) + ")", true
	}
	return "$.dispatch(" + t.eventParam() + ", " + t.args(c.Args) + ")", true
}

// detailCall translates rx.DetailOf(e, fallback) to $.detailOf(e, fallback,
// TYPE), the event's detail decoded as a TYPE, else fallback, or returns
// false for any other call.
func (t *translator) detailCall(c *ast.CallExpr, obj types.Object) (string, bool) {
	fn, ok := obj.(*types.Func)
	if !ok || !inPackage(fn, rxPath, "DetailOf") {
		return "", false
	}
	typ := t.typeOf(c)
	if !travels(typ) {
		t.rejectType(c.Pos(), "rx.DetailOf of type ", typ)
		return "", true
	}
	return "$.detailOf(" + t.eventReceiver(c.Args[0]) + ", " + t.valueAs(c.Args[1], typ) + ", " + strconv.Quote(descriptor(typ)) + ")", true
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
		name, ok := constString(t.info, c.Args[1])
		if !ok || !dataName.MatchString(name) {
			t.fail(c.Args[1].Pos(), `the name of TargetData is a constant of lower-case letters, digits and hyphens, as e.TargetData("li", "track-id") for data-track-id`)
			return ""
		}
		if strings.HasPrefix(name, "ts-") || strings.HasPrefix(name, "templstack-") {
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
	if s, ok := constString(t.info, arg); !ok || s == "" {
		t.fail(arg.Pos(), "the selector of "+method+" is a constant string that is not empty, as "+example)
		return false
	}
	return true
}

// dataName is the name of a data-* attribute after data-, as TargetData
// takes it.
var dataName = regexp.MustCompile(`^[a-z0-9-]+$`)
