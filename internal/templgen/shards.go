package templgen

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/gosrc"
)

// A shard is a component that the server renders again whenever a signal
// among its arguments changes, so structure inside it that reads those
// arguments is current after every render and needs no warning.

// shardComponents returns the components of pkg whose template reads some
// parameters as shard arguments, by name, with the indexes of those
// parameters. A shard is a component that the package passes directly to
// ui.NewShard0 to ui.NewShard3, in its Go files or in the Go of its
// templates, as an identifier or a selector naming a function of pkg; all
// its parameters are arguments. A component that is also called directly
// is still a shard here: the direct call renders once, like any component,
// and a warning there would be wrong for the shard.
//
// A helper is a component that is called only from shards and helpers of
// pkg, never used otherwise, and receives at some parameter, in every
// call, a parameter of the caller that is an argument: it is rendered again
// with the shard, so those parameters are arguments too.
//
// Not recognized, on purpose: a function literal or a generic component
// instance passed to NewShard, a registration through a wrapper function
// or from another package, and calls with type arguments.
func shardComponents(pkg *gosrc.Package) map[string]map[int]bool {
	scopes := map[string]map[int]bool{}
	params := map[string]map[types.Object]int{} // the parameters of each function
	type site struct {
		caller string
		args   []ast.Expr
	}
	calls := map[types.Object][]site{}
	called := map[types.Object]int{} // uses as a callee without type arguments
	for _, f := range pkg.Files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil {
				continue
			}
			params[fd.Name.Name] = paramIndexes(pkg.Info, fd)
		}
		var caller string
		ast.Inspect(f, func(n ast.Node) bool {
			if fd, ok := n.(*ast.FuncDecl); ok {
				caller = ""
				if fd.Recv == nil {
					caller = fd.Name.Name
				}
				return true
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, _, _ := callee(nil, nil, call.Fun)
			fn, ok := pkg.Info.Uses[id].(*types.Func)
			_, typeArgs, _ := genericFun(call.Fun)
			switch {
			case !ok:
			case isFuncOf(fn, uiPath) && strings.HasPrefix(fn.Name(), "NewShard"):
				if c := componentArg(pkg, call); c != nil {
					all := map[int]bool{}
					for i := range c.Signature().Params().Len() {
						all[i] = true
					}
					scopes[c.Name()] = all
				}
			case fn.Pkg() == pkg.Types && !typeArgs.IsValid() && caller != "":
				calls[fn] = append(calls[fn], site{caller, call.Args})
				called[fn]++
			}
			return true
		})
	}
	uses := map[types.Object]int{}
	for _, obj := range pkg.Info.Uses {
		uses[obj]++
	}
	for changed := true; changed; {
		changed = false
		for fn, sites := range calls {
			if scopes[fn.Name()] != nil || uses[fn] != called[fn] {
				continue
			}
			var common map[int]bool
			for _, s := range sites {
				caller := scopes[s.caller]
				if caller == nil {
					common = nil
					break
				}
				here := map[int]bool{}
				for i, a := range s.args {
					if id, ok := ast.Unparen(a).(*ast.Ident); ok {
						if j, ok := params[s.caller][pkg.Info.Uses[id]]; ok && caller[j] && (common == nil || common[i]) {
							here[i] = true
						}
					}
				}
				common = here
				if len(common) == 0 {
					break
				}
			}
			if len(common) > 0 {
				scopes[fn.Name()], changed = common, true
			}
		}
	}
	return scopes
}

// paramIndexes returns the index of each parameter of fd.
func paramIndexes(info *types.Info, fd *ast.FuncDecl) map[types.Object]int {
	indexes := map[types.Object]int{}
	i := 0
	for _, field := range fd.Type.Params.List {
		for _, id := range field.Names {
			indexes[info.Defs[id]] = i
			i++
		}
		if len(field.Names) == 0 {
			i++
		}
	}
	return indexes
}

// componentArg returns the function of pkg that a NewShard call takes as
// its component, its second argument (options may follow), or nil.
func componentArg(pkg *gosrc.Package, call *ast.CallExpr) *types.Func {
	if len(call.Args) < 2 {
		return nil
	}
	var comp *ast.Ident
	switch arg := ast.Unparen(call.Args[1]).(type) {
	case *ast.Ident:
		comp = arg
	case *ast.SelectorExpr:
		comp = arg.Sel
	}
	if c, ok := pkg.Info.Uses[comp].(*types.Func); ok && c.Pkg() == pkg.Types && c.Signature().Recv() == nil {
		return c
	}
	return nil
}

// templateName returns the name of the component a template declares, or
// "" for a method component, which is never a shard.
func templateName(h *parser.HTMLTemplate) string {
	value := strings.TrimSpace(h.Expression.Value)
	name, _, ok := strings.Cut(value, "(")
	if !ok || name == "" {
		return ""
	}
	name, _, _ = strings.Cut(name, "[") // a generic component
	return strings.TrimSpace(name)
}

// shardScope is what the pass knows about the shard it is in: its
// parameters, and the derived values its template creates.
type shardScope struct {
	params  map[types.Object]bool
	derived map[types.Object]ast.Expr // the expression of each Derived
	known   map[types.Object]bool     // derived values found to come from arguments
}

// shardScope reads the parameters of the component name that are shard
// arguments, at the indexes args, and the derived values it creates, from
// its generated function.
func (p *implicitPass) shardScope(name string, args map[int]bool) *shardScope {
	s := &shardScope{params: map[types.Object]bool{}, derived: map[types.Object]ast.Expr{}, known: map[types.Object]bool{}}
	for _, d := range p.ast.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != name {
			continue
		}
		for param, i := range paramIndexes(p.info, fn) {
			s.params[param] = args[i]
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != len(assign.Rhs) {
				return true
			}
			for i, lhs := range assign.Lhs {
				id, ok := lhs.(*ast.Ident)
				call, isCall := ast.Unparen(assign.Rhs[i]).(*ast.CallExpr)
				if !ok || !isCall || len(call.Args) != 2 || rxCall(p.info, call) != "Derived" {
					continue
				}
				if obj := p.info.Defs[id]; obj != nil {
					s.derived[obj] = call.Args[1]
				}
			}
			return true
		})
	}
	return s
}

// argument reports whether n, a node that reads state, reads an argument
// of the shard: a parameter, or a derived value of the shard computed from
// arguments only. Procedure state and state created in the shard are not.
func (s *shardScope) argument(p *implicitPass, n ast.Node) bool {
	id, ok := n.(*ast.Ident)
	if !ok {
		return false
	}
	obj := p.info.Uses[id]
	if s.params[obj] {
		return true
	}
	expr, ok := s.derived[obj]
	if !ok {
		return false
	}
	if known, ok := s.known[obj]; ok {
		return known
	}
	s.known[obj] = false // a derived value that reads itself is not an argument
	fromArguments := true
	ast.Inspect(expr, func(n ast.Node) bool {
		if fromArguments && p.isState(n) && !s.argument(p, n) {
			fromArguments = false
		}
		return fromArguments
	})
	s.known[obj] = fromArguments
	return fromArguments
}

// hasSignalParam reports whether the component name takes a signal.
func (p *implicitPass) hasSignalParam(name string) bool {
	for _, d := range p.ast.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != name {
			continue
		}
		for _, field := range fn.Type.Params.List {
			if isNamed(p.info.Types[field.Type].Type, rxPath, "Signal") {
				return true
			}
		}
	}
	return false
}
