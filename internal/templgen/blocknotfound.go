package templgen

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// ui.NotFound in a block or a view (design-universal-forms 2): the server
// renders c and sets status 404 on a document's answer; a render in the
// browser has no status to set, so it writes c's body, a component of the
// module called directly or a component value, or nothing for nil.

// notFound writes @ui.NotFound(c), call, at at.
func (bb *blockBuilder) notFound(call *ast.CallExpr, at parser.Position) {
	if len(call.Args) != 1 {
		bb.fail(at, stopComponent)
		return
	}
	bb.allow("notFound")
	arg := ast.Unparen(call.Args[0])
	inner, ok := arg.(*ast.CallExpr)
	switch {
	case isNil(bb.r.pkg.Info, arg):
	case !ok:
		// A component value: a local of the template (blockchildren.go),
		// varied as the server varies ui.NotFound around it (givenVaries).
		bb.varyComponent(arg, func() { bb.renderValue(arg) })
	default:
		bb.componentCall(inner, at)
	}
}

// componentCall writes inner, a call of a component given as a value, at
// at, as any call of a component (callee): of the package, or of another
// package of the module; generic, or taking children, which it is given
// none of.
func (bb *blockBuilder) componentCall(inner *ast.CallExpr, at parser.Position) {
	info := bb.r.pkg.Info
	fun, _, _ := genericFun(inner.Fun)
	if f, ok := fun.(*ast.SelectorExpr); ok {
		fn, _ := info.Uses[f.Sel].(*types.Func)
		if info.Selections[f] != nil || fn == nil || fn.Pkg() == nil || fn.Pkg().Path() == uiPath {
			bb.fail(at, stopComponent)
			return
		}
	}
	name, _, _ := strings.Cut(types.ExprString(inner), "(")
	if ref, takes, ok := bb.callee(inner, name, at); ok {
		bb.writeCall(ref, inner, nil, takes)
	}
}
