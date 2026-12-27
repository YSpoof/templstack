package templgen

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Islands in a page's view (design-pages-islands.md 1.2 to 1.5): a shard
// placed with Component, Defer or Lazy. The view writes the shard's
// comments with the next instance of the region, its option words and its
// arguments, and the fallback, and the runtime loads its content with one
// shard request after the bind:
//
//	o += b.island("defer", ["posts.comments", "debounce=300", "live"], [v_q], (b) => {
//	let o = "";
//	o += b.component(k0, ("…"));
//	return o;
//	});
//
// The handle is the shard's name, or its name and words as the server's
// placedWords writes them (debounce, every, limit, live), read from the shard's
// declaration in its package, the page's or another of the module: var x
// = ui.NewShardN("name", F, options). Component's content is the server's alone: the view writes no
// fallback for it and the runtime loads it as Defer's. Inside a block,
// which renders again in the browser, a placement stops it. Children of a
// placement are an error in any template: the shard's request does not
// carry them, so they would vanish on its first update.

// The stops of a shard placement, after "its body".
const (
	stopShardBlock      = "places a shard inside a block, which renders again in the browser: place it at page level, inside an element that state hides (hidden?={ … }), and with Lazy it loads when first shown"
	stopShardDecl       = "places the shard %s, whose declaration the generator cannot read: declare it in its package as var %s = ui.NewShardN(\"name\", Component, options), each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with constant durations"
	stopShardName       = "places the shard %s, whose name the generator cannot read: %s is not a constant; give ui.NewShardN a constant string"
	stopShardOption     = "places the shard %s, whose option the generator cannot read: %s; each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with constant durations"
	stopShardFallback   = "places a shard whose fallback is not nil or a call of a component: write nil or @Component(args) there"
	stopTreeUnreadShard = "places the shard %s of the package %s, whose route tree %s does not generate (see its error): the generator cannot tell whether a middleware guards it; fix that error, or mark the page //templstack:server REASON"
	stopGuardedShard    = "places the shard %s of the package %s, which is behind the middleware of %s: the server places it only where that middleware ran; put the page behind that middleware, declare the shard in a package outside it, or mark the page //templstack:server REASON"
)

// islandChildren is the error of a placement with children.
const islandChildren = "an island takes no children: its content is rendered by the server for each request; pass values as arguments"

// placementKinds are the methods of a shard that place it, by the kind
// the view's b.island takes.
var placementKinds = map[string]string{"Component": "component", "Defer": "defer", "Lazy": "lazy"}

// placement returns the shard handle call places, its method's kind, or
// nil when call is no placement of a shard.
func placement(info *types.Info, call *ast.CallExpr) (handle ast.Expr, kind string) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, ""
	}
	s := info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || !isShard(s.Recv()) {
		return nil, ""
	}
	return sel.X, placementKinds[sel.Sel.Name]
}

// islandCall writes n, whose Go is call, when it places a shard, and
// reports whether it does.
func (bb *blockBuilder) islandCall(n *parser.TemplElementExpression, call *ast.CallExpr) bool {
	handle, kind := placement(bb.r.pkg.Info, call)
	switch {
	case handle == nil:
		return false
	case kind == "":
		return false // another method: a templ.Component value
	case !bb.page:
		bb.fail(n.Expression.Range.From, stopShardBlock)
		return true
	}
	at := n.Expression.Range.From
	words, stop := bb.r.shardWords(handle)
	if stop == "" {
		stop = bb.r.guardedShard(handle)
	}
	if stop != "" {
		bb.fail(at, stop)
		return true
	}
	bb.allow("island")
	bb.shardTarget(handleOf(bb.r.pkg.Info, handle), handle.Pos())
	args := call.Args
	var fallback ast.Expr
	if kind != "component" {
		args, fallback = args[:len(args)-1], args[len(args)-1]
	}
	values := make([]string, len(args))
	for i, a := range args {
		values[i], _ = bb.js(a, true)
	}
	head := "b.island(" + transpile.Quote(kind) + ", " + words + ", [" + strings.Join(values, ", ") + "], "
	if fallback == nil || isNil(bb.r.pkg.Info, fallback) {
		bb.write(head + "null)")
		return true
	}
	bb.writeWith(head, func() { bb.fallback(fallback, at) })
	return true
}

// guardedShard returns the stop of a placement of the shard handle names
// when it is a shard of another package whose code a middleware guards
// that does not run for the template's package, by the rule of a call of
// a component of that package (guardOf): ui places a shard only in a
// render whose request ran the middleware of its package
// (checkPlacement), so the server refuses the page that a view would
// render; "" for any other. A handle only read (Pending, Failed, Refresh)
// is no placement: the server answers Pending and Failed without a check.
func (r *rewriter) guardedShard(handle ast.Expr) string {
	v := handleOf(r.pkg.Info, handle)
	if v == nil || v.Pkg() == r.pkg.Types {
		return ""
	}
	if why := r.f.gen.guardOf(r.f.gen.loader.Dir(v.Pkg()), r.pkgPath, true, true); why != (guardWhy{}) {
		return why.stop(stopGuardedShard, stopTreeUnreadShard, types.ExprString(handle), v.Pkg().Path())
	}
	return ""
}

// isNil reports whether x is the identifier nil.
func isNil(info *types.Info, x ast.Expr) bool {
	id := identOf(x)
	_, ok := info.Uses[id].(*types.Nil)
	return id != nil && ok
}

// fallback writes x, the fallback of a placement at at: a call of a
// component of the module the view can render.
func (bb *blockBuilder) fallback(x ast.Expr, at parser.Position) {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil {
		bb.fail(at, stopShardFallback)
		return
	}
	fun, _, _ := genericFun(call.Fun)
	name := types.ExprString(fun)
	var fn *types.Func
	switch f := fun.(type) {
	case *ast.Ident:
		fn, _ = bb.r.pkg.Info.Uses[f].(*types.Func)
		if owner, h := bb.r.owner(f); h != nil {
			if ref, takes, ok := bb.callComponent(owner, h, at); ok {
				bb.writeCall(ref, call, nil, takes)
			}
			return
		}
	case *ast.SelectorExpr:
		if bb.r.pkg.Info.Selections[f] == nil {
			fn, _ = bb.r.pkg.Info.Uses[f.Sel].(*types.Func)
		}
	}
	if fn == nil || fn.Pkg() == nil || fn.Pkg() == bb.r.pkg.Types {
		bb.fail(at, stopShardFallback)
		return
	}
	if ref, takes, ok := bb.callForeign(name, fn, call, at); ok {
		bb.writeCall(ref, call, nil, takes)
	}
}

// shardWords returns the JavaScript of the handle of the shard that
// handle names, its name or [NAME, ...WORDS], or the stop of a shard whose
// declaration the generator cannot read. The shard is a package variable
// of the file's package or of another package of the module, whose
// declaration is read there (declaring).
func (r *rewriter) shardWords(handle ast.Expr) (string, string) {
	text := types.ExprString(handle)
	v := handleOf(r.pkg.Info, handle)
	if v == nil {
		return "", fmt.Sprintf(stopShardDecl, text, text)
	}
	stop := fmt.Sprintf(stopShardDecl, text, v.Name())
	site, v := r.declaring(v)
	if v == nil {
		return "", stop
	}
	call := site.declaredCall(v)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) < 2 || !isFuncCall(site.info, call, uiPath, "NewShard0", "NewShard1", "NewShard2", "NewShard3") {
		return "", stop
	}
	name := site.info.Types[call.Args[0]].Value
	if name == nil || name.Kind() != constant.String {
		return "", fmt.Sprintf(stopShardName, text, types.ExprString(call.Args[0]))
	}
	byWord := map[string]string{}
	for _, o := range call.Args[2:] {
		word, ms := site.shardOption(o)
		switch word {
		case "":
			return "", fmt.Sprintf(stopShardOption, text, types.ExprString(o))
		case "live":
			byWord[word] = word
		default:
			byWord[word] = word + "=" + strconv.FormatInt(ms, 10)
		}
	}
	list := []string{transpile.Quote(constant.StringVal(name))}
	for _, word := range []string{"debounce", "every", "limit", "live"} {
		if w, ok := byWord[word]; ok {
			list = append(list, transpile.Quote(w))
		}
	}
	if len(list) == 1 {
		return list[0], ""
	}
	return "[" + strings.Join(list, ", ") + "]", ""
}

// declaredCall returns the call that sets the package variable v of the
// site's package: the one of its declaration, var v = CALL, or, for a
// declaration without a value, of its one assignment, v = CALL, among the
// top-level statements of a func init (a shard whose component places it,
// or a procedure's options name, is set there to break the initialization
// cycle); nil when anything else assigns v, or may: an assignment
// elsewhere, its address handed to anything but a Refreshable of a
// function of package ui or the registry of another package's generated
// forms file (ui/gen.RegisterHandles), which only read it (shardinit.go).
func (s declSite) declaredCall(v *types.Var) *ast.CallExpr {
	var found []ast.Expr
	for _, f := range s.files {
		for _, d := range f.Decls {
			top := initStatements(d)
			read := map[ast.Expr]bool{} // addresses ui only reads
			ast.Inspect(d, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ValueSpec:
					for i, id := range n.Names {
						if s.info.Defs[id] == v && len(n.Values) == len(n.Names) {
							found = append(found, n.Values[i])
						}
					}
				case *ast.AssignStmt:
					for i, lhs := range n.Lhs {
						if s.info.Uses[identOf(lhs)] != v {
							continue
						}
						if !top[n] || len(n.Lhs) != len(n.Rhs) || n.Tok != token.ASSIGN {
							found = append(found, nil, nil)
							continue
						}
						found = append(found, n.Rhs[i])
					}
				case *ast.CallExpr:
					if isFuncCall(s.info, n, genPath, "RegisterHandles") {
						return false // the generated registry only reads the addresses
					}
					for _, a := range refreshableArgs(s.info, n) {
						read[a] = true
					}
				case *ast.UnaryExpr:
					if n.Op == token.AND && s.info.Uses[identOf(n.X)] == v && !read[n] {
						found = append(found, nil, nil) // its address may assign it
					}
				}
				return true
			})
		}
	}
	if len(found) != 1 {
		return nil
	}
	call, _ := ast.Unparen(found[0]).(*ast.CallExpr)
	return call
}

// funcOf returns the function call calls, written f or pkg.f, or nil.
func funcOf(info *types.Info, call *ast.CallExpr) *types.Func { return funcNamed(info, call.Fun) }

// funcNamed returns the function x names, written f or pkg.f, or an instance
// of, or nil.
func funcNamed(info *types.Info, x ast.Expr) *types.Func {
	fn, _ := info.Uses[nameIn(x)].(*types.Func)
	return fn
}

// nameIn returns the identifier of the function x would name (funcNamed), or
// nil.
func nameIn(x ast.Expr) *ast.Ident {
	fun, _, _ := genericFun(x)
	if sel, ok := ast.Unparen(fun).(*ast.SelectorExpr); ok {
		fun = sel.Sel
	}
	return identOf(fun)
}

// isFuncCall reports whether call calls one of the functions names of the
// package path.
func isFuncCall(info *types.Info, call *ast.CallExpr, path string, names ...string) bool {
	fn := funcOf(info, call)
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == path && slices.Contains(names, fn.Name())
}

// islandChildren reports, as errors, the shard placements of the file's
// templates that have children: templ passes them in the context of the
// placement's Render (templ.WithChildren), which a shard never reads.
func (r *rewriter) islandChildren() {
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Render" {
			return true
		}
		placed, _ := ast.Unparen(sel.X).(*ast.CallExpr)
		with, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
		if placed == nil || with == nil || !isFuncCall(r.pkg.Info, with, templPath, "WithChildren") {
			return true
		}
		if handle, kind := placement(r.pkg.Info, placed); handle != nil && kind != "" {
			r.errorAt(placed.Pos(), islandChildren)
		}
		return true
	})
}
