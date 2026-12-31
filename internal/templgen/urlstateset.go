package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"iter"
	"slices"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/render"
)

// A signal set while a template renders (docs/expressions.md, "Statements
// in templates"). A Set or SetOptimistic that runs during the render is
//
//   - an error on URL state, in every template, whatever renders it: the
//     address does not follow it, so a document load would show the value
//     written and a navigation in place to the same address, after which the
//     browser sets each signal to the address's value, another;
//   - an error on stored state (LocalStorage, SessionStorage, Memory,
//     Broadcast, a handle's Use): the server has no store, and panics;
//   - an error on a leader signal (Leader), which no code sets, in a handler
//     too (leaderset.go);
//   - an error for a SetOptimistic of any signal, which the server refuses;
//   - an error on an argument of a shard, whatever its kind, in the shard: a
//     request for the shard alone cannot change the page's signal;
//   - a warning on a parameter of an exported component of a package others
//     may import, whose callers may give any of these, unless the run follows
//     them (setcallers.go).
//
// A handler and an Effect's function run in the browser and may set them all,
// but a leader signal.
//
// What runs is the code of the package's templates, of its Go functions and of
// the literals that make a shard (read), the function literals it calls, and
// what the Go functions of the package it calls do to their signal parameters
// (setAt). The signal is followed back (origin) through variables, the
// parameters of the components and the shards of the package, at any depth,
// and the fields of a struct that a variable of the same function holds.
// Conditions are not weighed: a Set is judged by every value its signal may be
// given in the package.
//
// It is followed into a component or a Go function of another package of the
// module, or of the run, that holds templates (setcallers.go). It is not into
// one of any other package, a struct passed on, a method value (f := p.Set),
// or a function literal given to a helper, which may keep it as a handler.
// There the server panics (rx.Signal.Set), in a page's render and in a shard request, which
// carries no key: a signal of URL state is refused there as the shard's
// argument.

// The messages: the call as written comes first. A key declared outside the
// function of the call has its place after it (setDeclared); a call of a Go
// function that sets what it is given, the place of that Set at the end
// (setByFunc).
const (
	setURLState = "%s writes URL state, the key %q%s, while the template renders: the address would not follow, and a navigation in place to it would show another page than a load of it; %s, " + render.SetRedirect
	setStored   = "%s writes stored state, %s%s, while the template renders: the server has no store, so the render fails (a panic); set it in an event handler or an Effect, which run in the browser, or set a State instead"
	setGuess    = "%s sets an optimistic value while the template renders: only the browser shows one, so the render fails (a panic); call it in an event handler's or an Effect's own function"
	setArgument = "%s sets an argument of the shard %s while the shard renders: a request for the shard alone cannot change the page's signal, and the two would show different values; %s, or set the signal in an event handler, or in the page before it places the shard"
	setExported = "%s runs while the template renders, on a parameter of %s, which other packages may call: a caller that gives URL state, stored state, a leader signal or an argument of a shard fails the render (a panic); %s, " + render.SetRedirect + ", or unexport the component if only this package uses it; not said when other packages generated in the same run call it and each of their calls is checked"
	setDeclared = " (declared at %s)"
	setByFunc   = " (it sets %s at %s)"
)

// renderSetter judges the sets of a package.
type renderSetter struct {
	r    *rewriter // of any file: it reads the handles and the functions
	rs   []*rewriter
	gen  *Generator // what the packages of the run set (setcallers.go)
	pkg  *gosrc.Package
	pass *implicitPass // finds the literal a call runs (litOf)
	// given are the values each place (a variable, a component's parameter,
	// a field of a variable's struct) of a signal type may hold, and the
	// struct literals each variable may.
	given map[any][]ast.Expr
	// unknown are the places that may hold a value the generator does not
	// read: a struct that is no literal, a parameter of a function of held,
	// those used as a value, whose calls it does not see.
	unknown map[any]bool
	held    []*types.Func
	// shards names the component of each parameter that is a shard's
	// argument; exported are the parameters another package may give.
	shards   map[types.Object]string
	exported map[types.Object]exportedParam
	// passed are the values the package gives each signal parameter of its
	// Go functions that return no component, passedBy the function of each,
	// and passers those of them that other packages may call (trace).
	passed   map[types.Object][]ast.Expr
	passedBy map[types.Object]*types.Func
	passers  map[*types.Func]bool
	// sets are what each signal parameter of the Go functions read so far
	// (done) goes through.
	sets        map[*types.Var][]paramSet
	done        map[*ast.FuncDecl]bool
	leaders     map[*ast.CallExpr]bool // refused as writing a leader signal
	errs, warns ErrorList
}

// renderSets returns the errors and the warnings of the sets that the
// package of rs, its files' rewriters, runs while it renders.
func renderSets(rs []*rewriter) (errs, warns ErrorList) {
	if len(rs) == 0 {
		return nil, nil
	}
	s := &renderSetter{r: rs[0], rs: rs, gen: rs[0].f.gen, pkg: rs[0].pkg,
		pass:  &implicitPass{info: rs[0].pkg.Info, lits: map[types.Object]*ast.FuncLit{}},
		given: map[any][]ast.Expr{}, unknown: map[any]bool{}, shards: map[types.Object]string{}, exported: map[types.Object]exportedParam{},
		passed: map[types.Object][]ast.Expr{}, passedBy: map[types.Object]*types.Func{}, passers: map[*types.Func]bool{},
		sets: map[*types.Var][]paramSet{}, done: map[*ast.FuncDecl]bool{}, leaders: map[*ast.CallExpr]bool{}}
	roots := s.read()
	for _, root := range roots {
		s.running(root, nil, map[*ast.FuncLit]bool{}, func(call, use *ast.CallExpr) {
			tail := ""
			if use != nil {
				tail = fmt.Sprintf(peekRun, types.ExprString(use), s.r.where(use.Pos()))
			}
			if sel := s.write(call); sel != nil {
				s.judge(root, call, sel.X, types.ExprString(sel), tail, s.placeOf(call))
				return
			}
			if isNamed(s.pkg.Info.TypeOf(call), templPath, "Component") {
				return // its own calls are judged, or it is one of callsAbroad's
			}
			for i, param := range s.setParams(call) {
				if at := s.setAt(param, map[*types.Var]bool{}); at.File != "" {
					s.judge(root, call, call.Args[i], types.ExprString(call), fmt.Sprintf(setByFunc, param.Name(), s.placeName(at))+tail, at)
				}
			}
		})
	}
	s.callsAbroad()
	s.leaderSets()
	s.keepFunctions()
	return s.errs, s.warns
}

// placeOf returns the place of call, an Error without a message.
func (s *renderSetter) placeOf(call *ast.CallExpr) Error {
	return warningAt(s.rs, s.pkg.Fset.Position(call.Pos()), "")
}

// judge reports call, which root runs, written name, as setting x, with the
// Set at place.
func (s *renderSetter) judge(root ast.Node, call *ast.CallExpr, x ast.Expr, name, tail string, place Error) {
	var o setOrigin
	s.origin(x, &o, map[any]bool{})
	local := render.SetLocal(isNumberSignal(s.pkg.Info.TypeOf(x)))
	at := func(msg string) Error {
		e := s.placeOf(call)
		e.Msg += msg + tail // after what an unmapped place says
		return e
	}
	declared := s.declaredAt(root, o.declared)
	written := s.write(call)
	guess := written != nil && written.Sel.Name == "SetOptimistic"
	switch {
	case o.declared != nil && isLeader(s.pkg.Info, o.declared):
		s.refuseLeader(root, call, o.declared, name, tail)
	case o.stored != "" && !guess:
		s.errs = append(s.errs, at(fmt.Sprintf(setStored, name, o.stored, declared)))
	case o.declared != nil && o.stored == "":
		s.errs = append(s.errs, at(fmt.Sprintf(setURLState, name, o.key, declared, local)))
	case o.shard != "":
		s.errs = append(s.errs, at(fmt.Sprintf(setArgument, name, o.shard, local)))
	case guess:
		s.errs = append(s.errs, at(fmt.Sprintf(setGuess, name)))
	case len(o.exported) > 0:
		s.setsExported(o.exported, place, func(component string) Error { return at(fmt.Sprintf(setExported, name, component, local)) })
	}
}

// declaredAt says where call d declares a signal (setDeclared) when that is
// outside root, the function of the call that sets it, else "".
func (s *renderSetter) declaredAt(root ast.Node, d *ast.CallExpr) string {
	if d == nil || root.Pos() <= d.Pos() && d.Pos() < root.End() {
		return ""
	}
	return fmt.Sprintf(setDeclared, s.r.where(d.Pos()))
}

// setOrigin is what a signal may be: a key of URL state or of stored state
// (as storedKey names it), the first found, with the call that declares it, an
// argument of a shard's component, parameters of exported ones.
type setOrigin struct {
	key, stored, shard string
	declared           *ast.CallExpr
	exported           []exportedParam
}

// origin adds to o what x may be, followed back through what its variable
// or parameter is given (seen once each).
func (s *renderSetter) origin(x ast.Expr, o *setOrigin, seen map[any]bool) {
	if call, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		if o.declared != nil {
			return
		}
		if key, ok := s.key(call); ok {
			o.key, o.declared = key, call
		} else if key := s.storedKey(call); key != "" {
			o.stored, o.declared = key, call
		}
		return
	}
	place := s.place(x)
	if place == nil || seen[place] {
		return
	}
	seen[place] = true
	if obj, ok := place.(types.Object); ok {
		o.shard = cmp.Or(o.shard, s.shards[obj])
		if p, ok := s.exported[obj]; ok {
			o.exported = append(o.exported, p)
		}
	}
	for _, value := range s.values(x) {
		s.origin(value, o, seen)
	}
}

// heldField is a field of the struct that the variable holder holds.
type heldField struct {
	holder types.Object
	field  *types.Var
}

// place returns the variable x is (a types.Object) or the field of a
// variable's struct (a heldField), nil for any other expression.
func (s *renderSetter) place(x ast.Expr) any {
	if id := identOf(x); id != nil {
		if obj := s.pkg.Info.ObjectOf(id); obj != nil {
			return obj
		}
		return nil
	}
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || identOf(sel.X) == nil {
		return nil
	}
	holder := s.pkg.Info.ObjectOf(identOf(sel.X))
	field, ok := s.pkg.Info.Uses[sel.Sel].(*types.Var)
	if holder == nil || !ok || !field.IsField() {
		return nil
	}
	return heldField{holder, field.Origin()}
}

// values returns what x, a variable or a field of a variable's struct, may
// have been given.
func (s *renderSetter) values(x ast.Expr) []ast.Expr {
	place := s.place(x)
	values := slices.Clone(s.given[place])
	held, ok := place.(heldField)
	if !ok {
		return values
	}
	for _, v := range s.given[held.holder] {
		if lit := structLit(s.pkg.Info, v); lit != nil {
			if value := fieldValue(s.pkg.Info, lit, held.field); value != nil {
				values = append(values, value)
			}
		}
	}
	return values
}

// key returns the key of URL state call declares: Query, QueryFlag or a
// handle's Use. A key that is not a constant is refused where it is
// declared (queries).
func (s *renderSetter) key(call *ast.CallExpr) (string, bool) {
	if h := s.r.stateUse(call); h != nil {
		return h.key, h.name == "Query" || h.name == "QueryFlag"
	}
	if name := rxCall(s.pkg.Info, call); name != "Query" && name != "QueryFlag" || len(call.Args) < 2 {
		return "", false
	}
	return constString(s.pkg.Info, call.Args[1])
}

// storedKey names the key of the stored state that call declares, by
// LocalStorage, SessionStorage, Memory, Broadcast, Leader or a handle's Use,
// as a message does: a computed key, or that of a handle the generator cannot read, is not known.
// It is "" for any other call.
func (s *renderSetter) storedKey(call *ast.CallExpr) string {
	const unknown = "a key not known at generation"
	if h := s.r.storedUse(call); h != nil {
		if h.key == "" {
			return unknown
		}
		return fmt.Sprintf("the key %q", h.key)
	}
	if storageKinds[rxCall(s.pkg.Info, call)] == "" || len(call.Args) < 2 {
		return ""
	}
	if k, ok := constString(s.pkg.Info, call.Args[1]); ok {
		return fmt.Sprintf("the key %q", k)
	}
	return unknown
}

// refusesSet reports whether call makes a signal that no render may set, URL
// state or stored state, by any function or method of package rx that does,
// whether its key is read or not.
func refusesSet(info *types.Info, call *ast.CallExpr) bool {
	name, handle := rxCall(info, call), useType(info, call)
	return name == "Query" || name == "QueryFlag" || storageKinds[name] != "" || handle == "QueryHandle" || handle == "StoredHandle"
}

// running calls visit for each call that runs when node does, with the
// call that runs the literal it stands in (use), nil outside one. A
// function literal does not run where it is written, but for templ's own (a
// template's, a component's children) and that of a templ.ComponentFunc,
// which is the component; one that a call runs is walked once (seen).
func (s *renderSetter) running(node ast.Node, use *ast.CallExpr, seen map[*ast.FuncLit]bool, visit func(call, use *ast.CallExpr)) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return templFunc(n)
		case *ast.CallExpr:
			visit(n, use)
			lit, by := s.pass.litOf(n.Fun), n
			if isNamed(s.pkg.Info.TypeOf(n.Fun), templPath, "ComponentFunc") && len(n.Args) == 1 {
				lit, by = s.pass.litOf(n.Args[0]), use
			}
			if lit != nil && !templFunc(lit) && !seen[lit] {
				seen[lit] = true
				s.running(lit.Body, by, seen, visit)
			}
		}
		return true
	})
}

// write returns the method call calls when it writes a signal, or nil.
func (s *renderSetter) write(call *ast.CallExpr) *ast.SelectorExpr {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Set" && sel.Sel.Name != "SetOptimistic" {
		return nil
	}
	if m := s.pkg.Info.Selections[sel]; m == nil || m.Kind() != types.MethodVal || !isNamed(m.Recv(), rxPath, "Signal") {
		return nil
	}
	return sel
}

// paramSet is what a Go function does to a signal parameter of its own: a
// Set at at, or, with to, a call that gives it to the parameter to.
type paramSet struct {
	at Error
	to *types.Var
}

// setParams returns the signal parameters, by the index of their argument,
// of the function that call calls, a component too, whose body it has read
// (readSets), or which another package declares (facts).
func (s *renderSetter) setParams(call *ast.CallExpr) iter.Seq2[int, *types.Var] {
	return func(yield func(int, *types.Var) bool) {
		fn := funcOf(s.pkg.Info, call)
		if fn == nil {
			return
		}
		params := fn.Origin().Signature().Params()
		if fd := s.r.funcDecl(call); fd != nil {
			s.readSets(fd, params)
		} else if s.foreign(fn) {
			for i, at := range s.facts(fn) {
				s.sets[params.At(i)] = []paramSet{{at: at}}
			}
		}
		for i := range min(params.Len(), len(call.Args)) {
			if p := params.At(i); isNamed(p.Type(), rxPath, "Signal") && !yield(i, p) {
				return
			}
		}
	}
}

// readSets records in s.sets, in the order of the source, what fd does to
// those of params that are signals. Each function is read once, and one
// without a signal parameter, which can set none it is given, not at all.
func (s *renderSetter) readSets(fd *ast.FuncDecl, params *types.Tuple) {
	var signals []*types.Var
	for p := range params.Variables() {
		if isNamed(p.Type(), rxPath, "Signal") {
			signals = append(signals, p)
		}
	}
	if len(signals) == 0 || s.done[fd] {
		return
	}
	s.done[fd] = true
	add := func(x ast.Expr, set paramSet) {
		for _, p := range signals {
			if s.reaches(x, p, map[any]bool{}) {
				s.sets[p] = append(s.sets[p], set)
			}
		}
	}
	s.running(fd.Body, nil, map[*ast.FuncLit]bool{}, func(call, _ *ast.CallExpr) {
		if sel := s.write(call); sel != nil {
			add(sel.X, paramSet{at: s.placeOf(call)})
			return
		}
		for i, to := range s.setParams(call) {
			add(call.Args[i], paramSet{to: to})
		}
	})
}

// setAt returns where the parameter param is first set, in its function or
// in those it is given to (seen once each), or no place (File "").
func (s *renderSetter) setAt(param *types.Var, seen map[*types.Var]bool) Error {
	if seen[param] {
		return Error{}
	}
	seen[param] = true
	for _, set := range s.sets[param] {
		if set.to == nil {
			return set.at
		}
		if at := s.setAt(set.to, seen); at.File != "" {
			return at
		}
	}
	return Error{}
}

// reaches reports whether x may be the parameter param (seen once each).
func (s *renderSetter) reaches(x ast.Expr, param types.Object, seen map[any]bool) bool {
	place := s.place(x)
	if place == nil || seen[place] {
		return false
	}
	seen[place] = true
	if place == any(param) {
		return true
	}
	return slices.ContainsFunc(s.values(x), func(v ast.Expr) bool { return s.reaches(v, param, seen) })
}

// isNumberSignal reports whether t is a signal of a number.
func isNumberSignal(t types.Type) bool { return signalInfo(t)&types.IsNumeric != 0 }
