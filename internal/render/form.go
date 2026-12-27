package render

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Forms in renders: the outcome of a failed submission, which the page
// rendered again for it shows, and the capture of a form in a payload.

// FormOf reports whether c is a form instance, and its name and key, ""
// for the form itself (ui.Form.At). Package ui sets it.
var FormOf = func(c any) (name, key string, ok bool) { return "", "", false }

// FormKeyBytes is the longest key of a form instance, in bytes.
const FormKeyBytes = 128

// ValidFormKey reports whether key can be the key of a form instance: 1 to
// FormKeyBytes bytes of valid UTF-8 without control characters.
func ValidFormKey(key string) bool {
	return key != "" && len(key) <= FormKeyBytes && utf8.ValidString(key) && !strings.ContainsFunc(key, unicode.IsControl)
}

// FormUpload returns the upload limit of the form name, and whether it is
// a multipart form: its input has a file field. Package ui sets it.
var FormUpload = func(name string) (limit int64, multipart bool) { return 0, false }

// FormDirect returns the paths of the stored file fields of the form name,
// sorted, when it uploads them straight to storage (ui.Direct), else nil.
// Package ui sets it.
var FormDirect = func(name string) []string { return nil }

// FormTimeLimit returns the time limit of the answer of a submission of
// the form name (ui.TimeLimit) in whole milliseconds, -1 for none, 0 for
// the browser's default, which travels as nothing. Package ui sets it.
var FormTimeLimit = func(name string) int64 { return 0 }

// FormHookLimit returns the time limit of the answer of each begin, sign
// and complete of the direct uploads of the form name (ui.DirectUpload's
// HookLimit) in whole milliseconds, -1 for none, 0 for the browser's
// default, which travels as nothing. Package ui sets it.
var FormHookLimit = func(name string) int64 { return 0 }

// FormFixedAction returns the action the form name declares (ui.Action), ""
// for none. Package ui sets it.
var FormFixedAction = func(name string) string { return "" }

// FormRefreshes returns the names of the shards and of the resources the
// form name declares with ui.Refreshes, nil for none. Package ui sets it.
var FormRefreshes = func(name string) (shards, resources []string) { return nil, nil }

// FormWithheld reports whether a template writes, in the form name, an input
// that may be a password's and whose name the generator could not read: the
// page of a failed submission then carries none of its values (member o).
// Package ui sets it.
var FormWithheld = func(name string) bool { return false }

// FormPlaced returns an error when the form name may not stand in the
// render of ctx: its package's middleware did not run for the request.
// Package ui sets it.
var FormPlaced = func(ctx context.Context, name string) error { return nil }

// FormSpec returns the fields of the form name (FormFields) and the paths
// of its sensitive fields (ui.Sensitive), sorted, nil for none; both nil
// for no form. Package ui sets it.
var FormSpec = func(name string) (fields map[string]FormField, sensitive []string) { return nil, nil }

// KnownField reports whether path names a leaf field of the form name, a
// row's field with its index included (LookupField): the check of
// ui.Form.Field, ErrorFor and Name.
func KnownField(name, path string) bool {
	fields, _ := FormSpec(name)
	_, _, ok := LookupField(fields, path)
	return ok
}

// FormOutcome is a failed submission of the instance Key of the form Name
// ("" for the form itself): the input the page shows (Shown) and its
// errors by field path, "" for the form-level error.
type FormOutcome struct {
	Name, Key string
	Input     reflect.Value
	Errors    map[string]string
	// Texts are the values sent by name (FormValues.Texts), nil when
	// ui.Again replaced the input.
	Texts map[string][]string
	// Sent are the paths the submission sent (the names of
	// FormValues.Texts), kept when ui.Again replaced the input: a field
	// sent shows its value then, the zero value too.
	Sent map[string]bool
	// passwords are the fields the render wrote as password inputs
	// (NotePassword), the page holds one of or the runtime named one of
	// (Withhold): the path each was written with, by the path without a
	// row's index.
	passwords map[string]string
	// withheld keeps the outcome out of the page's table: the scan cannot
	// name the page's password inputs (WithholdPasswords).
	withheld bool
	// shown are the fields the render wrote as controls that show what was
	// sent (NoteShown), by the path without a row's index.
	shown map[string]bool
}

// NotePassword notes that the render writes the field path, a row's field
// with its index, as a password input (ref.FormField's kind "password"):
// the outcome the render's table carries (member o) leaves it out, as
// for a sensitive field, whether or not the generator could register it
// (RegisterPasswords). It panics for a field the render wrote as a control
// that shows what was sent (NoteShown), which showed the password.
func (o *FormOutcome) NotePassword(path string) {
	if o.shown[rowless(path)] {
		panic(o.passwordTwice(path))
	}
	o.Withhold(path)
}

// Withhold leaves the field path, a row's field in every row, out of member
// o, as NotePassword does, whatever the render wrote it as; a path that
// names no field of the form is left aside.
func (o *FormOutcome) Withhold(path string) {
	if !KnownField(o.Name, path) {
		return
	}
	if o.passwords == nil {
		o.passwords = map[string]string{}
	}
	o.passwords[rowless(path)] = path
}

// NoteShown notes that the render writes the field path, a row's field
// with its index, as a control that shows what was sent (ref.FormField's
// kinds value, hidden, checked, select and textarea). It panics for a
// field the render wrote as a password input (NotePassword).
func (o *FormOutcome) NoteShown(path string) {
	if o.passwords[rowless(path)] != "" {
		panic(o.passwordTwice(path))
	}
	if o.shown == nil {
		o.shown = map[string]bool{}
	}
	o.shown[rowless(path)] = true
}

// passwordTwice is the refusal of the field path written both as a
// password input and as a control that shows what was sent.
func (o *FormOutcome) passwordTwice(path string) string {
	return fmt.Sprintf("ui: form %q: Field: %q is written as a password input and as a control that shows what was sent, which would show the password: write a password field as password inputs only", o.Name, path)
}

// rowless returns the field path without a row's index:
// Items.3.Pin is Items.Pin.
func rowless(path string) string {
	head, row, tail, ok := SplitFieldPath(path)
	if !ok || row < 0 {
		return path
	}
	return head + "." + tail
}

// FormErrorID returns the id of the element that shows the error of the
// field path of the instance key ("" for the form itself) of the form name
// (ui.Form.ErrorFor): "ts:NAME:PATH", or "ts:NAME:KEY:PATH" with the key
// query-escaped. Names and paths hold no colon, and the escaped key holds
// neither a colon nor white space, so the id is valid and no other
// instance or path has it.
func FormErrorID(name, key, path string) string {
	if key == "" {
		return "ts:" + name + ":" + path
	}
	return "ts:" + name + ":" + url.QueryEscape(key) + ":" + path
}

// field returns the value of the field path in the input o shows, and its
// field; ok is false for a path that names no leaf field, a row the input
// does not hold, a file field or a sensitive field.
func (o *FormOutcome) field(path string) (v reflect.Value, f FormField, ok bool) {
	fields, _ := FormSpec(o.Name)
	f, row, ok := LookupField(fields, path)
	if !ok || f.isFile() || f.stored || f.sensitive {
		return reflect.Value{}, FormField{}, false
	}
	if row >= 0 && row >= o.Input.FieldByIndex(fields[f.rows].index).Len() {
		return reflect.Value{}, FormField{}, false
	}
	return fieldValue(o.Input, fields, f, row), f, true
}

// FieldText returns the value a text-like control of the field path shows:
// the text sent for it, a number or a bool that did not parse included;
// after ui.Again, the input's value, a string as it is, a number and a bool
// as Format writes them, "" for the zero value of a field not sent and for
// a nil pointer field. It is "" for a slice and what field refuses.
func (o *FormOutcome) FieldText(path string) string {
	v, f, ok := o.field(path)
	switch {
	case !ok || f.kind == reflect.Slice:
		return ""
	case o.Texts != nil:
		texts := o.Texts[path]
		if len(texts) == 0 {
			return ""
		}
		return texts[0]
	}
	if value, given := pointed(v); given && (!v.IsZero() || o.Sent[path]) {
		return FormatValue(value)
	}
	return ""
}

// pointed returns v, the value of a field, or what it points to for a
// pointer field; given is false for a nil pointer, a value not given, which
// shows nothing.
func pointed(v reflect.Value) (value reflect.Value, given bool) {
	if v.Kind() != reflect.Pointer {
		return v, true
	}
	return v.Elem(), !v.IsNil()
}

// FieldTexts returns the texts the page shows for the field path (member
// o's TEXTS), whatever the field's type: the texts sent for it, as sent;
// after ui.Again, its value as Format writes it, a slice's each. It is
// empty when the page shows none: the field was not sent, or field
// refuses it.
func (o *FormOutcome) FieldTexts(path string) []string {
	texts := map[string][]string{}
	switch _, _, shown := o.field(path); {
	case o.Texts == nil:
		o.againTexts(texts, path)
	case shown && o.passwords[rowless(path)] == "":
		texts[path] = o.Texts[path]
	}
	return texts[path]
}

// Sensitive reports whether path names a sensitive field of o's form
// (FormSpec), a row's at any index: the page never gives it back (field),
// and the form's descriptor names it, a row's without its index, so the
// browser knows it too.
func (o *FormOutcome) Sensitive(path string) bool {
	fields, _ := FormSpec(o.Name)
	f, _, ok := LookupField(fields, path)
	return ok && f.sensitive
}

// FieldChecked reports whether a checkbox or radio of the field path whose
// own value is own is checked: its name was sent with own; after ui.Again,
// own decodes, by the field's rule, to the field's value, other than the
// zero value unless the field was sent, or to one of a slice's values; a
// nil pointer field checks none.
func (o *FormOutcome) FieldChecked(path, own string) bool {
	v, f, ok := o.field(path)
	switch {
	case !ok:
		return false
	case o.Texts != nil:
		return slices.Contains(o.Texts[path], own)
	case f.kind != reflect.Slice && v.IsZero() && !o.Sent[path]:
		return false
	}
	v, given := pointed(v)
	if !given {
		return false
	}
	kind, values := f.kind, []reflect.Value{v}
	if kind == reflect.Slice {
		kind, values = f.elem, nil
		for i := range v.Len() {
			values = append(values, v.Index(i))
		}
	}
	if len(values) == 0 {
		return false
	}
	want := reflect.New(values[0].Type()).Elem()
	errs := map[string]Problem{}
	if setScalar(want, kind, own, path, errs); len(errs) > 0 {
		return false
	}
	return slices.ContainsFunc(values, want.Equal)
}

type formOutcomeKey struct{}

// WithFormOutcome returns ctx carrying the outcome o of the submission the
// render shows.
func WithFormOutcome(ctx context.Context, o *FormOutcome) context.Context {
	return context.WithValue(ctx, formOutcomeKey{}, o)
}

// FormOutcomeOf returns the outcome in ctx of the instance key of the form
// name, or nil when the render shows no failed submission of it.
func FormOutcomeOf(ctx context.Context, name, key string) *FormOutcome {
	o, _ := ctx.Value(formOutcomeKey{}).(*FormOutcome)
	if o == nil || o.Name != name || o.Key != key {
		return nil
	}
	return o
}

// HasFormOutcome reports whether ctx carries the outcome of a failed
// submission.
func HasFormOutcome(ctx context.Context) bool {
	o, _ := ctx.Value(formOutcomeKey{}).(*FormOutcome)
	return o != nil
}

// FormCapture is the payload entry of a form captured by an expression:
// [NAME, ERRORS], or [NAME, KEY, ERRORS] for an instance with a key, the
// errors of the submission the render shows.
type FormCapture struct {
	Name, Key string
	Errors    map[string]string
}

// FormLongQuery is the query parameter of a form's action on a page whose
// address is too long for a submission: package ui answers 414 to one that
// carries it, as to one to the address itself.
const FormLongQuery = "_long"

// FormAction returns the action of the instance key of the form name on the
// page of the URL r: r's path and query with _form set to name and, for a
// key, _key to key, an existing _form, _key and _long removed. For no URL, a
// URL below AssetsPath (a shard rendered again) or a path that would name
// another host, it is "?_form=NAME" (and "&_key=KEY"): the runtime posts to
// the document's URL. For an address a submission to is answered 414
// (addressBytes over MaxDestination), it is "?_long=1&_form=NAME" (and
// "&_key=KEY"), which is answered alike: a page never repeats a long
// address per form.
func FormAction(r *url.URL, name, key string) string {
	return actionBase(r) + formPairs(name, key)
}

// FormAction is FormAction on the page rc renders, whose address it reads
// once, however many forms the page has: the address is the visitor's, as
// long as the HTTP server admits. In a shard rendered again and outside HTTP
// it is the action for no URL.
func (rc *Context) FormAction(name, key string) string {
	if rc == nil || rc.Request == nil || rc.ShardRender {
		return FormAction(nil, name, key)
	}
	rc.actionOnce.Do(func() { rc.actionBase = actionBase(rc.Request.URL) })
	return rc.actionBase + formPairs(name, key)
}

// formPairs returns the pairs that name the instance key of the form name,
// with which an action ends.
func formPairs(name, key string) string {
	pairs := "_form=" + url.QueryEscape(name)
	if key != "" {
		pairs += "&_key=" + url.QueryEscape(key)
	}
	return pairs
}

// actionBase returns what the actions of the forms on the page of the URL r
// start with (FormAction), up to the pairs that name one.
func actionBase(r *url.URL) string {
	if r == nil || strings.HasPrefix(r.Path, AssetsPath) {
		return "?"
	}
	// A path that starts with // or /\ would name another host: a mux
	// cleans it, a handler without one may not.
	path := r.EscapedPath()
	if strings.HasPrefix(path, "//") || strings.HasPrefix(path, `/\`) {
		return "?"
	}
	query := strings.Join(WithoutFormQuery(r.RawQuery), "&")
	switch {
	case addressBytes(path, query) > MaxDestination:
		return "?" + FormLongQuery + "=1&"
	case query == "":
		return path + "?"
	}
	return path + "?" + query + "&"
}

// addressBytes returns the length of the address a submission is measured
// by for its 414 (withoutForm in ui/formserve.go): the escaped path and, for
// one, ? and the query without the framework's pairs, where each byte the
// destination rule refuses counts as %XX (escapeQuery in ui/rules.go).
func addressBytes(path, query string) int {
	n := len(path)
	if query != "" {
		n += len("?") + len(query)
	}
	for _, c := range []byte(query) {
		if c <= ' ' || c >= 0x7f || c == '\\' || c == '#' {
			n += len("%XX") - 1
		}
	}
	return n
}

// FixedFormAction returns the action of the instance key of the form name
// declared with the action action (ui.Action, which checked it): action
// with _form and _key appended as FormAction appends them, the same on
// every page, in a shard rendered again and outside HTTP alike.
func FixedFormAction(action, name, key string) string {
	u, err := url.Parse(action)
	if err != nil {
		panic(fmt.Sprintf("render: the action %q of form %q does not parse: %v", action, name, err))
	}
	return FormAction(u, name, key)
}

// ValidFixedAction reports whether action has the shape of a form's action
// as a marker or a descriptor carries it (ui.Action checks more): a path of
// the page's origin, starting with one / and no backslash, of printable
// ASCII without # and at most MaxDestination bytes, so no forged one makes
// the runtime post to another origin (isFixedAction in browser/formMarker.js).
func ValidFixedAction(action string) bool {
	return len(action) <= MaxDestination && strings.HasPrefix(action, "/") && !strings.HasPrefix(action, "//") &&
		printable(action) && !strings.Contains(action, "#")
}

// WithoutFormQuery returns the pairs of the raw query without its _form,
// _key and _long parameters and its empty pairs, as written.
func WithoutFormQuery(raw string) []string {
	var kept []string
	for pair := range strings.SplitSeq(raw, "&") {
		key, _, _ := strings.Cut(pair, "=")
		if k, err := url.QueryUnescape(key); pair == "" || err == nil && (k == "_form" || k == "_key" || k == FormLongQuery) {
			continue
		}
		kept = append(kept, pair)
	}
	return kept
}
