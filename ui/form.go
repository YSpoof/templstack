package ui

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Form is a form whose submissions the server decodes into a T and hands to
// the form's function. A template writes an ordinary <form> with
// { f.Attrs()... } and fields named after T's fields; see NewForm. A Form
// is also an instance of its form: the form itself, or one that At returns.
type Form[T any] struct{ name, key string }

// form is a registered form.
type form struct {
	typ    reflect.Type
	fields map[string]render.FormField
	// sensitive are the paths of its sensitive fields, sorted (Sensitive).
	sensitive []string
	run       func(cx *Cx, in reflect.Value) error
	limit     int64 // the upload limit of a multipart form, else 0
	// timeLimit is the time limit of the answer of a submission in place
	// (TimeLimit), -1 for none, 0 for the default; its marker carries it.
	timeLimit int64
	direct    *DirectUpload
	// hookLimit is the time limit of the answer of each hook of its direct
	// uploads (DirectUpload's HookLimit), as timeLimit holds it.
	hookLimit int64
	// action is the address the form posts to from every page (Action),
	// "" for the page's own.
	action string
	// refreshes returns the shards and resources the form declares
	// (Refreshes).
	refreshes func() declared
	// againWarned is set once the development warning of an Again answered
	// to the runtime was logged.
	againWarned atomic.Bool
	// noPageWarned is set once the warning of an action that names no page
	// was logged (warnNoPage).
	noPageWarned atomic.Bool
	// unshownWarned is set once the notice of a value that travels unseen
	// was logged (warnUnshown).
	unshownWarned atomic.Bool
	// slashWarned is set once the warning of an action beside the tree's
	// final slash was logged (warnSlash).
	slashWarned atomic.Bool
}

// FormRows is the number of rows a row field holds at most: a row's index
// runs from 0 to FormRows-1 in a body, and Name panics for any other. A
// template that renders rows from what the visitor sent, such as a shard's
// argument, clamps them to it.
const FormRows = render.FormRows

// forms is the program-wide table of forms, by name, with the paths of
// the password inputs the generated code registered, by the type of the
// forms' input (registerPasswords); started tells that Assets ran, after
// which no registration changes a form.
var forms struct {
	sync.RWMutex
	byName    map[string]*form
	passwords map[reflect.Type][]string
	// withheld are the input types whose forms' values stay out of the page
	// of a failed submission (withholdValues).
	withheld map[reflect.Type]bool
	started  bool
}

// NewForm creates the form name, whose submissions fn handles. Declare
// forms as package-level variables, so they exist before the first
// request. Names follow the rule of procedure names and are unique among
// forms; a bad name, a nil fn, a second form of a name, or a T outside the
// field rule panics, naming the form.
//
// The field rule: T is a struct whose fields are exported, named in ASCII,
// untagged and not embedded, of type string, int, float64, bool (or a
// named type of one), *bool, *int or *float64 (nil when absent or sent
// empty: a choice that may be not made), a slice of string, int or float64 (a name given
// several times), a *multipart.FileHeader for a file input (nil without a
// file) or a slice of them for one with multiple, a StoredFile or a slice
// of them (below), a slice of structs, or a
// struct of these (named Outer.Inner), at most 8 levels deep. A field's
// name in the form is its Go name.
//
// A slice of structs holds rows, such as the items of an order: a row's
// field is named with the row's index, Items.0.Description (write it with
// Name), from 0 to 999 without leading zeros. A row holds string, int,
// float64 and bool fields, named types of them and pointers to the last
// three only: no struct, slice
// or file; and its names with the index 999 fit 256 bytes. The indexes of
// a submission run from 0 without a gap, else it is a 400, and the slice
// holds one row per index. Give each row a hidden key field, so that every
// row sends a pair.
//
// A form with a file field is a multipart form: Attrs writes its enctype,
// and its body is at most 8 MiB, or what the option UploadLimit says. An
// uploaded file is readable through Open while fn runs and removed once
// the submission is answered.
//
// The option Sensitive names fields that are never given back, such as a
// password; a field written as a password input (<input type="password">
// with Field) is never given back without it, in every form of the same
// input type T: a field one form writes as a password input is never given
// back by another form of T either. The option Refreshes declares the shards and resources whose
// new content the answer of a submission in place that stays (cx.Stay) may
// carry. The option Action makes the form post to one address from every
// page.
//
// A field of type StoredFile, or []StoredFile for an input with multiple,
// is filled by uploads that go straight from the browser to storage: its
// form needs the option Direct, and the page needs JavaScript to upload.
// Its Ref is a value Begin returned whose Complete returned nil; the
// framework vouches for it. Name, Type and Size are the browser's claim.
//
// fn returns nil for success: the visitor is redirected to where
// cx.Redirect says, or else to the page again. It returns errors made by
// Invalid, alone or joined with errors.Join, for a failure that the page
// shows next to the fields, and Again to show the form again with another
// input. Any other error, or a panic, is a 500, logged.
// The input arrives from the browser and is user input: fn validates it
// and checks that the visitor may do what it asks, as a procedure does.
func NewForm[T any](name string, fn func(cx *Cx, in T) error, opts ...FormOption) Form[T] {
	namedFunc("form", name, fn)
	typ := reflect.TypeFor[T]()
	fields, err := render.FormFields(typ)
	if err != nil {
		panic(fmt.Sprintf("ui: form %q: %v", name, err))
	}
	limit, direct, refreshes := formOptions(name, fields, opts)
	timeLimit := limitMillis("form", name, limitsAmong(opts))
	hookLimit := direct.hookMillis(name)
	action := actionOf(name, opts)
	f := &form{typ: typ, fields: fields, sensitive: render.SensitiveFields(fields), limit: limit, timeLimit: timeLimit, direct: direct, hookLimit: hookLimit, action: action, refreshes: refreshes, run: func(cx *Cx, in reflect.Value) error {
		return fn(cx, in.Interface().(T))
	}}
	registerForm(name, f)
	// Guarded as a procedure is: by the chain of the package whose code
	// created it (middleware.go).
	attribute(formEndpoint.key, name)
	return Form[T]{name: name}
}

// registerForm records f under name, and panics for a name used twice.
func registerForm(name string, f *form) {
	forms.Lock()
	defer forms.Unlock()
	if _, ok := forms.byName[name]; ok {
		panic(fmt.Sprintf("ui: form %q is created twice; form names are unique in a program", name))
	}
	if forms.byName == nil {
		forms.byName = map[string]*form{}
	}
	forms.byName[name] = f
	f.markPasswords(name, forms.passwords[f.typ])
}

// registerPasswords records, by the type of a form's input, the paths of
// the fields that generated code writes as password inputs, and marks them
// sensitive in every form of that input, created or yet to be: a password
// input's field is never given back, ui.Sensitive or not. A key of byType
// is a nil pointer to the input type, (*T)(nil): the type itself, never
// its name, which a type declared inside a function shares. Generated
// code calls it from init as gen.RegisterPasswords; a call once Assets
// ran panics: it would change the fields of forms that requests read
// without a lock.
func registerPasswords(byType map[any][]string) {
	forms.Lock()
	defer forms.Unlock()
	if forms.started {
		panic("ui: gen.RegisterPasswords after ui.Assets: the generated code registers the password inputs from init, before the program serves")
	}
	if forms.passwords == nil {
		forms.passwords = map[reflect.Type][]string{}
	}
	types := map[reflect.Type][]string{}
	for key, paths := range byType {
		t := reflect.TypeOf(key)
		if t == nil || t.Kind() != reflect.Pointer {
			panic(fmt.Sprintf("ui: gen.RegisterPasswords: the key %v is no nil pointer to a form's input type", key))
		}
		types[t.Elem()] = paths
		forms.passwords[t.Elem()] = append(forms.passwords[t.Elem()], paths...)
	}
	for name, f := range forms.byName {
		f.markPasswords(name, types[f.typ])
	}
}

// withholdValues keeps what a failed submission sent out of the table of its
// page (render.FormWithheld) for every form of the input types, created or
// yet to be, each given as a nil pointer to it: a template writes in one an
// input that may be a password's and whose name the generator could not
// read. Generated code calls it from init as gen.WithholdValues; a call once
// Assets ran panics, as registerPasswords does.
func withholdValues(types ...any) {
	forms.Lock()
	defer forms.Unlock()
	if forms.started {
		panic("ui: gen.WithholdValues after ui.Assets: the generated code calls it from init, before the program serves")
	}
	if forms.withheld == nil {
		forms.withheld = map[reflect.Type]bool{}
	}
	for _, key := range types {
		t := reflect.TypeOf(key)
		if t == nil || t.Kind() != reflect.Pointer {
			panic(fmt.Sprintf("ui: gen.WithholdValues: %v is no nil pointer to a form's input type", key))
		}
		forms.withheld[t.Elem()] = true
	}
}

// formWithheld is render.FormWithheld.
func formWithheld(name string) bool {
	forms.RLock()
	defer forms.RUnlock()
	f := forms.byName[name]
	return f != nil && forms.withheld[f.typ]
}

// startForms ends the registrations of the generated code (registerPasswords,
// withholdValues): Assets calls it.
func startForms() {
	forms.Lock()
	defer forms.Unlock()
	forms.started = true
}

// markPasswords marks the fields paths of f, the form name, sensitive
// (render.SetPassword), and panics, naming the form, for a path its input
// lacks: the generated code is older than the input type.
func (f *form) markPasswords(name string, paths []string) {
	if len(paths) == 0 {
		return
	}
	for _, path := range paths {
		if err := render.SetPassword(f.fields, path); err != nil {
			panic(fmt.Sprintf("ui: form %q: the generated code writes a password input for %v: generate again (templstack generate ./...)", name, err))
		}
	}
	f.sensitive = render.SensitiveFields(f.fields)
}

// formPlaced returns an error when the request of ctx did not run every
// middleware of the chain of the form name, as the start of its own chain:
// a form is submitted, and rendered, only on a page behind the middleware
// of the package that created it, as a shard is placed (checkPlacementOf).
func formPlaced(ctx context.Context, name string) error {
	return checkPlacementOf(ctx, formEndpoint, name, "place it")
}

// lookupForm returns the form name, or nil.
func lookupForm(name string) *form {
	forms.RLock()
	defer forms.RUnlock()
	return forms.byName[name]
}

// Sensitive names fields of the form's input that are never given back,
// such as a password: after a failed submission Values gives them zeroed
// (an Again's input too), Field writes no value for them, and their
// controls show what their author wrote, as the server's 422 page shows
// them, after a 422 in place and after a stay that keeps the values; one
// bound to a signal is emptied, and its signal follows. A path that is no
// field of the input (a row's field included), a file field, a path given
// twice, or no path panics at start,
// naming the form. A field written as a password input needs no Sensitive:
// it is sensitive in every form of its input type (NewForm).
func Sensitive(paths ...string) FormOption {
	return formSetting{sensitive: append([]string{}, paths...)}
}

func init() {
	render.FormSpec = func(name string) (map[string]render.FormField, []string) {
		if f := lookupForm(name); f != nil {
			return f.fields, f.sensitive
		}
		return nil, nil
	}
	render.FormPlaced = formPlaced
	render.FormWithheld = formWithheld
	link.RegisterPasswords = registerPasswords
	link.WithholdValues = withholdValues
	render.FormOf = func(c any) (string, string, bool) {
		f, ok := c.(formCapture)
		if !ok {
			return "", "", false
		}
		return f.formName(), f.formKey(), true
	}
}

// formCapture is implemented by every form value, whatever its type
// parameter.
type formCapture interface {
	formName() string
	formKey() string
}

func (f Form[T]) formName() string { return f.name }
func (f Form[T]) formKey() string  { return f.key }

// At returns the instance of f with key, such as a row's id, for a form
// placed several times on a page: each instance has its own errors, values
// and pending state, and everything f offers works on it, written
// {{ rf := f.At(row.ID) }} in a template. f itself is the instance without
// a key. key is 1 to 128 bytes of UTF-8 without control characters; At
// panics, naming the form, for a key outside that rule and on an instance
// that already has a key. The key travels in the page and back with a
// submission, so the visitor controls it there (Cx.FormKey). A key that
// comes from the visitor (a path parameter, a shard argument) is checked
// before At: look the row up and use the key of the row found; At panics on
// a key outside the rule.
func (f Form[T]) At(key string) Form[T] {
	if f.key != "" {
		panic(fmt.Sprintf("ui: form %q: At on the instance %q, which has a key already", f.name, f.key))
	}
	if !render.ValidFormKey(key) {
		panic(fmt.Sprintf("ui: form %q: At: the key %.40q is not 1 to %d bytes of UTF-8 without control characters", f.name, key, render.FormKeyBytes))
	}
	return Form[T]{name: f.name, key: key}
}

// FormKey returns the key of the instance (Form.At) whose submission the
// form's function handles, "" for the form itself and outside a form's
// function. The visitor sends it: check it as any input, such as that the
// row it names is one they may change.
func (cx *Cx) FormKey() string {
	if !cx.form {
		return ""
	}
	return cx.request.URL.Query().Get(formKeyQuery)
}

// Attrs returns the attributes of the form's <form> element: method="post",
// the action, the page's own URL with _form set, and the marker by which
// the browser runtime submits the form in place. Write it as
// { f.Attrs()... } directly on a <form>; templstack generate rewrites it to
// ref.FormRef(ctx, f), which Go code outside a template calls itself. Not
// rewritten, it panics.
func (f Form[T]) Attrs() templ.Attributes { panic(unrewritten(f.name, "Attrs", "ref.FormRef(ctx, f)")) }

// Error returns the message of the field (a field path such as
// "Address.City", a row's field such as "Items.1.Price" or
// f.Name("Items", i, "Price"), or "" for the form-level error) of the
// submission the
// page shows, or "". In an expression of the browser it follows the
// form's errors after each submission in place. templstack generate
// rewrites it in a template to ref.FormError(ctx, f, field), which Go code
// outside a template calls itself. Not rewritten, it panics.
func (f Form[T]) Error(field string) string {
	panic(unrewritten(f.name, "Error", "ref.FormError(ctx, f, field)"))
}

// Values returns the input of the failed submission of f that the page
// shows, else initial: write a field's value from it, so the visitor's
// input comes back after a failure. Its sensitive fields (Sensitive) are
// zero after a failure: name a password there. It runs
// on the server only. templstack generate rewrites it in a template to
// ref.FormValues(ctx, f, initial), which Go code outside a template calls
// itself. Not rewritten, it panics.
func (f Form[T]) Values(initial T) T {
	panic(unrewritten(f.name, "Values", "ref.FormValues(ctx, f, initial)"))
}

// Field returns the attributes of the <input>, <select> or <textarea> of
// the field path, written { f.Field("Name")... } on the element: its name;
// after a failed submission of f the value it gives back (value on a
// text-like input, checked on a checkbox or radio whose own value matches,
// selected on the option of a select that holds the text sent, unless its
// options write their own, the text sent as an empty textarea's content;
// none for a sensitive field, or when the element has its own value or
// checked); and, while the field has an error,
// aria-invalid="true" and aria-describedby naming the element of ErrorFor.
// With DescribedBy, aria-describedby names its ids always, the error's
// after them while one shows. In the browser both follow the form's errors
// in place. templstack generate rewrites it in a template to
// ref.FormField(ctx, f, path, kind, own, hints...), with what the element
// tells and the ids of DescribedBy. Not rewritten, it panics.
func (f Form[T]) Field(path string, options ...FieldOption) templ.Attributes {
	panic(unrewritten(f.name, "Field", "ref.FormField(ctx, f, path, kind, own, hints...)"))
}

// FieldOption is an option of Form.Field: DescribedBy. It holds nothing:
// templstack generate reads the option where the template writes it.
type FieldOption struct{}

// DescribedBy names the elements that describe a field, such as a hint
// shown always, by their ids: Field writes them first in aria-describedby,
// the error's id last while one shows:
//
//	<input type="password" { f.Field("Password", ui.DescribedBy("newPwHint"))... }/>
//	<p id="newPwHint">At least 12 characters.</p>
//	<p { f.ErrorFor("Password")... }>{ f.Error("Password") }</p>
//
// Each id is a non-empty text without whitespace: templstack generate
// refuses a constant one that is not, the render panics for another.
// Write it inside the call of Field, where templstack generate reads it; a
// hidden input takes none.
func DescribedBy(ids ...string) FieldOption { return FieldOption{} }

// ErrorFor returns the attributes of the element that shows the error of
// the field path, written { f.ErrorFor("Name")... } on it: the id that
// Field's aria-describedby names, the same in every render and unique to
// the form, the instance and the path, and aria-live="polite", so that an
// error shown in place is announced; templstack generate leaves the latter
// out on an element with a role or aria-live of its own. It panics, naming
// the form, for a path that is no field of the input; templstack generate
// checks a constant one.
func (f Form[T]) ErrorFor(path string) templ.Attributes {
	if !render.KnownField(f.name, path) {
		panic(fmt.Sprintf("ui: form %q: ErrorFor: %q is no field of the input", f.name, path))
	}
	return templ.Attributes{"id": render.FormErrorID(f.name, f.key, path), "aria-live": "polite"}
}

// Pending reports whether a submission in place is under way. The browser
// gives it its meaning; on the server it is always false.
func (f Form[T]) Pending() bool { return false }

// Failed returns the reason the last submission in place failed (status
// 500, network, timeout, visitor changed for a page of another visitor than
// the one signed in), or "". The browser gives it its meaning; on the
// server it is always empty.
func (f Form[T]) Failed() string { return "" }

// Reset, as a statement of an event handler, clears the page's errors of f
// and its Failed(), such as when a dialog that holds the form opens again.
// The values of the controls stay, and a submission under way goes on: its
// answer sets the state as usual. The browser gives it its meaning; on the
// server it does nothing.
func (f Form[T]) Reset() {}

func unrewritten(name, method, form string) string {
	return fmt.Sprintf("ui: form %s: %s is rewritten by templstack generate in a template; generate again, or call %s in Go code", name, method, form)
}

// Invalid returns the error of a field the form's function refuses: field
// is a field path of the form's input ("Email", "Address.City", a row's
// field with its index "Items.1.Quantity") or "" for the form-level error,
// message what the page shows. Return several joined with errors.Join; the
// first message of a field wins. A field that is no field path of the
// input, such as a row field ("Items"), a row ("Items.1") or a row's field
// without its index ("Items.Quantity"), is a 500, logged; so is a message
// that is not valid UTF-8 (ValidText).
func Invalid(field, message string) error {
	return &invalidError{field: field, message: message}
}

type invalidError struct{ field, message string }

func (e *invalidError) Error() string {
	if e.field == "" {
		return e.message
	}
	return e.field + " " + e.message
}

// Again returns the error by which the form's function shows the form
// again, with the input in: a failure, answered as the failures of Invalid
// are (422), with the errors of Invalid joined to it and none without. A
// page without JavaScript adds or removes a row this way: the button
// "Add" posts, the function appends a row to in and returns Again(in). The
// page renders with f.Values giving in, its file fields cleared. Of several,
// the first wins; one whose input is of another type than the form's, or
// holds text that is not valid UTF-8 (ValidText), is a 500, logged. A redirect (cx.Redirect) wins over it. Answered to the
// runtime alone, it is a 422 without errors, logged as a warning the first
// time for each form: give such buttons formmethod="post", or handle them
// in place.
func Again[T any](in T) error { return &againError{in: in} }

type againError struct{ in any }

func (e *againError) Error() string { return "the form is shown again" }

// fieldErrors returns the messages of err by field when err is made only of
// Invalid and Again errors, joined or not, and the input of the first
// Again, invalid without one; ok is false for anything else, an Invalid
// naming no field of f, or an Again of another type than f's input.
func fieldErrors(err error, f *form) (errs map[string]string, again reflect.Value, ok bool) {
	out := map[string]string{}
	var walk func(err error) bool
	walk = func(err error) bool {
		if inv, ok := err.(*invalidError); ok {
			if _, _, known := render.LookupField(f.fields, inv.field); !known && inv.field != "" {
				return false
			}
			if _, set := out[inv.field]; !set {
				out[inv.field] = inv.message
			}
			return true
		}
		if ag, ok := err.(*againError); ok {
			v := reflect.ValueOf(ag.in)
			if !v.IsValid() || v.Type() != f.typ {
				return false
			}
			if !again.IsValid() {
				again = v
			}
			return true
		}
		joined, ok := err.(interface{ Unwrap() []error })
		if !ok {
			return false
		}
		for _, e := range joined.Unwrap() {
			if e != nil && !walk(e) {
				return false
			}
		}
		return true
	}
	if !walk(err) {
		return nil, reflect.Value{}, false
	}
	return out, again, true
}

// Name returns the name of field of row i of the row field rows of the
// form's input, such as Name("Items", 2, "Price"), "Items.2.Price": the
// name of the row's control and the key of its error (Error). In an
// expression of the browser it gives the same text. It panics, naming the
// form, for an index outside 0 to 999 or a path that is no row's field;
// templstack generate checks constant rows and field.
func (f Form[T]) Name(rows string, i int, field string) string {
	if i < 0 || i >= render.FormRows {
		panic(fmt.Sprintf("ui: form %q: Name: row %d is outside 0 to %d", f.name, i, render.FormRows-1))
	}
	path := rows + "." + strconv.Itoa(i) + "." + field
	if !render.KnownField(f.name, path) {
		panic(fmt.Sprintf("ui: form %q: Name: %q is no row's field of the input", f.name, path))
	}
	return path
}
