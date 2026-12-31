package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"

	"github.com/yspoof/templstack/internal/render"
)

// The sets of a signal parameter (urlstateset.go) across the packages of a
// run. Of each package generated the generator keeps which signal parameters
// its exported components and Go functions set while they render
// (Generator.paramSets), directly or through what they call. A call from
// another package is then judged as one inside the package is, at the call:
// URL state, stored state, a leader signal or an argument of a shard is
// refused there; a parameter of the caller makes the caller one that sets it,
// judged at its own calls. A run generates each package after those it imports, whatever order it
// is given them in, and Go has no import cycle: what a callee sets is known,
// once and whole, before any caller is read.
//
// Only the callers come later, so a run (NewRun) keeps the warnings of an
// exported component's own sets to its end: UncheckedSets returns those of
// the components that no other package of the run calls, or that one calls
// in a way the generator did not check: with a signal it could not follow
// (trace), with URL state or stored state it did not refuse, or through a value
// that holds the function (held). A package generated alone (New) gives them at
// once.
//
// A package of the module that the run was not given is generated in memory
// where a call needs to know what it sets (facts), and tells only that
// (Generator.aside): its callers may be packages the run was not given
// either. Packages of several modules have no order in a run: a call read
// before its callee's package is not judged, and counts as not checked.

// exportedParam is the signal parameter of an exported component, by its
// index.
type exportedParam struct {
	fn    *types.Func
	index int
}

// exportedSet is a set of what may be parameters of the exported components
// of (funcID), in the order they were found, with its warning for each.
type exportedSet struct {
	of    []string
	warns ErrorList
}

// setCall is a call of a function that takes signal parameters: whether what
// it gives those the function sets was followed to where each signal is made
// (trace), not so for one the generator did not judge, and the exported Go
// functions whose own calls give it (funcID).
type setCall struct {
	traced  bool
	through []string
}

// UncheckedSets returns the warnings of the sets that the packages of the run
// do, while they render, on a parameter of an exported component whose calls
// the run did not check, or saw none of (checked), sorted by position. A run
// asks once every package is generated: a caller may be in one that failed.
func (g *Generator) UncheckedSets() ErrorList {
	var warns ErrorList
	for _, set := range g.exportedSets {
		if i := slices.IndexFunc(set.of, func(fn string) bool { return !g.checked(fn, map[string]bool{}) }); i >= 0 {
			warns = append(warns, set.warns[i])
		}
	}
	return warns.sorted()
}

// checked reports whether the run saw calls of the function fn (funcID) and
// followed what each gives it, also through the functions that pass it on
// (seen once each).
func (g *Generator) checked(fn string, seen map[string]bool) bool {
	if seen[fn] {
		return true
	}
	seen[fn] = true
	calls := g.setCalls[fn]
	return len(calls) > 0 && !slices.ContainsFunc(calls, func(c setCall) bool {
		return !c.traced || slices.ContainsFunc(c.through, func(by string) bool { return !g.checked(by, seen) })
	})
}

// generateAside generates in memory the package in dir, which the run was
// not given: it says nothing of the calls it holds, nor warns.
func (g *Generator) generateAside(dir string) (map[string][]byte, error) {
	aside := g.aside
	g.aside = true
	files, _, err := g.Package(dir)
	g.aside = aside
	return files, err
}

// funcID names fn, a function of the package or of another, by its import
// path: the check of the package itself knows only its name.
func (s *renderSetter) funcID(fn *types.Func) string {
	if s.foreign(fn) {
		return fn.Pkg().Path() + "." + funcKey(fn)
	}
	return s.r.qualified(funcKey(fn))
}

// setsExported records that a call sets the parameters given, at the Set
// place, and warns of it: warning gives the warning for a component's name.
func (s *renderSetter) setsExported(params []exportedParam, place Error, warning func(name string) Error) {
	var set exportedSet
	for _, p := range params {
		s.keepSet(p, place)
		set.of, set.warns = append(set.of, s.funcID(p.fn)), append(set.warns, warning(p.fn.Name()))
	}
	switch {
	case s.gen.setCalls == nil:
		s.warns = append(s.warns, set.warns[0])
	case !s.gen.aside:
		s.gen.exportedSets = append(s.gen.exportedSets, set)
	}
}

// keepSet keeps for the packages generated later that p is set at the Set
// place, the first one found.
func (s *renderSetter) keepSet(p exportedParam, place Error) {
	sets := s.gen.paramSets[s.funcID(p.fn)]
	if sets == nil {
		sets = map[int]Error{}
		s.gen.paramSets[s.funcID(p.fn)] = sets
	}
	if _, ok := sets[p.index]; !ok {
		sets[p.index] = place
	}
}

// keepFunctions keeps what the exported Go functions of the package that
// return no component do to their signal parameters; a component's sets are
// kept as they are judged (judge).
func (s *renderSetter) keepFunctions() {
	if s.pkg.Types.Name() == "main" {
		return
	}
	for _, f := range s.pkg.Files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || !fd.Name.IsExported() {
				continue
			}
			fn, ok := s.pkg.Info.Defs[fd.Name].(*types.Func)
			if !ok || returnsComponent(fn.Signature()) {
				continue
			}
			params := fn.Signature().Params()
			s.readSets(fd, params)
			for i := range params.Len() {
				if place := s.setAt(params.At(i), map[*types.Var]bool{}); place.File != "" {
					s.keepSet(exportedParam{fn, i}, place)
				}
			}
		}
	}
}

// foreign reports whether fn is a function of another package.
func (s *renderSetter) foreign(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg() != s.pkg.Types
}

// facts returns the places where fn, a function of another package, sets its
// signal parameters, by index. A package of the module that nothing
// generated yet is generated for it.
func (s *renderSetter) facts(fn *types.Func) map[int]Error {
	id := s.funcID(fn)
	if s.gen.paramSets[id] == nil && takesSignal(fn) {
		if dir := s.gen.loader.Dir(fn.Pkg()); s.r.sameModule(fn.Pkg().Path(), dir) {
			_ = s.gen.generated(dir)
		}
	}
	return s.gen.paramSets[id]
}

// takesSignal reports whether a parameter of fn is a signal.
func takesSignal(fn *types.Func) bool {
	for p := range fn.Signature().Params().Variables() {
		if isNamed(p.Type(), rxPath, "Signal") {
			return true
		}
	}
	return false
}

// callsAbroad judges the calls of components of other packages, wherever
// the package places one, and the shards it makes of one, and counts each
// call of a function of another package that sets its parameters, or whose
// package the run may generate later, and of the package's own exported Go
// functions, which other packages may call too. A function held as a value
// has calls that are not seen.
func (s *renderSetter) callsAbroad() {
	for _, f := range s.pkg.Files {
		for _, root := range f.Decls {
			ast.Inspect(root, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				fn := funcOf(s.pkg.Info, call)
				switch {
				case isNewShard(s.pkg.Info, call):
					s.shardAbroad(call)
				case s.foreign(fn):
					facts := s.facts(fn)
					if facts == nil && takesSignal(fn) {
						s.keepCall(fn, setCall{})
					}
					var given []ast.Expr
					for i, arg := range call.Args {
						if place, ok := facts[i]; ok {
							given = append(given, arg)
							if returnsComponent(fn.Signature()) {
								s.judge(root, call, arg, types.ExprString(call), s.setBy(fn, i, place), place)
							}
						}
					}
					s.count(fn, given)
				case fn != nil && s.passers[fn.Origin()]:
					s.count(fn, slices.DeleteFunc(slices.Clone(call.Args), func(x ast.Expr) bool {
						return !isNamed(s.pkg.Info.TypeOf(x), rxPath, "Signal")
					}))
				}
				return true
			})
		}
	}
	for _, fn := range s.held {
		s.keepCall(fn, setCall{})
	}
}

// shardAbroad refuses call, a NewShard of a component of another package
// that sets one of its parameters: an argument of the shard.
func (s *renderSetter) shardAbroad(call *ast.CallExpr) {
	component := ast.Unparen(call.Args[1])
	fn := funcNamed(s.pkg.Info, component)
	if !s.foreign(fn) {
		return
	}
	params := s.pkg.Info.TypeOf(component).(*types.Signature).Params() // an instance's
	for i := range params.Len() {
		if place, ok := s.facts(fn)[i]; ok {
			name, local := types.ExprString(component), render.SetLocal(isNumberSignal(params.At(i).Type()))
			s.errs = append(s.errs, warningAt(s.rs, s.pkg.Fset.Position(component.Pos()),
				fmt.Sprintf(setArgument, name, name, local)+s.setBy(fn, i, place)))
		}
	}
}

// count records a call of fn that gives it the signals given.
func (s *renderSetter) count(fn *types.Func, given []ast.Expr) {
	if len(given) == 0 {
		return
	}
	call := setCall{traced: true}
	for _, x := range given {
		s.trace(x, &call, map[any]bool{})
	}
	s.keepCall(fn, call)
}

// keepCall keeps call, of fn, for the end of the run; none of a package the
// run was not given.
func (s *renderSetter) keepCall(fn *types.Func, call setCall) {
	if s.gen.setCalls != nil && !s.gen.aside {
		id := s.funcID(fn)
		s.gen.setCalls[id] = append(s.gen.setCalls[id], call)
	}
}

// trace follows x, a signal that call gives, back to where it is made, as
// origin does, and through the Go functions of the package, and notes in
// call what it did not check: a signal that no function of package rx makes
// in the package (a helper's result, an element, a field of a struct passed on
// or given a value that is no literal, a loop's variable) and that is no
// parameter whose own calls are judged; and URL state or stored state, which is
// an error where the call is judged, and nothing where it is not (a literal no
// code calls).
func (s *renderSetter) trace(x ast.Expr, call *setCall, seen map[any]bool) {
	if made, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		if fn := funcOf(s.pkg.Info, made); fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != rxPath || refusesSet(s.pkg.Info, made) {
			call.traced = false
		}
		return
	}
	place := s.place(x)
	if place == nil {
		call.traced = false
		return
	}
	if seen[place] {
		return
	}
	seen[place] = true
	values, judged, unknown := s.values(x), false, s.unknown[place]
	switch place := place.(type) {
	case types.Object:
		by := s.passedBy[place]
		if s.passers[by] {
			call.through = append(call.through, s.funcID(by))
		}
		values = append(values, s.passed[place]...)
		_, exported := s.exported[place]
		judged = exported || s.passers[by] || s.shards[place] != ""
	case heldField:
		v, ok := place.holder.(*types.Var)
		unknown = unknown || s.unknown[place.holder] || ok && (v.Kind() == types.ParamVar || v.Kind() == types.RecvVar)
	}
	if !judged && (unknown || len(values) == 0) {
		call.traced = false
	}
	for _, value := range values {
		s.trace(value, call, seen)
	}
}

// setBy ends the message of a call of fn, whose parameter i is set at place.
func (s *renderSetter) setBy(fn *types.Func, i int, place Error) string {
	return fmt.Sprintf(setByFunc, fn.Signature().Params().At(i).Name(), s.placeName(place))
}

// placeName writes place, the place of a Set, as places does: by its file's
// name in the package's directory, from the module's root elsewhere.
func (s *renderSetter) placeName(place Error) string {
	if filepath.Dir(place.File) == filepath.Dir(s.r.f.templPath) {
		return fmt.Sprintf("%s:%d:%d", filepath.Base(place.File), place.Line, place.Column)
	}
	return fromModuleRoot(place)
}
