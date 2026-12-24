package templgen

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"github.com/yspoof/templstack/internal/gosrc"
)

// What renderSets (urlstateset.go) reads of a package before it judges a
// set: the values each place of a signal is given, the shards and the
// placements of components, and the code that runs while it renders.

// read reads the declarations, the assignments, the shards and the
// placements of components of the package, and returns the code that may run
// while it renders: the body of each function, template or Go, and of each
// literal that makes a shard's. A Go function that only handlers call is one
// too: it is given its signals, and declares no URL state or stored state.
func (s *renderSetter) read() []ast.Node {
	var roots []ast.Node
	called := map[*ast.Ident]bool{} // the names of functions called, or made a shard
	for _, f := range s.pkg.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				fn, ok := s.pkg.Info.Defs[n.Name].(*types.Func)
				if !ok || n.Body == nil {
					break
				}
				roots = append(roots, n.Body)
				others := n.Name.IsExported() && s.pkg.Types.Name() != "main"
				if !returnsComponent(fn.Signature()) {
					s.passers[fn] = others
					for p := range fn.Signature().Params().Variables() {
						s.passedBy[p] = fn
					}
				} else if others {
					for i := range fn.Signature().Params().Len() {
						if p := fn.Signature().Params().At(i); isNamed(p.Type(), rxPath, "Signal") {
							s.exported[p] = exportedParam{fn, i}
						}
					}
				}
			case *ast.Ident:
				if fn, ok := s.pkg.Info.Uses[n].(*types.Func); ok && !called[n] && takesSignal(fn) {
					s.held = append(s.held, fn)
					for p := range fn.Origin().Signature().Params().Variables() {
						s.unknown[p] = true
					}
				}
			case *ast.RangeStmt:
				s.give(n.Key, n.X)
				s.give(n.Value, n.X)
			case *ast.AssignStmt:
				if len(n.Lhs) == len(n.Rhs) && (n.Tok == token.DEFINE || n.Tok == token.ASSIGN) {
					for i, lhs := range n.Lhs {
						s.give(lhs, n.Rhs[i])
					}
				} else if len(n.Rhs) == 1 { // one of several results
					for _, lhs := range n.Lhs {
						s.give(lhs, n.Rhs[0])
					}
				}
			case *ast.ValueSpec:
				if len(n.Names) == len(n.Values) {
					for i, id := range n.Names {
						s.give(id, n.Values[i])
					}
				}
			case *ast.CallExpr:
				called[nameIn(n.Fun)] = true
				if isNewShard(s.pkg.Info, n) {
					called[nameIn(n.Args[1])] = true
				}
				if c := shardComponent(s.pkg, n); c != nil {
					lit, _ := c.(*ast.FuncLit)
					if lit != nil {
						roots = append(roots, lit.Body)
						nameParams(s.shards, s.paramsOf(c), constantOr(s.pkg.Info, n.Args[0], "of a function literal"))
					} else {
						nameParams(s.shards, s.paramsOf(c), types.ExprString(c))
					}
					return true
				}
				params := s.placed(n)
				for i := range min(params.Len(), len(n.Args)) {
					if p := params.At(i); isNamed(p.Type(), rxPath, "Signal") {
						s.given[p] = append(s.given[p], n.Args[i])
					}
				}
				if fn := funcOf(s.pkg.Info, n); fn != nil && fn.Pkg() == s.pkg.Types && !returnsComponent(fn.Signature()) {
					params := fn.Origin().Signature().Params()
					for i := range min(params.Len(), len(n.Args)) {
						s.passed[params.At(i)] = append(s.passed[params.At(i)], n.Args[i])
					}
				}
			}
			return true
		})
	}
	return roots
}

// nameParams records component for each parameter among params that is a signal.
func nameParams(names map[types.Object]string, params *types.Tuple, component string) {
	for v := range params.Variables() {
		if isNamed(v.Type(), rxPath, "Signal") {
			names[v] = component
		}
	}
}

// give records for lhs, a variable or a field of a variable's struct, value,
// or what a loop goes over.
func (s *renderSetter) give(lhs, value ast.Expr) {
	place := s.place(lhs)
	if place == nil {
		return
	}
	if lit, ok := ast.Unparen(value).(*ast.FuncLit); ok {
		if obj, ok := place.(types.Object); ok {
			s.pass.lits[obj] = lit
		}
	}
	if isNamed(s.pkg.Info.TypeOf(lhs), rxPath, "Signal") || structLit(s.pkg.Info, value) != nil {
		s.given[place] = append(s.given[place], value)
	} else {
		s.unknown[place] = true
	}
}

// placed returns the parameters of the component of the package that call
// places, itself or through a shard whose declaration names it (a shard's
// arguments come first, before a Defer's or Lazy's fallback); nil for any
// other call.
func (s *renderSetter) placed(call *ast.CallExpr) *types.Tuple {
	if !isNamed(s.pkg.Info.TypeOf(call), templPath, "Component") {
		return nil
	}
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if m := s.pkg.Info.Selections[sel]; m != nil && isShard(m.Recv()) {
			v, ok := s.pkg.Info.Uses[identOf(sel.X)].(*types.Var)
			if !ok {
				return nil
			}
			made := declSite{s.pkg.Info, s.pkg.Files}.declaredCall(v)
			if made == nil {
				return nil
			}
			return s.paramsOf(shardComponent(s.pkg, made))
		}
	}
	if fn := funcOf(s.pkg.Info, call); fn != nil && fn.Pkg() == s.pkg.Types {
		return fn.Origin().Signature().Params()
	}
	return nil
}

// paramsOf returns the parameters of c, a function of the package named, as
// declared, or a function literal, or nil.
func (s *renderSetter) paramsOf(c ast.Expr) *types.Tuple {
	if c == nil {
		return nil
	}
	if fn := funcNamed(s.pkg.Info, c); fn != nil {
		return fn.Origin().Signature().Params()
	}
	sig, ok := s.pkg.Info.TypeOf(c).(*types.Signature)
	if !ok {
		return nil
	}
	return sig.Params()
}

// shardComponent returns the component that call, a NewShard0 to
// NewShard3, makes a shard of: a function of pkg, also an instance of a
// generic one, or a function literal, or nil.
func shardComponent(pkg *gosrc.Package, call *ast.CallExpr) ast.Expr {
	if !isNewShard(pkg.Info, call) {
		return nil
	}
	if lit, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit); ok {
		return lit
	}
	if fn := funcNamed(pkg.Info, call.Args[1]); fn == nil || fn.Pkg() != pkg.Types {
		return nil
	}
	return ast.Unparen(call.Args[1])
}

// isNewShard reports whether call is a NewShard0 to NewShard3 with its name
// and its component.
func isNewShard(info *types.Info, call *ast.CallExpr) bool {
	return isFuncCall(info, call, uiPath, "NewShard0", "NewShard1", "NewShard2", "NewShard3") && len(call.Args) >= 2
}

// returnsComponent reports whether sig returns one value, a
// templ.Component.
func returnsComponent(sig *types.Signature) bool {
	return sig.Results().Len() == 1 && isNamed(sig.Results().At(0).Type(), templPath, "Component")
}

// constantOr returns the constant string x, quoted, or other.
func constantOr(info *types.Info, x ast.Expr, other string) string {
	if v := info.Types[x].Value; v != nil && v.Kind() == constant.String {
		return v.ExactString()
	}
	return other
}

// structLit returns the literal of a struct that x is, or whose address it
// takes, or nil.
func structLit(info *types.Info, x ast.Expr) *ast.CompositeLit {
	if u, ok := ast.Unparen(x).(*ast.UnaryExpr); ok && u.Op == token.AND {
		x = u.X
	}
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	if _, ok := info.TypeOf(lit).Underlying().(*types.Struct); !ok {
		return nil
	}
	return lit
}

// fieldValue returns what lit, a struct's literal, gives field, or nil.
func fieldValue(info *types.Info, lit *ast.CompositeLit, field *types.Var) ast.Expr {
	st := info.TypeOf(lit).Underlying().(*types.Struct)
	for i, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if v, ok := info.Uses[identOf(kv.Key)].(*types.Var); ok && v.Origin() == field.Origin() {
				return kv.Value
			}
		} else if st.Field(i).Origin() == field.Origin() {
			return elt
		}
	}
	return nil
}
