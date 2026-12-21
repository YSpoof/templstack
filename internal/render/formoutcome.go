package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"reflect"
	"slices"
	"strconv"
)

// The failed submission a page shows, for a render the browser makes on that
// page (design-universal-forms 1.2): while the browser renders views
// (FormsInBrowser), the table of a page rendered for a failed submission (a
// 422 page) holds member o,
//
//	"o":[[NAME, KEY, TEXTS, INPUT]]
//
// KEY "" for the form itself; TEXTS the texts a control of each field path
// shows (FieldText, FieldChecked), INPUT the input Values gives back, as
// encoded values, or null for an input that does not travel. Neither holds
// what the page does not show: a sensitive field (ui.Sensitive, a password
// input, RegisterPasswords), one the render wrote as a password input
// (NotePassword), a stored file field and a file field are left out of
// TEXTS and zeroed in INPUT.
// The visitor sent the rest, and the page shows it already.

// outcomeMember returns the entries of member o: the outcome the render's
// request carries, while FormsInBrowser; nil otherwise.
func (rc *Context) outcomeMember() []jsontext.Value {
	if rc.Request == nil || !FormsInBrowser() {
		return nil
	}
	o, _ := rc.Request.Context().Value(formOutcomeKey{}).(*FormOutcome)
	if o == nil || !o.Input.IsValid() {
		return nil
	}
	fields, _ := FormSpec(o.Name)
	input, err := EncodeValue(Shown(o.Input, o.shownFields(fields)))
	if err != nil {
		input = jsontext.Value("null")
	}
	raw, err := json.Marshal([]any{o.Name, o.Key, o.shownTexts(), input}, json.Deterministic(true))
	if err != nil {
		return nil // a text that is not valid UTF-8: the browser shows the controls without it
	}
	return []jsontext.Value{raw}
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
