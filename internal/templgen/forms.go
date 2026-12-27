package templgen

import (
	"cmp"
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// Forms: f.Attrs(), f.Error(x), f.Values(v) and f.Field(x) of a ui.Form
// need the render's context, which a template's Go expression does not
// pass. The rewrite turns them into templstackref.FormRef(ctx, f),
// templstackref.FormError(ctx, f, x), templstackref.FormValues(ctx, f, v)
// and templstackref.FormField(ctx, f, x, kind, own, ids...), the ids of
// its options (formhints.go), wherever they stand,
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
	r.fields, r.quiet = map[*ast.CallExpr]fieldSpread{}, map[*ast.CallExpr]bool{}
	var quiet []*ast.CallExpr // ErrorFor beside a role or aria-live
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
				r.quiet[call] = true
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
			field, ok := r.formControl(call, sel, s.Recv(), controls)
			if !ok {
				return true
			}
			r.fields[call] = field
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
		field, isField := r.fields[call]
		params := call.Args
		if isField {
			params = call.Args[:1] // the options follow kind and own
		}
		for _, a := range params {
			args = append(args, r.text(a))
		}
		if isField {
			args = append(args, strconv.Quote(field.kind), cmp.Or(field.own, `""`))
			for _, id := range fieldHints(call) {
				args = append(args, r.text(id))
			}
			r.removeFieldOptions(call)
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
	if len(call.Args) == 0 {
		return true
	}
	field, ok := r.constString(call.Args[0])
	input := formInput(recv)
	if !ok || input == nil || field == "" && method == "Error" {
		return true
	}
	if fault := pathFault(input, field, method); fault != "" {
		r.errorAt(call.Args[0].Pos(), fault)
		return false
	}
	return true
}

// fieldSpread is what f.Field(path) writes on its element el, as
// formControl decided: FormField's kind, and own, the Go source of the
// value of a checkbox or radio ("" for none).
type fieldSpread struct {
	kind, own string
	el        *element
}

// formControls are the elements Field is spread on.
var formControls = []string{"input", "select", "textarea"}

// formControl checks that f.Field(path) is the whole of a spread on a form
// control, once per element, beside none of the attributes it writes, with
// a constant path that names a field; it returns what the element takes,
// FormField's arguments after the path: kind "value" for a text-like
// input, "checked" for a checkbox or radio, "password" for a password
// input, "select" and "textarea" for those elements but where a binding
// gives the value, "" for the others (a file input among them) and for an element
// whose value or checked is written by itself, a binding or a reactive
// attribute, which on an input it refuses inside a condition; own, the
// option's value.
func (r *rewriter) formControl(call *ast.CallExpr, sel *ast.SelectorExpr, recv types.Type, controls map[*element]int) (fieldSpread, bool) {
	what := types.ExprString(sel) + "()"
	el := r.spread(call)
	if el == nil || !slices.Contains(formControls, el.name) {
		r.errorAt(call.Pos(), what+" can only be spread on an <input>, <select> or <textarea>: <input { "+types.ExprString(sel)+`("Name")... }/>`)
		return fieldSpread{}, false
	}
	for _, name := range []string{"name", "aria-invalid", "aria-describedby"} {
		if el.attrs[name] {
			fix := "remove the " + name + " attribute"
			if name == "aria-describedby" {
				fix += ", and name the elements that describe the field with ui.DescribedBy: { " + types.ExprString(sel) + "(" + types.ExprString(call.Args[0]) + `, ui.DescribedBy("hintID"))... }`
			}
			r.errorAt(call.Pos(), "an element with "+what+" takes its "+name+" from it: "+fix)
			return fieldSpread{}, false
		}
	}
	if controls[el]++; controls[el] > 1 {
		r.errorAt(call.Pos(), "an element takes the attributes of one field only")
		return fieldSpread{}, false
	}
	typ, _ := strconv.Unquote(el.values["type"])
	if !r.formField(call, recv, "Field") || !r.checkFieldHints(call, what, el.name == "input" && strings.EqualFold(typ, "hidden")) {
		return fieldSpread{}, false
	}
	if el.name != "input" {
		// A select or textarea shows the text sent through its options and
		// content (boundselect.go), unless a binding gives its value.
		for _, p := range el.spreads {
			if _, binding := r.spreadWrites(p); binding {
				return fieldSpread{el: el}, true
			}
		}
		return fieldSpread{el.name, "", el}, true
	}
	// The type and an option's value decide what Field writes, so they
	// are written once, outside a condition, and not as reactive
	// attributes.
	if el.attrs["type"] && !el.fixed["type"] {
		r.errorAt(call.Pos(), "an <input> with "+what+" needs its type written once, as a constant: not inside a condition")
		return fieldSpread{}, false
	}
	// A binding or a reactive attribute writes the value or checked: Field
	// writes none then, as beside the element's own. Written inside a
	// condition, it may not.
	reactive, bound := map[string]bool{}, map[string]bool{}
	for _, p := range el.spreads {
		names, binding := r.spreadWrites(p)
		written, which := reactive, ""
		if binding {
			written, which = bound, "binding"
		}
		for _, name := range names {
			written[name] = true
			if !binding && (name == "value" || name == "checked") {
				which = "reactive " + name
			}
		}
		if which != "" && slices.Contains(el.conditional, p) {
			r.errorAt(call.Pos(), "an <input> with "+what+" needs its "+which+" written once, outside a condition")
			return fieldSpread{}, false
		}
	}
	typ, err := strconv.Unquote(cmp.Or(el.values["type"], `"text"`))
	if err != nil || reactive["type"] {
		r.errorAt(call.Pos(), "an <input> with "+what+" needs its type written as a constant, such as type=\"email\"")
		return fieldSpread{}, false
	}
	switch typ = strings.ToLower(typ); {
	case typ == "hidden" && (!el.fixed["value"] || el.values["value"] == `""`) && !bound["value"] && !reactive["value"] && isBool(r.fieldType(formInput(recv), call.Args[0])):
		// Without a value written always, or with an empty one, it may
		// send "", which no bool decodes: every submission would fail on
		// a control the visitor cannot see. value?={ … } writes an empty
		// value or none; if/else is not proven to write one.
		r.errorAt(call.Pos(), `a hidden <input> with `+what+` over a bool needs a value written outside a condition: value="true" or value="false", the value the form carries, or for a computed one value={ strconv.FormatBool(x) } (with none, or an empty one, it sends "", which is no bool)`)
		return fieldSpread{}, false
	// A hidden input is no control a visitor fixes: no aria attributes.
	case typ == "hidden" && (el.attrs["value"] || bound["value"] || reactive["value"]):
		return fieldSpread{"name", "", el}, true
	case typ == "hidden":
		return fieldSpread{"hidden", "", el}, true
	// A password is never written back, sensitive or not, nor given back
	// any other way (passwords.go), and a file input always comes back
	// empty.
	case typ == "password":
		return fieldSpread{"password", "", el}, true
	case typ == "file":
		return fieldSpread{el: el}, true
	case typ == "checkbox" || typ == "radio":
		if el.attrs["value"] && !el.fixed["value"] || reactive["value"] {
			r.errorAt(call.Pos(), `an <input type="`+typ+`"> with `+what+" needs its value written once, outside a condition and not as a reactive attribute")
			return fieldSpread{}, false
		}
		if el.attrs["checked"] || bound["checked"] || reactive["checked"] {
			return fieldSpread{el: el}, true
		}
		// A browser sends a checkbox without a value as on.
		return fieldSpread{"checked", cmp.Or(el.values["value"], `"on"`), el}, true
	case el.attrs["value"] || bound["value"] || reactive["value"]:
		return fieldSpread{el: el}, true
	}
	return fieldSpread{"value", "", el}, true
}

// spreadWrites returns the names, in lower case, of the attributes the
// spread at p writes from signals, and whether it is a binding: the
// constant names of Attr and Attrs (a show-password toggle's type), and
// what a binding writes on a control. Field cannot see these values when it
// decides what to write back.
func (r *rewriter) spreadWrites(p position) (names []string, binding bool) {
	call, ok := ast.Unparen(r.spreadExpr(p)).(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	step := 0
	switch fn := rxCall(r.pkg.Info, call); {
	case markers[fn].kind == bindKind:
		return r.bindWrites(fn, call.Args), true
	case fn == "Attr":
		step = len(call.Args)
	case fn == "Attrs":
		step = 2
	}
	for i := 0; step > 0 && i < len(call.Args); i += step {
		if name, ok := r.constString(call.Args[i]); ok {
			names = append(names, strings.ToLower(name))
		}
	}
	return names, false
}

// bindWrites returns what the binding fn(args...) writes on a control, as
// ref.BindRef and its kin do: checked for a bool, value for the others;
// both for BindGroup, and where the type is not known here (a field named
// by a variable).
func (r *rewriter) bindWrites(fn string, args []ast.Expr) []string {
	var t types.Type
	switch {
	case fn == "Bind" && len(args) > 0:
		t = signalValue(r.pkg.Info.TypeOf(args[0]))
	case fn == "BindField" && len(args) > 1:
		t = r.namedField(signalValue(r.pkg.Info.TypeOf(args[0])), args[1])
	case fn == "BindAt" && len(args) > 2:
		if rows := signalValue(r.pkg.Info.TypeOf(args[0])); rows != nil {
			if slice, ok := rows.Underlying().(*types.Slice); ok {
				t = r.namedField(slice.Elem(), args[2])
			}
		}
	}
	switch {
	case t == nil:
		return []string{"value", "checked"}
	case isBool(t):
		return []string{"checked"}
	}
	return []string{"value"}
}

// signalValue returns T of a Signal[T], the one type argument of the named
// type t, or nil.
func signalValue(t types.Type) types.Type {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.TypeArgs().Len() != 1 {
		return nil
	}
	return named.TypeArgs().At(0)
}

// signalInfo returns the properties of the basic type that the value of a
// Signal[T] of type t is, or is based on; 0 for any other.
func signalInfo(t types.Type) types.BasicInfo {
	if v := signalValue(t); v != nil {
		if basic, ok := v.Underlying().(*types.Basic); ok {
			return basic.Info()
		}
	}
	return 0
}

// namedField returns the type of the field of struct type owner that the
// constant arg names, or nil.
func (r *rewriter) namedField(owner types.Type, arg ast.Expr) types.Type {
	name, ok := r.constString(arg)
	if owner == nil || !ok {
		return nil
	}
	st, ok := owner.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	if field := structField(st, name); field != nil {
		return field.Type()
	}
	return nil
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
func (r *rewriter) constString(e ast.Expr) (string, bool) { return constString(r.pkg.Info, e) }

// constString returns the value of e, by info, when it is a constant
// string.
func constString(info *types.Info, e ast.Expr) (string, bool) {
	v := info.Types[e].Value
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
func formInput(t types.Type) types.Type { return signalValue(elemOf(t)) }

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
