package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// Paths through generic field helpers: the server's f.Field(path) and
// f.ErrorFor(path) panic for a path that is no field of the form's input
// (render.KnownField), and the browser knows the grammar of a path only. A
// form of a named input type takes a constant path, which formField checks
// and a block or a view requires (pathStop). A generic helper,
// templ Field[T any](f ui.Form[T], name string), has no input to check its
// path against: it leaves the path to its callers. Each component's
// summary lists the paths it leaves open: for each parameter that passes a
// form of a type parameter, the parameter that passes the path, or a field
// of it (o.Name), or the constant a call of it passes; through the
// components it calls, of its package and of others, as passwords.go
// follows password inputs. A call that passes a form of a named input type
// passes a constant path (or f.Name with constant parts, or a struct
// literal's field), which must name a field of the input: one that names
// none is an error at the call, as it is on the form's own spread; one the
// generator cannot follow stops the block or the view that makes the call
// (stopFieldPath), and a helper's spread whose path is neither its
// parameter nor a field of one stops the helper's own.

// pathUse is a path of f.Field or f.ErrorFor (method) that a component
// leaves to its callers: form is the index of its parameter that passes
// the form, whose input type is a type parameter; param that of the
// parameter that passes the path, with path the fields selected of it
// (".Name", or ""), or -1 with path a constant.
type pathUse struct {
	method      string
	form, param int
	path        string
}

// helperPaths finds the paths the components of the files of rs, the
// rewriters of one package after their first phase, leave to their
// callers, to a fixed point: the stops of the spreads and calls whose path
// the generator cannot follow (pathStops), the errors of the calls that
// pass a path the form's input lacks, and, in the run's generator, each
// component's summary, by qualified name.
func helperPaths(rs []*rewriter) {
	if len(rs) == 0 {
		return
	}
	open := map[*types.Func][]pathUse{}
	var errs map[*rewriter]map[token.Pos]string
	for changed := true; changed; {
		// The stops and errors of the last pass, which follows the whole
		// summary, stand.
		changed, errs, rs[0].pf.pathStops = false, map[*rewriter]map[token.Pos]string{}, map[*ast.CallExpr]string{}
		for _, r := range rs {
			errs[r] = map[token.Pos]string{}
			for _, fd := range r.funcDecls() {
				fn := r.pkg.Info.Defs[fd.Name].(*types.Func)
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok {
						for _, u := range r.pathsAt(fn, call, open, errs[r]) {
							if !slices.Contains(open[fn], u) {
								open[fn], changed = append(open[fn], u), true
							}
						}
					}
					return true
				})
			}
		}
	}
	for _, r := range rs {
		for _, pos := range slices.Sorted(maps.Keys(errs[r])) {
			r.errorAt(pos, errs[r][pos])
		}
	}
	if g := rs[0].f.gen; g != nil {
		for fn, uses := range open {
			g.helperPaths[rs[0].qualified(funcKey(fn))] = uses
		}
	}
}

// pathsAt returns the paths that call, in the component fn, leaves to fn's
// callers: of a spread of f.Field or f.ErrorFor on a form of a type
// parameter, or of a call of a component that leaves paths open, resolved
// from its arguments. It records the stop of a path it cannot follow, and
// in errs the error of a constant path the form's input lacks.
func (r *rewriter) pathsAt(fn *types.Func, call *ast.CallExpr, open map[*types.Func][]pathUse, errs map[token.Pos]string) []pathUse {
	args, uses := r.openPaths(call, open)
	var out []pathUse
	for _, u := range uses {
		if u.form >= len(args) || u.param >= len(args) {
			r.pf.pathStops[call] = fmt.Sprintf(stopFieldPath, types.ExprString(call))
			continue
		}
		form := args[u.form]
		path, param, at, ok := u.path, -1, ast.Node(call), true
		if u.param >= 0 {
			path, param, at, ok = r.pathSource(fn, args[u.param], u.path)
		}
		input := formInput(r.pkg.Info.TypeOf(form))
		_, generic := types.Unalias(input).(*types.TypeParam)
		switch index := paramIndex(r.pkg.Info, fn, form); {
		case generic && index >= 0 && ok:
			out = append(out, pathUse{u.method, index, param, path})
		case input == nil || holdsTypeParam(input) || !ok || param >= 0:
			r.pf.pathStops[call] = fmt.Sprintf(stopFieldPath, types.ExprString(call))
		default:
			if fault := pathFault(input, path, u.method); fault != "" {
				errs[at.Pos()] = types.ExprString(call) + ": " + fault
			}
		}
	}
	return out
}

// openPaths returns the arguments of call and the paths it leaves open
// through them: a spread of f.Field(path) or f.ErrorFor(path) on a form of
// a type parameter leaves its own, with the form as argument 0 and the
// path as 1; a call of a component those its summary lists, open's for one
// of the package, the run's for one of another package of the module. A
// call that spreads a slice passes no argument by position.
func (r *rewriter) openPaths(call *ast.CallExpr, open map[*types.Func][]pathUse) ([]ast.Expr, []pathUse) {
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && len(call.Args) > 0 {
		if s := r.pkg.Info.Selections[sel]; s != nil && s.Kind() == types.MethodVal && isNamed(s.Recv(), uiPath, "Form") &&
			(sel.Sel.Name == "Field" || sel.Sel.Name == "ErrorFor") {
			if !holdsTypeParam(s.Recv()) {
				return nil, nil // formField checks it
			}
			return []ast.Expr{sel.X, call.Args[0]}, []pathUse{{method: sel.Sel.Name, form: 0, param: 1}}
		}
	}
	callee := funcOf(r.pkg.Info, call)
	args := call.Args
	if call.Ellipsis.IsValid() {
		args = nil
	}
	switch g := r.f.gen; {
	case callee == nil:
		return nil, nil
	case callee.Pkg() == r.pkg.Types:
		return args, open[callee.Origin()]
	case g == nil || callee.Pkg() == nil:
		return nil, nil
	default:
		key := callee.Pkg().Path() + "." + funcKey(callee)
		r.generateFor(callee, call, g.helperPaths[key] == nil)
		return args, g.helperPaths[key]
	}
}

// pathSource returns the path that e, a path in the component fn, passes
// with sel the fields selected of it: a constant, f.Name with constant
// parts, or a struct literal's field of one, with the node that writes it;
// or the index of fn's parameter it is a field of, with the fields
// selected of that, at most maxPathFields (a block or a view writes no
// parameter); false for any other.
func (r *rewriter) pathSource(fn *types.Func, e ast.Expr, sel string) (path string, param int, at ast.Node, ok bool) {
	names := strings.Split(sel, ".")[1:]
	for len(names) > 0 {
		lit := compositeLit(e)
		if lit == nil {
			break
		}
		if e = r.litField(lit, names[0]); e == nil {
			// A field the literal leaves out is "", or a nil pointer,
			// which no path reaches a name through.
			if field, _, _ := types.LookupFieldOrMethod(r.pkg.Info.TypeOf(lit), false, r.pkg.Types, names[0]); field != nil && len(names) > 1 {
				if _, isPtr := field.Type().Underlying().(*types.Pointer); isPtr {
					return "", -1, nil, false
				}
			}
			return "", -1, lit, true
		}
		names = names[1:]
	}
	if len(names) == 0 {
		if path, ok := r.constString(e); ok {
			return path, -1, e, true
		}
		if path, ok := r.namePath(e); ok {
			return path, -1, e, true
		}
	}
	rest := ""
	for _, name := range names {
		rest += "." + name
	}
	for {
		s, isSel := ast.Unparen(e).(*ast.SelectorExpr)
		if !isSel {
			break
		}
		if r.pkg.Info.Selections[s] == nil || r.pkg.Info.Selections[s].Kind() != types.FieldVal {
			return "", -1, nil, false
		}
		rest, e = "."+s.Sel.Name+rest, s.X
	}
	if param = paramIndex(r.pkg.Info, fn, e); param < 0 || strings.Count(rest, ".") > maxPathFields {
		return "", -1, nil, false
	}
	return rest, param, nil, true
}

// maxPathFields bounds the fields of a parameter that a path pathSource
// follows selects: a component that passes a field of a pointer field on
// to itself, @Fields(f, c.Next), makes a path one field longer on each pass
// of a fixed point. Beyond it the generator cannot follow the path.
const maxPathFields = 8

// compositeLit returns the composite literal e is, or that e takes the
// address of, or nil.
func compositeLit(e ast.Expr) *ast.CompositeLit {
	if u, ok := ast.Unparen(e).(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = u.X
	}
	lit, _ := ast.Unparen(e).(*ast.CompositeLit)
	return lit
}

// litField returns the value lit, a struct literal, gives its field name,
// or nil when it gives none.
func (r *rewriter) litField(lit *ast.CompositeLit, name string) ast.Expr {
	st, _ := r.pkg.Info.TypeOf(lit).Underlying().(*types.Struct)
	if st == nil {
		return nil
	}
	for i, elt := range lit.Elts {
		kv, keyed := elt.(*ast.KeyValueExpr)
		switch {
		case keyed && identOf(kv.Key) != nil && identOf(kv.Key).Name == name:
			return kv.Value
		case !keyed && i < st.NumFields() && st.Field(i).Name() == name:
			return elt
		}
	}
	return nil
}

// pathFault returns why path is no field of input that method, Error,
// Field or ErrorFor, takes; "" for one that is. formField and the checks
// of helpers write it.
func pathFault(input types.Type, path, method string) string {
	rows := map[string][]string{}
	if slices.Contains(fieldPaths(input, "", 0, rows), path) {
		return ""
	}
	if head, row, tail, ok := render.SplitFieldPath(path); ok && row >= 0 && slices.Contains(rows[head], tail) {
		return ""
	}
	hint := method + ` takes a field path such as "Email" or "Address.City"`
	if method == "Error" {
		hint = `Error takes "" for the form's own error or a field path such as "Email" or "Address.City"`
	}
	if i := strings.LastIndexByte(path, '.'); i > 0 && slices.Contains(rows[path[:i]], path[i+1:]) {
		hint = "a row's field takes its index, as in " + strconv.Quote(path[:i]+".0."+path[i+1:])
	}
	return typeName(input) + " has no field " + strconv.Quote(path) + ": " + hint
}
