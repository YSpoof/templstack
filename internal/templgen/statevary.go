package templgen

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// The wrapping of what a page renders that may make another State on
// another render (statekeys.go, "The States of a page region"): the server
// writes templstackref.VaryIn(ctx) and VaryOut(ctx) around it, a view
// b.vary(1) and b.vary(-1), and a State made in between is unknown.

// varyEdits returns the edits that write templstackref.VaryIn(ctx) before
// and templstackref.VaryOut(ctx) after each if (with its else), for, switch
// and type switch of a template that holds a State, a component's render (a call, a
// component value, the children): a State made while it runs, at any depth
// of calls, is unknown in member k (render.Context.Vary). A view says the
// same around the same structures (varyAround). One of plain markup gets
// nothing: a loop over rows costs nothing more. So does each component's
// render after a return written in a {{ }} statement, and in a template
// whose statements jump (firstExit), which no view translates; and a
// statement that defers or starts a goroutine says VaryIn before it and
// defers VaryOut, so what it defers runs inside.
func (r *rewriter) varyEdits() []edit {
	var edits []edit
	elseIfs, listed := map[ast.Node]bool{}, map[ast.Node]bool{}
	spans := r.statementSpans()
	exited := r.exits()
	ast.Inspect(r.ast, func(n ast.Node) bool {
		wrap := func(stmt ast.Stmt) {
			start, end := r.offset(stmt.Pos()), r.offset(stmt.End())
			edits = append(edits, edit{start, start, refAlias + ".VaryIn(ctx)\n"}, edit{end, end, "\n" + refAlias + ".VaryOut(ctx)"})
		}
		switch n := n.(type) {
		case *ast.FuncDecl:
			return !r.inSource(n) // a function written in Go, no template
		case *ast.FuncLit:
			return !r.writtenAt(n.Pos()) // a handler's, or an argument's: run at another time
		case *ast.IfStmt:
			if n.Else != nil {
				elseIfs[n.Else] = true
			}
		case *ast.BlockStmt:
			for _, s := range n.List {
				_, clause := s.(*ast.CaseClause)
				listed[s] = !clause
			}
		case *ast.CaseClause:
			for _, s := range n.Body {
				listed[s] = true
			}
		}
		stmt, ok := n.(ast.Stmt)
		// After a return written in a statement, or anywhere in a template
		// that jumps, a render is reached on one render and not on
		// another, or more than once: what it makes is unknown.
		after := ok && exited(stmt.Pos())
		switch {
		case !ok || !listed[n] || elseIfs[n]:
			// Not a statement of a list: a header's, or an else.
			return true
		case slices.ContainsFunc(spans, func(s [2]token.Pos) bool { return s[0] <= n.Pos() && n.Pos() < s[1] }):
			// A statement of a {{ }}: what it renders, and how often, is
			// not known. What it defers, or starts in a goroutine, runs
			// after every wrapping closed: from it on, the render says so
			// until the function returns, after the deferred calls.
			if r.defers(stmt) {
				at := r.offset(stmt.Pos())
				edits = append(edits, edit{at, at, refAlias + ".VaryIn(ctx)\ndefer " + refAlias + ".VaryOut(ctx)\n"})
			}
			if r.mayRender(stmt) {
				wrap(stmt)
			}
			return false
		case r.templateStructure(stmt):
			if r.varies(stmt) || r.mayRender(stmt) {
				wrap(stmt)
			}
			return true
		case r.rendered(stmt) == nil:
			// templ's own, with template text in it: a text, an attribute;
			// or without: the children's render, which after an exit is
			// one as a component's is (varies).
			if r.mayRender(stmt) || after && r.varies(stmt) {
				wrap(stmt)
				return false
			}
			return true
		case !after && !r.componentVaries(r.rendered(stmt)):
			return true
		}
		wrap(stmt)
		// The children are the caller's: while a template renders them,
		// the render takes back what it says around the call (its own
		// structures around them say so again). Not while a component no
		// template writes renders them: how often, and where, is not known;
		// nor after an exit, which the children stand after too.
		if call, ok := r.rendered(stmt).(*ast.CallExpr); ok && !after && r.callsTemplate(call) {
			if lit := r.childrenLit(call); lit != nil && len(lit.Body.List) > 0 {
				at := r.offset(lit.Body.List[0].End())
				edits = append(edits, edit{at, at, "\n" + refAlias + ".VaryOut(ctx)\ndefer " + refAlias + ".VaryIn(ctx)"})
			}
		}
		return true
	})
	return edits
}

// defers reports whether stmt, a {{ }} statement, holds a defer or a go
// statement of its own, outside the function literals written in it.
func (r *rewriter) defers(stmt ast.Stmt) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeferStmt, *ast.GoStmt:
			found = true
		}
		return !found
	})
	return found
}

// rendered returns what stmt renders when it is the Go templ writes for an
// @ element of a template, templ_7745c5c3_Err = X.Render(...), X template
// text; nil otherwise.
func (r *rewriter) rendered(stmt ast.Stmt) ast.Expr {
	a, ok := stmt.(*ast.AssignStmt)
	if !ok || len(a.Rhs) != 1 {
		return nil
	}
	call, ok := a.Rhs[0].(*ast.CallExpr)
	if !ok {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || sel.Sel.Name != "Render" || !isNamed(r.pkg.Info.TypeOf(sel.X), templPath, "Component") {
		return nil
	}
	if _, written := r.f.sourcePosition(r.pkg.Fset.Position(sel.X.Pos())); !written {
		return nil
	}
	return sel.X
}

// componentVaries reports whether x, what an @ element of a template
// renders, may render another component, or the same one with other data,
// on another render of the page: then the States made while it renders
// start again (varyEdits; varyComponent in a view). So does a component
// value, unless it is render-invariant (invariant); a call of a method
// (its receiver is data); a call of a function value; a call of a
// component no template writes (callsTemplate): what it renders, and how
// often, is not known where it is called; and a call of a template given
// an argument that is neither render-invariant nor a signal or a handle
// given whole (givenWhole), or one that may hold the template's ctx
// (carries: a State seeded with a value built with it). A marker and templ.Raw render no State of
// their own. A function of ui renders each component it is given once
// (Document, PageRegion, NotFound, Wrap, which renders inner as outer's
// children), as does one of rx/ref, which the generator writes
// (PlainChildren, its children); a shard's placement keeps its States its
// own and renders its fallback once (Defer, Lazy), and a form's method
// renders its fields: each varies only when what it is given may
// (givenVaries).
func (r *rewriter) componentVaries(x ast.Expr) bool {
	if x == nil {
		return false
	}
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok {
		return !r.invariant(x)
	}
	info := r.pkg.Info
	fun, _, _ := genericFun(call.Fun)
	if sel, ok := ast.Unparen(fun).(*ast.SelectorExpr); ok && info.Selections[sel] != nil {
		recv := info.Selections[sel].Recv()
		if !isShard(recv) && !isNamed(recv, uiPath, "Form") {
			return true // a method's receiver is data
		}
		return r.givenVaries(call)
	}
	fn := funcOf(info, call)
	switch _, marker := markers[rxCall(info, call)]; {
	case fn == nil:
		return true // a function value
	case marker || isTemplRaw(fn):
		return r.givenVaries(call)
	case fn.Pkg() != nil && (fn.Pkg().Path() == uiPath || fn.Pkg().Path() == refPath):
		return r.givenVaries(call)
	case !r.callsTemplate(call):
		return true
	}
	for _, arg := range call.Args {
		if !r.invariant(arg) && (!r.givenWhole(arg) || r.carries(arg, r.carriers(r.funcDeclAt(arg.Pos())))) {
			return true
		}
	}
	return false
}

// givenVaries reports whether call, of a component that renders what it
// is given once, is given a component that varies (componentVaries), or an
// argument that may render one (mayRender: templ.Raw of what a helper
// rendered).
func (r *rewriter) givenVaries(call *ast.CallExpr) bool {
	return slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
		return r.isComponent(r.pkg.Info.TypeOf(arg)) && r.componentVaries(arg) || r.mayRender(arg)
	})
}

// callsTemplate reports whether call calls a template the generator
// writes: one of the package (owner), or one of another package of the
// module, whose form keepForms kept and whose generated files on disk are
// what it generates now (generated: the program runs those files, which
// an older generator, or an older template, wrote without the wrapping of
// today); not a function written in Go, of the file, the package, another
// package or another module. A package of the run is generated before its
// importers, and its files are written at the end of the run: current; one
// outside the run is judged against its files as the run found them, so
// the judgement does not depend on the order of the run.
func (r *rewriter) callsTemplate(call *ast.CallExpr) bool {
	fn := funcOf(r.pkg.Info, call)
	if fn == nil || fn.Pkg() == nil || fn.Signature().Recv() != nil {
		return false
	}
	if fn.Pkg() == r.pkg.Types {
		fun, _, _ := genericFun(call.Fun)
		id, ok := ast.Unparen(fun).(*ast.Ident)
		if !ok {
			return false
		}
		_, h := r.owner(id)
		return h != nil
	}
	g := r.f.gen
	if g == nil {
		return false
	}
	dir := g.loader.Dir(fn.Pkg())
	if !r.sameModule(fn.Pkg().Path(), dir) || g.generated(dir) != nil {
		return false
	}
	return g.forms[formKey{fn.Pkg().Path() + "." + fn.Name(), false}] != nil
}

// givenWhole reports whether x is a signal or a handle given whole, which
// the callee follows: a variable of type rx.Signal, writable, that a
// declaration of package rx (State, Query, LocalStorage, a handle's Use,
// ...) declares; a package-level variable that holds a procedure, a
// stream, a resource, a form or a shard (handleType), the same object on
// every render; or a parameter of the template of either kind. Not a
// Computed signal (Derived): its value is computed from data, as an
// argument given data is.
func (r *rewriter) givenWhole(x ast.Expr) bool {
	x = ast.Unparen(x)
	if sel, ok := x.(*ast.SelectorExpr); ok {
		x = sel.Sel // a qualified identifier, or a field, which no rule takes
	}
	v, ok := r.pkg.Info.Uses[identOf(x)].(*types.Var)
	switch {
	case !ok:
		return false
	case isNamed(v.Type(), rxPath, "Signal"):
		if call, ok := ast.Unparen(r.declaredBy(v)).(*ast.CallExpr); ok {
			return rxCall(r.pkg.Info, call) != ""
		}
	case handleType(v) != "":
		if v.Pkg() != nil && v.Parent() == v.Pkg().Scope() {
			return true
		}
	default:
		return false
	}
	for _, d := range r.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Type.Params.Pos() <= v.Pos() && v.Pos() < fd.Type.Params.End() {
			return true
		}
	}
	return false
}

// invariant reports whether x, an argument of a component's call or a
// component value, is the same on every render of the page: a literal, a
// constant, nil, a composite literal (of a pointer too) or a conversion of
// such values, or a component's call that does not vary (componentVaries),
// or templ.NopComponent, which renders nothing.
// Not a variable, of the package too, which a handler may change, nor
// what a function returns, which may come from anywhere.
func (r *rewriter) invariant(x ast.Expr) bool {
	info := r.pkg.Info
	if tv := info.Types[x]; tv.Value != nil || tv.IsNil() || isTemplNop(info, x) {
		return true
	}
	switch x := ast.Unparen(x).(type) {
	case *ast.CompositeLit:
		for _, e := range x.Elts {
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				// A field's name is no value.
				if v, field := info.Uses[identOf(kv.Key)].(*types.Var); !(field && v.IsField()) && !r.invariant(kv.Key) {
					return false
				}
				e = kv.Value
			}
			if !r.invariant(e) {
				return false
			}
		}
		return true
	case *ast.UnaryExpr:
		_, lit := ast.Unparen(x.X).(*ast.CompositeLit)
		return x.Op == token.AND && lit && r.invariant(x.X)
	case *ast.CallExpr:
		if r.isComponent(info.TypeOf(x)) {
			return !r.componentVaries(x) // renders the same on every render
		}
		return info.Types[x.Fun].IsType() && len(x.Args) == 1 && r.invariant(x.Args[0])
	}
	return false
}

// isTemplNop reports whether x is templ.NopComponent.
func isTemplNop(info *types.Info, x ast.Expr) bool {
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	v, _ := info.Uses[sel.Sel].(*types.Var)
	return v != nil && v.Pkg() != nil && v.Pkg().Path() == templPath && v.Name() == "NopComponent"
}

// templateStructure reports whether stmt is the Go templ writes for an if,
// a for, a switch or a type switch of the template, with a header or
// without (a for of nothing, a tagless switch): templ writes the keyword,
// then the header as template text, empty or not, and the brace of the
// body after it, so the brace follows template text on its line and the
// keyword does not (one written in a {{ }} statement is written whole:
// conditional).
func (r *rewriter) templateStructure(stmt ast.Stmt) bool {
	var body *ast.BlockStmt
	switch s := stmt.(type) {
	case *ast.IfStmt:
		body = s.Body
	case *ast.ForStmt:
		body = s.Body
	case *ast.RangeStmt:
		body = s.Body
	case *ast.SwitchStmt:
		body = s.Body
	case *ast.TypeSwitchStmt:
		body = s.Body
	default:
		return false
	}
	return r.inSource(body) && !r.inSource(stmt)
}

// inSource reports whether n starts in template text, or after template
// text on its line (templ's source map).
func (r *rewriter) inSource(n ast.Node) bool {
	_, ok := r.f.sourcePosition(r.pkg.Fset.Position(n.Pos()))
	return ok
}

// writtenAt reports whether pos is in template text, by templ's source
// map, exactly: inSource also takes what follows template text on its
// line, as templ's own .Render( after an @ element's expression.
func (r *rewriter) writtenAt(pos token.Pos) bool {
	p := r.pkg.Fset.Position(pos)
	_, ok := r.f.sourceMap.TargetLinesToSource[uint32(p.Line-1)][uint32(p.Column-1)]
	return ok
}

// statementSpans returns where the {{ }} statements of the file's
// templates stand in its generated Go: templ writes the text of each as it
// is.
func (r *rewriter) statementSpans() [][2]token.Pos {
	var spans [][2]token.Pos
	for _, n := range r.f.t.Nodes {
		if h, ok := n.(*parser.HTMLTemplate); ok {
			r.anyNode(h.Children, false, func(_ *rewriter, n parser.Node) bool {
				if g, ok := n.(*parser.GoCode); ok {
					if at, ok := templTarget(r.f, r.tf, g.Expression); ok {
						spans = append(spans, [2]token.Pos{at, at + token.Pos(len(g.Expression.Value))})
					}
				}
				return false
			})
		}
	}
	return spans
}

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

// varies reports whether stmt makes a State or renders a component.
func (r *rewriter) varies(stmt ast.Stmt) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if found || !ok {
			return !found
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		found = isStateCall(rxCall(r.pkg.Info, call)) || sel != nil && sel.Sel.Name == "Render" && isNamed(r.pkg.Info.TypeOf(sel.X), templPath, "Component")
		return !found
	})
	return found
}

// varyAround writes the structure n of a view with write, between
// b.vary(1) and b.vary(-1) when it holds what varyEdits marks on the
// server (holdsVarying).
func (bb *blockBuilder) varyAround(n parser.CompositeNode, write func()) {
	vary := holdsVarying(n.ChildNodes())
	if vary {
		bb.line("b.vary(1);")
	}
	write()
	if vary {
		bb.line("b.vary(-1);")
	}
}

// varyComponent writes, with write, the render of x, what an @ element
// renders, between b.vary(1) and b.vary(-1) when it varies
// (componentVaries), as varyEdits wraps it on the server.
func (bb *blockBuilder) varyComponent(x ast.Expr, write func()) {
	vary := bb.r.componentVaries(x)
	if vary {
		bb.line("b.vary(1);")
	}
	write()
	if vary {
		bb.line("b.vary(-1);")
	}
}

// holdsVarying reports whether nodes hold, at any depth, a State or
// LiveState declaration, a component call or value, or the children.
func holdsVarying(nodes []parser.Node) bool {
	for _, n := range nodes {
		switch n := n.(type) {
		case *parser.GoCode:
			if strings.Contains(n.Expression.Value, "State(") {
				return true
			}
		case *parser.TemplElementExpression, *parser.CallTemplateExpression, *parser.ChildrenExpression:
			return true
		}
		if c, ok := n.(parser.CompositeNode); ok && holdsVarying(c.ChildNodes()) {
			return true
		}
	}
	return false
}
