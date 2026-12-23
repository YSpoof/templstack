package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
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
//   - an error on an argument of a shard, whatever its kind, in the shard: a
//     request for the shard alone cannot change the page's signal;
//   - a warning on a parameter of an exported component of a package others
//     may import, whose callers may give either.
//
// A handler and an Effect's function run in the browser and may set both.
//
// What runs is the code of the package's templates and of its Go functions
// that return a templ.Component or make a shard's (read), the function
// literals it calls, and what the Go functions of the package it calls do to
// their signal parameters (setAt). The signal is followed back (origin)
// through variables, the parameters of the components and the shards of the
// package, at any depth, and the fields of a struct that a variable of the
// same function holds. Conditions are not weighed: a Set is judged by
// every value its signal may be given in the package.
//
// It is not followed into a component of another package, a struct passed
// on, a method value (f := p.Set), or a function literal given to a helper,
// which may keep it as a handler. There the server panics (rx.Signal.Set), in
// a page's render and in a shard request, which carries no key: a signal of
// URL state is refused there as the shard's argument.

// The messages: the call as written comes first. A key declared outside the
// function of the call has its place after it (setDeclared); a call of a Go
// function that sets what it is given, the place of that Set at the end
// (setByFunc).
const (
	setURLState = "%s writes URL state, the key %q%s, while the template renders: the address would not follow, and a navigation in place to it would show another page than a load of it; %s, " + render.SetRedirect
	setArgument = "%s sets an argument of the shard %s while the shard renders: a request for the shard alone cannot change the page's signal, and the two would show different values; %s, or set the signal in an event handler, or in the page before it places the shard"
	setExported = "%s runs while the template renders, on a parameter of %s, which other packages may call: a caller that gives URL state, or an argument of a shard, fails the render (a panic); %s, " + render.SetRedirect + ", or unexport the component if only this package uses it"
	setDeclared = " (declared at %s)"
	setByFunc   = " (it sets %s at %s)"
)

// renderSetter judges the sets of a package.
type renderSetter struct {
	r    *rewriter // of any file: it reads the handles and the functions
	rs   []*rewriter
	pkg  *gosrc.Package
	pass *implicitPass // finds the literal a call runs (litOf)
	// given are the values each place (a variable, a component's parameter,
	// a field of a variable's struct) of a signal type may hold, and the
	// struct literals each variable may.
	given map[any][]ast.Expr
	// shards and exported name the component of each parameter that is a
	// shard's argument or that another package may give.
	shards, exported map[types.Object]string
	// sets are what each signal parameter of the Go functions read so far
	// (done) goes through.
	sets        map[*types.Var][]paramSet
	done        map[*ast.FuncDecl]bool
	errs, warns ErrorList
}

// renderSets returns the errors and the warnings of the sets that the
// package of rs, its files' rewriters, runs while it renders.
func renderSets(rs []*rewriter) (errs, warns ErrorList) {
	if len(rs) == 0 {
		return nil, nil
	}
	s := &renderSetter{r: rs[0], rs: rs, pkg: rs[0].pkg,
		pass:  &implicitPass{info: rs[0].pkg.Info, lits: map[types.Object]*ast.FuncLit{}},
		given: map[any][]ast.Expr{}, shards: map[types.Object]string{}, exported: map[types.Object]string{},
		sets: map[*types.Var][]paramSet{}, done: map[*ast.FuncDecl]bool{}}
	roots := s.read()
	for _, root := range roots {
		s.running(root, nil, map[*ast.FuncLit]bool{}, func(call, use *ast.CallExpr) {
			tail := ""
			if use != nil {
				tail = fmt.Sprintf(peekRun, types.ExprString(use), s.r.where(use.Pos()))
			}
			if sel := s.write(call); sel != nil {
				s.judge(root, call, sel.X, types.ExprString(sel), tail)
				return
			}
			for i, param := range s.setParams(call) {
				if at := s.setAt(param, map[*types.Var]bool{}); at.IsValid() {
					s.judge(root, call, call.Args[i], types.ExprString(call), fmt.Sprintf(setByFunc, param.Name(), s.r.where(at))+tail)
				}
			}
		})
	}
	return s.errs, s.warns
}

// judge reports call, which root runs, written name, as setting x.
func (s *renderSetter) judge(root ast.Node, call *ast.CallExpr, x ast.Expr, name, tail string) {
	var o setOrigin
	s.origin(x, &o, map[any]bool{})
	local := render.SetLocal(isNumberSignal(s.pkg.Info.TypeOf(x)))
	at := func(msg string) Error { return warningAt(s.rs, s.pkg.Fset.Position(call.Pos()), msg+tail) }
	switch {
	case o.declared != nil:
		place := ""
		if o.declared.Pos() < root.Pos() || o.declared.Pos() >= root.End() {
			place = fmt.Sprintf(setDeclared, s.r.where(o.declared.Pos()))
		}
		s.errs = append(s.errs, at(fmt.Sprintf(setURLState, name, o.key, place, local)))
	case o.shard != "":
		s.errs = append(s.errs, at(fmt.Sprintf(setArgument, name, o.shard, local)))
	case o.exported != "":
		s.warns = append(s.warns, at(fmt.Sprintf(setExported, name, o.exported, local)))
	}
}

// setOrigin is what a signal may be: a key of URL state, with the call that
// declares it, an argument of a shard's component, a parameter of an
// exported one.
type setOrigin struct {
	key, shard, exported string
	declared             *ast.CallExpr
}

// origin adds to o what x may be, followed back through what its variable
// or parameter is given (seen once each).
func (s *renderSetter) origin(x ast.Expr, o *setOrigin, seen map[any]bool) {
	if call, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		if key, ok := s.key(call); ok && o.declared == nil {
			o.key, o.declared = key, call
		}
		return
	}
	place := s.place(x)
	if place == nil || seen[place] {
		return
	}
	seen[place] = true
	if obj, ok := place.(types.Object); ok {
		o.shard, o.exported = cmp.Or(o.shard, s.shards[obj]), cmp.Or(o.exported, s.exported[obj])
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
	k := s.pkg.Info.Types[call.Args[1]].Value
	if k == nil || k.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(k), true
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
	at token.Pos
	to *types.Var
}

// setParams returns the signal parameters, by the index of their argument,
// of the Go function of the package that call calls, whose body it has read
// (readSets); none for a component, whose own calls are judged (renderSets).
func (s *renderSetter) setParams(call *ast.CallExpr) iter.Seq2[int, *types.Var] {
	return func(yield func(int, *types.Var) bool) {
		fd := s.r.funcDecl(call)
		if fd == nil || isNamed(s.pkg.Info.TypeOf(call), templPath, "Component") {
			return
		}
		params := funcOf(s.pkg.Info, call).Origin().Signature().Params()
		s.readSets(fd, params)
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
			add(sel.X, paramSet{at: call.Pos()})
			return
		}
		for i, to := range s.setParams(call) {
			add(call.Args[i], paramSet{to: to})
		}
	})
}

// setAt returns where the parameter param is first set, in its function or
// in those it is given to (seen once each), or NoPos.
func (s *renderSetter) setAt(param *types.Var, seen map[*types.Var]bool) token.Pos {
	if seen[param] {
		return token.NoPos
	}
	seen[param] = true
	for _, set := range s.sets[param] {
		if set.to == nil {
			return set.at
		}
		if at := s.setAt(set.to, seen); at.IsValid() {
			return at
		}
	}
	return token.NoPos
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

// read reads the declarations, the assignments, the shards and the
// placements of components of the package, and returns the code that runs
// while it renders: the body of each function that returns a component,
// template or Go, and of each literal that makes a shard's.
func (s *renderSetter) read() []ast.Node {
	var roots []ast.Node
	for _, f := range s.pkg.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if fn, ok := s.pkg.Info.Defs[n.Name].(*types.Func); ok && n.Body != nil && returnsComponent(fn.Signature()) {
					roots = append(roots, n.Body)
					if n.Name.IsExported() && s.pkg.Types.Name() != "main" {
						nameParams(s.exported, fn.Signature().Params(), n.Name.Name)
					}
				}
			case *ast.AssignStmt:
				if len(n.Lhs) == len(n.Rhs) && (n.Tok == token.DEFINE || n.Tok == token.ASSIGN) {
					for i, lhs := range n.Lhs {
						s.give(lhs, n.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				if len(n.Names) == len(n.Values) {
					for i, id := range n.Names {
						s.give(id, n.Values[i])
					}
				}
			case *ast.CallExpr:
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

// give records value for lhs, a variable or a field of a variable's struct.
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

// paramsOf returns the parameters of c, a function of the package named or
// a function literal, or nil.
func (s *renderSetter) paramsOf(c ast.Expr) *types.Tuple {
	if c == nil {
		return nil
	}
	sig, ok := s.pkg.Info.TypeOf(c).(*types.Signature)
	if !ok {
		return nil
	}
	return sig.Params()
}

// shardComponent returns the component that call, a NewShard0 to
// NewShard3, makes a shard of: a function of pkg or a function literal, or
// nil.
func shardComponent(pkg *gosrc.Package, call *ast.CallExpr) ast.Expr {
	if !isFuncCall(pkg.Info, call, uiPath, "NewShard0", "NewShard1", "NewShard2", "NewShard3") || len(call.Args) < 2 {
		return nil
	}
	if lit, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit); ok {
		return lit
	}
	if componentArg(pkg, call) == nil {
		return nil
	}
	return ast.Unparen(call.Args[1])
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

// isNumberSignal reports whether t is a signal of a number.
func isNumberSignal(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.TypeArgs().Len() != 1 {
		return false
	}
	basic, ok := named.TypeArgs().At(0).Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsNumeric != 0
}
