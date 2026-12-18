package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// The ctx rule (design-universal-forms 4): in a block or a view the
// template's ctx may appear only as the first argument of a call whose
// callee is declared in a package of the framework's module (State, Query,
// res.Get, ...), judged by the callee's object. Any other use reads the
// request, which a render in the browser does not have: it stops with one
// message naming the two ways out. A function of package ui given ctx
// (ui.Request, ui.Cookie, ui.Flashed, ui.Session, ...) and a value of the
// request (its URL, query, header) stop with the rewrite that reads the same
// data in the browser. Every such use fails translation, so the rule
// replaces the translator's message where a translation fails
// (translationStop).

// The stops of the ctx rule.
const (
	stopCtx     = "%s reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server"
	stopRequest = "%s reads the request: take the path from the page's parameters, the query from URL state (Query), cookies, headers, the session or the viewer from a resource; or mark the component //templstack:server"
)

// requestStop returns the stop of the first use in n of the template's ctx
// that the rule refuses, else of the first value of the request, and its
// place; "" for none.
func (bb *blockBuilder) requestStop(n ast.Node) (string, token.Pos) {
	info := bb.r.pkg.Info
	var stack []ast.Node
	what, at := "", token.NoPos
	ast.Inspect(n, func(x ast.Node) bool {
		if x == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		stack = append(stack, x)
		id, ok := x.(*ast.Ident)
		if what != "" || !ok || !bb.r.isTemplateCtx(info.Uses[id]) {
			return what == ""
		}
		call, _ := parentOf(stack).(*ast.CallExpr)
		var use ast.Expr
		switch fn := calleeOf(info, call); {
		case call == nil:
			use, what = chainOf(stack[:len(stack)-1], id), stopCtx
		case len(call.Args) == 0 || ast.Unparen(call.Args[0]) != id, fn == nil || fn.Pkg() == nil || !inModule(fn.Pkg().Path()):
			use, what = call, stopCtx
		case fn.Pkg().Path() == uiPath && fn.Type().(*types.Signature).Recv() == nil:
			use, what = chainOf(stack[:len(stack)-2], call), stopRequest
		}
		if use != nil {
			what, at = fmt.Sprintf(what, types.ExprString(use)), use.Pos()
		}
		return what == ""
	})
	if what != "" {
		return what, at
	}
	ast.Inspect(n, func(x ast.Node) bool {
		if e, ok := x.(ast.Expr); ok && what == "" && typeClass(info.TypeOf(e)) == "requestRead" {
			what, at = fmt.Sprintf(stopRequest, types.ExprString(e)), e.Pos()
		}
		return what == ""
	})
	return what, at
}

// parentOf returns the node below the last of stack, or nil.
func parentOf(stack []ast.Node) ast.Node {
	if len(stack) < 2 {
		return nil
	}
	return stack[len(stack)-2]
}

// chainOf returns the outermost expression of stack, the ancestors of x,
// that reads x: a selector, an index or a call of a method of it.
func chainOf(stack []ast.Node, x ast.Expr) ast.Expr {
	for i := len(stack) - 1; i >= 0; i-- {
		switch p := stack[i].(type) {
		case *ast.SelectorExpr:
			if p.X != x {
				return x
			}
		case *ast.IndexExpr:
			if p.X != x {
				return x
			}
		case *ast.CallExpr:
			if p.Fun != x {
				return x
			}
		case *ast.ParenExpr:
		default:
			return x
		}
		x = stack[i].(ast.Expr)
	}
	return x
}

// calleeOf returns the function or method call calls, or nil.
func calleeOf(info *types.Info, call *ast.CallExpr) *types.Func {
	if call == nil {
		return nil
	}
	fun, _, _ := genericFun(call.Fun)
	switch f := ast.Unparen(fun).(type) {
	case *ast.Ident:
		fn, _ := info.Uses[f].(*types.Func)
		return fn
	case *ast.SelectorExpr:
		if s := info.Selections[f]; s != nil {
			fn, _ := s.Obj().(*types.Func)
			return fn
		}
		fn, _ := info.Uses[f.Sel].(*types.Func)
		return fn
	}
	return nil
}

// inModule reports whether path is a package of the framework's module
// (frameworkPath).
func inModule(path string) bool {
	return path == frameworkPath || strings.HasPrefix(path, frameworkPath+"/")
}

// isTemplateCtx reports whether obj is the ctx of a template's generated
// function: the variable templ declares from its input, ctx :=
// templ_7745c5c3_Input.Context, not a local of the template's own.
func (r *rewriter) isTemplateCtx(obj types.Object) bool {
	v, ok := obj.(*types.Var)
	if !ok || v.Name() != "ctx" || !isNamed(v.Type(), "context", "Context") {
		return false
	}
	found := false
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if found || n == nil || n.Pos() > v.Pos() || n.End() <= v.Pos() {
			return false
		}
		if a, ok := n.(*ast.AssignStmt); ok {
			for i, lhs := range a.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && id.Pos() == v.Pos() && i < len(a.Rhs) {
					found = strings.HasPrefix(types.ExprString(a.Rhs[i]), "templ_7745c5c3_Input.")
				}
			}
		}
		return true
	})
	return found
}
