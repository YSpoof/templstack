package templgen

import (
	"go/ast"
	"go/types"
)

// recursive reports whether fn, a component of the package, refers to
// itself, directly or through functions of the package, whether it calls
// them or passes them on: its parameters then hold more than what the call
// the generator followed gives (literaltypes.go).
func (r *rewriter) recursive(fn *types.Func) bool {
	if r.pf.refs == nil {
		r.pf.refs = map[*types.Func]map[*types.Func]bool{}
		for _, f := range r.pkg.Files {
			for _, d := range f.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok {
					if from, ok := r.pkg.Info.Defs[fd.Name].(*types.Func); ok {
						r.pf.refs[from] = r.refersTo(fd)
					}
				}
			}
		}
	}
	return r.refersOn(fn, fn)
}

// cycled returns, as guesses, what the calls between a component that
// renders itself and itself give its parameter x: nothing for any other. It
// only adds to what is read of a parameter that is never read for certain.
func (s *templateScope) cycled(x ast.Expr) (list []source) {
	info := s.r.pkg.Info
	i := paramIndex(info, s.fn, x)
	if i < 0 || !isNamed(s.fn.Signature().Results().At(0).Type(), templPath, "Component") || !s.r.recursive(s.fn) {
		return nil
	}
	v, seen := info.Uses[identOf(x)].(*types.Var), s.cycle
	if seen == nil {
		seen = map[*types.Var]bool{}
	}
	if seen[v] {
		return nil
	}
	seen[v] = true
	for from := range s.r.pf.refs {
		fd := s.r.declOf(from)
		if fd == nil || !s.r.refersOn(s.fn, from) || !s.r.refersOn(from, s.fn) {
			continue
		}
		in := &templateScope{r: s.r, fn: from, decl: fd, known: s.known, cycle: seen}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && passedAt(call, i) {
				if fn := funcOf(info, call); fn != nil && fn.Origin() == s.fn {
					list, _ = in.follow(list, call.Args[i])
				}
			}
			return true
		})
	}
	return guesses(list)
}

// refersTo returns the functions of the package that fd names.
func (r *rewriter) refersTo(fd *ast.FuncDecl) map[*types.Func]bool {
	named := map[*types.Func]bool{}
	ast.Inspect(fd, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if fn, ok := r.pkg.Info.Uses[id].(*types.Func); ok && fn.Pkg() == r.pkg.Types {
				named[fn.Origin()] = true
			}
		}
		return true
	})
	return named
}

// refersOn reports whether from refers to to, directly or through others
// (packageForms.refs).
func (r *rewriter) refersOn(from, to *types.Func) bool {
	seen := map[*types.Func]bool{}
	var walk func(from *types.Func) bool
	walk = func(from *types.Func) bool {
		for fn := range r.pf.refs[from] {
			if fn == to {
				return true
			}
			if !seen[fn] {
				seen[fn] = true
				if walk(fn) {
					return true
				}
			}
		}
		return false
	}
	return walk(from)
}
