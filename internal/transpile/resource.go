package transpile

import (
	"go/ast"
	"go/types"
	"strings"
)

// Resources: a resource of package ui is a named server function a
// template reads with Get. It travels as a capture of code q, the name the
// browser asks for (browser/resource.js). Get is a reactive read in an
// expression and an awaited fetch in the root literal of a handler or an
// Effect function; Refresh asks the server again from a handler; Pending
// and Failed read its state, as for procedures (hasState).

// resourceTypes are the resource types of package ui, one per argument
// count.
var resourceTypes = []string{"Resource0", "Resource1", "Resource2", "Resource3"}

// IsResource reports whether t is a resource type of package ui, Resource0
// to Resource3.
func IsResource(t types.Type) bool { return isNamed(t, uiPath, resourceTypes...) }

// refPath is the package of the generated forms, which holds Consumed.
const refPath = "github.com/yspoof/templstack/rx/ref"

// resourceCall translates a resource's Get or Refresh and rejects creating
// a resource, or returns false for any other call. A resource must be
// registered on the server before any request, so an expression cannot
// make one.
func (t *translator) resourceCall(c *ast.CallExpr, obj types.Object) (string, bool) {
	if fn, ok := obj.(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == uiPath && strings.HasPrefix(fn.Name(), "NewResource") {
		t.reject(c.Pos(), "creating a resource")
		return "", true
	}
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	switch t.method(sel, IsResource) {
	case "Get":
		return t.resourceGet(c, sel), true
	case "Refresh":
		return t.resourceRefresh(c, sel), true
	}
	return "", false
}

// resourceGet translates q.Get(ctx, args). The context is checked and not
// translated: the browser's resource belongs to the page. In the root
// literal of a handler or an Effect function the read waits for the
// server when the page holds no value, as a procedure call does; a nested
// literal cannot wait. Anywhere else it reads the page's copy, which
// makes the expression reactive: it follows refreshes and its arguments.
// A read in the body of a called function is refused, as its other
// package variables are.
func (t *translator) resourceGet(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	result := t.typeOf(c)
	switch {
	case t.current() != nil:
		t.reject(c.Pos(), "reading a resource inside a called function")
	case !t.componentCtx(c.Args[0]):
		t.reject(c.Args[0].Pos(), "passing a context other than the component's ctx to a resource")
	case !travels(result):
		t.rejectType(c.Pos(), "reading a resource of result type ", result)
	case t.resourceFetches() && t.literals > 1:
		t.reject(c.Pos(), "reading a resource in a nested function literal")
	case t.resourceFetches():
		t.async = true
		t.run = true
		return "(await " + t.procReceiver(sel.X) + ".fetch(" + runParam + strings.Join(append([]string{""}, t.resourceArgs(c)...), ", ") + "))"
	default:
		t.reactive = true
		return t.procReceiver(sel.X) + ".get(" + strings.Join(t.resourceArgs(c), ", ") + ")"
	}
	return ""
}

// resourceArgs translates the arguments of r.Get(ctx, args...) after the
// context, each as its parameter's type: nil for an optional value is null.
func (t *translator) resourceArgs(c *ast.CallExpr) []string {
	params := t.typeOf(c.Fun).Underlying().(*types.Signature).Params()
	js := make([]string, len(c.Args)-1)
	for i, arg := range c.Args[1:] {
		js[i] = t.valueAs(arg, params.At(i+1).Type())
	}
	return js
}

// resourceFetches reports whether a resource read waits for the server:
// in an expression whose root is a function literal, a handler or an
// Effect function, as for a procedure call.
func (t *translator) resourceFetches() bool {
	return t.rootLit() != nil
}

// componentCtx reports the context of the component, written ctx or, as
// the generator writes a consumer read, templstackref.Consumed(ctx): a
// local variable of type context.Context declared outside the expression.
func (t *translator) componentCtx(arg ast.Expr) bool {
	arg = ast.Unparen(arg)
	if c, ok := arg.(*ast.CallExpr); ok && len(c.Args) == 1 {
		if fn, ok := t.callee(ast.Unparen(c.Fun)).(*types.Func); ok && inPackage(fn, refPath, "Consumed") {
			arg = ast.Unparen(c.Args[0])
		}
	}
	id, ok := arg.(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := t.info.Uses[id].(*types.Var)
	return ok && !t.inside(v) && v.Parent() != v.Pkg().Scope() && isNamed(v.Type(), "context", "Context")
}

// resourceRefresh translates q.Refresh() to a call of the capture's
// refresh, which asks again for every set of arguments the page shows and
// returns: no await. As a shard's Refresh, it runs only in a handler or an
// Effect function, nested literals included.
func (t *translator) resourceRefresh(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	if !t.resourceFetches() {
		t.reject(c.Pos(), "refreshing a resource outside a handler")
		return ""
	}
	return t.procReceiver(sel.X) + ".refresh()"
}

// isResourceFetch reports a resource's Get that the browser awaits: one in
// a handler or an Effect function.
func (t *translator) isResourceFetch(sel *ast.SelectorExpr) bool {
	return t.method(sel, IsResource) == "Get" && t.resourceFetches()
}
