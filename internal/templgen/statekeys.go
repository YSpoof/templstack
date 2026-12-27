package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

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
//     written in a statement of its template, nor in a template whose
//     statements hold a goto, a label, a defer or a go (conditional); one
//     made
//     while such a structure runs, at any depth of component calls, is
//     made unknown by the render itself: each structure that holds a
//     State, a component call, the children or a component value says so
//     before and after it (templstackref.VaryIn, VaryOut: varyEdits; b.vary
//     in a view: varyAround), and so does each render of a component that
//     may render something else, or the same with other data or more
//     than once, on another render (componentVaries): a component value,
//     a component no template writes, a template given data;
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
	calls, known := r.seedCalls(call)
	keys := make([]string, len(calls))
	for i, c := range calls {
		keys[i], _, _ = r.queryKey(c)
	}
	slices.Sort(keys)
	return slices.Compact(keys), known
}

// seedCalls returns the calls that declare the keys of seedKeys, and whether
// the seed is keepable.
func (r *rewriter) seedCalls(call *ast.CallExpr) (calls []*ast.CallExpr, known bool) {
	if len(call.Args) != 2 || !r.inTemplate(call) || r.conditional(call) || !r.usesFollowed(call) || !r.seedReads(call.Args[1], &calls) {
		return nil, false
	}
	return calls, true
}

// keyTargets reports, as errors, the keys calls declare that depend on the
// build target, each once (reported): the Go of a State whose seed reads one
// would hold the key's value where the generator runs, not that of the server
// (stateEdits). A handle's is refused at its Use (storedhandle.go).
func (r *rewriter) keyTargets(calls []*ast.CallExpr, reported map[*ast.CallExpr]bool) {
	for _, c := range calls {
		if useType(r.pkg.Info, c) != "" || reported[c] {
			continue
		}
		if msg := r.targetConstantOnly(declSite{r.pkg.Info, r.pkg.Files}, c.Args[1], "a key"); msg != "" {
			reported[c] = true
			r.errorAt(c.Args[1].Pos(), msg)
		}
	}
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

// seedReads adds to keys the calls that declare the keys of URL state x reads
// and reports whether it reads nothing else that may differ between two renders of the page.
func (r *rewriter) seedReads(x ast.Expr, keys *[]*ast.CallExpr) bool {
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

// seedIdent adds to keys the call of the key obj, a name a seed uses, or those of
// the Derived value it is, and reports whether it is of a known class.
func (r *rewriter) seedIdent(obj types.Object, keys *[]*ast.CallExpr) bool {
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
	if _, _, ok := r.queryKey(call); ok { // a handle's Use by its direct call's rule
		*keys = append(*keys, call)
		return true
	}
	if rxCall(r.pkg.Info, call) == "Derived" {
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
// after a return written in a statement of its template, or anywhere in
// one whose statements hold a goto, a label, a defer or a go (exits):
// either way,
// not reached once by the same path.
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
	return r.exits()(call.Pos())
}

// exits returns a function that reports whether control may leave or
// repeat, before pos, what runs pos: the function of the template, or of
// the children pos stands in, or any function around that one (firstExit,
// judged once for each). A return in a component's children ends the
// children alone.
func (r *rewriter) exits() func(pos token.Pos) bool {
	memo := map[ast.Node]token.Pos{}
	return func(pos token.Pos) bool {
		fd := r.funcDeclAt(pos)
		if fd == nil {
			return false
		}
		found := false
		ast.Inspect(fd, func(n ast.Node) bool {
			if found || n == nil || pos < n.Pos() || pos >= n.End() {
				return false
			}
			switch n.(type) {
			case *ast.FuncLit:
				if r.inSource(n) {
					return false // a literal written in the template: its own
				}
			case *ast.FuncDecl:
			default:
				return true
			}
			exit, ok := memo[n]
			if !ok {
				exit = r.firstExit(n)
				memo[n] = exit
			}
			found = exit.IsValid() && exit < pos
			return !found
		})
		return found
	}
}

// firstExit returns where fn, the function of a template or of its
// children, may first stop running its body straight through: the start of
// fn when a {{ }} statement holds a goto or a label, which may run any
// part of it again or skip it, or a defer or a go, whose render runs when
// fn returns, or at any time (varyEdits says so until fn returns); else
// the first return written in a
// statement, after which it may end; NoPos for none. The function literals
// in it are not fn's: those written there (handlers, helpers) return and
// jump on their own, templ's (children) are judged apart.
func (r *rewriter) firstExit(fn ast.Node) token.Pos {
	exit, jumps := token.NoPos, false
	ast.Inspect(fn, func(n ast.Node) bool {
		if jumps || n == nil {
			return false
		}
		_, written := r.f.sourcePosition(r.pkg.Fset.Position(n.Pos()))
		switch n := n.(type) {
		case *ast.FuncLit:
			return n == fn
		case *ast.ReturnStmt:
			if written && !exit.IsValid() {
				exit = n.Pos()
			}
		case *ast.LabeledStmt:
			jumps = written
		case *ast.BranchStmt:
			jumps = written && n.Tok == token.GOTO
		case *ast.DeferStmt, *ast.GoStmt:
			jumps = written
		}
		return !jumps
	})
	if jumps {
		return fn.Pos()
	}
	return exit
}

// stateEdits returns the edits that write each classified State and
// LiveState call of the file as templstackref.SeedKeys(call, SITE,
// KEYS...), and those of varyEdits.
func (r *rewriter) stateEdits() []edit {
	edits, reported := r.varyEdits(), map[*ast.CallExpr]bool{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isStateCall(rxCall(r.pkg.Info, call)) {
			return true
		}
		if keys, known := r.seedKeys(call); known {
			calls, _ := r.seedCalls(call)
			r.keyTargets(calls, reported)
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
