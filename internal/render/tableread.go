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

// scopedIdentity is the form of a signal identity inside a shard or the
// page region, "INSTANCE:n" or "0:n" (isIdentity in
// browser/signalTable.js).
var scopedIdentity = regexp.MustCompile(`^(0|(0\.)?[1-9][0-9]{0,5}(\.[1-9][0-9]{0,5}){0,7}):(0|[1-9][0-9]{0,8})$`)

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

// codeModuleName is the name of a code module (isCodeName in
// browser/signalTable.js).
var codeModuleName = regexp.MustCompile(`^code-[0-9a-f]{24}\.js$`)

// parseTable reads a table's JSON by the checks of the browser's
// parseTable: an object of the members s, f and m only, arrays; each
// signal entry [id, TYPE, value] or with a binding, each derived entry
// [id, "=", REF, PAYLOAD], each identity once; each form entry
// [NAME, ERRORS] or [NAME, KEY, ERRORS] with a name, a key and string
// messages, each name and key once; each code module's name well formed.
// A repeated member counts last, as JSON.parse keeps it.
func parseTable(text string) (map[string]jsontext.Value, bool) {
	var members map[string]jsontext.Value
	if json.Unmarshal([]byte(text), &members, jsontext.AllowDuplicateNames(true)) != nil || members == nil {
		return nil, false
	}
	var signals, forms, code []jsontext.Value
	for name, v := range members {
		var list []jsontext.Value
		if v.Kind() != '[' || json.Unmarshal(v, &list) != nil {
			return nil, false
		}
		switch name {
		case "s":
			signals = list
		case "f":
			forms = list
		case "m":
			code = list
		default:
			return nil, false
		}
	}
	for _, e := range code {
		var name string
		if e.Kind() != '"' || json.Unmarshal(e, &name) != nil || !codeModuleName.MatchString(name) {
			return nil, false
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
	instances := map[[2]string]bool{}
	for _, e := range forms {
		instance, ok := formEntryInstance(e)
		if !ok || instances[instance] {
			return nil, false
		}
		instances[instance] = true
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

// formEntryInstance returns the name and the key ("" for none) of a
// well-formed form entry, [NAME, ERRORS] or [NAME, KEY, ERRORS].
func formEntryInstance(e jsontext.Value) ([2]string, bool) {
	var m []jsontext.Value
	if e.Kind() != '[' || json.Unmarshal(e, &m) != nil || (len(m) != 2 && len(m) != 3) || m[0].Kind() != '"' || m[len(m)-1].Kind() != '{' {
		return [2]string{}, false
	}
	var name, key string
	var errs map[string]jsontext.Value
	if json.Unmarshal(m[0], &name) != nil || name == "" || json.Unmarshal(m[len(m)-1], &errs, jsontext.AllowDuplicateNames(true)) != nil {
		return [2]string{}, false
	}
	if len(m) == 3 && (m[1].Kind() != '"' || json.Unmarshal(m[1], &key) != nil || key == "") {
		return [2]string{}, false
	}
	for _, msg := range errs {
		if msg.Kind() != '"' {
			return [2]string{}, false
		}
	}
	return [2]string{name, key}, true
}

// scopedSignals returns, by shard instance, the signal entries of entries
// declared inside the instance or a shard nested in it ("INSTANCE:n",
// "INSTANCE.m:n") as a JSON object of [TYPE, value] by identity: what the
// browser sends with a request of the instance (scopedSignals,
// browser/shardRequest.js). A derived entry has no value of its own and is
// left out, as the browser leaves it out.
func scopedSignals(entries map[string]jsontext.Value) map[string]string {
	byScope := map[string]map[string][2]jsontext.Value{}
	for key, e := range entries {
		id, scoped := strings.CutPrefix(key, `"`)
		if !scoped {
			continue // an identity outside every shard
		}
		id = strings.TrimSuffix(id, `"`)
		var m []jsontext.Value
		var typ string
		if json.Unmarshal(e, &m) != nil || json.Unmarshal(m[1], &typ) != nil || typ == "=" {
			continue
		}
		scope, _, _ := strings.Cut(id, ":")
		for {
			if byScope[scope] == nil {
				byScope[scope] = map[string][2]jsontext.Value{}
			}
			byScope[scope][id] = [2]jsontext.Value{m[1], m[2]}
			i := strings.LastIndexByte(scope, '.')
			if i < 0 {
				break
			}
			scope = scope[:i]
		}
	}
	out := make(map[string]string, len(byScope))
	for scope, signals := range byScope {
		if text, err := json.Marshal(signals, json.Deterministic(true)); err == nil {
			out[scope] = string(text)
		}
	}
	return out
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
