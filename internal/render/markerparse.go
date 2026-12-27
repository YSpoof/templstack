package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A reader of the markers this package writes (token.go), for the test
// helpers of ui/uitest: the token a page announces, the shards it places,
// the server events it listens to, and the page without what the framework
// owns. The browser's runtime is the other reader; both follow
// browser/testdata/shards.json and protocol.json. The cut of a document
// into text, comments and tags (segments, htmlcut.go) also serves
// PlaceTable, which a page render calls: every reader and PlaceTable cut a
// document alike. The runtime walks the document's nodes, so what it cannot
// reach is nothing to a reader either: the text of a raw text element
// (rawText) and the content of a template element, which is no part of the
// document's tree.

// AssetsPath is where the framework serves its own files and endpoints;
// package ui exports it as ui.AssetsPath.
const AssetsPath = "/_templstack/"

const (
	// RuntimeScriptPrefix starts the script element that loads the browser
	// runtime (ui.Scripts): the rest of the runtime directory's name,
	// `/runtime.js"` and the attributes follow.
	RuntimeScriptPrefix = `<script type="module" src="` + AssetsPath + `runtime-`
	// RecoverScriptPrefix starts the element of recover.js (ui.Scripts), a
	// classic script in the runtime directory: the rest of the directory's
	// name, `/recover.js"` and the attributes follow.
	RecoverScriptPrefix = `<script src="` + AssetsPath + `runtime-`
	// PlainRuntimeScriptStart opens a script element that loads the runtime
	// at its plain path, which a page may write itself; its attributes
	// follow.
	PlainRuntimeScriptStart = `<script type="module" src="` + AssetsPath + `runtime.js"`
	// ModulePreloadStart opens a preload link of ui.Scripts in the runtime
	// directory; the rest of the URL and the end of the element follow.
	ModulePreloadStart = `<link rel="modulepreload" href="` + AssetsPath
	// RuntimeScriptPattern is a regular expression of the start of the
	// runtime's script element up to its src. Production code does not use
	// it: it is exported for the tests of ui, internal/integration and the
	// examples, which match the element and can share only a package that is
	// not a test.
	RuntimeScriptPattern = `<script type="module" src="/_templstack/runtime-[0-9a-f]{24}/runtime\.js"`
	// StylesheetStart opens the link element of the program's stylesheet
	// (ui.Styles); the file's name and the end of the element follow.
	StylesheetStart = `<link rel="stylesheet" href="` + AssetsPath
)

// instancePattern is the pattern of a shard instance: its place among the
// shards of each enclosing scope, from 1, at most 8 levels deep, such as
// "2" or "2.1", after "0." inside the page region (RegionInstance).
const instancePattern = `(0\.)?[1-9][0-9]{0,5}(\.[1-9][0-9]{0,5}){0,7}`

// InstanceForm is a shard instance (instancePattern).
var InstanceForm = regexp.MustCompile(`^` + instancePattern + `$`)

// attributePrefix starts the name of every attribute of the framework
// that carries no token (browser/testdata/protocol.json); markerPrefix
// starts those that carry one.
const (
	attributePrefix = "data-templstack"
	markerPrefix    = "data-ts-"
)

// markerKinds are the kinds of the marker comments: text, effect, shard,
// the head region, the signal table, block, the page region and a block's
// list of rows.
var markerKinds = []string{"ts$", "ts!", "ts#", "ts^", "ts=", "ts%", "ts&", "ts%r"}

// The option words of a shard's start comment, in the order they stand in,
// with the range of their number (none for defer and lazy): the limits of
// browser/testdata/shards.json.
var shardWords = []struct {
	word     string
	rank     int
	min, max int64
	number   bool
}{
	{"defer", 1, 0, 0, false},
	{"lazy", 1, 0, 0, false},
	{"debounce", 2, 1, 10_000, true},
	{"every", 3, 1000, 86_400_000, true},
	{"limit", 4, 0, 1<<31 - 1, true},
	{"live", 5, 0, 1<<53 - 1, true},
}

var wordForm = regexp.MustCompile(`^([a-z]+)(?:=(0|[1-9][0-9]{0,15}))?$`)

// ShardStart is the start comment of a placed shard: the shard's name, the
// instance and the payload, the JSON array of its arguments as written.
// Signals is what a browser sends for the instance's scope, from the signal
// table: a JSON object of [TYPE, value] by identity, "" for none. Live is
// the generation of a live shard's word live=GEN, "" for a shard that is
// not live.
type ShardStart struct {
	Name     string
	Instance string
	Payload  string
	Signals  string
	Live     string
}

// RuntimeScripts returns the attributes, by name in lower case, of each of
// the runtime's own script elements of html, in document order: what a page
// announces to the runtime stands on them (ownScripts in
// browser/ownScript.js). They are the script elements, however written,
// whose src is the URL of the runtime the page runs; one shown as text, in a
// comment or in a template's content is no element of the document.
//
// The page runs the runtime at each URL (runtimeURL) that a script element
// of type module loads, and each reads the elements of its own URL alone.
// Of several, as the runtime directory's beside the plain path's, the
// answer is for the first whose elements agree on a token, which is the one
// that binds markers, else for the first.
func RuntimeScripts(html string) []map[string]string {
	var loaded []string
	byURL := map[string][]map[string]string{}
	for seg := range segments(html) {
		if seg.kind != tagSegment || seg.templates > 0 || seg.name != "script" {
			continue
		}
		attrs := tagAttributes(seg.text)
		src := runtimeURL(attrs["src"])
		if src == "" {
			continue
		}
		byURL[src] = append(byURL[src], attrs)
		if strings.EqualFold(strings.TrimSpace(attrs["type"]), "module") && !slices.Contains(loaded, src) {
			loaded = append(loaded, src)
		}
	}
	for _, src := range loaded {
		if agreedToken(byURL[src]) != "" {
			return byURL[src]
		}
	}
	if len(loaded) == 0 {
		return nil
	}
	return byURL[loaded[0]]
}

// runtimePath is the path of the runtime, in the runtime directory or at the
// plain path.
var runtimePath = regexp.MustCompile(`^` + AssetsPath + `(?:runtime-[0-9a-f]{24}/)?runtime\.js$`)

// runtimeURL returns the path of the runtime that src, the src of a script
// element, names, or "" when it names none. It reads src as a browser's URL
// parser does, without its query and fragment, against https://localhost/:
// the page's address and base element are not known here, and ui.Scripts
// writes a path from the root, which reads alike against any.
func runtimeURL(src string) string {
	src = strings.TrimFunc(src, func(r rune) bool { return r <= ' ' })
	src = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(src)
	if end := strings.IndexAny(src, "?#"); end >= 0 {
		src = src[:end]
	}
	ref, err := url.Parse(strings.ReplaceAll(src, `\`, "/"))
	if err != nil {
		return ""
	}
	root := &url.URL{Scheme: "https", Host: "localhost", Path: "/"}
	u := root.ResolveReference(ref)
	if path := u.EscapedPath(); u.Scheme == root.Scheme && strings.EqualFold(u.Host, root.Host) && runtimePath.MatchString(path) {
		return path
	}
	return ""
}

// PageToken returns the token the runtime's script elements of html
// (RuntimeScripts) announce, or "" when there is none, when they disagree or
// when one of them announces none: the runtime then binds nothing.
func PageToken(html string) string { return agreedToken(RuntimeScripts(html)) }

// agreedToken returns the one token that every element of scripts announces,
// or "" (readToken in browser/ownScript.js).
func agreedToken(scripts []map[string]string) string {
	token := ""
	for i, attrs := range scripts {
		announced := attrs["data-templstack-token"]
		if announced == "" || i > 0 && announced != token {
			return ""
		}
		token = announced
	}
	return token
}

// ShardStarts returns the start comments of the shards placed in html that
// carry token, in document order, nested ones included; with token "" those
// written without a token. A start comment of another token, or one the
// runtime would refuse as malformed, is skipped. An argument [id] is
// replaced by its entry in the signal table of html with token, as the
// runtime resolves it; one the table lacks stays [id]. Signals holds the
// table's entries of the instance's scope; a render without a table, whose
// markers carry their captures, gives none.
func ShardStarts(html, token string) []ShardStart {
	entries := TableEntries(html, token)
	scoped := scopedSignals(entries)
	var starts []ShardStart
	for seg := range segments(html) {
		if seg.kind != commentSegment || seg.templates > 0 {
			continue
		}
		spec, ok := strings.CutPrefix(seg.text, "ts# "+tokenField(token))
		if !ok {
			continue
		}
		if s, ok := readShardStart(spec); ok {
			s.Payload = resolveArguments(s.Payload, entries)
			s.Signals = scoped[s.Instance]
			starts = append(starts, s)
		}
	}
	return starts
}

// ReadOutcome reads member o of the answer to a submission in place, the
// failed submission it gives back, as the runtime does (parseOutcome in
// browser/signalTable.js): exactly one [NAME, KEY, TEXTS, INPUT]. It returns
// TEXTS, the texts sent back by field path, and false for any other value.
func ReadOutcome(member jsontext.Value) (texts map[string][]string, ok bool) {
	var list, parts []jsontext.Value
	if json.Unmarshal(member, &list) != nil || len(list) != 1 || !formOutcomesOK(list) {
		return nil, false
	}
	if json.Unmarshal(list[0], &parts) != nil || json.Unmarshal(parts[2], &texts) != nil {
		return nil, false
	}
	return texts, true
}

// tokenField returns token followed by the space that ends it, "" for no
// token.
func tokenField(token string) string {
	if token == "" {
		return ""
	}
	return token + " "
}

// readShardStart reads the fields of a shard's start comment after its kind
// and token, NAME INSTANCE [WORD...] PAYLOAD, by the rule the runtime's
// readShardMarker follows.
func readShardStart(spec string) (ShardStart, bool) {
	fields := strings.Split(spec, " ")
	if len(fields) < 3 || fields[0] == "" || !InstanceForm.MatchString(fields[1]) {
		return ShardStart{}, false
	}
	s := ShardStart{Name: fields[0], Instance: fields[1]}
	at := len(fields[0]) + len(fields[1]) + 2
	last := 0
	var words []string
	for _, field := range fields[2:] {
		if strings.HasPrefix(field, "[") {
			break
		}
		rank, ok := wordRank(field, words)
		if !ok || rank <= last {
			return ShardStart{}, false
		}
		last = rank
		words = append(words, field)
		if gen, live := strings.CutPrefix(field, "live="); live {
			s.Live = gen
		}
		at += len(field) + 1
	}
	if at > len(spec) {
		return ShardStart{}, false
	}
	s.Payload = spec[at:]
	if v := jsontext.Value(s.Payload); !v.IsValid() || v.Kind() != '[' {
		return ShardStart{}, false
	}
	return s, true
}

// wordRank returns the rank of the option word field, and whether it is
// well formed, known, in range and not among earlier.
func wordRank(field string, earlier []string) (int, bool) {
	m := wordForm.FindStringSubmatch(field)
	if m == nil {
		return 0, false
	}
	for _, w := range shardWords {
		if w.word != m[1] || w.number != (m[2] != "") {
			continue
		}
		if w.number {
			n, err := strconv.ParseInt(m[2], 10, 64)
			if err != nil || n < w.min || n > w.max {
				return 0, false
			}
		}
		repeated := slices.ContainsFunc(earlier, func(e string) bool { return strings.SplitN(e, "=", 2)[0] == w.word })
		return w.rank, !repeated
	}
	return 0, false
}

// ServerEvents returns the server events the window handlers of html that
// carry token listen to, the handlers whose marker carries the option
// server, sorted, each once.
func ServerEvents(html, token string) []string {
	var events []string
	for seg := range segments(html) {
		if seg.kind != tagSegment || seg.templates > 0 {
			continue
		}
		for _, a := range attributes(seg.text) {
			if !strings.HasPrefix(strings.ToLower(a.name), markerPrefix) {
				continue
			}
			fields := strings.Split(strings.Trim(a.value, `"'`), " ")
			if len(fields) < 4 || fields[0] != token || fields[1] != "w" {
				continue
			}
			name, options, _ := strings.Cut(fields[2], "/")
			if slices.Contains(strings.Split(options, ","), "server") && !slices.Contains(events, name) {
				events = append(events, name)
			}
		}
	}
	slices.Sort(events)
	return events
}

// StripFramework returns html without what the framework owns: the marker
// comments, the signal table and the data-ts- attributes that carry token (every one when
// token is ""), every attribute named data-templstack or starting with
// data-templstack- (those of browser/testdata/protocol.json and any later
// one), the runtime's script element (in the runtime directory or at the
// plain path) and recover.js's, the preload links of ui.Scripts and the
// stylesheet's link element. Everything else stays as written: a marker of
// another token is data, and so is what stands in raw text (rawText), which
// the browser reads as text and may show. A template's content is cleaned as
// the rest: the runtime binds none of it, but its comments and attributes
// are markup, which no visitor reads.
func StripFramework(html, token string) string {
	var b strings.Builder
	skipScript := false
	for seg := range segments(html) {
		switch {
		case skipScript:
			// The framework's script element up to its end tag.
			skipScript = !(seg.kind == endTagSegment && indexASCIIFold(seg.text, "</script") == 0)
		case seg.kind == commentSegment && frameworkComment(seg.text, token):
		case seg.kind == commentSegment:
			b.WriteString(seg.raw)
		case seg.kind == tagSegment && (runtimeScript(seg.text) || strings.HasPrefix(seg.text, RecoverScriptPrefix)):
			skipScript = true
		case seg.kind == tagSegment && (strings.HasPrefix(seg.text, StylesheetStart) || strings.HasPrefix(seg.text, ModulePreloadStart)):
		case seg.kind == tagSegment:
			b.WriteString(stripAttributes(seg.text, token))
		default:
			b.WriteString(seg.text)
		}
	}
	return b.String()
}

// runtimeScript reports whether tag, as written, is the start tag of the
// runtime's script element that StripFramework takes out: in the runtime
// directory, as ui.Scripts writes it, or at the plain path. What a page
// announces is read from RuntimeScripts instead.
func runtimeScript(tag string) bool {
	return strings.HasPrefix(tag, RuntimeScriptPrefix) || strings.HasPrefix(tag, PlainRuntimeScriptStart)
}

// frameworkComment reports whether data, a comment's text, is a marker
// comment that carries token, or any marker comment for token "".
func frameworkComment(data, token string) bool {
	for _, kind := range markerKinds {
		if token == "" {
			if strings.HasPrefix(data, kind+" ") || data == "/"+kind || strings.HasPrefix(data, "/"+kind+" ") {
				return true
			}
			continue
		}
		// A block's end comment may carry the identities of its state.
		if data == kind+" "+token || strings.HasPrefix(data, kind+" "+token+" ") || data == "/"+kind+" "+token || strings.HasPrefix(data, "/"+kind+" "+token+" ") {
			return true
		}
	}
	return false
}

// stripAttributes returns the tag without the framework's attributes.
func stripAttributes(tag, token string) string {
	var b strings.Builder
	last := 0
	for _, a := range attributes(tag) {
		name := strings.ToLower(a.name)
		value := strings.Trim(a.value, `"'`)
		own := name == attributePrefix || strings.HasPrefix(name, attributePrefix+"-") ||
			strings.HasPrefix(name, markerPrefix) && (token == "" || strings.HasPrefix(value, token+" "))
		if own {
			b.WriteString(tag[last:a.start])
			last = a.end
		}
	}
	b.WriteString(tag[last:])
	return b.String()
}
