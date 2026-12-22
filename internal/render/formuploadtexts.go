package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"net/http"
	"slices"
)

// The words of direct uploads (member u of a table): the application's text
// (ui.ProblemText) for a file of a stored file field that could not be
// uploaded, which the browser shows when the file's begin got no answer,
// before begin's answer brings that text. A table writes
//
//	"u":[[FORM, FIELD, TEXT], ...]
//
// for the direct forms the render placed (UseDirectForm) or whose
// descriptor it carries (member d), only for the fields whose text differs
// from the English default, sorted by form, then field: a page of an
// application that words nothing writes no member u.

// FormUploadTexts returns the text of each stored file field of the direct
// form name, for the request r, that differs from the default, nil for
// none or without r. Package ui sets it.
var FormUploadTexts = func(r *http.Request, name string) map[string]string { return nil }

// UseDirectForm notes, for the render's table, that the render placed the
// form name, which uploads directly (ref.FormRef): its words travel in
// member u. A render without a table, or a paused one, notes nothing.
func (rc *Context) UseDirectForm(name string) {
	if t := rc.recording(); t != nil {
		noteSorted(&t.directForms, name)
	}
}

// uploadMember returns the entries of member u.
func (rc *Context) uploadMember() []jsontext.Value {
	names := append(slices.Clone(rc.table.directForms), rc.describedForms()...)
	slices.Sort(names)
	var entries []jsontext.Value
	for _, name := range slices.Compact(names) {
		if FormDirect(name) == nil {
			continue
		}
		texts := FormUploadTexts(rc.Request, name)
		for _, field := range slices.Sorted(maps.Keys(texts)) {
			raw, err := json.Marshal([]string{name, field, texts[field]})
			if err != nil {
				panic(err) // three strings: cannot fail
			}
			entries = append(entries, raw)
		}
	}
	return entries
}

// uploadTextsOK reports whether list, the entries of member u, are three
// strings each, a form's name and a field, each pair once (parseUploads in
// browser/signalTable.js).
func uploadTextsOK(list []jsontext.Value) bool {
	seen := map[[2]string]bool{}
	for _, e := range list {
		var parts []jsontext.Value
		var form, field, text string
		if e.Kind() != '[' || json.Unmarshal(e, &parts) != nil || len(parts) != 3 ||
			parts[0].Kind() != '"' || parts[1].Kind() != '"' || parts[2].Kind() != '"' ||
			json.Unmarshal(parts[0], &form) != nil || json.Unmarshal(parts[1], &field) != nil || json.Unmarshal(parts[2], &text) != nil ||
			form == "" || field == "" || seen[[2]string{form, field}] {
			return false
		}
		seen[[2]string{form, field}] = true
	}
	return true
}
