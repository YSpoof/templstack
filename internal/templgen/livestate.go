package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"strings"
)

// Live state (rx.LiveState) is state something on the page keeps current
// in the browser; in a layout that stays on screen the frame digest leaves
// its value out where the browser follows it (docs/layouts.md). Where the
// value is rendered otherwise, it counts, and the layout is rendered again
// on every navigation: the generator warns at each such read.

// liveRead is the warning for a read of live state where the browser does
// not follow it; %s is the state's name.
const liveRead = "LiveState %s is rendered here where the browser does not follow it: in a layout, this value makes the layout be rendered again on every navigation; read it in a reactive text or attribute, or pass the signal instead of its value"

// liveReads warns, once per state and template line, at each read of live
// state declared in a component that may be a layout's, where the browser
// does not follow it: in Go code ({{ }}, a component's argument, an
// attribute that is not reactive, text a bound textarea shows), in an if,
// for or switch that is no block (one that stopped, or
// //templstack:static), and in a shard's argument, which a shard's content
// renders from on the server, even as the signal itself. Pages, error
// pages and shards render inside the page region or a shard, where live
// state is State, and are not checked. The browser follows a read in a
// marker (a reactive text, Attr, Class, Style, Bind, Derived, Effect, a
// handler and its function), in a block, and the signal passed as a
// component's argument. Call it once the blocks are built (r.built).
func (r *rewriter) liveReads() {
	live := map[types.Object]bool{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok {
			for i, lhs := range a.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && i < len(a.Rhs) && len(a.Lhs) == len(a.Rhs) && rxCall(r.pkg.Info, a.Rhs[i]) == "LiveState" && r.pkg.Info.Defs[id] != nil {
					live[r.pkg.Info.Defs[id]] = true
				}
			}
		}
		return true
	})
	if len(live) == 0 {
		return
	}
	r.liveParams(live)
	shards := shardComponents(r.pkg)
	built := map[ast.Node]bool{}
	for _, b := range r.built {
		built[b] = true
	}
	seen := map[string]bool{}
	warn := func(n ast.Node, name string) {
		at := r.pkg.Fset.Position(n.Pos())
		if e := r.f.errorAt(at, ""); !seen[fmt.Sprint(name, e.Line)] {
			seen[fmt.Sprint(name, e.Line)] = true
			r.warnAt(n.Pos(), fmt.Sprintf(liveRead, name))
		}
	}
	var walk func(n ast.Node)
	walk = func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case ast.Stmt:
				return !built[n]
			case *ast.CallExpr:
				if id, _, _ := callee(nil, nil, n.Fun); id != nil {
					if _, ok := r.marker(id); ok {
						return false
					}
				}
				shard := r.shardPlacement(n)
				for _, arg := range n.Args {
					if id, ok := ast.Unparen(arg).(*ast.Ident); ok && live[r.pkg.Info.Uses[id]] {
						if shard {
							warn(id, id.Name)
						}
						continue // the signal itself
					}
					walk(arg)
				}
				walk(n.Fun)
				return false
			case *ast.Ident:
				if live[r.pkg.Info.Uses[n]] {
					warn(n, n.Name)
				}
			}
			return true
		})
	}
	for _, d := range r.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil && !inRegion(fd) && shards[fd.Name.Name] == nil {
			walk(fd.Body)
		}
	}
}

// liveParams adds to live the parameters of this file's components that a
// call passes live state to, the signal itself: a component that takes
// live state reads it too (one level: not the components it passes the
// parameter on to, nor those of other files).
func (r *rewriter) liveParams(live map[types.Object]bool) {
	params := map[types.Object][]types.Object{}
	for _, d := range r.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && r.pkg.Info.Defs[fd.Name] != nil {
			for _, field := range fd.Type.Params.List {
				for _, name := range field.Names {
					params[r.pkg.Info.Defs[fd.Name]] = append(params[r.pkg.Info.Defs[fd.Name]], r.pkg.Info.Defs[name])
				}
			}
		}
	}
	taken := map[types.Object]bool{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		fn, ok := ast.Unparen(call.Fun).(*ast.Ident)
		if !ok {
			return true
		}
		names := params[r.pkg.Info.Uses[fn]]
		for i, arg := range call.Args {
			if id, ok := ast.Unparen(arg).(*ast.Ident); ok && i < len(names) && names[i] != nil && live[r.pkg.Info.Uses[id]] {
				taken[names[i]] = true
			}
		}
		return true
	})
	maps.Copy(live, taken)
}

// inRegion reports whether fd is marked as a page or an error page, which
// render inside the page region.
func inRegion(fd *ast.FuncDecl) bool {
	if fd.Doc == nil {
		return false
	}
	for _, c := range fd.Doc.List {
		word, _, _ := strings.Cut(strings.TrimPrefix(c.Text, "//templstack:"), " ")
		if strings.HasPrefix(c.Text, "//templstack:") && (word == "page" || word == "error") {
			return true
		}
	}
	return false
}

// shardPlacement reports whether call places a shard: Component, Defer or
// Lazy of a ui.Shard0 to Shard3, whose content the server renders from its
// arguments.
func (r *rewriter) shardPlacement(call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	s := r.pkg.Info.Selections[sel]
	return s != nil && s.Kind() == types.MethodVal && isNamed(s.Recv(), uiPath, "Shard0", "Shard1", "Shard2", "Shard3") &&
		(s.Obj().Name() == "Component" || s.Obj().Name() == "Defer" || s.Obj().Name() == "Lazy")
}

// isStateCall reports whether name, a function of package rx, makes state
// a block declares in its body: State, or LiveState, which is State but in
// the frame digest.
func isStateCall(name string) bool { return name == "State" || name == "LiveState" }
