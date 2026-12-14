package transpile

import (
	"go/ast"
	"go/types"
)

// refMethods are the methods of an rx.ElementRef that a handler or an
// effect function calls, with the name of the decoded ref's function in the
// browser (browser/refs.js).
var refMethods = map[string]string{
	"Focus": "focus", "Blur": "blur", "Select": "select", "ScrollIntoView": "scrollIntoView", "Click": "click",
	"ShowModal": "showModal", "Show": "show", "Close": "close", "ShowPopover": "showPopover", "HidePopover": "hidePopover",
	"Reset": "reset", "RequestSubmit": "requestSubmit",
}

func isRef(t types.Type) bool { return isNamed(t, rxPath, "ElementRef") }

// refCall translates r.Method() on an rx.ElementRef captured from outside
// the expression, or returns false for any other call. Like navigation it
// acts on the page, so only a handler or an effect function may do it, the
// expressions whose root is a function literal.
func (t *translator) refCall(c *ast.CallExpr, sel *ast.SelectorExpr) (string, bool) {
	method := t.method(sel, isRef)
	if method == "" {
		return "", false
	}
	js := refMethods[method]
	switch _, root := ast.Unparen(t.root).(*ast.FuncLit); {
	case js == "":
		t.reject(c.Pos(), "calling "+method+" of an element reference")
		return "", true
	case !root:
		t.reject(c.Pos(), "acting on an element outside a handler")
		return "", true
	}
	return t.procReceiver(sel.X) + "." + js + "()", true
}
