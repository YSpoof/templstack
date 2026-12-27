package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"unicode/utf8"
)

// The failed submission a page shows, for a render the browser makes on that
// page (design-universal-forms 1.2): the table of a page rendered for a
// failed submission (a 422 page) holds member o where the browser may render
// what it gives back (outcomeRead), and the answer to a submission in place
// holds the same member when the runtime asks for it (package ui),
//
//	"o":[[NAME, KEY, TEXTS, INPUT]]
//
// KEY "" for the form itself; TEXTS the texts a control of each field path
// shows (FieldText, FieldChecked), INPUT the input Values gives back, as
// encoded values, or null for an input that does not travel. Neither holds
// what the page does not show: a sensitive field (ui.Sensitive, a password
// input, RegisterPasswords), one the render wrote as a password input
// (NotePassword), one the page holds a password input of (WithholdPasswords),
// a stored file field and a file field are left out of TEXTS and zeroed in
// INPUT. The table of a form with an input that may be a password's of a
// name the generator could not read holds no outcome (FormWithheld), nor does
// that of a page whose password inputs the scan cannot name.
// The visitor who gets it sent the rest.

// ReadsOutcome reports whether the browser's form of the binding or block
// ref, or a component it renders, reads what a failed submission gives back
// (f.Values, f.Field). Package ui sets it.
var ReadsOutcome = func(ref string) bool { return false }

// UseOutcome notes, for the render's table, that the browser may render
// what this render wrote of the form name again from the failed submission
// the page shows. A render without a table, or a paused one, notes nothing.
func (rc *Context) UseOutcome(name string) {
	if t := rc.recording(); t != nil {
		noteSorted(&t.outcomeForms, name)
	}
}

// outcomeMember returns the entries of member o: the outcome the render's
// request carries, where the browser may read it (outcomeRead) and its form
// does not withhold it (FormWithheld), nor the page (WithholdPasswords); nil
// otherwise.
func (rc *Context) outcomeMember() []jsontext.Value {
	o := rc.outcome()
	if o == nil || o.withheld || FormWithheld(o.Name) || !rc.outcomeRead(o.Name) {
		return nil
	}
	return o.Member()
}

// outcomeRead reports whether the browser may render what a failed
// submission of the form name gives back: a binding or a block of the
// render reads it (UseOutcome), the browser renders views (FormsInBrowser),
// or it renders the page from a view that reaches the form (BrowserView).
func (rc *Context) outcomeRead(name string) bool {
	return FormsInBrowser() || slices.Contains(rc.table.outcomeForms, name) || rc.BrowserView && slices.Contains(ViewForms(rc.RouteView), name)
}

// Member returns the entries of member o for o, one, or none for an
// outcome that does not travel.
func (o *FormOutcome) Member() []jsontext.Value {
	if !o.Input.IsValid() {
		return nil
	}
	fields, _ := FormSpec(o.Name)
	input, err := EncodeValue(Shown(o.Input, o.shownFields(fields)))
	if err != nil {
		input = jsontext.Value("null")
	}
	raw, err := json.Marshal([]any{o.Name, o.Key, o.shownTexts(), input}, json.Deterministic(true))
	if err != nil {
		return nil // no text of an outcome CheckText passed
	}
	return []jsontext.Value{raw}
}

// CheckText returns the refusal (ErrNotUTF8) of a field error, or of the
// input the page gives back, that holds text that is not valid UTF-8: the
// form's function wrote it, since a submission of such text is refused. An
// input that does not travel for its type is not checked.
func (o *FormOutcome) CheckText() error {
	for _, field := range slices.Sorted(maps.Keys(o.Errors)) {
		if !utf8.ValidString(o.Errors[field]) {
			return fmt.Errorf("the error of field %q %w", field, ErrNotUTF8)
		}
	}
	if !o.Input.IsValid() {
		return nil
	}
	fields, _ := FormSpec(o.Name)
	if _, err := EncodeValue(Shown(o.Input, fields)); errors.Is(err, ErrNotUTF8) {
		return fmt.Errorf("the input shown again: %w", err)
	}
	return nil
}

// shownTexts returns the texts the controls of o's form show, by field path:
// the texts sent for each field the page gives back (field), or, after
// ui.Again, each such field's value as Format writes it, a slice's each,
// left out when zero unless the submission sent the field.
func (o *FormOutcome) shownTexts() map[string][]string {
	texts := map[string][]string{}
	if o.Texts != nil {
		for path, sent := range o.Texts {
			if _, _, ok := o.field(path); ok && o.passwords[rowless(path)] == "" {
				texts[path] = sent
			}
		}
		return texts
	}
	fields, _ := FormSpec(o.Name)
	for path, f := range fields {
		if f.leaves == nil {
			o.againTexts(texts, path)
			continue
		}
		for i := range o.Input.FieldByIndex(f.index).Len() {
			for leaf := range f.leaves {
				o.againTexts(texts, path+"."+strconv.Itoa(i)+"."+leaf)
			}
		}
	}
	return texts
}

// againTexts sets texts[path] to the texts of the value of the field path
// after ui.Again, unless field refuses it, it is zero and was not sent, or
// it is a nil pointer.
func (o *FormOutcome) againTexts(texts map[string][]string, path string) {
	v, f, ok := o.field(path)
	switch {
	case !ok, o.passwords[rowless(path)] != "":
	case f.kind != reflect.Slice:
		if value, given := pointed(v); given && (!v.IsZero() || o.Sent[path]) {
			texts[path] = []string{FormatValue(value)}
		}
	default:
		for i := range v.Len() {
			texts[path] = append(texts[path], FormatValue(v.Index(i)))
		}
	}
}

// shownFields returns fields, those of o's form, with the ones the render
// wrote as password inputs (NotePassword) marked sensitive, as Shown
// zeroes them; fields themselves stay as they are.
func (o *FormOutcome) shownFields(fields map[string]FormField) map[string]FormField {
	if len(o.passwords) == 0 {
		return fields
	}
	out := maps.Clone(fields)
	for _, path := range o.passwords {
		if head, row, _, _ := SplitFieldPath(path); row >= 0 {
			rows := out[head]
			rows.leaves = maps.Clone(rows.leaves)
			out[head] = rows
		}
		_ = SetPassword(out, path) // FormField panicked for a path that names no field
	}
	return out
}

// formOutcomesOK reports whether list, the entries of member o, is at most
// one outcome as outcomeMember writes it: [NAME, KEY, TEXTS, INPUT] with a
// name, a key, and an object of arrays of strings (parseOutcome in
// browser/signalTable.js).
func formOutcomesOK(list []jsontext.Value) bool {
	if len(list) == 0 {
		return true
	}
	var parts []jsontext.Value
	var name, key string
	var texts map[string][]jsontext.Value
	if len(list) != 1 || list[0].Kind() != '[' || json.Unmarshal(list[0], &parts) != nil || len(parts) != 4 ||
		parts[0].Kind() != '"' || json.Unmarshal(parts[0], &name) != nil || name == "" ||
		parts[1].Kind() != '"' || json.Unmarshal(parts[1], &key) != nil ||
		parts[2].Kind() != '{' || json.Unmarshal(parts[2], &texts, jsontext.AllowDuplicateNames(true)) != nil {
		return false
	}
	for _, sent := range texts {
		if sent == nil || slices.ContainsFunc(sent, func(t jsontext.Value) bool { return t.Kind() != '"' }) {
			return false
		}
	}
	return true
}
