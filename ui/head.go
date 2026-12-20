package ui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"html"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// headKey is the context key of a page render's headState.
type headKey struct{}

// headState is what a page render knows of the head attribute: Scripts
// writes a placeholder, which the render replaces with the digest once the
// whole page is rendered and the head known.
type headState struct {
	attr string // the placeholder attribute as written, "" until Scripts runs
	// visitor is the visitor's attribute as written (visitorAttribute),
	// which the digest leaves out: one visitor's page can replace another's.
	visitor string
	// used reports that ui.Head ran; blocks are what each call held, in
	// render order (see pagehead.go).
	used   bool
	blocks [][]headElement
	// view reports the render of a view navigation's frame document
	// (viewSlotKey), whose head region placeHead writes in two parts;
	// afterRegion is how many blocks were added before the page region
	// closed (PageRegion), the rest after it.
	view        bool
	afterRegion int
	// regionStart and regionEnd are the comments PageRegion wrote around
	// the page region, regions how many times it did; frame is the frame
	// digest the render computed (frameDigest), "" for none.
	regionStart, regionEnd string
	regions                int
	frame                  string
	// flashed reports that the request's render got a flash (flashShown).
	flashed bool
	// parts are the frame's parts in development mode (frameParts), "" in
	// production.
	parts string
	// scripts and styles report that the render wrote ui.Scripts and
	// ui.Styles, or that the framework's document will (firstCall).
	scripts, styles bool
	// plain reports the render of a csr=false page (noRuntime): placeHead
	// writes its head's elements without the head region's comments.
	plain bool
}

// withHead returns ctx for a page render that fills in the head digest.
func withHead(ctx context.Context) (context.Context, *headState) {
	hs := &headState{view: ctx.Value(viewSlotKey{}) != nil, plain: noRuntime(ctx)}
	return context.WithValue(ctx, headKey{}, hs), hs
}

// headAttribute returns the head attribute of the framework's script
// element: in a page render a placeholder, which finishHead replaces;
// elsewhere nothing. The placeholder is the render's token reversed: the
// token is random per render and never given to page code, so content
// cannot hold the placeholder by accident or on purpose, and reversed it
// differs from the token that markers and the token attribute carry.
func headAttribute(ctx context.Context) string {
	hs, ok := ctx.Value(headKey{}).(*headState)
	rc := render.From(ctx)
	if !ok || rc == nil {
		return ""
	}
	token := []byte(rc.Token())
	slices.Reverse(token)
	hs.attr = ` data-templstack-head="` + string(token) + `"`
	return hs.attr
}

// finishHead writes the head region of the rendered page (placeHead), then
// replaces the placeholder with the digest of its head, computed without
// the placeholder and without the render's token wherever it occurs, with
// the response's policy (responsePolicy) folded in, and the frame digest
// (hs.frame) as data-templstack-frame when there is one, and
// data-templstack-flashed when the render got a flash (hs.flashed), and
// data-templstack-keepstate with render.KeepState on. A page
// without a head element gets none of them: the browser then loads it as a
// document. The error is placeHead's.
func finishHead(html []byte, hs *headState, rc *render.Context, policy string) ([]byte, error) {
	html, err := placeHead(html, hs, rc)
	if err != nil || hs.attr == "" {
		return html, err
	}
	// Without the placeholder, then the render's token wherever it is: on
	// the framework's script element, and in the marker attributes and
	// comments of reactive values, which a head element may carry too (a
	// reactive theme-color, a reactive stylesheet href). Each render has its
	// own token, so with it no two renders of a page would compare equal.
	// The fallback for a head that cannot be scanned hashes this form too.
	attr := ""
	if digest, found := headDigest(html, hs.attr, rc.Token(), hs.visitor); found {
		attr = ` data-templstack-head="` + withPolicy(digest, policy) + `"`
		if hs.frame != "" {
			attr += ` data-templstack-frame="` + hs.frame + `"`
		}
		if hs.flashed {
			attr += ` data-templstack-flashed`
		}
		if render.KeepState {
			attr += ` data-templstack-keepstate`
		}
		if hs.parts != "" {
			attr += ` data-templstack-frameparts="` + strings.ReplaceAll(hs.parts, `"`, "&#34;") + `"`
		}
	}
	return bytes.ReplaceAll(html, []byte(hs.attr), []byte(attr)), nil
}

// nonceSource is a nonce source of a Content-Security-Policy, whose value
// differs per render.
var nonceSource = regexp.MustCompile(`(?i)'nonce-[^']*'`)

// responsePolicy returns what of the response headers h governs the page
// as a whole: the values of Content-Security-Policy, without nonce
// sources, and of X-Frame-Options; "" when neither is set. Two pages with
// different policies must not be shown in place of each other, since the
// policy of the document on screen would hold for the second.
func responsePolicy(h http.Header) string {
	var b strings.Builder
	for _, v := range h.Values("Content-Security-Policy") {
		b.WriteString("csp\x00" + nonceSource.ReplaceAllString(v, "") + "\x00")
	}
	for _, v := range h.Values("X-Frame-Options") {
		b.WriteString("xfo\x00" + v + "\x00")
	}
	return b.String()
}

// withPolicy returns digest with policy, as responsePolicy writes it,
// folded in; without a policy, digest itself.
func withPolicy(digest, policy string) string {
	if policy == "" {
		return digest
	}
	sum := sha256.Sum256([]byte(digest + "\x00" + policy))
	return hex.EncodeToString(sum[:12])
}

// headDigest returns the digest of the head of the rendered document doc:
// what in it affects rendering and behavior, and has to be the same on two
// pages for the browser to swap one for the other in place. It is the
// head's markup as rendered, from after <head...> to before </head> (or,
// when that is missing, <body> or the end of the document), with white
// space between elements collapsed, and without:
//
//   - comments and title elements;
//   - descriptive meta elements: those without http-equiv whose name,
//     property and itemprop attributes are all descriptive (see
//     descriptiveNames). Every other meta counts: http-equiv ones (a
//     security policy, a refresh), viewport, referrer, color-scheme,
//     theme-color, charset;
//   - link elements that load no stylesheet: see linkCounts;
//   - the script element of recover.js (recoverScript);
//   - the value of a nonce attribute on script, style and link, which
//     differs per request: its presence counts. The head is never swapped,
//     so the nonce of the document on screen is the one that holds.
//
// Markup inside a tag counts as written: attribute order and white space
// inside tags make heads different. Inline script or style text counts too,
// so text that differs per request makes every page's digest different and
// links load documents: per-request data belongs in the body.
//
// removed are strings taken out of doc first, every occurrence of each in
// turn, an empty one skipped: finishHead passes the per-render attributes
// of the framework's script element and the render's token. Only what the
// scan reads is copied (scanHeadWithout).
//
// The scan is a small tokenizer, not an HTML parser: comments, quoted
// attribute values, the raw text of script, style, title, textarea and
// noscript, and a template's content (nested templates counted), before
// the head as inside it; a template's content counts as written. It
// compares names in ASCII case only, on the document's own bytes, and is
// linear in the document. A head
// it cannot scan, such as one with an unclosed comment or quote, gets the
// digest of the document's raw bytes, so two such documents compare equal
// only when identical: the answer to a navigation, which leaves out the
// preload links of Scripts, then differs from the document answer, and a
// navigation to such a page loads a document. found is false for a document without a head element before
// its body.
func headDigest(doc []byte, removed ...string) (digest string, found bool) {
	s, whole := scanHeadWithout(doc, removed)
	if !s.found {
		return "", false
	}
	canon := s.canon
	if !s.ok {
		canon = append([]byte("raw\x00"), whole...)
	}
	sum := sha256.Sum256(canon)
	return hex.EncodeToString(sum[:12]), true
}

// rawText are the elements whose content is text up to their end tag.
var rawText = map[string]bool{"script": true, "style": true, "title": true, "textarea": true, "noscript": true}

// headScan is what scanHead learns of a document's head.
type headScan struct {
	canon []byte // the canonical form, which headDigest hashes
	found bool   // the document has a head element before its body
	ok    bool   // the head could be scanned
	text  bool   // the head holds text other than white space
	// spans are the title and descriptive meta elements of the head, in
	// document order: what the head region (pagehead.go) takes from it.
	spans []headSpan
	start int // where the head starts: its start tag
	end   int // where the head ends: its end tag, the body's start tag or the end of the document
}

// headSpan is one element of the head, at doc[start:end], end tag included.
type headSpan struct {
	start, end int
	tag        tag
}

// headWindow is how many bytes of a document the head scan reads first,
// then eight times as many, and so on: the head is at the start of a
// page, whose body may be megabytes long.
var headWindow = 8 << 10

// scanHead scans doc's head: its canonical form and, when found and ok,
// the spans and end of the head.
func scanHead(doc []byte) headScan {
	s, _ := scanHeadWithout(doc, nil)
	return s
}

// scanHeadWithout is scanHead of whole, doc with every occurrence of each
// of removed taken out in turn, the empty ones skipped. It scans prefixes
// of whole first (headWindow): a scan that reads within a prefix is the
// scan of the whole document, and every search that runs past the
// prefix's end leaves the scan not ok or ending at that end. Only when the
// head does not end within a prefix, or cannot be scanned there, is whole
// made and scanned; whole is nil otherwise.
func scanHeadWithout(doc []byte, removed []string) (s headScan, whole []byte) {
	for size := headWindow; size < len(doc); size *= 8 {
		prefix := without(doc[:size], removed, true)
		if s := scanHeadIn(prefix); s.ok && s.end < len(prefix) {
			return s, nil
		}
	}
	whole = without(doc, removed, false)
	return scanHeadIn(whole), whole
}

// without returns doc with every occurrence of each of removed taken out
// in turn, the empty ones skipped. For a prefix of a document, each string
// of n bytes taken out also takes the last n-1 bytes, which may hold an
// occurrence cut short: what remains is a prefix of the whole document
// with the strings taken out.
func without(doc []byte, removed []string, prefix bool) []byte {
	for _, r := range removed {
		if r == "" {
			continue
		}
		doc = bytes.ReplaceAll(doc, []byte(r), nil)
		if prefix {
			doc = doc[:max(0, len(doc)-(len(r)-1))]
		}
	}
	return doc
}

// scanHeadIn is scanHead reading all of doc.
func scanHeadIn(doc []byte) (s headScan) {
	// Lower case for A to Z only, into a copy of the same length: every
	// position found in lower is a position in doc. bytes.ToLower would
	// change the length of non-ASCII text and of invalid UTF-8.
	lower := asciiLower(doc)
	hasHead := bytes.Contains(lower, []byte("<head"))
	var out bytes.Buffer
	inHead := false
	unreadable := func() headScan { return headScan{found: inHead || hasHead} }
	for i := 0; i < len(doc); {
		if doc[i] != '<' {
			j := bytes.IndexByte(doc[i:], '<')
			if j < 0 {
				j = len(doc) - i
			}
			if inHead {
				if text := strings.Join(strings.Fields(string(doc[i:i+j])), " "); text != "" {
					out.WriteString("text " + text + "\x00")
					s.text = true
				}
			}
			i += j
			continue
		}
		n, ok := nonElement(lower[i:])
		if !ok {
			return unreadable()
		}
		if n > 0 {
			i += n
			continue
		}
		tag, ok := scanTag(doc, lower, i)
		if !ok {
			return unreadable()
		}
		switch {
		case !inHead && !tag.closing && tag.name == "head":
			inHead = true
			s.start = i
			i = tag.end
			continue
		case !inHead && tag.name == "body":
			return headScan{ok: true} // no head before the body
		case inHead && (tag.closing && tag.name == "head" || !tag.closing && tag.name == "body"):
			s.canon, s.found, s.ok, s.end = out.Bytes(), true, true, i
			return s
		}
		// The raw text of script, style and the like is skipped as a whole,
		// before the head too, so markup inside it is never read as tags.
		// So is a template's content: a title in it is not the document's.
		content, next := "", tag.end
		raw := !tag.closing && (rawText[tag.name] || tag.name == "template")
		if raw {
			close, after, ok := contentEnd(doc, lower, tag)
			if !ok {
				return unreadable()
			}
			content = string(doc[tag.end:close])
			if strings.TrimSpace(content) == "" {
				content = "" // white space only, as between elements
			}
			next = after
		}
		switch {
		case !inHead:
		case tag.counts():
			out.WriteString("tag ")
			out.Write(tag.text(doc, i))
			if raw {
				out.WriteString("\x00raw " + content + "\x00end " + tag.name)
			}
			out.WriteByte(0)
		case !tag.closing && (tag.name == "title" || tag.name == "meta"):
			s.spans = append(s.spans, headSpan{start: i, end: next, tag: tag})
		}
		i = next
	}
	// The document ended inside the head: what was scanned is the head.
	s.canon, s.found, s.ok, s.end = out.Bytes(), inHead, true, len(doc)
	return s
}

// nonElement returns the length of the comment, declaration or processing
// instruction that rest, in lower case, starts with, 0 when it starts with
// none; ok is false for one that is not closed.
func nonElement(rest []byte) (n int, ok bool) {
	switch {
	case bytes.HasPrefix(rest, []byte("<!--")):
		end := bytes.Index(rest[4:], []byte("-->"))
		return 4 + end + 3, end >= 0
	case bytes.HasPrefix(rest, []byte("<!")), bytes.HasPrefix(rest, []byte("<?")):
		end := bytes.IndexByte(rest, '>')
		return end + 1, end >= 0
	}
	return 0, true
}

// contentEnd returns, for the start tag t of a raw text element or a
// template, where its content ends (its end tag) and the offset after that
// end tag; ok is false when it is not closed. A template's content ends at
// the end tag that matches it: nested templates count, and comments and raw
// text inside it are skipped, so a </template> there does not end it.
func contentEnd(doc, lower []byte, t tag) (close, after int, ok bool) {
	if t.name != "template" {
		close := bytes.Index(lower[t.end:], []byte("</"+t.name))
		if close < 0 {
			return 0, 0, false
		}
		closeEnd := bytes.IndexByte(lower[t.end+close:], '>')
		if closeEnd < 0 {
			return 0, 0, false
		}
		return t.end + close, t.end + close + closeEnd + 1, true
	}
	depth := 1
	for i := t.end; ; {
		j := bytes.IndexByte(lower[i:], '<')
		if j < 0 {
			return 0, 0, false
		}
		i += j
		n, ok := nonElement(lower[i:])
		if !ok {
			return 0, 0, false
		}
		if n > 0 {
			i += n
			continue
		}
		inner, ok := scanTag(doc, lower, i)
		if !ok {
			return 0, 0, false
		}
		start := i
		i = inner.end
		switch {
		case inner.name == "template" && inner.closing:
			if depth--; depth == 0 {
				return start, inner.end, true
			}
		case inner.name == "template":
			depth++
		case !inner.closing && rawText[inner.name]:
			if _, i, ok = contentEnd(doc, lower, inner); !ok {
				return 0, 0, false
			}
		}
	}
}

// tag is one start or end tag of a document.
type tag struct {
	end     int    // the offset after its '>'
	name    string // in lower case
	closing bool
	attrs   []attr
}

// attr is one attribute of a tag: its name and value in lower case, the
// value with character references decoded, and where the value is in the
// document; valueStart is -1 for an attribute without a value.
type attr struct {
	name, value          string
	valueStart, valueEnd int
}

// get returns the lower-case value of the attribute name, and whether the
// tag has it.
func (t tag) get(name string) (string, bool) {
	for _, a := range t.attrs {
		if a.name == name {
			return a.value, true
		}
	}
	return "", false
}

// counts reports whether the tag is part of the head's digest.
func (t tag) counts() bool {
	switch t.name {
	case "title":
		return false
	case "link":
		return t.linkCounts()
	case "meta":
		return t.metaCounts()
	case "script":
		// recover.js (recoverScript) acts only when a page loads as a
		// document, and the answer to a form's submission leaves it out.
		src, _ := t.get("src")
		return src != AssetsPath+runtimeDir()+"/recover.js"
	}
	return true
}

// linkCounts reports whether a link element counts: a stylesheet, by rel
// (also among other tokens, as in "alternate stylesheet"), by as="style",
// or by an event attribute such as the onload that turns a preload into a
// stylesheet. Other links (icons, canonical, alternate, manifest, preloads
// of scripts and fonts, modulepreload, a link without rel) change nothing
// on the page shown.
func (t tag) linkCounts() bool {
	rel, _ := t.get("rel")
	as, _ := t.get("as")
	return slices.Contains(strings.Fields(rel), "stylesheet") || strings.TrimSpace(as) == "style" ||
		slices.ContainsFunc(t.attrs, func(a attr) bool { return strings.HasPrefix(a.name, "on") })
}

// The meta elements that only describe the page. To decide for a name not
// listed: does it change how the page behaves or renders (a policy, a
// viewport, a color, a refresh, a capability of the device)? Then it is not
// descriptive and counts; when in doubt it counts, as a link that is not
// shown in place costs only a document load.
var (
	descriptiveNames = map[string]bool{
		"description": true, "keywords": true, "author": true, "generator": true, "robots": true,
		"title": true, "application-name": true, "google-site-verification": true,
		"apple-mobile-web-app-title": true,
	}
	descriptivePrefixes = []string{
		"og:", "twitter:", "article:", "profile:", "book:", "music:", "video:", "product:",
		"citation_", "dc.", "dcterms.", "msapplication-",
	}
)

// descriptiveName reports whether a meta name or property describes the
// page only.
func descriptiveName(v string) bool {
	v = strings.TrimSpace(v)
	return descriptiveNames[v] ||
		slices.ContainsFunc(descriptivePrefixes, func(prefix string) bool { return strings.HasPrefix(v, prefix) })
}

// metaCounts reports whether a meta element counts: it is left out only
// when it has no http-equiv and every one of its name, property and
// itemprop attributes is descriptive (any itemprop is). A meta with none of
// them, such as charset, counts.
func (t tag) metaCounts() bool {
	if _, ok := t.get("http-equiv"); ok {
		return true
	}
	seen := false
	for _, a := range t.attrs {
		switch a.name {
		case "itemprop":
			seen = true
		case "name", "property":
			seen = true
			if !descriptiveName(a.value) {
				return true
			}
		}
	}
	return !seen
}

// text returns the tag as written at doc[i:], without the value of a nonce
// attribute on script, style and link.
func (t tag) text(doc []byte, i int) []byte {
	if t.name != "script" && t.name != "style" && t.name != "link" {
		return doc[i:t.end]
	}
	for _, a := range t.attrs {
		if a.name == "nonce" && a.valueStart >= 0 {
			return append(bytes.Clone(doc[i:a.valueStart]), doc[a.valueEnd:t.end]...)
		}
	}
	return doc[i:t.end]
}

// scanTag reads the tag that starts at doc[i], '<'; ok is false for a tag
// without its '>'.
func scanTag(doc, lower []byte, i int) (t tag, ok bool) {
	j := i + 1
	if j < len(doc) && doc[j] == '/' {
		t.closing = true
		j++
	}
	start := j
	for j < len(doc) && !isSpaceByte(doc[j]) && doc[j] != '>' && doc[j] != '/' {
		j++
	}
	t.name = string(lower[start:j])
	for j < len(doc) {
		switch c := doc[j]; {
		case c == '>':
			t.end = j + 1
			return t, true
		case isSpaceByte(c) || c == '/':
			j++
		default:
			// An attribute: name, then = and a value, quoted or not.
			attrStart := j
			for j < len(doc) && !isSpaceByte(doc[j]) && doc[j] != '=' && doc[j] != '>' && doc[j] != '/' {
				j++
			}
			a := attr{name: string(lower[attrStart:j]), valueStart: -1}
			k := j
			for k < len(doc) && isSpaceByte(doc[k]) {
				k++
			}
			if k >= len(doc) || doc[k] != '=' {
				t.attrs = append(t.attrs, a)
				continue
			}
			j = k + 1
			for j < len(doc) && isSpaceByte(doc[j]) {
				j++
			}
			if j < len(doc) && (doc[j] == '"' || doc[j] == '\'') {
				q := doc[j]
				k := bytes.IndexByte(doc[j+1:], q)
				if k < 0 {
					return t, false
				}
				a.valueStart, a.valueEnd = j+1, j+1+k
				j += k + 2
			} else {
				a.valueStart = j
				for j < len(doc) && !isSpaceByte(doc[j]) && doc[j] != '>' {
					j++
				}
				a.valueEnd = j
			}
			// Decoded first, as the browser reads it: rel="&#115;tylesheet"
			// is a stylesheet.
			a.value = string(asciiLower([]byte(html.UnescapeString(string(doc[a.valueStart:a.valueEnd])))))
			t.attrs = append(t.attrs, a)
		}
	}
	return t, false
}

func isSpaceByte(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// asciiLower returns a copy of b with A to Z lowered and every other byte
// unchanged, so it has b's length.
func asciiLower(b []byte) []byte {
	out := make([]byte, len(b))
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return out
}
