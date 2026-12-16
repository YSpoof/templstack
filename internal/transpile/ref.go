package transpile

import (
	"cmp"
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
	"Focus": "focus", "FocusFirst": "focusFirst", "FocusLast": "focusLast", "Blur": "blur", "Select": "select", "ScrollIntoView": "scrollIntoView", "Click": "click",
	"ShowModal": "showModal", "Show": "show", "Close": "close", "ShowPopover": "showPopover", "ShowPopoverAt": "showPopoverAt", "HidePopover": "hidePopover",
	"Reset": "reset", "RequestSubmit": "requestSubmit", "ScrollToChild": "scrollToChild", "RequestFullscreen": "requestFullscreen",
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
// any; those of ScrollIntoView by scrollArgs. Like navigation it acts on the page, so only a handler or an effect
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
		return "$.byID(" + t.expr(byID.Args[0]) + ")." + js + "(" + t.refArgs(c, method) + ")", true
	}
	return t.procReceiver(sel.X) + "." + js + "(" + t.refArgs(c, method) + ")", true
}

// refArgs translates the arguments of a ref's method: the options of
// ScrollIntoView by scrollArgs, the index of ScrollToChild as any argument
// and its options by scrollArgs, the anchor of ShowPopoverAt by refValue, the
// selector of FocusFirst and FocusLast as a constant, any other as any
// argument.
func (t *translator) refArgs(c *ast.CallExpr, method string) string {
	switch method {
	case "ScrollIntoView":
		return t.scrollArgs(c, c.Args, method, "nearest")
	case "ScrollToChild":
		js := t.expr(c.Args[0])
		if options := t.scrollArgs(c, c.Args[1:], method, "start"); options != "" {
			js += ", " + options
		}
		return js
	case "ShowPopoverAt":
		return t.refValue(c.Args[0])
	case "FocusFirst", "FocusLast":
		if !t.constSelector(c.Args[0], method, "r."+method+`("[role=menuitem]")`) {
			return ""
		}
	}
	return t.args(c.Args)
}

// refValue translates x, a ref passed to a ref's method: rx.ElementByID(id)
// to $.byID(id), a ref to its capture, the object of its methods.
func (t *translator) refValue(x ast.Expr) string {
	byID := t.elementByID(x)
	if byID == nil {
		return t.procReceiver(x)
	}
	if _, ok := t.elementID(byID); !ok {
		return ""
	}
	return "$.byID(" + t.expr(byID.Args[0]) + ")"
}

// scrollAligns are the alignments of ScrollIntoView and ScrollToChild,
// variables of package rx, with the block the browser takes.
var scrollAligns = map[string]string{"AlignNearest": "nearest", "AlignCenter": "center", "AlignStart": "start", "AlignEnd": "end"}

// scrollOptionsRule is the error for an option of method that is not one.
func scrollOptionsRule(method string) string {
	example := "r.ScrollIntoView(AlignCenter, Smooth)"
	if method == "ScrollToChild" {
		example = "r.ScrollToChild(i, AlignCenter, Smooth)"
	}
	return "the options of " + method + " are written in the call: one of AlignNearest, AlignCenter, AlignStart and AlignEnd, " +
		"and Smooth, as " + example
}

// scrollArgs translates options, the options of method in the call c, each
// a variable of package rx written in the call, to the block of its
// alignment, fallback without one, and "smooth" with Smooth; to nothing
// without options. It reports any other argument, a second alignment and
// Smooth twice.
func (t *translator) scrollArgs(c *ast.CallExpr, options []ast.Expr, method, fallback string) string {
	if c.Ellipsis.IsValid() {
		t.fail(c.Pos(), scrollOptionsRule(method))
		return ""
	}
	align, smooth := "", false
	for _, arg := range options {
		name := ""
		if v, ok := t.callee(ast.Unparen(arg)).(*types.Var); ok && v.Pkg() != nil && v.Pkg().Path() == rxPath && v.Parent() == v.Pkg().Scope() {
			name = v.Name()
		}
		switch {
		case name == "Smooth" && smooth:
			t.fail(arg.Pos(), method+" takes Smooth once")
		case name == "Smooth":
			smooth = true
		case scrollAligns[name] != "" && align != "":
			t.fail(arg.Pos(), method+" takes one alignment, not "+align+" and "+name)
		case scrollAligns[name] != "":
			align = name
		default:
			t.fail(arg.Pos(), scrollOptionsRule(method))
		}
	}
	switch {
	case smooth:
		return strconv.Quote(cmp.Or(scrollAligns[align], fallback)) + `, "smooth"`
	case align != "":
		return strconv.Quote(scrollAligns[align])
	}
	return ""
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
