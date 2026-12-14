package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// The signal table as the test helpers read it (ui/uitest,
// internal/render/rendertest), by the rules of the browser's reader,
// browser/signalTable.js (parseTable, takeTable): both read the shared
// cases of browser/testdata/signaltable.json.

// scopedIdentity is the form of a signal identity inside a shard,
// "INSTANCE:n" (isIdentity in browser/signalTable.js).
var scopedIdentity = regexp.MustCompile(`^([1-9][0-9]{0,5}(\.[1-9][0-9]{0,5}){0,7}):(0|[1-9][0-9]{0,8})$`)

// IdentityKey returns the key of a signal identity as the browser keys its
// registry, the JSON text of the identity after JSON.parse: an integer from
// 0 to 2^53-1 (1.0 is 1) or a scoped identity; false for anything else.
func IdentityKey(raw jsontext.Value) (string, bool) {
	switch raw.Kind() {
	case '0':
		f, err := strconv.ParseFloat(string(raw), 64)
		if err != nil || f < 0 || f > 1<<53-1 || f != math.Trunc(f) {
			return "", false
		}
		return strconv.FormatInt(int64(f), 10), true
	case '"':
		var s string
		if json.Unmarshal(raw, &s) != nil || !scopedIdentity.MatchString(s) {
			return "", false
		}
		return `"` + s + `"`, true
	}
	return "", false
}

// TableEntries returns the signal entries of the signal table of html with
// token (with token "": one written without a token), keyed by IdentityKey,
// as the browser reads them: the last comment that starts "ts= TOKEN "
// counts, and a table that fails any check of the browser's reader is
// refused whole: nil, as for none.
func TableEntries(html, token string) map[string]jsontext.Value {
	var last string
	found := false
	for seg := range segmentsWith(html, browserRawText) {
		if seg.kind != commentSegment {
			continue
		}
		if rest, ok := strings.CutPrefix(seg.text, "ts= "+tokenField(token)); ok {
			last, found = rest, true
		}
	}
	if !found {
		return nil
	}
	entries, ok := parseTable(last)
	if !ok {
		return nil
	}
	return entries
}

// parseTable reads a table's JSON by the checks of the browser's
// parseTable: an object of the members s and f only, arrays; each signal
// entry [id, TYPE, value] or with a binding, each derived entry
// [id, "=", REF, PAYLOAD], each identity once; each form entry
// [NAME, ERRORS] with a name, string messages, each name once. A repeated
// member counts last, as JSON.parse keeps it.
func parseTable(text string) (map[string]jsontext.Value, bool) {
	var members map[string]jsontext.Value
	if json.Unmarshal([]byte(text), &members, jsontext.AllowDuplicateNames(true)) != nil || members == nil {
		return nil, false
	}
	var signals, forms []jsontext.Value
	for name, v := range members {
		var list []jsontext.Value
		if (name != "s" && name != "f") || v.Kind() != '[' || json.Unmarshal(v, &list) != nil {
			return nil, false
		}
		if name == "s" {
			signals = list
		} else {
			forms = list
		}
	}
	entries := map[string]jsontext.Value{}
	for _, e := range signals {
		key, ok := signalEntryKey(e)
		if _, twice := entries[key]; !ok || twice {
			return nil, false
		}
		entries[key] = e
	}
	names := map[string]bool{}
	for _, e := range forms {
		name, ok := formEntryName(e)
		if !ok || names[name] {
			return nil, false
		}
		names[name] = true
	}
	return entries, true
}

// signalEntryKey returns the identity key of a well-formed signal or
// derived entry.
func signalEntryKey(e jsontext.Value) (string, bool) {
	var m []jsontext.Value
	if e.Kind() != '[' || json.Unmarshal(e, &m) != nil || len(m) < 3 {
		return "", false
	}
	key, ok := IdentityKey(m[0])
	if !ok || m[1].Kind() != '"' {
		return "", false
	}
	var typ string
	_ = json.Unmarshal(m[1], &typ)
	derived := len(m) == 4 && typ == "=" && m[2].Kind() == '"' && m[3].Kind() == '['
	signal := (len(m) == 3 || len(m) == 4) && typ != "="
	return key, derived || signal
}

// formEntryName returns the name of a well-formed form entry.
func formEntryName(e jsontext.Value) (string, bool) {
	var m []jsontext.Value
	if e.Kind() != '[' || json.Unmarshal(e, &m) != nil || len(m) != 2 || m[0].Kind() != '"' || m[1].Kind() != '{' {
		return "", false
	}
	var name string
	var errs map[string]jsontext.Value
	if json.Unmarshal(m[0], &name) != nil || name == "" || json.Unmarshal(m[1], &errs, jsontext.AllowDuplicateNames(true)) != nil {
		return "", false
	}
	for _, msg := range errs {
		if msg.Kind() != '"' {
			return "", false
		}
	}
	return name, true
}

// resolveArguments returns payload, a shard start comment's arguments,
// with each [id] replaced by its entry in entries; one the table lacks
// stays [id].
func resolveArguments(payload string, entries map[string]jsontext.Value) string {
	var args []jsontext.Value
	if err := json.Unmarshal([]byte(payload), &args); err != nil {
		return payload
	}
	changed := false
	for i, a := range args {
		var ref []jsontext.Value
		if a.Kind() != '[' || json.Unmarshal(a, &ref) != nil || len(ref) != 1 {
			continue
		}
		key, _ := IdentityKey(ref[0])
		if e, ok := entries[key]; ok {
			args[i], changed = e, true
		}
	}
	if !changed {
		return payload
	}
	out, err := json.Marshal(args)
	if err != nil {
		return payload
	}
	return string(out)
}
