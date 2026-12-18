package templgen

import (
	"go/ast"
	"go/types"
	"strings"
)

// Components and attributes without a call on a csr=false page (nojs.go):
// the check follows calls, so what reaches a template as a value, @banner
// of a package variable, @s.Body of a field, @body of a parameter, or
// { attrs... } of a variable or a parameter, has an origin it cannot read,
// and a handler in it would silently never run. Each such form is refused,
// also behind a conversion (@templ.Component(banner)), in a literal of a
// type written in Go (@Wrap{Body: banner}, whose Render is Go) and as an
// argument of a function of templ or of the framework, which the check
// does not follow (@templ.Join(banner)); a call by name, a component's
// children (templ's own closures, checked where the caller writes them),
// templ.NopComponent, a function literal converted to a component (its
// body is read) and a literal of attributes are read.

// templRuntimePath is the import path of templ's runtime package.
const templRuntimePath = templPath + "/runtime"

// valueUse returns, for call, templ's render of a component value or its
// spread of attributes, the value that reaches the template without a
// call and its need; false for any other call.
func (r *rewriter) valueUse(call *ast.CallExpr) (ast.Expr, need, bool) {
	info := r.pkg.Info
	var x ast.Expr
	attrs := false
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Render" && r.componentType(info.TypeOf(sel.X)) {
		x = r.converted(sel.X)
	} else if len(call.Args) > 0 && (isFuncCall(info, call, templRuntimePath, "RenderAttributes") || isFuncCall(info, call, templPath, "RenderAttributes")) {
		x, attrs = r.converted(call.Args[len(call.Args)-1]), true
	}
	if x == nil || r.readableValue(x) {
		return nil, need{}, false
	}
	return x, need{value: types.ExprString(x), attrs: attrs}, true
}

// converted returns e without its parentheses and without the conversions
// around it: templ.Component(banner) is banner.
func (r *rewriter) converted(e ast.Expr) ast.Expr {
	for {
		e = ast.Unparen(e)
		call, ok := e.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !r.pkg.Info.Types[call.Fun].IsType() {
			return e
		}
		e = call.Args[0]
	}
}

// passedValue returns, for call, a call of a function of templ or of the
// framework, which the check does not follow, the first component or
// attributes it is passed that reach the template without a call, and its
// need: templ.Join(banner), templ.WithChildren(ctx, body).
func (r *rewriter) passedValue(call *ast.CallExpr) (ast.Expr, need, bool) {
	info := r.pkg.Info
	if fn := funcOf(info, call); fn == nil || !frameworkFunc(fn) {
		return nil, need{}, false
	}
	for _, arg := range call.Args {
		t := info.TypeOf(arg)
		component := r.componentType(t)
		if x := r.converted(arg); (component || r.attributesType(t)) && !r.readableValue(x) {
			return x, need{value: types.ExprString(x), attrs: !component}, true
		}
	}
	return nil, need{}, false
}

// componentType reports whether a value of type t is a templ.Component:
// the interface, templ.ComponentFunc, any type with its Render method,
// on a pointer receiver too.
func (r *rewriter) componentType(t types.Type) bool {
	return t != nil && (r.isComponent(t) || r.isComponent(types.NewPointer(t)))
}

// attributesType reports whether a value of type t is attributes: a
// templ.Attributer, the interface, templ.Attributes or any type with its
// Items method, on a pointer receiver too.
func (r *rewriter) attributesType(t types.Type) bool {
	if t == nil {
		return false
	}
	for _, p := range r.pkg.Types.Imports() {
		if p.Path() == templPath {
			iface, _ := p.Scope().Lookup("Attributer").Type().Underlying().(*types.Interface)
			return iface != nil && (types.Implements(t, iface) || types.Implements(types.NewPointer(t), iface))
		}
	}
	return false
}

// readableValue reports whether x, a component or attributes a template
// renders, without the conversions around it (converted), has an origin
// the check reads: a call (followed, or refused as written in Go), a
// function literal, whose body the check reads, a literal of a type of
// templ or of a type without a name, which has no method written in Go,
// templ's own closure of children, or a value of package templ.
func (r *rewriter) readableValue(x ast.Expr) bool {
	switch x := x.(type) {
	case *ast.CallExpr, *ast.FuncLit:
		return true
	case *ast.CompositeLit:
		n, ok := types.Unalias(r.pkg.Info.TypeOf(x)).(*types.Named)
		return !ok || n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == templPath
	case *ast.Ident:
		return strings.HasPrefix(x.Name, "templ_7745c5c3_")
	case *ast.SelectorExpr:
		pkg, ok := r.pkg.Info.Uses[identOf(x.X)].(*types.PkgName)
		return ok && pkg.Imported().Path() == templPath
	}
	return false
}
