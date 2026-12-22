package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/transpile"
)

// Forms in blocks and views (design-universal-forms 1.2): the spreads
// { f.Attrs()... }, { f.Field(path)... } and { f.ErrorFor(path)... } are
// written by the builder's form methods (browser/formRender.js) from the
// form, a capture of type F: b.formAttrs(f), b.formField(f, PATH, KIND,
// OWN, IDS...), IDS the ids of ui.DescribedBy (formhints.go), and
// b.errorFor(f, PATH, QUIET). KIND is what the server's FormField
// writes for the element (formControl), as the browser writes it: a field
// whose text the server never gives back, a slice, takes kind ""
// (or "name" for a hidden input, "password" for a password input), which
// writes the same attributes. The
// path of Field and of ErrorFor is one the generator checked against the
// form's input, a constant or f.Name with constant rows and field: the
// server refuses a path the input lacks, which the browser cannot tell
// (pathStop). A checkbox or radio is checked on a page that shows a failed submission
// when the texts sent hold its value; after ui.Again the server decodes the
// value by the field's type, the browser compares it with the texts of the
// input: the two agree only for a value written as the field's type writes
// it, so any other stops. f.Error, f.Values, f.At and f.Pending are
// expressions (internal/transpile).

// The stops of a form's spreads.
const (
	stopFormValue  = "spreads the attributes of %s, which is no variable: bind the form first, {{ rf := f.At(key) }}, or pass it as a parameter"
	stopFieldPath  = "spreads %s with a path the generator cannot follow: write a constant path, or f.Name with constant parts"
	stopFieldOwn   = "spreads %s on a checkbox or radio whose value %s its field reads as %s: write value=%s, as a failed submission writes it back"
	stopFieldType  = "spreads %s on a checkbox or radio whose value, of type %s, its field of type %s may read in another form: write a value of the field's type"
	stopFieldFloat = "spreads %s on a checkbox or radio of a field of type %s, whose values a failed submission writes back in a form the browser does not compare: use a string or an int field"
)

// formSpread writes call, a spread of f.Attrs(), f.Field(path) or
// f.ErrorFor(path), sel its method of the form of type recv, at at.
func (bb *blockBuilder) formSpread(call *ast.CallExpr, sel *ast.SelectorExpr, recv types.Type, at parser.Position) {
	form := bb.formValue(sel.X, at)
	switch sel.Sel.Name {
	case "Attrs":
		bb.allow("form")
		bb.write("b.formAttrs(" + form + ")")
	case "Field":
		if stop := bb.r.pf.passwordStops[call]; stop != "" {
			bb.fail(at, stop) // passwords.go
		}
		bb.pathStop(call, recv, at)
		path, _ := bb.js(call.Args[0], true)
		kind, own := bb.fieldKind(call, recv, at)
		args := []string{form, path, transpile.Quote(kind), own}
		for _, id := range fieldHints(call) { // formhints.go
			js, _ := bb.js(id, true)
			args = append(args, js)
		}
		bb.allow("form")
		bb.write("b.formField(" + strings.Join(args, ", ") + ")")
		if k := bb.r.fields[call].kind; k == "select" || k == "textarea" || k == "checked" {
			// What the options, the content and a radio's initial show
			// (boundselect.go): the text sent, whatever the field's type.
			bb.line("b.formBound(" + form + ", " + path + ");")
		}
	case "ErrorFor":
		bb.pathStop(call, recv, at)
		path, _ := bb.js(call.Args[0], true)
		bb.allow("form")
		bb.write("b.errorFor(" + form + ", " + path + ", " + strconv.FormatBool(bb.r.quiet[call]) + ")")
	default:
		bb.fail(at, stopFormSpread)
	}
}

// pathStop stops the builder when the path of call, f.Field(path) or
// f.ErrorFor(path) of the form of type recv, is none the generator checked
// against the form's input (fieldType): the server refuses a path its input
// lacks, and the browser, which knows the grammar of a path only, would
// render it. A form whose type holds a type parameter has no input here:
// its helper leaves the path to its callers, which check it, or stops
// (helperpaths.go).
func (bb *blockBuilder) pathStop(call *ast.CallExpr, recv types.Type, at parser.Position) {
	switch {
	case holdsTypeParam(recv):
		if stop := bb.r.pf.pathStops[call]; stop != "" {
			bb.fail(at, stop)
		}
	case bb.r.fieldType(formInput(recv), call.Args[0]) == nil:
		bb.fail(at, fmt.Sprintf(stopFieldPath, types.ExprString(call)))
	}
}

// formValue returns the JavaScript of the form x, a variable: a local of
// the builder, or its capture.
func (bb *blockBuilder) formValue(x ast.Expr, at parser.Position) string {
	id := identOf(x)
	v, _ := bb.r.pkg.Info.Uses[id].(*types.Var)
	if v == nil {
		bb.fail(at, fmt.Sprintf(stopFormValue, types.ExprString(x)))
		return "undefined"
	}
	return bb.captureVar(v, id)
}

// fieldKind returns the kind of f.Field(path), call, of the form of type
// recv, as the browser writes it, and the JavaScript of the text of its
// own value.
func (bb *blockBuilder) fieldKind(call *ast.CallExpr, recv types.Type, at parser.Position) (kind, own string) {
	field := bb.r.fields[call]
	if field.kind == "" || field.kind == "name" || field.kind == "password" {
		return field.kind, `""`
	}
	what := types.ExprString(call)
	if (field.kind == "select" || field.kind == "textarea") && holdsTypeParam(recv) {
		return field.kind, `""` // writes what "" writes; the text sent is taken as the field's
	}
	if stop := bb.genericFieldStop(what, recv); stop != "" {
		bb.fail(at, stop) // genericforms.go
		return "", `""`
	}
	t := bb.r.fieldType(formInput(recv), call.Args[0])
	if t == nil {
		bb.fail(at, fmt.Sprintf(stopFieldPath, what))
		return "", `""`
	}
	slice, isSlice := t.Underlying().(*types.Slice)
	if field.kind != "checked" {
		// FieldText gives no text for a slice.
		switch {
		case !isSlice:
			return field.kind, `""`
		case field.kind == "hidden":
			return "name", `""`
		}
		return "", `""`
	}
	if isSlice {
		t = slice.Elem()
	}
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem() // a choice that may be not made: compared as its element
	}
	return "checked", bb.ownText(field, t, what, at)
}

// ownText returns the JavaScript of the text of the value of the checkbox
// or radio of field, a field of type t (of its elements for a slice), what
// the spread: a constant written as t writes it, or an expression whose
// text is so.
func (bb *blockBuilder) ownText(field fieldSpread, t types.Type, what string, at parser.Position) string {
	basic, _ := t.Underlying().(*types.Basic)
	if basic == nil || basic.Info()&(types.IsString|types.IsInteger|types.IsBoolean) == 0 {
		bb.fail(at, fmt.Sprintf(stopFieldFloat, what, types.TypeString(t, bb.r.qualifier)))
		return `""`
	}
	if e, ok := field.el.exprs["value"]; ok {
		expr := bb.expr(e)
		value, _ := bb.js(expr, true)
		text := bb.text(e, expr, value)
		own, _ := bb.r.pkg.Info.TypeOf(expr).Underlying().(*types.Basic)
		if basic.Info()&types.IsString == 0 && (own == nil || own.Info()&basic.Info()&(types.IsInteger|types.IsBoolean) == 0) {
			bb.fail(at, fmt.Sprintf(stopFieldType, what, types.TypeString(bb.r.pkg.Info.TypeOf(expr), bb.r.qualifier), types.TypeString(t, bb.r.qualifier)))
		}
		return text
	}
	own, _ := strconv.Unquote(field.own)
	if canonical, decodes := ownCanonical(own, basic); decodes && canonical != own {
		bb.fail(at, fmt.Sprintf(stopFieldOwn, what, strconv.Quote(own), canonical, strconv.Quote(canonical)))
	}
	return transpile.Quote(own)
}

// ownCanonical returns the text of the value own decodes to by the field
// rule of a field of type basic (render's setScalar), as Format writes it,
// and whether it decodes. A number's text is read generously: a value that
// may decode stops rather than differ.
func ownCanonical(own string, basic *types.Basic) (string, bool) {
	switch {
	case basic.Info()&types.IsString != 0:
		return render.ValidUTF8(own), true
	case basic.Info()&types.IsBoolean != 0:
		switch own {
		case "on", "true":
			return "true", true
		case "false":
			return "false", true
		}
		return "", false
	}
	text := strings.Trim(own, " \t\n\f\r")
	if text == "" {
		return "0", true
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return "", false
	}
	return strconv.FormatInt(n, 10), true
}

// fieldType returns the type of the field that arg, the path of a form's
// Field, names in input: a constant path, or f.Name(rows, i, field) with
// constant rows and field; nil for any other.
func (r *rewriter) fieldType(input types.Type, arg ast.Expr) types.Type {
	if path, ok := r.constString(arg); ok {
		return pathType(input, strings.Split(path, "."))
	}
	if path, ok := r.namePath(arg); ok {
		return pathType(input, strings.Split(path, "."))
	}
	return nil
}

// namePath returns the path that arg names when it is f.Name(rows, i,
// field) with constant rows and field: the row's field with the index 0.
func (r *rewriter) namePath(arg ast.Expr) (string, bool) {
	call, ok := ast.Unparen(arg).(*ast.CallExpr)
	if !ok || len(call.Args) != 3 {
		return "", false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	if s := r.pkg.Info.Selections[sel]; s == nil || s.Obj().Name() != "Name" || !isNamed(s.Recv(), uiPath, "Form") {
		return "", false
	}
	rows, ok := r.constString(call.Args[0])
	leaf, ok2 := r.constString(call.Args[2])
	return rows + ".0." + leaf, ok && ok2
}

// pathType returns the type of the field of t that parts name, a row by
// its index; nil when they name none.
func pathType(t types.Type, parts []string) types.Type {
	for _, part := range parts {
		if t == nil {
			return nil
		}
		if slice, ok := t.Underlying().(*types.Slice); ok {
			if _, err := strconv.Atoi(part); err != nil {
				return nil
			}
			t = slice.Elem()
			continue
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			return nil
		}
		f := structField(st, part)
		if f == nil {
			return nil
		}
		t = f.Type()
	}
	return t
}

// useForms returns the Go statements that note, before a block's
// BlockOpen, the descriptor of each form among its captures, when the
// block, or a component it calls, writes a form's attributes: a render of
// the block in the browser writes them from it (render.Context.UseForm).
func (r *rewriter) useForms(bb *blockBuilder) string {
	if !bb.writesForm() {
		return ""
	}
	var b strings.Builder
	for _, c := range bb.captures {
		if c.typ == "F" {
			b.WriteString(r.form("UseForm", "", "ctx", c.expr) + "\n")
		}
	}
	return b.String()
}

// readsDescriptor reports whether the JavaScript source reads a form's
// descriptor: it writes the form's attributes, or opens a form's multiple
// select.
func readsDescriptor(source string) bool {
	return strings.Contains(source, "b.formAttrs(") || strings.Contains(source, "b.openMultiple(")
}

// writesForm reports whether the builder's function, or the form of a
// component it calls, writes a form's attributes or opens a form's
// multiple select, which reads the form's descriptor (its sensitive
// fields).
func (bb *blockBuilder) writesForm() bool {
	var writes func(f *componentForm) bool
	writes = func(f *componentForm) bool {
		if f == nil {
			return false
		}
		if readsDescriptor(f.source) {
			return true
		}
		for _, d := range f.deps {
			if writes(d) {
				return true
			}
		}
		return false
	}
	if readsDescriptor(bb.out.String()) {
		return true
	}
	for name := range bb.called {
		if writes(bb.r.copied[name]) {
			return true
		}
	}
	return false
}
