package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"math"
	"regexp"
	"slices"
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
var scopedIdentity = regexp.MustCompile(`^(0|` + instancePattern + `):(0|[1-9][0-9]{0,8})$`)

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
// counts, outside raw text and every template's content, which the
// browser's walk does not reach, and a table that fails any check of the
// browser's reader is refused whole: nil, as for none.
func TableEntries(html, token string) map[string]jsontext.Value {
	tbl, found := lastTable(html, token)
	if !found {
		return nil
	}
	return tbl.signals
}

// lastTable returns the signal table of html with token as TableEntries
// reads it, and false for none or one the browser's reader refuses.
func lastTable(html, token string) (parsedTable, bool) {
	var last string
	found := false
	for seg := range segments(html) {
		if seg.kind != commentSegment || seg.templates > 0 {
			continue
		}
		if rest, ok := strings.CutPrefix(seg.text, "ts= "+tokenField(token)); ok {
			last, found = rest, true
		}
	}
	if !found {
		return parsedTable{}, false
	}
	return parseTable(last)
}

// parsedTable is a table parseTable read: the signal entries by identity
// key, the resource entries in order, and the generation of each live
// resource by name.
type parsedTable struct {
	signals   map[string]jsontext.Value
	resources []resourceResult
	live      map[string]uint64
}

// resourceResult is a resource entry of a table: ARGS and VALUE as written.
type resourceResult struct {
	name, typ   string
	args, value jsontext.Value
}

// codeModuleName is the name of a code module (isCodeName in
// browser/signalTable.js).
var codeModuleName = regexp.MustCompile(`^code-[0-9a-f]{24}\.js$`)

// parseTable reads a table's JSON by the checks of the browser's
// parseTable: an object of the members s, f, m, r, l, v, d, u, o and k only,
// arrays; each
// signal entry [id, TYPE, value] or with a binding, each derived entry
// [id, "=", REF, PAYLOAD], each identity once; each form entry
// [NAME, ERRORS] or [NAME, KEY, ERRORS] with a name, a key and string
// messages, each name and key once; each code module's name well formed;
// each resource entry [NAME, ARGS, TYPE, VALUE] with a name, an array and
// a type, each name and arguments once, compared as the browser's keyOf
// compares them; each live generation (liveEntries); the page view of a
// development render, v, [FILE,
// PAYLOAD, READS] with a view module's name, an array, and an array of
// resource entries as r's; each form descriptor of d well formed, each name
// once (formDescriptorsOK); the words of u (uploadTextsOK); the outcome of o (formOutcomesOK); the page
// region's States of k (keepEntriesOK). A repeated member counts last, as
// JSON.parse keeps it.
func parseTable(text string) (parsedTable, bool) {
	var members map[string]jsontext.Value
	if json.Unmarshal([]byte(text), &members, jsontext.AllowDuplicateNames(true)) != nil || members == nil {
		return parsedTable{}, false
	}
	lists := map[string][]jsontext.Value{}
	for name, v := range members {
		var list []jsontext.Value
		if !slices.Contains([]string{"s", "f", "m", "r", "l", "v", "d", "u", "o", "k"}, name) || v.Kind() != '[' || json.Unmarshal(v, &list) != nil {
			return parsedTable{}, false
		}
		lists[name] = list
	}
	for _, e := range lists["m"] {
		var name string
		if e.Kind() != '"' || json.Unmarshal(e, &name) != nil || !codeModuleName.MatchString(name) {
			return parsedTable{}, false
		}
	}
	tbl := parsedTable{signals: map[string]jsontext.Value{}}
	for _, e := range lists["s"] {
		key, ok := signalEntryKey(e)
		if _, twice := tbl.signals[key]; !ok || twice {
			return parsedTable{}, false
		}
		tbl.signals[key] = e
	}
	instances := map[[2]string]bool{}
	for _, e := range lists["f"] {
		instance, ok := formEntryInstance(e)
		if !ok || instances[instance] {
			return parsedTable{}, false
		}
		instances[instance] = true
	}
	var ok bool
	if tbl.resources, ok = resourceEntries(lists["r"]); !ok {
		return parsedTable{}, false
	}
	if tbl.live, ok = liveEntries(lists["l"]); !ok {
		return parsedTable{}, false
	}
	if view, has := lists["v"]; has && !viewMemberOK(view) {
		return parsedTable{}, false
	}
	if !formDescriptorsOK(lists["d"]) || !uploadTextsOK(lists["u"]) || !formOutcomesOK(lists["o"]) || !keepEntriesOK(lists["k"]) {
		return parsedTable{}, false
	}
	return tbl, true
}

// keepEntriesOK reports whether the entries of member k are well formed:
// [ID, TYPE, SITE, KEYS] with an identity of the page region's scope, each
// once, a type that is not empty, a site, and KEYS null or an array of keys
// (checkKeep in browser/signalTable.js).
func keepEntriesOK(list []jsontext.Value) bool {
	seen := map[string]bool{}
	for _, e := range list {
		var m []jsontext.Value
		var id, typ, site string
		var keys []string
		if e.Kind() != '[' || json.Unmarshal(e, &m) != nil || len(m) != 4 || json.Unmarshal(m[0], &id) != nil || !strings.HasPrefix(id, RegionInstance+":") || seen[id] {
			return false
		}
		if _, ok := IdentityKey(m[0]); !ok || json.Unmarshal(m[1], &typ) != nil || typ == "" || m[2].Kind() != '"' || json.Unmarshal(m[2], &site) != nil || m[3].Kind() != 'n' && (m[3].Kind() != '[' || json.Unmarshal(m[3], &keys) != nil) {
			return false
		}
		seen[id] = true
	}
	return true
}

// liveEntries reads the entries of member l, [NAME, GEN] with a name that
// is not empty and GEN a whole number from 0 to 2^53 - 1, each name once
// (checkLive in browser/signalTable.js).
func liveEntries(list []jsontext.Value) (map[string]uint64, bool) {
	live := map[string]uint64{}
	for _, e := range list {
		var m []jsontext.Value
		var name string
		if e.Kind() != '[' || json.Unmarshal(e, &m) != nil || len(m) != 2 || m[0].Kind() != '"' || json.Unmarshal(m[0], &name) != nil || name == "" {
			return nil, false
		}
		var gen float64 // as JavaScript reads it: Number.isSafeInteger, not negative
		if _, twice := live[name]; m[1].Kind() != '0' || json.Unmarshal(m[1], &gen) != nil || gen != math.Trunc(gen) || gen < 0 || gen > 1<<53-1 || twice {
			return nil, false
		}
		live[name] = uint64(gen)
	}
	return live, true
}

// TableLive returns the generation that the signal table of html with
// token holds for the live resource name (member l), and whether it holds
// one; a table the browser's reader refuses holds none.
func TableLive(html, token, name string) (uint64, bool) {
	tbl, found := lastTable(html, token)
	gen, ok := tbl.live[name]
	return gen, found && ok
}

// resourceEntries reads well-formed resource entries, each name and
// arguments once.
func resourceEntries(list []jsontext.Value) ([]resourceResult, bool) {
	var out []resourceResult
	sets := map[string]bool{}
	for _, e := range list {
		res, ok := resourceEntryOf(e)
		key, canonical := canonicalArgs(res.args)
		if !ok || !canonical || sets[resourceKey(res.name, key)] {
			return nil, false
		}
		sets[resourceKey(res.name, key)] = true
		out = append(out, res)
	}
	return out, true
}

// ViewModuleName matches the name of a page view's module in the runtime
// directory, which ui serves (isViewName in browser/signalTable.js).
var ViewModuleName = regexp.MustCompile(`^view-[0-9a-f]{24}\.js$`)

// viewMemberOK reports whether v, the entries of member v, is a page view
// as RecordView writes it: [FILE, PAYLOAD, READS].
func viewMemberOK(v []jsontext.Value) bool {
	var file string
	var reads []jsontext.Value
	if len(v) != 3 || v[0].Kind() != '"' || json.Unmarshal(v[0], &file) != nil || !ViewModuleName.MatchString(file) ||
		v[1].Kind() != '[' || v[2].Kind() != '[' || json.Unmarshal(v[2], &reads) != nil {
		return false
	}
	_, ok := resourceEntries(reads)
	return ok
}

// canonicalArgs returns the arguments of a resource entry as the browser
// keys them (keyOf in browser/signalTable.js): parsed, and written again
// with the keys of every object sorted, so two sets equal as values are one
// set whatever their escapes and key order.
func canonicalArgs(args jsontext.Value) (jsontext.Value, bool) {
	var v any
	if json.Unmarshal(args, &v, jsontext.AllowDuplicateNames(true)) != nil {
		return nil, false
	}
	out, err := json.Marshal(v, json.Deterministic(true))
	return out, err == nil
}

// resourceEntryOf reads a well-formed resource entry, [NAME, ARGS, TYPE,
// VALUE] with a name that is not empty, an array and a string.
func resourceEntryOf(e jsontext.Value) (resourceResult, bool) {
	var m []jsontext.Value
	if e.Kind() != '[' || json.Unmarshal(e, &m) != nil || len(m) != 4 || m[0].Kind() != '"' || m[1].Kind() != '[' || m[2].Kind() != '"' {
		return resourceResult{}, false
	}
	var res resourceResult
	if json.Unmarshal(m[0], &res.name) != nil || res.name == "" || json.Unmarshal(m[2], &res.typ) != nil {
		return resourceResult{}, false
	}
	res.args, res.value = m[1], m[3]
	return res, true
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
