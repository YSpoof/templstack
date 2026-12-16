package templgen

import (
	"cmp"
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// Forms: f.Attrs(), f.Error(x), f.Values(v) and f.Field(x) of a ui.Form
// need the render's context, which a template's Go expression does not
// pass. The rewrite turns them into templstackref.FormRef(ctx, f),
// templstackref.FormError(ctx, f, x), templstackref.FormValues(ctx, f, v)
// and templstackref.FormField(ctx, f, x, kind, own), wherever they stand,
// also inside the arguments of a marker, whose text the rewrite copies
// (rewriter.text applies them there). f.Name(r, i, x) and f.ErrorFor(x)
// need none: their constant parts are checked, and they stay.

// formMethods are the methods of ui.Form that the rewrite replaces, with
// their generated form.
var formMethods = map[string]string{
	"Attrs":  "FormRef",
	"Error":  "FormError",
	"Values": "FormValues",
	"Field":  "FormField",
}

// formEdits returns the edits of every form method call of the file, and
// reports misplaced Attrs and constant Error arguments that name no field.
// It sets r.forms, which rewriter.text applies.
func (r *rewriter) formEdits() []edit {
	var calls []*ast.CallExpr
	spreads := map[*element]int{}
	controls := map[*element]int{}
	extra := map[*ast.CallExpr]string{} // the arguments of FormField after the path
	var quiet []*ast.CallExpr           // ErrorFor beside a role or aria-live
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
		switch s.Obj().Name() {
		// Name and ErrorFor need no render context: checked, not rewritten,
		// but for an ErrorFor that leaves aria-live to the element.
		case "Name":
			r.formRowName(call, s.Recv())
			return true
		case "ErrorFor":
			if r.formErrorFor(call, sel, s.Recv()) {
				quiet = append(quiet, call)
			}
			return true
		case "Attrs":
			if !r.formAttrs(call, sel, spreads) {
				return true
			}
		case "Error":
			if !r.formField(call, s.Recv(), "Error") {
				return true
			}
		case "Field":
			args, ok := r.formControl(call, sel, s.Recv(), controls)
			if !ok {
				return true
			}
			extra[call] = args
		}
		if formMethods[s.Obj().Name()] == "" {
			return true
		}
		if r.ctx(call) {
			calls = append(calls, call)
		}
		return true
	})
	// Inner calls come after outer ones in this order: made backward, the
	// text of an outer call holds its inner ones rewritten.
	r.forms = make([]edit, 0, len(calls)+len(quiet))
	for _, call := range slices.Backward(calls) {
		sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		args := []string{"ctx", r.text(sel.X)}
		for _, a := range call.Args {
			args = append(args, r.text(a))
		}
		if more := extra[call]; more != "" {
			args = append(args, more)
		}
		r.forms = append(r.forms, edit{r.offset(call.Pos()), r.offset(call.End()), refAlias + "." + formMethods[sel.Sel.Name] + "(" + strings.Join(args, ", ") + ")"})
	}
	// After the others, which an argument of ErrorFor may hold.
	for _, call := range quiet {
		r.forms = append(r.forms, edit{r.offset(call.Pos()), r.offset(call.End()), `templ.Attributes{"id": ` + r.withForms(r.offset(call.Pos()), r.offset(call.End())) + `["id"]}`})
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

// formField checks a constant argument of the method of f, Error, Field
// or ErrorFor: a field path of the form's input type, a row's field with
// its index, or "" for Error's form-level error.
func (r *rewriter) formField(call *ast.CallExpr, recv types.Type, method string) bool {
	if len(call.Args) != 1 {
		return true
	}
	field, ok := r.constString(call.Args[0])
	input := formInput(recv)
	if !ok || input == nil || field == "" && method == "Error" {
		return true
	}
	rows := map[string][]string{}
	if slices.Contains(fieldPaths(input, "", 0, rows), field) {
		return true
	}
	if head, row, tail, ok := render.SplitFieldPath(field); ok && row >= 0 && slices.Contains(rows[head], tail) {
		return true
	}
	hint := method + ` takes a field path such as "Email" or "Address.City"`
	if method == "Error" {
		hint = `Error takes "" for the form's own error or a field path such as "Email" or "Address.City"`
	}
	if i := strings.LastIndexByte(field, '.'); i > 0 && slices.Contains(rows[field[:i]], field[i+1:]) {
		hint = "a row's field takes its index, as in " + strconv.Quote(field[:i]+".0."+field[i+1:])
	}
	r.errorAt(call.Args[0].Pos(), typeName(input)+" has no field "+strconv.Quote(field)+": "+hint)
	return false
}

// formControls are the elements Field is spread on.
var formControls = []string{"input", "select", "textarea"}

// formControl checks that f.Field(path) is the whole of a spread on a form
// control, once per element, beside none of the attributes it writes, with
// a constant path that names a field; it returns FormField's arguments
// after the path, which tell what the element takes: kind "value" for a
// text-like input, "checked" for a checkbox or radio, "" for the others (a
// password and a file input among them) and for an element whose value or
// checked is written by itself, a binding or a reactive attribute; own, the
// option's value.
func (r *rewriter) formControl(call *ast.CallExpr, sel *ast.SelectorExpr, recv types.Type, controls map[*element]int) (string, bool) {
	what := types.ExprString(sel) + "()"
	el := r.spread(call)
	if el == nil || !slices.Contains(formControls, el.name) {
		r.errorAt(call.Pos(), what+" can only be spread on an <input>, <select> or <textarea>: <input { "+types.ExprString(sel)+`("Name")... }/>`)
		return "", false
	}
	for _, name := range []string{"name", "aria-invalid", "aria-describedby"} {
		if el.attrs[name] {
			r.errorAt(call.Pos(), "an element with "+what+" takes its "+name+" from it: remove the "+name+" attribute")
			return "", false
		}
	}
	if controls[el]++; controls[el] > 1 {
		r.errorAt(call.Pos(), "an element takes the attributes of one field only")
		return "", false
	}
	if !r.formField(call, recv, "Field") {
		return "", false
	}
	if el.name != "input" {
		return `"", ""`, true
	}
	// The type and an option's value decide what Field writes, so they
	// are written once, outside a condition, and not as reactive
	// attributes.
	if el.attrs["type"] && !el.fixed["type"] {
		r.errorAt(call.Pos(), "an <input> with "+what+" needs its type written once, as a constant: not inside a condition")
		return "", false
	}
	reactive := r.reactiveNames(el)
	typ, err := strconv.Unquote(cmp.Or(el.values["type"], `"text"`))
	if err != nil || reactive["type"] {
		r.errorAt(call.Pos(), "an <input> with "+what+" needs its type written as a constant, such as type=\"email\"")
		return "", false
	}
	// A binding or a reactive attribute writes the value or checked: Field
	// writes none then, as beside the element's own.
	bound := r.binds(el)
	switch typ = strings.ToLower(typ); {
	// A hidden input is no control a visitor fixes: no aria attributes.
	case typ == "hidden" && (el.attrs["value"] || bound || reactive["value"]):
		return `"name", ""`, true
	case typ == "hidden":
		return `"hidden", ""`, true
	// A password is never written back, sensitive or not, and a file
	// input always comes back empty.
	case typ == "file" || typ == "password":
		return `"", ""`, true
	case typ == "checkbox" || typ == "radio":
		if el.attrs["value"] && !el.fixed["value"] || reactive["value"] {
			r.errorAt(call.Pos(), `an <input type="`+typ+`"> with `+what+" needs its value written once, outside a condition and not as a reactive attribute")
			return "", false
		}
		if el.attrs["checked"] || bound || reactive["checked"] {
			return `"", ""`, true
		}
		// A browser sends a checkbox without a value as on.
		return `"checked", ` + cmp.Or(el.values["value"], `"on"`), true
	case el.attrs["value"] || bound || reactive["value"]:
		return `"", ""`, true
	}
	return `"value", ""`, true
}

// reactiveNames returns the constant names, in lower case, of the reactive
// attributes spread on el with Attr or Attrs (a show-password toggle's
// type): a value Field cannot see when it decides what to write back.
func (r *rewriter) reactiveNames(el *element) map[string]bool {
	names := map[string]bool{}
	for _, p := range el.spreads {
		call, ok := ast.Unparen(r.spreadExpr(p)).(*ast.CallExpr)
		if !ok {
			continue
		}
		step := 0
		switch rxCall(r.pkg.Info, call) {
		case "Attr":
			step = len(call.Args)
		case "Attrs":
			step = 2
		}
		for i := 0; step > 0 && i < len(call.Args); i += step {
			if name, ok := r.constString(call.Args[i]); ok {
				names[strings.ToLower(name)] = true
			}
		}
	}
	return names
}

// binds reports whether a binding of package rx is spread on el: Bind,
// BindAt and BindField, with or without Lazy or Debounce, and BindGroup,
// which write the control's value or checked.
func (r *rewriter) binds(el *element) bool {
	return slices.ContainsFunc(el.spreads, func(p position) bool {
		return markers[rxCall(r.pkg.Info, r.spreadExpr(p))].kind == bindKind
	})
}

// formErrorFor checks f.ErrorFor(path): a constant path names a field, and
// the element it is spread on has no id of its own. It reports whether the
// element has a role or aria-live of its own, which wins over ErrorFor's
// aria-live: the spread is then the id alone.
func (r *rewriter) formErrorFor(call *ast.CallExpr, sel *ast.SelectorExpr, recv types.Type) (quiet bool) {
	el := r.spread(call)
	if el != nil && el.attrs["id"] {
		r.errorAt(call.Pos(), "an element with "+types.ExprString(sel)+"() takes its id from it: remove the id attribute")
		return false
	}
	return r.formField(call, recv, "ErrorFor") && el != nil && (el.attrs["role"] || el.attrs["aria-live"])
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
