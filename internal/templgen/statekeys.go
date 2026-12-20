package templgen

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// The States of a page region across a navigation that changes a render
// key (docs/urlstate.md, "Render keys").
//
// THE INVARIANT: A VALUE MOVES ONLY FROM A STATE TO ITSELF. The browser
// keeps a State's value only when the old and the new entry at its
// position of member k (a view's $.seed) are both keepable, with the same
// identity, type and site, and none of the new entry's keys changed
// (browser/regionState.js); anything else starts again from its seed, as a
// fresh load shows it. Here each State and LiveState call is judged
// keepable, on the server and in a page's view alike, only when it is
// the same State on every render and keeping it shows what a fresh load
// would:
//
//   - its call stands directly in a template's body (inTemplate): a State
//     a Go function makes is one call for every caller;
//   - not under Go control flow of a {{ }} statement, nor in a body of a
//     template's if, for, switch or type switch, nor after a return
//     written in a statement of its template (conditional); one made
//     while such a structure runs, at any depth of component calls, is
//     made unknown by the render itself: each structure that holds a
//     State, a component call, the children or a component value says so
//     before and after it (templstackref.VaryIn, VaryOut: varyEdits; b.vary
//     in a view: varyAround);
//   - every use of its variable is one the browser follows (usesFollowed), as the render
//     keys' trace judges a key's (renderkeys.go): one the server's render
//     reads once would show the seed's result beside the kept value;
//   - its seed is constant (literals, constants, package-level variables
//     and calls of package-level functions on such values) or reads keys
//     of URL state declared with Query or QueryFlag and a constant key,
//     with Get or Peek, directly or through Derived values of them
//     (seedReads): it starts again when one of those keys changed.
//
// Any other is unknown (a seed of a component's parameter, a local, a
// resource's value, a helper given ctx). The server writes a keepable call
// as templstackref.SeedKeys(call, SITE, KEYS...) (rx/ref SeedKeys), SITE
// its place (seedSite), and leaves an unknown one as it is, which member k
// lists with null keys; a view declares each as $.seed(b.state(...), KEYS,
// SITE), or $.seed(b.state(...), null).

// seedKeys returns the keys of URL state the seed of call, a State or
// LiveState call, reads, sorted, and whether it is keepable: none for a
// constant seed; nil and false for an unknown one.
func (r *rewriter) seedKeys(call *ast.CallExpr) ([]string, bool) {
	keys := []string{}
	if len(call.Args) != 2 || !r.inTemplate(call) || r.conditional(call) || !r.usesFollowed(call) || !r.seedReads(call.Args[1], &keys) {
		return nil, false
	}
	slices.Sort(keys)
	return slices.Compact(keys), true
}

// inTemplate reports whether call stands directly in a template's body: its
// ctx is the one templ declares for the template (isTemplateCtx). A State
// a Go function makes, of a .templ or a .go file, is the same call for
// every caller, at any place and in any loop: never the same State.
func (r *rewriter) inTemplate(call *ast.CallExpr) bool {
	return r.isTemplateCtx(r.pkg.Info.Uses[identOf(call.Args[0])])
}

// usesFollowed reports whether call declares a State the render keys' trace
// followed (renderkeys.go declares) whose every use the browser follows
// (renderReason). One the trace did not follow is not known to be.
func (r *rewriter) usesFollowed(call *ast.CallExpr) bool {
	if r.f.renderKeys == nil {
		return false
	}
	at := r.source(call.Pos())
	for _, v := range r.f.renderKeys.states {
		if v.at == at {
			return r.renderReason(v) == nil
		}
	}
	return false
}

// seedReads adds to keys the keys of URL state x reads and reports whether
// it reads nothing else that may differ between two renders of the page.
func (r *rewriter) seedReads(x ast.Expr, keys *[]string) bool {
	info, ok := r.pkg.Info, true
	ast.Inspect(x, func(n ast.Node) bool {
		if !ok {
			return false
		}
		switch n := n.(type) {
		case *ast.SelectorExpr:
			// A qualified identifier is its package's; a field or a method
			// is of what it is selected from: a Peek of a key, which the
			// browser does not follow, still gives the seed its value, as
			// Get does (this walk, not the render keys' trace, which leaves
			// peeks out).
			if _, qualified := info.Uses[identOf(n.X)].(*types.PkgName); qualified {
				ok = renderInvariant(info.Uses[n.Sel])
			} else {
				ok = r.seedReads(n.X, keys)
			}
			return false
		case *ast.KeyValueExpr:
			if v, field := info.Uses[identOf(n.Key)].(*types.Var); !field || !v.IsField() {
				ok = r.seedReads(n.Key, keys)
			}
			ok = ok && r.seedReads(n.Value, keys)
			return false
		case *ast.Ident:
			ok = r.seedIdent(info.Uses[n], keys)
		}
		return true
	})
	return ok
}

// seedIdent adds to keys the key obj, a name a seed uses, is, or those of
// the Derived value it is, and reports whether it is of a known class.
func (r *rewriter) seedIdent(obj types.Object, keys *[]string) bool {
	if renderInvariant(obj) {
		return true
	}
	v, ok := obj.(*types.Var)
	if !ok {
		return false
	}
	call, _ := ast.Unparen(r.declaredBy(v)).(*ast.CallExpr)
	if call == nil {
		return false
	}
	switch rxCall(r.pkg.Info, call) {
	case "Query", "QueryFlag":
		key := r.pkg.Info.Types[call.Args[1]].Value
		if key == nil || key.Kind() != constant.String {
			return false
		}
		*keys = append(*keys, constant.StringVal(key))
		return true
	case "Derived":
		return r.seedReads(call.Args[1], keys)
	}
	return false
}

// renderInvariant reports whether obj is the same in every render: a constant,
// a type, a builtin, nil, a package, a function or a package-level
// variable.
func renderInvariant(obj types.Object) bool {
	switch obj := obj.(type) {
	case *types.Const, *types.TypeName, *types.Builtin, *types.Nil, *types.PkgName, *types.Func:
		return true
	case *types.Var:
		return obj.Pkg() != nil && obj.Parent() == obj.Pkg().Scope()
	}
	return false
}

// declaredBy returns the value the file declares v with in a := or a var
// with values, or nil: a parameter, a variable of a range or of another
// file.
func (r *rewriter) declaredBy(v *types.Var) ast.Expr {
	var value ast.Expr
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if value != nil || n == nil || v.Pos() < n.Pos() || v.Pos() >= n.End() {
			return false
		}
		var names []*ast.Ident
		var values []ast.Expr
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, lhs := range n.Lhs {
					names = append(names, identOf(lhs))
				}
				values = n.Rhs
			}
		case *ast.ValueSpec:
			names, values = n.Names, n.Values
		}
		if len(names) == len(values) {
			for i, name := range names {
				if name != nil && r.pkg.Info.Defs[name] == v {
					value = values[i]
				}
			}
		}
		return value == nil
	})
	return value
}

// conditional reports whether call stands under Go control flow written in
// a {{ }} statement (an if, a for, a switch, a select or a function literal
// whose keyword is template text) or in a body of a template's structure
// (templateStructure), which the render would say too (varyEdits), or
// after a return written in a statement of its template (returnsBefore):
// either way, not reached once by the same path.
func (r *rewriter) conditional(call *ast.CallExpr) bool {
	var stack, path []ast.Node
	ast.Inspect(r.ast, func(n ast.Node) bool {
		switch {
		case path != nil:
			return false
		case n == nil:
			stack = stack[:len(stack)-1]
			return false
		case n == call:
			path = append([]ast.Node{}, stack...)
			return false
		case n.End() <= call.Pos() || n.Pos() >= call.End():
			return false
		}
		stack = append(stack, n)
		return true
	})
	for _, n := range path {
		switch n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.FuncLit:
			if _, written := r.f.sourcePosition(r.pkg.Fset.Position(n.Pos())); written {
				return true
			}
		}
		if stmt, ok := n.(ast.Stmt); ok && r.templateStructure(stmt) {
			return true
		}
	}
	for _, n := range path {
		if fd, ok := n.(*ast.FuncDecl); ok {
			return r.returnsBefore(fd, call.Pos())
		}
	}
	return false
}

// returnsBefore reports whether fn, the function call stands in, holds a
// return written in a {{ }} statement before pos, outside the function
// literals written there: a render may end there, so a State declared
// after it exists on one render and not on another.
func (r *rewriter) returnsBefore(fn ast.Node, pos token.Pos) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if found || n == nil || n.Pos() >= pos {
			return false
		}
		_, written := r.f.sourcePosition(r.pkg.Fset.Position(n.Pos()))
		switch n.(type) {
		case *ast.FuncLit:
			return !written
		case *ast.ReturnStmt:
			found = written
		}
		return !found
	})
	return found
}

// stateEdits returns the edits that write each classified State and
// LiveState call of the file as templstackref.SeedKeys(call, SITE,
// KEYS...), and those of varyEdits.
func (r *rewriter) stateEdits() []edit {
	edits := r.varyEdits()
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isStateCall(rxCall(r.pkg.Info, call)) {
			return true
		}
		if keys, known := r.seedKeys(call); known {
			start, end := r.offset(call.Pos()), r.offset(call.End())
			tail := ", " + strconv.Quote(r.seedSite(call))
			for _, key := range keys {
				tail += ", " + strconv.Quote(key)
			}
			edits = append(edits, edit{start, start, refAlias + ".SeedKeys("}, edit{end, end, tail + ")"})
		}
		return true
	})
	return edits
}

// seedMark returns the JavaScript of what a view's State call declares
// with: an array of the keys and the site, or null for an unknown seed.
func (r *rewriter) seedMark(call *ast.CallExpr) string {
	keys, known := r.seedKeys(call)
	if !known {
		return "null"
	}
	quoted := make([]string, len(keys))
	for i, key := range keys {
		quoted[i] = transpile.Quote(key)
	}
	return "[" + strings.Join(quoted, ", ") + "], " + transpile.Quote(r.seedSite(call))
}

// seedSite returns the site of call, a State or LiveState call of the
// file: "HASH:N", HASH the FNV-1a hash of the package's import path and the
// name of the function the call stands in (a template's), N the call's order
// among that function's State calls. It names the place of the call in the
// program, whatever file holds the function, and nothing of the source
// tree.
func (r *rewriter) seedSite(call *ast.CallExpr) string {
	for _, d := range r.ast.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || call.Pos() < fd.Pos() || call.End() > fd.End() {
			continue
		}
		n, at := 0, -1
		ast.Inspect(fd, func(x ast.Node) bool {
			if c, ok := x.(*ast.CallExpr); ok && at < 0 && isStateCall(rxCall(r.pkg.Info, c)) {
				if c == call {
					at = n
				}
				n++
			}
			return at < 0
		})
		h := fnv.New32a()
		h.Write([]byte(r.pkgPath + "." + fd.Name.Name))
		return fmt.Sprintf("%08x:%d", h.Sum32(), at)
	}
	return ""
}

// varyEdits returns the edits that write templstackref.VaryIn(ctx) before
// and templstackref.VaryOut(ctx) after each if (with its else), for, switch
// and type switch of a template that holds a State, a component's render (a call, a
// component value, the children): a State made while it runs, at any depth
// of calls, is unknown in member k (render.Context.Vary). A view says the
// same around the same structures (varyAround). One of plain markup gets
// nothing: a loop over rows costs nothing more.
func (r *rewriter) varyEdits() []edit {
	var edits []edit
	elseIfs := map[ast.Node]bool{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if s, ok := n.(*ast.IfStmt); ok && s.Else != nil {
			elseIfs[s.Else] = true
		}
		stmt, ok := n.(ast.Stmt)
		if !ok || elseIfs[n] || !(r.templateStructure(stmt) && r.varies(stmt) || r.componentVaries(r.rendered(stmt))) {
			return true
		}
		start, end := r.offset(stmt.Pos()), r.offset(stmt.End())
		edits = append(edits, edit{start, start, refAlias + ".VaryIn(ctx)\n"}, edit{end, end, "\n" + refAlias + ".VaryOut(ctx)"})
		// The children are the caller's: while they render, the render
		// takes back what it says around the call.
		if call, ok := r.rendered(stmt).(*ast.CallExpr); ok {
			if lit := r.childrenLit(call); lit != nil && len(lit.Body.List) > 0 {
				at := r.offset(lit.Body.List[0].End())
				edits = append(edits, edit{at, at, "\n" + refAlias + ".VaryOut(ctx)\ndefer " + refAlias + ".VaryIn(ctx)"})
			}
		}
		return true
	})
	return edits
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
// value, unless it is render-invariant (invariant: a package-level
// variable); a call of a method (its receiver is data; not a shard's
// placement, whose States are its own, nor a form's); a call of a function
// value; and a call of a function given an argument that is neither
// render-invariant nor a signal given whole (wholeSignal). Not a marker,
// a function of package ui or templ.Raw.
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
		return !isShard(recv) && !isNamed(recv, uiPath, "Form") // a method's receiver is data
	}
	fn := funcOf(info, call)
	if fn == nil {
		return true // a function value
	}
	if _, marker := markers[rxCall(info, call)]; marker || fn.Pkg() != nil && fn.Pkg().Path() == uiPath || isTemplRaw(fn) {
		return false
	}
	for _, arg := range call.Args {
		if !r.invariant(arg) && !r.wholeSignal(arg) {
			return true
		}
	}
	return false
}

// wholeSignal reports whether x is a signal given whole, which the callee
// follows: a variable of a signal type that a declaration of package rx
// (State, Query, Derived, ...) declares, or a parameter of the template.
func (r *rewriter) wholeSignal(x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	v, ok := r.pkg.Info.Uses[id].(*types.Var)
	if id == nil || !ok || !isNamed(v.Type(), rxPath, "Signal", "Computed") {
		return false
	}
	if call, ok := ast.Unparen(r.declaredBy(v)).(*ast.CallExpr); ok {
		return rxCall(r.pkg.Info, call) != ""
	}
	for _, d := range r.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Type.Params.Pos() <= v.Pos() && v.Pos() < fd.Type.Params.End() {
			return true
		}
	}
	return false
}

// invariant reports whether x reads nothing that may differ between two
// renders of the page: what a constant seed reads (seedReads): literals,
// constants, types, builtins, nil, package-level variables and functions,
// calls of package-level functions on such values, fields and methods of
// such values, composite literals of them.
func (r *rewriter) invariant(x ast.Expr) bool {
	keys := []string{}
	return r.seedReads(x, &keys) && len(keys) == 0
}

// templateStructure reports whether stmt is the Go templ writes for an if,
// a for, a switch or a type switch of the template: its header is template text, its
// keyword is not (one written in a {{ }} statement is: conditional).
func (r *rewriter) templateStructure(stmt ast.Stmt) bool {
	var header ast.Node
	switch s := stmt.(type) {
	case *ast.IfStmt:
		header = s.Cond
	case *ast.ForStmt:
		header = s.Cond
	case *ast.RangeStmt:
		header = s.X
	case *ast.SwitchStmt:
		header = s.Tag
		if header == nil && len(s.Body.List) > 0 && len(s.Body.List[0].(*ast.CaseClause).List) > 0 {
			header = s.Body.List[0].(*ast.CaseClause).List[0]
		}
	case *ast.TypeSwitchStmt:
		header = s.Assign
	}
	if header == nil {
		return false
	}
	written := func(n ast.Node) bool {
		_, ok := r.f.sourcePosition(r.pkg.Fset.Position(n.Pos()))
		return ok
	}
	return written(header) && !written(stmt)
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
