package templgen

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/transpile"
)

// What an attribute of an <input> written by hand may hold
// (literalpasswords.go): the generator follows an expression to the ones its
// value comes from, through the functions of the package, whose every return
// it reads, and the local variables of a component or such a function, whose
// every assignment it reads wherever it stands. What it cannot follow whole
// may be anything: a parameter of a Go function, a package variable, another
// package's function, one that calls itself or names its result, a variable
// whose address is taken, a map something else may change, what a file of
// some builds only declares, a parameter of a component that renders itself,
// and a value of a type with methods of its own, by which templ prints it or
// lists its attributes. What it reads of such a one is a guess: a password
// there is one to register, and leaves the values of the form withheld.

// source is an expression that a value may come from, of the scope s: one of
// the value itself, nil for the zero value of a variable, or, with key, the
// value of that key added to a map. guess tells that the value may be
// another even where x is a constant.
type source struct {
	s      *templateScope
	key, x ast.Expr
	guess  bool
}

// guesses returns list as guesses.
func guesses(list []source) []source {
	list = slices.Clone(list)
	for i := range list {
		list[i].guess = true
	}
	return list
}

// sourceOf is what is read from: a function of the package, or a variable
// of a scope.
type sourceOf struct {
	s   *templateScope
	obj types.Object
}

// sourceList are the sources of one of them; ok tells that they are all.
// While it is read ok is false, so that one that leads to itself cannot be
// read.
type sourceList struct {
	list []source
	ok   bool
}

// sources returns the expressions that the value of x, an expression of s,
// may come from; false when the generator cannot tell them all, or one may
// give another value than it says.
func (s *templateScope) sources(x ast.Expr) ([]source, bool) {
	if x == nil {
		return nil, false
	}
	x = ast.Unparen(x)
	leaf := []source{{s: s, x: x}}
	t := s.r.pkg.Info.Types[x]
	if t.Value != nil {
		return leaf, true
	}
	list, ok := leaf, true
	call, _ := x.(*ast.CallExpr)
	if call != nil {
		if fd := s.r.funcDecl(call); fd != nil {
			fn, _ := s.r.pkg.Info.Defs[fd.Name].(*types.Func)
			list, ok = s.read(sourceOf{nil, fn}, func() ([]source, bool) {
				return (&templateScope{r: s.r, fn: fn, decl: fd, known: s.known}).returned()
			})
			if s.r.someBuilds(fd) {
				list, ok = guesses(list), false
			}
		}
	} else if v, isVar := s.r.pkg.Info.Uses[identOf(x)].(*types.Var); isVar {
		list, ok = s.read(sourceOf{s, v}, func() ([]source, bool) { return s.variable(v, x) })
	}
	if !isString(t.Type) && !isAttributeMap(t.Type) && (call == nil || !types.IsInterface(t.Type)) {
		return guesses(list), false
	}
	return list, ok
}

// variable returns the sources of v, a variable that x names. A string
// parameter that nothing in the component sets is what the call gave it,
// unless the component renders itself; what it gave any other is a guess, and
// so is what the component gives itself (cycled).
func (s *templateScope) variable(v *types.Var, x ast.Expr) ([]source, bool) {
	list, declared, ok := s.assigned(v)
	list = append(list, s.cycled(x)...)
	up, arg := s.argument(x)
	if up == nil {
		return list, declared && ok
	}
	given, all := up.sources(arg)
	if ok && len(list) == 0 && isString(v.Type()) && !s.r.recursive(s.fn) {
		return given, all
	}
	return append(guesses(given), list...), false
}

// read returns what list returns for of, called once.
func (s *templateScope) read(of sourceOf, list func() ([]source, bool)) ([]source, bool) {
	if known := s.known[of]; known != nil {
		return known.list, known.ok
	}
	known := &sourceList{}
	s.known[of] = known
	known.list, known.ok = list()
	return known.list, known.ok
}

// follow adds the sources of x to list, each once.
func (s *templateScope) follow(list []source, x ast.Expr) ([]source, bool) {
	more, ok := s.sources(x)
	for _, src := range more {
		if !slices.Contains(list, src) {
			list = append(list, src)
		}
	}
	return list, ok
}

// returned returns the sources of what the function of s returns, not all of
// them for one whose result has a name, which a deferred function may set.
func (s *templateScope) returned() (list []source, ok bool) {
	returns := returnsOf(s.decl)
	ok = len(returns) > 0 && len(s.decl.Type.Results.List[0].Names) == 0
	for _, x := range returns {
		var all bool
		list, all = s.follow(list, x)
		ok = ok && all
	}
	return list, ok
}

// returnsOf returns the expressions the function fd itself returns.
func returnsOf(fd *ast.FuncDecl) (xs []ast.Expr) {
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if ret, ok := n.(*ast.ReturnStmt); ok {
			xs = append(xs, ret.Results...)
		}
		_, inner := n.(*ast.FuncLit)
		return !inner
	})
	return xs
}

// argument returns the scope and the expression of what the call that led to
// s gave its parameter x; nil for anything else. The component that writes
// the form has no such call, so its own parameters are never read: were its
// calls looked for, one that is exported or used as a value would have some
// that the generator does not see.
func (s *templateScope) argument(x ast.Expr) (*templateScope, ast.Expr) {
	i := paramIndex(s.r.pkg.Info, s.fn, x)
	if i < 0 || s.up == nil || !passedAt(s.call, i) {
		return nil, nil
	}
	return s.up, s.call.Args[i]
}

// assigned returns the sources of every value the function of s gives its
// variable v, whether it declares v, and false for a value the generator
// cannot follow: one of several results, a range's, one set through an
// address or a method. A map may also change through any other name for it,
// so v is then only spread, returned, indexed, ranged over and measured.
func (s *templateScope) assigned(v *types.Var) (list []source, declared, ok bool) {
	info := s.r.pkg.Info
	if s.decl == nil {
		return nil, false, false
	}
	basic, _ := v.Type().Underlying().(*types.Basic)
	mapped := basic == nil
	is := func(x ast.Expr) bool {
		id := identOf(x)
		return id != nil && (info.Uses[id] == v || info.Defs[id] == v)
	}
	// entry is the index expression x of v, a map, nil for any other.
	entry := func(x ast.Expr) *ast.IndexExpr {
		if at, ok := ast.Unparen(x).(*ast.IndexExpr); ok && is(at.X) {
			return at
		}
		return nil
	}
	plain := map[*ast.Ident]bool{} // uses that give the map no other name here
	for _, x := range returnsOf(s.decl) {
		plain[identOf(x)] = true
	}
	ok = true
	ast.Inspect(s.decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, to := range n.Lhs {
				at := entry(to)
				if at == nil && !is(to) {
					continue
				}
				if len(n.Lhs) != len(n.Rhs) || n.Tok != token.ASSIGN && n.Tok != token.DEFINE {
					ok = false
					continue
				}
				if at != nil {
					list = append(list, source{s: s, key: at.Index, x: n.Rhs[i]})
					continue
				}
				id := identOf(to)
				plain[id] = true
				declared = declared || info.Defs[id] == v
				var all bool
				list, all = s.follow(list, n.Rhs[i])
				ok = ok && all
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				switch {
				case info.Defs[name] != v:
				case len(n.Values) == 0:
					declared, list = true, append(list, source{s: s})
				case len(n.Values) != len(n.Names):
					ok = false
				default:
					var all bool
					list, all = s.follow(list, n.Values[i])
					declared, ok = true, ok && all
				}
			}
		case *ast.RangeStmt:
			plain[identOf(n.X)] = true
			for _, to := range []ast.Expr{n.Key, n.Value} {
				if to != nil && (is(to) || entry(to) != nil) {
					ok = false
				}
			}
		case *ast.UnaryExpr:
			ok = ok && (n.Op != token.AND || !is(n.X))
		case *ast.SelectorExpr: // a method may take its address
			ok = ok && !is(n.X)
		case *ast.IndexExpr:
			plain[identOf(n.X)] = true
		case *ast.CallExpr:
			if s.reads(n) {
				for _, a := range n.Args {
					plain[identOf(a)] = true
				}
			}
		case *ast.Ident:
			ok = ok && (!mapped || info.Uses[n] != v || plain[n])
		}
		return true
	})
	return list, declared, ok
}

// reads reports whether call only reads the maps it is given: a spread, as
// templ writes it, Join, or len.
func (s *templateScope) reads(call *ast.CallExpr) bool {
	info := s.r.pkg.Info
	if b, ok := info.Uses[identOf(call.Fun)].(*types.Builtin); ok {
		return b.Name() == "len"
	}
	return isFuncCall(info, call, templPath+"/runtime", "RenderAttributes") || rxCall(info, call) == "Join"
}

// constant returns the value of x, a constant, and whether templ writes it
// so in every build: it must be of the type string itself, since templ
// prints a value of a type of its own by its String method.
func (s *templateScope) constant(x ast.Expr) (string, bool) {
	v, ok := s.r.constString(x)
	return v, ok && isString(s.r.pkg.Info.TypeOf(x)) && s.everyBuild(x)
}

// everyBuild reports whether x, a constant string, is the same in every
// build: string literals and constants declared as such in files that every
// build compiles, joined or converted. The generator does not follow a
// constant of another package to those it rests on.
func (s *templateScope) everyBuild(x ast.Expr) bool {
	info := s.r.pkg.Info
	switch x := ast.Unparen(x).(type) {
	case *ast.BasicLit:
		return x.Kind == token.STRING
	case *ast.BinaryExpr:
		return x.Op == token.ADD && s.everyBuild(x.X) && s.everyBuild(x.Y)
	case *ast.CallExpr:
		return len(x.Args) == 1 && info.Types[x.Fun].IsType() && s.everyBuild(x.Args[0])
	case *ast.SelectorExpr:
		return s.everyBuild(x.Sel)
	case *ast.Ident:
		c, ok := info.Uses[x].(*types.Const)
		if !ok || c.Pkg() == nil {
			return false
		}
		_, ok = s.read(sourceOf{nil, c}, func() ([]source, bool) {
			init := s.r.constInit(c)
			return nil, init != nil && s.everyBuild(init)
		})
		return ok
	}
	return false
}

// constInit returns the expression that declares c, nil when some builds
// leave its file out or the generator does not find it. A file of another
// package is read again, for its comments; a generated one may not be
// written yet.
func (r *rewriter) constInit(c *types.Const) (init ast.Expr) {
	own := c.Pkg() == r.pkg.Types
	var f *ast.File
	if own {
		f = r.fileAt(c.Pos())
	} else if name := r.pkg.Fset.PositionFor(c.Pos(), false).Filename; !strings.HasSuffix(name, "_templ.go") {
		f, _ = goparser.ParseFile(token.NewFileSet(), name, nil, goparser.ParseComments|goparser.SkipObjectResolution)
		if f != nil && transpile.Constrained(filepath.Base(name), f) {
			return nil
		}
	}
	if f == nil || own && r.someBuilds(f) {
		return nil
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if _, inner := n.(*ast.FuncDecl); inner {
			return own
		}
		decl, ok := n.(*ast.GenDecl)
		if !ok || decl.Tok != token.CONST {
			return init == nil
		}
		var values []ast.Expr // of the last constants with some, which the others repeat
		for _, spec := range decl.Specs {
			spec := spec.(*ast.ValueSpec)
			if len(spec.Values) > 0 {
				values = spec.Values
			}
			for i, name := range spec.Names {
				if i < len(values) && name.Name == c.Name() && (!own || name.Pos() == c.Pos()) {
					init = values[i]
				}
			}
		}
		return false
	})
	return init
}

// fileAt returns the file of the package that holds pos, or nil.
func (r *rewriter) fileAt(pos token.Pos) *ast.File {
	for _, f := range r.pkg.Files {
		if f.FileStart <= pos && pos < f.FileEnd {
			return f
		}
	}
	return nil
}

// someBuilds reports whether only some builds compile the file of n, a node
// of the package: another may then declare something else in its place.
func (r *rewriter) someBuilds(n ast.Node) bool {
	f := r.fileAt(n.Pos())
	return f == nil || transpile.Constrained(filepath.Base(r.pkg.Fset.PositionFor(n.Pos(), false).Filename), f)
}

// isString reports whether t is string itself, or an untyped constant's.
func isString(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

// isAttributeMap reports whether t is templ.Attributes, or a map without
// methods that converts to it: any other type lists its attributes itself.
func isAttributeMap(t types.Type) bool {
	m, ok := types.Unalias(t).(*types.Map)
	return ok && isString(m.Key()) && types.IsInterface(m.Elem()) || isNamed(t, templPath, "Attributes")
}
