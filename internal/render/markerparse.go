package render

import (
	"encoding/json/jsontext"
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
// into text, comments and tags (segments) also serves PlaceTable, which a
// page render calls: every reader and PlaceTable cut a document alike. The
// runtime walks the document's nodes, so what it cannot reach is nothing to
// a reader either: the text of a raw text element (rawText) and the content
// of a template element, which is no part of the document's tree.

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

// PageToken returns the token the runtime's script element of html (in the
// runtime directory or at the plain path) announces, or "" when there is
// none.
func PageToken(html string) string {
	for seg := range segments(html) {
		if seg.kind != tagSegment || seg.templates > 0 || !runtimeScript(seg.text) {
			continue
		}
		for _, a := range attributes(seg.text) {
			if strings.EqualFold(a.name, "data-templstack-token") {
				return strings.Trim(a.value, `"'`)
			}
		}
	}
	return ""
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

// runtimeScript reports whether tag opens the runtime's script element: in
// the runtime directory, as ui.Scripts writes it, or at the plain path.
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

// attribute is an attribute of a start tag: its name, its value as written
// (quotes included, "" for none) and the span it takes in the tag, the
// white space before it included.
type attribute struct {
	name, value string
	start, end  int
}

// attributes returns the attributes of tag, a start tag as written, cut as
// the HTML parser cuts them.
func attributes(tag string) []attribute {
	var out []attribute
	i := 1
	for i < len(tag) && !isSpaceByte(tag[i]) && tag[i] != '>' && tag[i] != '/' {
		i++ // the element's name
	}
	for i < len(tag) {
		start := i
		for i < len(tag) && (isSpaceByte(tag[i]) || tag[i] == '/') {
			i++
		}
		if i >= len(tag) || tag[i] == '>' {
			break
		}
		nameStart := i
		i++ // an "=" where a name starts is its first character
		for i < len(tag) && !isSpaceByte(tag[i]) && tag[i] != '=' && tag[i] != '>' && tag[i] != '/' {
			i++
		}
		a := attribute{name: tag[nameStart:i], start: start}
		j := i
		for j < len(tag) && isSpaceByte(tag[j]) {
			j++
		}
		if j < len(tag) && tag[j] == '=' {
			j++
			for j < len(tag) && isSpaceByte(tag[j]) {
				j++
			}
			valueStart := j
			switch {
			case j < len(tag) && (tag[j] == '"' || tag[j] == '\''):
				end := strings.IndexByte(tag[j+1:], tag[j])
				if end < 0 {
					j = len(tag)
				} else {
					j += end + 2
				}
			default:
				for j < len(tag) && !isSpaceByte(tag[j]) && tag[j] != '>' {
					j++
				}
			}
			a.value = tag[valueStart:j]
			i = j
		}
		a.end = i
		out = append(out, a)
	}
	return out
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

// The kinds of the segments of a document.
const (
	textSegment    = iota // text, raw text, anything else, as written
	commentSegment        // a comment: text holds what is between <!-- and -->
	tagSegment            // a start tag as written
	endTagSegment         // an end tag as written
)

type segment struct {
	kind int
	text string
	raw  string // the segment as written: a comment with its delimiters
	at   int    // where the segment starts in html
	// name is a tag's element name, lower-case; templates how many template
	// elements' contents the segment stands in, a template's own tags
	// counted outside it.
	name      string
	templates int
}

// rawText are the elements whose content a browser with scripting on, as
// the runtime's is, parses as text up to their end tag; plaintext holds the
// rest of the document. A marker, a table or an end tag inside one is text
// to the runtime, so to every reader here and to PlaceTable.
var rawText = []string{"script", "style", "textarea", "title", "noscript", "xmp", "noembed", "noframes", "iframe", "plaintext"}

// segments returns html cut into text, comments and tags, in order; joined,
// they give html back. A template's content is counted by its tags alone, as
// PlaceTable always counted it: one in foreign content (svg, math), which is
// no template to the HTML parser, counts as one too.
func segments(html string) func(yield func(segment) bool) { return segmentsBy(html, rawText) }

// segmentsBy is segments with raw as the raw text elements.
func segmentsBy(html string, raw []string) func(yield func(segment) bool) {
	return func(yield func(segment) bool) {
		templates := 0
		// plain is a segment of kind whose text is html[i:i+n].
		plain := func(kind, i, n int) segment {
			return segment{kind: kind, text: html[i : i+n], raw: html[i : i+n], at: i, templates: templates}
		}
		for i := 0; i < len(html); {
			lt := strings.IndexByte(html[i:], '<')
			if lt != 0 {
				end := len(html)
				if lt > 0 {
					end = i + lt
				}
				if !yield(plain(textSegment, i, end-i)) {
					return
				}
				i = end
				continue
			}
			rest := html[i:]
			switch {
			case strings.HasPrefix(rest, "<!--"):
				data, size, closed := CommentAt(rest)
				if !closed {
					yield(plain(textSegment, i, len(rest)))
					return
				}
				if !yield(segment{kind: commentSegment, text: data, raw: rest[:size], at: i, templates: templates}) {
					return
				}
				i += size
			case len(rest) > 2 && rest[1] == '/' && isLetter(rest[2]):
				end := tagEnd(rest)
				name := tagName(rest[2:end])
				if name == "template" && templates > 0 {
					templates--
				}
				seg := plain(endTagSegment, i, end)
				seg.name = name
				if !yield(seg) {
					return
				}
				i += end
			case len(rest) > 1 && isLetter(rest[1]):
				end := tagEnd(rest)
				seg := plain(tagSegment, i, end)
				seg.name = tagName(rest[1:end])
				if !yield(seg) {
					return
				}
				i += end
				name := seg.name
				if name == "template" {
					templates++
				}
				if !slices.Contains(raw, name) {
					continue
				}
				stop := RawTextEnd(html[i:], name)
				if stop < 0 || name == "plaintext" {
					stop = len(html) - i
				}
				if stop > 0 && !yield(plain(textSegment, i, stop)) {
					return
				}
				i += stop
			case len(rest) > 1 && strings.IndexByte("!?/", rest[1]) >= 0:
				// A doctype or a malformed comment: up to the first ">".
				end := strings.IndexByte(rest, '>') + 1
				if end == 0 {
					end = len(rest)
				}
				if !yield(plain(textSegment, i, end)) {
					return
				}
				i += end
			default:
				if !yield(plain(textSegment, i, 1)) {
					return
				}
				i++
			}
		}
	}
}

// CommentAt reads the comment that starts rest, at "<!--", as the HTML
// parser does: "<!-->" and "<!--->" are empty comments, and a comment ends
// at the first "-->" or "--!>". It returns the comment's text, its length
// as written, and false when it is not closed.
func CommentAt(rest string) (data string, size int, closed bool) {
	switch {
	case strings.HasPrefix(rest, "<!-->"):
		return "", len("<!-->"), true
	case strings.HasPrefix(rest, "<!--->"):
		return "", len("<!--->"), true
	}
	body := rest[4:]
	// One pass over the comment: a search for each end through the rest of
	// the document would be quadratic in a page of many comments.
	for end := 0; ; end++ {
		dashes := strings.Index(body[end:], "--")
		if dashes < 0 {
			return "", 0, false
		}
		end += dashes
		switch after := body[end+2:]; {
		case strings.HasPrefix(after, ">"):
			return body[:end], 4 + end + len("-->"), true
		case strings.HasPrefix(after, "!>"):
			return body[:end], 4 + end + len("--!>"), true
		}
	}
}

// RawTextEnd returns the index in s of the end tag of the raw text element
// name, "</name" before white space, "/" or ">", regardless of ASCII case,
// or -1. Any other "</name", as in "</stylex>" or at the end of s, is text
// to the HTML parser, and what follows it still raw text.
func RawTextEnd(s, name string) int {
	for from := 0; ; {
		k := indexASCIIFold(s[from:], "</"+name)
		if k < 0 {
			return -1
		}
		end := from + k + len("</") + len(name)
		if end < len(s) && (isSpaceByte(s[end]) || s[end] == '/' || s[end] == '>') {
			return from + k
		}
		from = end
	}
}

// indexASCIIFold returns the index of the first sub, lower-case ASCII, in s
// regardless of ASCII case, or -1.
func indexASCIIFold(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := 0; j < len(sub) && match; j++ {
			c := s[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			match = c == sub[j]
		}
		if match {
			return i
		}
	}
	return -1
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// tagEnd returns the length of the tag that starts tag, a start or an end
// tag: up to its ">" outside a quoted attribute value, or all of tag. As to
// the HTML parser, a quote opens a value only right after the "=" of an
// attribute's name: elsewhere, as in `a==">` or `="`, it is a character.
func tagEnd(tag string) int {
	const (
		element   = iota // in the element's name
		between          // before an attribute's name
		name             // in it
		afterName        // in white space after it
		equals           // after its "=", before the value
		value            // in an unquoted value
	)
	at := element
	for j := 2; j < len(tag); j++ {
		c := tag[j]
		space := isSpaceByte(c)
		switch {
		case c == '>':
			return j + 1
		case at == equals && (c == '"' || c == '\''):
			k := strings.IndexByte(tag[j+1:], c)
			if k < 0 {
				return len(tag)
			}
			j += k + 1
			at = between
		case at == equals:
			if !space {
				at = value
			}
		case at == value:
			if space {
				at = between
			}
		case c == '/' || at == element && space:
			at = between
		case at == name && space:
			at = afterName
		case c == '=' && (at == name || at == afterName):
			at = equals
		case at != element && !space:
			at = name
		}
	}
	return len(tag)
}
