package templgen

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// What Go written in a template may render a component where it stands, and
// what of it may hold the template's ctx, with which it would (statevary.go
// varyEdits).

// mayRender reports whether n, Go of a template, may render a component
// where template text says so: a call written in the template calls a
// component's Render; or, unless it calls a template or a function of
// package rx, ui, rx/ref or on (owned), a conversion or a builtin, it calls a
// function value (a local, a field, an element, a method value: no
// function or method declared, nor a function literal called where it is
// written, whose body this walk judges), a method of what may hold the
// template's ctx (carries), or a function given a component or what may
// hold ctx (a closure that captured it), which may render one with it. A
// function given a function that holds no ctx (a handler, a comparison)
// renders nothing with it. templ's own calls render
// the template's nodes, and its functions render the children, which
// varyEdits judges where they stand.
func (r *rewriter) mayRender(n ast.Node) bool {
	info := r.pkg.Info
	var carry map[types.Object]bool // made for the first call that needs it
	handlers := map[*ast.FuncLit]bool{}
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			return !found && !handlers[lit] && r.writtenAt(lit.Pos()) // not templ's: the children's
		}
		call, ok := n.(*ast.CallExpr)
		if found || !ok || !r.writtenAt(call.Lparen) {
			return !found
		}
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Render" && r.isComponent(info.TypeOf(sel.X)) {
			found = true
			return false
		}
		if fn := funcOf(info, call); fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == onPath {
			// A handler written as a function literal runs on an event,
			// not while the page renders; any other argument runs now.
			for _, a := range call.Args {
				if lit, ok := ast.Unparen(a).(*ast.FuncLit); ok {
					handlers[lit] = true
				}
			}
		}
		if tv := info.Types[call.Fun]; tv.IsType() || tv.IsBuiltin() || r.owned(call) {
			return true
		}
		if carry == nil {
			carry = r.carriers(r.funcDeclAt(call.Pos()))
		}
		_, lit := ast.Unparen(call.Fun).(*ast.FuncLit)
		found = funcOf(info, call) == nil && !lit || r.carries(call.Fun, carry) || slices.ContainsFunc(call.Args, func(a ast.Expr) bool {
			return r.isComponent(info.TypeOf(a)) || r.carries(a, carry)
		})
		return !found
	})
	return found
}

// owned reports whether call calls a template the generator writes, or a
// function or a method of package rx, ui, rx/ref or on (whose handlers run
// on an event, not while the page renders): none renders what it is given
// but as varyEdits judges (componentVaries).
func (r *rewriter) owned(call *ast.CallExpr) bool {
	fn := funcOf(r.pkg.Info, call)
	return r.callsTemplate(call) || fn != nil && fn.Pkg() != nil && slices.Contains([]string{rxPath, uiPath, refPath, onPath}, fn.Pkg().Path())
}

// funcDeclAt returns the function declaration of the file at pos, or nil.
func (r *rewriter) funcDeclAt(pos token.Pos) *ast.FuncDecl {
	for _, d := range r.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Pos() <= pos && pos < fd.End() {
			return fd
		}
	}
	return nil
}

// carriers returns what in fd, a template's function, may hold its ctx:
// the template's ctx (isTemplateCtx), and each variable written in the
// template whose type can hold a context (mayHoldCtx) and that is given
// what carries one: by its declaration or an assignment, by a range over
// it, by a send on it (a channel), or beside it in a call written in the
// template, which may keep ctx
// in what it is given (a pointer, a receiver). Only a closure or a value
// built with ctx reaches it without being given it.
func (r *rewriter) carriers(fd *ast.FuncDecl) map[types.Object]bool {
	info, carry := r.pkg.Info, map[types.Object]bool{}
	if fd == nil {
		return carry
	}
	seen := map[types.Object]bool{}
	ast.Inspect(fd, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "ctx" && !seen[info.Uses[id]] {
			seen[info.Uses[id]] = true
			carry[info.Uses[id]] = r.isTemplateCtx(info.Uses[id])
		}
		return true
	})
	for grew := true; grew; {
		grew = false
		mark := func(e ast.Expr) {
			id := rootIdent(e)
			if id == nil || !r.writtenAt(id.Pos()) {
				return
			}
			if v, ok := info.ObjectOf(id).(*types.Var); ok && !carry[v] && !renderInvariant(v) && mayHoldCtx(v.Type(), map[types.Type]bool{}) {
				carry[v], grew = true, true
			}
		}
		given := func(lhs []ast.Expr, rhs []ast.Expr) {
			for i, l := range lhs {
				if len(rhs) == len(lhs) && r.carries(rhs[i], carry) || len(rhs) == 1 && r.carries(rhs[0], carry) {
					mark(l)
				}
			}
		}
		ast.Inspect(fd, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				given(n.Lhs, n.Rhs)
			case *ast.ValueSpec:
				lhs := make([]ast.Expr, len(n.Names))
				for i, name := range n.Names {
					lhs[i] = name
				}
				given(lhs, n.Values)
			case *ast.RangeStmt:
				if r.carries(n.X, carry) {
					mark(n.Key)
					mark(n.Value)
				}
			case *ast.SendStmt:
				if r.carries(n.Value, carry) {
					mark(n.Chan)
				}
			case *ast.CallExpr:
				if r.writtenAt(n.Lparen) && !r.owned(n) && r.carries(n, carry) {
					mark(n.Fun)
					for _, a := range n.Args {
						mark(a)
					}
				}
			}
			return true
		})
	}
	return carry
}

// carries reports whether x names a carrier (carriers), outside a field
// of a type that cannot hold a context, and outside the ctx a call of rx,
// ui or rx/ref, or a template, is given first, the render's: what it is
// given besides still counts (a State seeded with such a value).
func (r *rewriter) carries(x ast.Node, carry map[types.Object]bool) bool {
	info, found := r.pkg.Info, false
	ast.Inspect(x, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			if r.owned(n) {
				found = r.carries(n.Fun, carry) || slices.ContainsFunc(n.Args, func(a ast.Expr) bool {
					return !(a == n.Args[0] && carry[info.Uses[identOf(a)]]) && r.carries(a, carry)
				})
				return false
			}
		case *ast.SelectorExpr:
			if s := info.Selections[n]; s != nil && s.Kind() == types.FieldVal && !mayHoldCtx(info.TypeOf(n), map[types.Type]bool{}) {
				return false
			}
		case *ast.Ident:
			found = carry[info.Uses[n]]
		}
		return !found
	})
	return found
}

// rootIdent returns the variable e stands for or selects, indexes or
// points into (s, s.f, s[i], *s, &s), or nil.
func rootIdent(e ast.Expr) *ast.Ident {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return rootIdent(e.X)
	case *ast.IndexExpr:
		return rootIdent(e.X)
	case *ast.StarExpr:
		return rootIdent(e.X)
	case *ast.UnaryExpr:
		return rootIdent(e.X)
	}
	return nil
}

// mayHoldCtx reports whether a value of type t may hold a context: an
// interface, a function or a type parameter may, and so may a pointer,
// slice, array, map, channel or struct of one; a basic type cannot.
func mayHoldCtx(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return false
	case *types.Pointer:
		return mayHoldCtx(u.Elem(), seen)
	case *types.Slice:
		return mayHoldCtx(u.Elem(), seen)
	case *types.Array:
		return mayHoldCtx(u.Elem(), seen)
	case *types.Chan:
		return mayHoldCtx(u.Elem(), seen)
	case *types.Map:
		return mayHoldCtx(u.Key(), seen) || mayHoldCtx(u.Elem(), seen)
	case *types.Struct:
		for i := range u.NumFields() {
			if mayHoldCtx(u.Field(i).Type(), seen) {
				return true
			}
		}
		return false
	}
	return true
}
