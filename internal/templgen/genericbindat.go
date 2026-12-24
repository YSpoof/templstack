package templgen

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"
)

// BindAt in a generic component, a row input shared by lists of several
// row types:
//
//	templ RowField[R any](rows rx.Signal[[]R], key int, col string) {
//		<input { BindAt(rows, key, col)... }/>
//	}
//
// What the browser writes for it, b.bindAt(FORM, rows, key, field, option)
// (blockbind.go), depends on no type: browser/blockMarkers.js takes the
// field's kind from the signal's type at run time, so one form of the
// component serves every R; the server's ref.BindAtRef checks the row, its
// Key and the field when it renders. bindAt leaves a row of a type
// parameter to the calls of its component: each component's summary lists
// the bindings over a row of its type parameters it leaves to its callers
// (rowBind), through the components it calls, of its package and of
// others, as helperPaths follows field paths. A call that gives such a row
// a type that holds no type parameter is checked with bindAt's messages: a
// slice of structs, a Key of the key's type, and a constant field, written
// at the call or in the component, that Bind binds, a bool on <details>,
// as markercall.go requires of a non-generic one. A field the generator
// cannot follow is left to the render, as a variable field is in any
// component.

// stopRowsTypeParam is the stop of BindAt's rows or key, of a type that
// holds a type parameter, read other than as a parameter of the generic
// component; %s are the expression and its type.
const stopRowsTypeParam = "binds rows by %s of type %s, which holds a type parameter: a generic component's BindAt takes the rows and the key as its own parameters, as in RowField[R any](rows rx.Signal[[]R], key int, field string)"

// rowBind is a BindAt over a row of a type parameter that a component
// leaves to its callers: row is the index of the component's type
// parameter that is the row's type, key that of the key's type, or -1 with
// keyType the key's type (nil: the render checks it); param is the index of
// the parameter that passes the field's name, with path the fields
// selected of it (".Col", or ""), or -1 with path a constant, or -2 for a
// name the generator cannot follow; open is a binding on <details>, whose
// field is its open state, a bool.
type rowBind struct {
	row, key, param int
	keyType         types.Type
	path            string
	open            bool
}

// bindAtOwn is rx.BindAt's own summary: BindAt[R, K](rows Signal[[]R], key
// K, field string).
var bindAtOwn = []rowBind{{row: 0, key: 1, param: 2}}

// rowErr is an error of rowBinds: two at one call, of two bindings its
// component leaves open, both stand.
type rowErr struct {
	pos token.Pos
	msg string
}

// rowBinds finds the bindings the components of the files of rs, the
// rewriters of one package after their first phase, leave to their
// callers, to a fixed point: the errors of the calls whose row cannot be
// bound and, in the run's generator, each component's summary, by
// qualified name.
func rowBinds(rs []*rewriter) {
	if len(rs) == 0 {
		return
	}
	open := map[*types.Func][]rowBind{}
	var errs map[*rewriter]map[rowErr]bool
	for changed := true; changed; {
		changed, errs = false, map[*rewriter]map[rowErr]bool{} // the last pass's errors stand
		for _, r := range rs {
			errs[r] = map[rowErr]bool{}
			for _, fd := range r.funcDecls() {
				fn := r.pkg.Info.Defs[fd.Name].(*types.Func)
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok {
						for _, b := range r.rowBindsAt(fn, call, open, errs[r]) {
							if !slices.Contains(open[fn], b) {
								open[fn], changed = append(open[fn], b), true
							}
						}
					}
					return true
				})
			}
		}
	}
	for _, r := range rs {
		for _, e := range slices.SortedFunc(maps.Keys(errs[r]), func(a, b rowErr) int {
			return cmp.Or(cmp.Compare(a.pos, b.pos), strings.Compare(a.msg, b.msg))
		}) {
			r.errorAt(e.pos, e.msg)
		}
	}
	if g := rs[0].f.gen; g != nil {
		for fn, binds := range open {
			g.rowBinds[rs[0].qualified(funcKey(fn))] = binds
		}
	}
}

// rowBindsAt returns the bindings that call, in the component fn, leaves
// to fn's callers: of BindAt itself, or of a component that leaves
// bindings open, its rows' types resolved from the call's type arguments.
// It records in errs the fault of a binding whose row the call gives a type
// that holds no type parameter, BindAt itself being bindAt's to check then,
// and, once, of a binding over a row of fn's type parameter whose field
// fn names Key, wrong for every row.
func (r *rewriter) rowBindsAt(fn *types.Func, call *ast.CallExpr, open map[*types.Func][]rowBind, errs map[rowErr]bool) []rowBind {
	callee, binds := r.openRowBinds(call, open)
	if len(binds) == 0 {
		return nil
	}
	targs := typeArgs(r.pkg.Info, callee, call)
	var out []rowBind
	for _, u := range binds {
		if isRxFunc(callee) {
			el := r.spread(call)
			u.open = el != nil && el.name == "details"
		}
		row, key := targs[u.row], u.keyType
		if u.key >= 0 {
			key = targs[u.key]
		}
		ki := typeParamIndex(fn, key)
		if key != nil && holdsTypeParam(key) {
			key = nil
		}
		param, path, at := r.rowField(fn, call, u)
		prefix := types.ExprString(call) + ": "
		if isRxFunc(callee) {
			prefix = "" // bindAt's message
		}
		switch i := typeParamIndex(fn, row); {
		case i >= 0 && param == -1 && path == "Key":
			errs[rowErr{at.Pos(), prefix + keyUnbound}] = true
		case i >= 0:
			out = append(out, rowBind{row: i, key: ki, keyType: key, param: param, path: path, open: u.open})
		case row == nil || holdsTypeParam(row) || isRxFunc(callee):
			// the render checks it, or bindAt does
		default:
			fault, arg := rowFault(types.NewSlice(row), key, path, param == -1)
			if fault == "" && u.open && param == -1 && !isBool(structField(row.Underlying().(*types.Struct), path).Type()) {
				fault, arg = "BindAt on <details> takes a bool field: its open state", 2 // markercall.go's message
			}
			if fault != "" {
				if arg != 2 {
					at = call
				}
				errs[rowErr{at.Pos(), prefix + fault}] = true
			}
		}
	}
	return out
}

// rowField returns the field's name that call, in the component fn, gives
// u, a binding of its callee: a constant (param -1), with the node that
// writes it; a parameter of fn, or a field of one, by its index and the
// fields selected of it; or -2 for one the generator cannot follow. The
// node is call when no other writes the name.
func (r *rewriter) rowField(fn *types.Func, call *ast.CallExpr, u rowBind) (param int, path string, at ast.Node) {
	if u.param < 0 {
		return u.param, u.path, call
	}
	if u.param >= len(call.Args) || call.Ellipsis.IsValid() {
		return -2, "", call
	}
	path, param, node, ok := r.pathSource(fn, call.Args[u.param], u.path)
	switch {
	case !ok:
		return -2, "", call
	case node == nil:
		return param, path, call
	}
	return param, path, node
}

// openRowBinds returns the function call calls and the bindings it leaves
// open: BindAt's own; open's for a component of the package, the run's for
// one of another package of the module, generated first when it has not
// been.
func (r *rewriter) openRowBinds(call *ast.CallExpr, open map[*types.Func][]rowBind) (*types.Func, []rowBind) {
	callee := funcOf(r.pkg.Info, call)
	g := r.f.gen
	switch {
	case callee == nil || callee.Signature().TypeParams().Len() == 0:
		return nil, nil
	case callee.Pkg() == r.pkg.Types:
		return callee, open[callee.Origin()]
	case isRxFunc(callee) && callee.Name() == "BindAt":
		return callee, bindAtOwn
	case g == nil || callee.Pkg() == nil:
		return nil, nil
	}
	key := callee.Pkg().Path() + "." + funcKey(callee)
	if dir := g.loader.Dir(callee.Pkg()); g.rowBinds[key] == nil && r.sameModule(callee.Pkg().Path(), dir) {
		_ = g.generated(dir)
	}
	return callee, g.rowBinds[key]
}

// typeArgs returns the type arguments call gives fn, a generic function, by
// the index of its type parameters: matched where fn's parameters' types
// hold them against the types of the call's instance; nil where none does.
func typeArgs(info *types.Info, fn *types.Func, call *ast.CallExpr) []types.Type {
	generic := fn.Origin().Signature()
	out := make([]types.Type, generic.TypeParams().Len())
	inst, _ := info.TypeOf(call.Fun).(*types.Signature)
	if inst == nil || inst.Params().Len() != generic.Params().Len() {
		return out
	}
	for i := range generic.Params().Len() {
		matchTypeArgs(generic.Params().At(i).Type(), inst.Params().At(i).Type(), out)
	}
	return out
}

// matchTypeArgs sets in out the type arguments that t, an instance of the
// generic type g, gives the type parameters g holds.
func matchTypeArgs(g, t types.Type, out []types.Type) {
	switch g := types.Unalias(g).(type) {
	case *types.TypeParam:
		if g.Index() < len(out) && out[g.Index()] == nil {
			out[g.Index()] = t
		}
	case *types.Slice:
		if t, ok := types.Unalias(t).(*types.Slice); ok {
			matchTypeArgs(g.Elem(), t.Elem(), out)
		}
	case *types.Pointer:
		if t, ok := types.Unalias(t).(*types.Pointer); ok {
			matchTypeArgs(g.Elem(), t.Elem(), out)
		}
	case *types.Named:
		if t, ok := types.Unalias(t).(*types.Named); ok && t.TypeArgs().Len() == g.TypeArgs().Len() {
			for i := range g.TypeArgs().Len() {
				matchTypeArgs(g.TypeArgs().At(i), t.TypeArgs().At(i), out)
			}
		}
	}
}

// typeParamIndex returns the index of t among fn's type parameters, or -1
// when t is none of them.
func typeParamIndex(fn *types.Func, t types.Type) int {
	tp, ok := types.Unalias(t).(*types.TypeParam)
	if !ok {
		return -1
	}
	params := fn.Signature().TypeParams()
	for i := range params.Len() {
		if params.At(i) == tp {
			return i
		}
	}
	return -1
}

// isTypeParam reports whether t is a type parameter.
func isTypeParam(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.TypeParam)
	return ok
}
