package templgen

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"github.com/yspoof/templstack/internal/gosrc"
)

// A key declared twice (docs/urlstate.md): the server panics on the second
// declaration of one key of URL state (Query and QueryFlag share the key)
// or of a snapshot in one render: the page, every component it renders and
// its layouts (rx/query.go pageState). A component that declares one twice
// where its body evaluates both exactly once, by itself or through a
// component of its package it renders there, never renders, so it is
// refused at generation. The scan of a body stops where it ends the render
// unconditionally (ui.Fail, ui.Redirect, ui.Moved, or a template of the
// package that does), which the server never passes; ui.NotFound only sets
// the status. A declaration that may not run (a branch, a loop,
// a component's children, a function literal, the right of && or ||) is
// left to the render; so are storage signals, whose declarations of one key
// are one signal.

// stateKinds are the server's kinds of the keyed page signals.
var stateKinds = map[string]string{"Query": "q", "QueryFlag": "q", "Snapshot": "s"}

// keyDecl is a declaration of a key a body evaluates exactly once: kind
// and key ("q page"), the rx function that declares it, the template it
// declares it through ("" for the body's own call) and where.
type keyDecl struct {
	key, fn, via string
	pos          token.Pos
}

// by names what declares d: "Query", or "@filter (its Query)".
func (d keyDecl) by() string {
	if d.via == "" {
		return d.fn
	}
	return "@" + d.via + " (its " + d.fn + ")"
}

// keysTwice refuses, in each template of the file, a key declared twice.
func (r *rewriter) keysTwice() {
	k := keyScan{info: r.pkg.Info, pkg: r.pkg.Types, bodies: templBodies(r.pkg), memo: map[*ast.FuncLit]scanned{}}
	for _, d := range r.ast.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Recv != nil || k.bodies[fd.Name.Name] == nil {
			continue
		}
		first := map[string]keyDecl{}
		for _, d := range k.scan(k.bodies[fd.Name.Name]).keys {
			f, ok := first[d.key]
			if !ok {
				first[d.key] = d
				continue
			}
			at := r.f.errorAt(r.pkg.Fset.Position(f.pos), "")
			r.errorAt(d.pos, fmt.Sprintf("%s declares the key %q a second time in this render (first by %s at %d:%d), where the server panics: declare it once and pass the signal", d.by(), d.key[2:], f.by(), at.Line, at.Column))
		}
	}
}

// templBodies returns the function templ writes around each template body
// of pkg, by the template's name.
func templBodies(pkg *gosrc.Package) map[string]*ast.FuncLit {
	bodies := map[string]*ast.FuncLit{}
	for _, f := range pkg.Files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Body == nil || len(fd.Body.List) != 1 {
				continue
			}
			ret, ok := fd.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				continue
			}
			if call, ok := ret.Results[0].(*ast.CallExpr); ok && len(call.Args) == 1 {
				if lit, ok := call.Args[0].(*ast.FuncLit); ok && templFunc(lit) {
					bodies[fd.Name.Name] = lit
				}
			}
		}
	}
	return bodies
}

// keyScan finds the keys template bodies declare exactly once.
type keyScan struct {
	info   *types.Info
	pkg    *types.Package
	bodies map[string]*ast.FuncLit
	// memo holds what each scanned body declares, one declaration per
	// key; nothing while it is being scanned.
	memo map[*ast.FuncLit]scanned
}

// scanned is what a body declares exactly once, and whether it ends the
// render unconditionally.
type scanned struct {
	keys []keyDecl
	ends bool
}

// renderEnds are the functions of package ui whose component ends the
// render (render.ErrEnded).
var renderEnds = []string{"Fail", "Redirect", "Moved"}

// scan returns, in order, the declarations of keys body evaluates exactly
// once with its render's ctx: its own calls of Query, QueryFlag and
// Snapshot of a constant key, and the keys of each template of the package
// it renders, up to where it ends the render.
func (k *keyScan) scan(body *ast.FuncLit) scanned {
	var out scanned
	ctx := templCtx(k.info, body)
	if ctx == nil {
		return out
	}
	var inspect func(ast.Node) bool
	inspect = func(n ast.Node) bool {
		if out.ends {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit, *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.DeferStmt, *ast.GoStmt:
			return false
		case *ast.BinaryExpr:
			return n.Op != token.LAND && n.Op != token.LOR
		case *ast.CallExpr:
			// The operands first, as Go evaluates them before the call.
			ast.Inspect(n.Fun, inspect)
			for _, a := range n.Args {
				ast.Inspect(a, inspect)
			}
			name := rxCall(k.info, n)
			if kind := stateKinds[name]; kind != "" && len(n.Args) > 1 && k.info.Uses[identOf(n.Args[0])] == ctx {
				if v := k.info.Types[n.Args[1]].Value; v != nil && v.Kind() == constant.String {
					out.keys = append(out.keys, keyDecl{key: kind + " " + constant.StringVal(v), fn: name, pos: n.Pos()})
				}
			}
			fn, at := k.rendered(n, ctx)
			switch {
			case fn == nil:
			case fn.Pkg().Path() == uiPath && fn.Signature().Recv() == nil && slices.Contains(renderEnds, fn.Name()):
				out.ends = true
			case fn.Pkg() == k.pkg && fn.Signature().Recv() == nil && k.bodies[fn.Name()] != nil:
				callee := k.keys(k.bodies[fn.Name()])
				for _, d := range callee.keys {
					out.keys = append(out.keys, keyDecl{key: d.key, fn: d.fn, via: fn.Name(), pos: at})
				}
				out.ends = callee.ends
			}
			return false
		}
		return true
	}
	ast.Inspect(body.Body, inspect)
	return out
}

// keys returns what body declares exactly once, one declaration per key.
func (k *keyScan) keys(body *ast.FuncLit) scanned {
	if s, ok := k.memo[body]; ok {
		return s
	}
	k.memo[body] = scanned{} // a template that renders itself adds nothing
	s := k.scan(body)
	seen := map[string]bool{}
	var keys []keyDecl
	for _, d := range s.keys {
		if !seen[d.key] {
			seen[d.key] = true
			keys = append(keys, d)
		}
	}
	s.keys = keys
	k.memo[body] = s
	return s
}

// rendered returns the function c whose component call renders with ctx,
// c(...).Render(ctx or templ.WithChildren(ctx, ...), w), and the position
// of c(...); nil for any other call.
func (k *keyScan) rendered(call *ast.CallExpr, ctx types.Object) (*types.Func, token.Pos) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Render" || len(call.Args) != 2 {
		return nil, token.NoPos
	}
	inner, _ := sel.X.(*ast.CallExpr)
	fn := calleeOf(k.info, inner)
	if fn == nil || fn.Pkg() == nil {
		return nil, token.NoPos
	}
	arg := call.Args[0]
	if with, ok := arg.(*ast.CallExpr); ok && len(with.Args) == 2 {
		if f := calleeOf(k.info, with); f != nil && f.Pkg() != nil && f.Pkg().Path() == templPath && f.Name() == "WithChildren" {
			arg = with.Args[0]
		}
	}
	if k.info.Uses[identOf(arg)] != ctx {
		return nil, token.NoPos
	}
	return fn, inner.Pos()
}

// templCtx returns the ctx templ declares first in body, or nil.
func templCtx(info *types.Info, body *ast.FuncLit) types.Object {
	if len(body.Body.List) == 0 {
		return nil
	}
	a, ok := body.Body.List[0].(*ast.AssignStmt)
	if !ok {
		return nil
	}
	for _, l := range a.Lhs {
		if id, ok := l.(*ast.Ident); ok && id.Name == "ctx" {
			return info.Defs[id]
		}
	}
	return nil
}
