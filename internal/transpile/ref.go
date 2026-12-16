package transpile

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
	"strings"
)

// refMethods are the methods of an rx.ElementRef that a handler or an
// effect function calls, with the name of the decoded ref's function in the
// browser (browser/refs.js).
var refMethods = map[string]string{
	"Focus": "focus", "Blur": "blur", "Select": "select", "ScrollIntoView": "scrollIntoView", "Click": "click",
	"ShowModal": "showModal", "Show": "show", "Close": "close", "ShowPopover": "showPopover", "HidePopover": "hidePopover",
	"Reset": "reset", "RequestSubmit": "requestSubmit", "ScrollToChild": "scrollToChild",
}

// The errors about element references that the generator reports too, for
// a template's Go code (internal/templgen/refs.go).
const (
	ActingOutsideHandler = "acting on an element outside a handler"
	ElementByIDValue     = `using rx.ElementByID except to call a method of its result, as rx.ElementByID("loadButton").Focus()`
)

// ElementByIDAttr is the error for Attr of rx.ElementByID(id).
func ElementByIDAttr(id string) string {
	return "an element found by its id has no Attr; write id=" + strconv.Quote(id) + " on the element"
}

func isRef(t types.Type) bool { return isNamed(t, rxPath, "ElementRef") }

// refCall translates r.Method(args) on an rx.ElementRef captured from
// outside the expression, or on rx.ElementByID(id), or returns false for
// any other call. The arguments, ScrollToChild's index, are translated as
// any. Like navigation it acts on the page, so only a handler or an effect
// function may do it, the expressions whose root is a function literal.
func (t *translator) refCall(c *ast.CallExpr, sel *ast.SelectorExpr) (string, bool) {
	method := t.method(sel, isRef)
	if method == "" {
		return "", false
	}
	byID := t.elementByID(sel.X)
	id, ok := "", true
	if byID != nil {
		id, ok = t.elementID(byID)
	}
	js := refMethods[method]
	switch _, root := ast.Unparen(t.root).(*ast.FuncLit); {
	case !ok:
		return "", true
	case byID != nil && method == "Attr":
		t.fail(c.Pos(), ElementByIDAttr(id))
		return "", true
	case js == "":
		t.reject(c.Pos(), "calling "+method+" of an element reference")
		return "", true
	case !root || byID != nil && t.current() != nil:
		// A package function is pure: it cannot act on the page. t.current()
		// is the package function being translated (funcs.go); a shared
		// handler function is translated inside its handler, so it passes.
		t.reject(c.Pos(), ActingOutsideHandler)
		return "", true
	case byID != nil:
		// The id is template text, a string literal of the output.
		return "$.byID(" + t.expr(byID.Args[0]) + ")." + js + "(" + t.args(c.Args) + ")", true
	}
	return t.procReceiver(sel.X) + "." + js + "(" + t.args(c.Args) + ")", true
}

// elementByID returns x when it is a call of rx.ElementByID, or nil.
func (t *translator) elementByID(x ast.Expr) *ast.CallExpr {
	c, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || !inPackage(t.callee(ast.Unparen(c.Fun)), rxPath, "ElementByID") {
		return nil
	}
	return c
}

// elementByIDCall rejects a call of rx.ElementByID that refCall did not
// take: its result is only the receiver of a method call written at once.
func (t *translator) elementByIDCall(c *ast.CallExpr) bool {
	if t.elementByID(c) == nil {
		return false
	}
	t.fail(c.Pos(), ElementByIDValue)
	return true
}

// elementID returns the id of rx.ElementByID(id): a constant string of at
// least one character and no space, which an id attribute can match.
// Otherwise it reports the id and returns false.
func (t *translator) elementID(c *ast.CallExpr) (string, bool) {
	v := t.info.Types[c.Args[0]].Value
	if v == nil || v.Kind() != constant.String {
		t.fail(c.Args[0].Pos(), `the id of rx.ElementByID must be a constant string, as rx.ElementByID("loadButton")`)
		return "", false
	}
	id := constant.StringVal(v)
	if id == "" || strings.ContainsAny(id, " \t\n\f\r") {
		t.fail(c.Args[0].Pos(), "rx.ElementByID("+strconv.Quote(id)+"): an id has at least one character and no spaces")
		return "", false
	}
	return id, true
}
