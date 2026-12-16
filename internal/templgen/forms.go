package templgen

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// Forms: f.Attrs(), f.Error(x) and f.Values(v) of a ui.Form need the
// render's context, which a template's Go expression does not pass. The
// rewrite turns them into templstackref.FormRef(ctx, f),
// templstackref.FormError(ctx, f, x) and templstackref.FormValues(ctx, f,
// v), wherever they stand, also inside the arguments of a marker, whose
// text the rewrite copies (rewriter.text applies them there). f.Name(r, i,
// x) needs none: its constant parts are checked, and it stays.

// formMethods are the methods of ui.Form that the rewrite replaces, with
// their generated form.
var formMethods = map[string]string{
	"Attrs":  "FormRef",
	"Error":  "FormError",
	"Values": "FormValues",
}

// formEdits returns the edits of every form method call of the file, and
// reports misplaced Attrs and constant Error arguments that name no field.
// It sets r.forms, which rewriter.text applies.
func (r *rewriter) formEdits() []edit {
	var calls []*ast.CallExpr
	spreads := map[*element]int{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		s := r.pkg.Info.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || !isNamed(s.Recv(), uiPath, "Form") {
			return true
		}
		// Name needs no render context: checked, not rewritten.
		if s.Obj().Name() == "Name" {
			r.formRowName(call, s.Recv())
			return true
		}
		if formMethods[s.Obj().Name()] == "" {
			return true
		}
		switch s.Obj().Name() {
		case "Attrs":
			if !r.formAttrs(call, sel, spreads) {
				return true
			}
		case "Error":
			if !r.formField(call, s.Recv()) {
				return true
			}
		}
		if r.ctx(call) {
			calls = append(calls, call)
		}
		return true
	})
	// Inner calls come after outer ones in this order: made backward, the
	// text of an outer call holds its inner ones rewritten.
	r.forms = make([]edit, len(calls))
	for i, call := range slices.Backward(calls) {
		sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		args := []string{"ctx", r.text(sel.X)}
		for _, a := range call.Args {
			args = append(args, r.text(a))
		}
		r.forms[i] = edit{r.offset(call.Pos()), r.offset(call.End()), refAlias + "." + formMethods[sel.Sel.Name] + "(" + strings.Join(args, ", ") + ")"}
	}
	return outermost(r.forms)
}

// formAttrs checks that f.Attrs() is the whole of a spread on a <form>
// element without method, action or enctype, once per element.
func (r *rewriter) formAttrs(call *ast.CallExpr, sel *ast.SelectorExpr, spreads map[*element]int) bool {
	el := r.spread(call)
	if el == nil || el.name != "form" {
		r.errorAt(call.Pos(), types.ExprString(sel)+"() can only be spread on a <form> element: <form { "+types.ExprString(sel)+"()... }>")
		return false
	}
	for _, name := range []string{"method", "action", "enctype"} {
		if el.attrs[name] {
			r.errorAt(call.Pos(), "a <form> with "+types.ExprString(sel)+"() takes its "+name+" from it: remove the "+name+" attribute")
			return false
		}
	}
	if spreads[el]++; spreads[el] > 1 {
		r.errorAt(call.Pos(), "a <form> takes the attributes of one form only")
		return false
	}
	return true
}

// formField checks a constant argument of f.Error: "" or a field path of
// the form's input type, a row's field with its index.
func (r *rewriter) formField(call *ast.CallExpr, recv types.Type) bool {
	if len(call.Args) != 1 {
		return true
	}
	field, ok := r.constString(call.Args[0])
	input := formInput(recv)
	if !ok || field == "" || input == nil {
		return true
	}
	rows := map[string][]string{}
	if slices.Contains(fieldPaths(input, "", 0, rows), field) {
		return true
	}
	if head, row, tail, ok := render.SplitFieldPath(field); ok && row >= 0 && slices.Contains(rows[head], tail) {
		return true
	}
	hint := `Error takes "" for the form's own error or a field path such as "Email" or "Address.City"`
	if i := strings.LastIndexByte(field, '.'); i > 0 && slices.Contains(rows[field[:i]], field[i+1:]) {
		hint = "a row's field takes its index, as in " + strconv.Quote(field[:i]+".0."+field[i+1:])
	}
	r.errorAt(call.Args[0].Pos(), typeName(input)+" has no field "+strconv.Quote(field)+": "+hint)
	return false
}

// formRowName checks the constant arguments of f.Name(rows, i, field): rows
// a row field of the form's input type, field a field of its row.
func (r *rewriter) formRowName(call *ast.CallExpr, recv types.Type) {
	input := formInput(recv)
	head, ok := r.constString(call.Args[0])
	if input == nil || !ok {
		return
	}
	rows := map[string][]string{}
	fieldPaths(input, "", 0, rows)
	leaves, found := rows[head]
	if !found {
		r.errorAt(call.Args[0].Pos(), typeName(input)+" has no row field "+strconv.Quote(head)+": Name takes the path of a slice of structs, such as \"Items\"")
		return
	}
	if field, ok := r.constString(call.Args[2]); ok && !slices.Contains(leaves, field) {
		r.errorAt(call.Args[2].Pos(), typeName(input)+": the row of "+strconv.Quote(head)+" has no field "+strconv.Quote(field))
	}
}

// constString returns the value of e when it is a constant string.
func (r *rewriter) constString(e ast.Expr) (string, bool) {
	v := r.pkg.Info.Types[e].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

// typeName is the name of t without its package.
func typeName(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return "" })
}

// formInput returns the input type T of ui.Form[T].
func formInput(t types.Type) types.Type {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.TypeArgs().Len() != 1 {
		return nil
	}
	return named.TypeArgs().At(0)
}

// fieldPaths lists the leaf field paths of struct type t, prefixed, as the
// server's field rule names them. A row field (a slice of structs) is no
// leaf: rows gets the names of its row's fields, by its path.
func fieldPaths(t types.Type, prefix string, depth int, rows map[string][]string) []string {
	st, ok := t.Underlying().(*types.Struct)
	if !ok || depth > 8 {
		return nil
	}
	var out []string
	for f := range st.Fields() {
		if storedFile(f.Type()) {
			out = append(out, prefix+f.Name())
			continue
		}
		if _, nested := f.Type().Underlying().(*types.Struct); nested {
			out = append(out, fieldPaths(f.Type(), prefix+f.Name()+".", depth+1, rows)...)
			continue
		}
		if slice, ok := f.Type().Underlying().(*types.Slice); ok {
			if row, ok := slice.Elem().Underlying().(*types.Struct); ok {
				rows[prefix+f.Name()] = []string{}
				for leaf := range row.Fields() {
					rows[prefix+f.Name()] = append(rows[prefix+f.Name()], leaf.Name())
				}
				continue
			}
		}
		out = append(out, prefix+f.Name())
	}
	return out
}

// storedFile reports whether t is ui.StoredFile, the alias of
// render.StoredFile, or a slice of it: a leaf of the field rule, neither a
// struct of fields nor rows.
func storedFile(t types.Type) bool {
	if slice, ok := t.Underlying().(*types.Slice); ok {
		t = slice.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "github.com/yspoof/templstack/internal/render" && obj.Name() == "StoredFile"
}

// withForms returns src[start:end] with the form edits inside it made.
func (r *rewriter) withForms(start, end int) string {
	return string(apply(r.f.src[start:end], r.innerForms(start, end)))
}

// innerForms returns the form edits made so far (formEdits makes inner
// ones first) inside src[start:end], outermost only, relative to start.
func (r *rewriter) innerForms(start, end int) []edit {
	var inner []edit
	for _, e := range r.forms {
		if e.text != "" && e.start >= start && e.end <= end {
			inner = append(inner, edit{e.start - start, e.end - start, e.text})
		}
	}
	return outermost(inner)
}

// outermost returns the edits not inside another of them.
func outermost(edits []edit) []edit {
	return slices.DeleteFunc(slices.Clone(edits), func(e edit) bool {
		return slices.ContainsFunc(edits, func(o edit) bool {
			return o != e && o.start <= e.start && e.end <= o.end
		})
	})
}
