package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// doc is a document whose head holds head.
func doc(head string) string {
	return "<!DOCTYPE html><html><head>" + head + "</head><body><p>body</p></body></html>"
}

const base = `<meta charset="utf-8"><title>One</title><link rel="stylesheet" href="/a.css"><script src="/a.js"></script><style>p{color:red}</style>`

func TestHeadDigestTable(t *testing.T) {
	digest := func(d string) string {
		t.Helper()
		got, found := headDigest([]byte(d))
		if !found {
			t.Fatalf("no head found in %q", d)
		}
		checkRegionKeepsDigest(t, d)
		return got
	}
	same := digest(doc(base))
	for name, head := range map[string]string{
		"another title":       strings.Replace(base, "<title>One</title>", "<title>Two</title>", 1),
		"other meta":          base + `<meta name="description" content="x"><meta property="og:title" content="y">`,
		"icon and canonical":  base + `<link rel="icon" href="/i.png"><link rel="canonical" href="/x"><link rel="preload" href="/f.woff2" as="font">`,
		"white space between": strings.ReplaceAll(base, "><", ">\n\t  <"),
		"a comment":           base + `<!-- a note -->`,
		// To a browser too these are a link without a rel and a meta that
		// only describes the page: "=rel" and "=http-equiv" are the names.
		"a link with an =rel":            base + `<link =rel="stylesheet" href="/c.css">`,
		"a meta with an =http-equiv":     base + `<meta =http-equiv="refresh" name="description" content="5">`,
		"a title with a longer end tag":  strings.Replace(base, "One", `One</titles><link rel="stylesheet" href="/c.css">`, 1),
		"a title's end tag with a quote": strings.Replace(base, "</title>", `</title a="><link rel='stylesheet' href='/c.css'>">`, 1),
		"a comment ended by --!>":        base + `<!-- a --!>`,
		"empty comments":                 base + `<!--><!--->`,
	} {
		if got := digest(doc(head)); got != same {
			t.Errorf("%s: digest %s, want %s", name, got, same)
		}
	}
	for name, head := range map[string]string{
		"another stylesheet":    strings.Replace(base, "/a.css", "/b.css", 1),
		"another script source": strings.Replace(base, "/a.js", "/b.js", 1),
		"inline style text":     strings.Replace(base, "color:red", "color:blue", 1),
		"inline script text":    base + `<script>let x = 1</script>`,
		"a base element":        base + `<base href="/app/">`,
		"attribute order":       strings.Replace(base, `<link rel="stylesheet" href="/a.css">`, `<link href="/a.css" rel="stylesheet">`, 1),
		"space inside a tag":    strings.Replace(base, `<script src="/a.js">`, `<script  src="/a.js">`, 1),
		"alternate stylesheet":  base + `<link rel="alternate stylesheet" href="/c.css">`,
		"an unclosed comment":   base + `<!-- never closed`,
		// An "=" where a name starts is an attribute of its own.
		// A comment ends where a browser ends it: what follows counts.
		"a stylesheet after <!-->":               base + `<!--><link rel="stylesheet" href="/c.css"><!-- -->`,
		"a stylesheet after <!--->":              base + `<!---><link rel="stylesheet" href="/c.css"><!-- -->`,
		"a stylesheet after --!>":                base + `<!-- a --!><link rel="stylesheet" href="/c.css"><!-- -->`,
		"a stylesheet after a stray equals sign": base + `<link = rel="stylesheet" href="/c.css">`,
		"a refresh after a stray equals sign":    base + `<meta = http-equiv="refresh" name="description" content="5">`,
	} {
		if got := digest(doc(head)); got == same {
			t.Errorf("%s: digest equal to the base head's", name)
		}
	}
	// Raw text ends at its element's own end tag, "</stylex>" is text: the
	// link after it counts.
	raw := func(href string) string {
		return doc(base + `<style></stylex><!--</style><link rel="stylesheet" href="` + href + `"><!-- -->`)
	}
	if digest(raw("/c.css")) == digest(raw("/d.css")) {
		t.Error("a stylesheet after a style that holds </stylex> does not count")
	}
	// A head that cannot be scanned gets the digest of the raw bytes: two
	// identical ones compare equal.
	broken := doc(base + `<!-- never closed`)
	if digest(broken) != digest(broken) {
		t.Error("the digest of an unscannable head is not stable")
	}
	// A head without the framework's script element has a digest too; a
	// document without a head element before its body has none.
	if _, found := headDigest([]byte("<html><body><p>no head</p></body></html>")); found {
		t.Error("a digest for a document without a head")
	}
	// Hostile input never panics and ends.
	for _, s := range []string{"<", "<head", "<head><script>", "<head><a href='", "<head></", "<head><!", "\x00<head>\xff<title>"} {
		headDigest([]byte(s))
	}
}

// layoutPage renders a document with the framework's script element in its
// head, title as its title and body as its body.
func layoutPage(title, body string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<!DOCTYPE html><html><head><title>"+title+"</title>"); err != nil {
			return err
		}
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</head><body>"+body+"</body></html>")
		return err
	})
}

var headAttr = regexp.MustCompile(`data-templstack-head="([^"]*)"`)

// TestHeadAttribute: every page render writes the digest, two renders and
// pages with other titles give the same one, the placeholder never reaches
// a response, and a page without a head element carries no attribute.
func TestHeadAttribute(t *testing.T) {
	serve := func(c templ.Component) string {
		rec := httptest.NewRecorder()
		Page(func(*http.Request) templ.Component { return c }).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		return rec.Body.String()
	}
	first, second, other := serve(layoutPage("A", "one")), serve(layoutPage("A", "one")), serve(layoutPage("B", "two"))
	digests := []string{}
	for _, body := range []string{first, second, other} {
		m := headAttr.FindStringSubmatch(body)
		if m == nil || !regexp.MustCompile(`^[0-9a-f]{24}$`).MatchString(m[1]) {
			t.Fatalf("no digest in %q", body)
		}
		digests = append(digests, m[1])
	}
	if digests[0] != digests[1] || digests[0] != digests[2] {
		t.Errorf("digests %v, want one value: two renders and another title share the head", digests)
	}
	// The placeholder is the reversed token: neither it nor the token's
	// reversal is left in the page.
	token := regexp.MustCompile(`data-templstack-token="([A-Z2-7]{26})"`).FindStringSubmatch(first)
	if token == nil {
		t.Fatalf("no token in %q", first)
	}
	reversed := []rune(token[1])
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	if strings.Contains(first, string(reversed)) {
		t.Errorf("the placeholder reached the response: %q", first)
	}
	// Without a head element: no attribute at all.
	headless := serve(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<body>"); err != nil {
			return err
		}
		return Scripts().Render(ctx, w)
	}))
	if strings.Contains(headless, "data-templstack-head") {
		t.Errorf("a page without a head element carries the attribute: %q", headless)
	}
	// Outside a page render: no attribute.
	var b strings.Builder
	if err := Scripts().Render(NewContext(context.Background()), &b); err != nil || strings.Contains(b.String(), "data-templstack-head") {
		t.Errorf("outside a page render: %q, %v", b.String(), err)
	}
	// An error page gets its digest like any page.
	rec := httptest.NewRecorder()
	route(func(*http.Request) templ.Component { return noPage },
		oneErrorPage(func(*http.Request) templ.Component { return layoutPage("Missing", "gone") }),
	).ServeHTTP(rec, htmlRequest(http.MethodGet, "/"))
	if m := headAttr.FindStringSubmatch(rec.Body.String()); rec.Code != 404 || m == nil || m[1] != digests[0] {
		t.Errorf("error page: %d %q, want 404 and digest %s", rec.Code, rec.Body.String(), digests[0])
	}
}

// TestHeadDigestPolicy: the response's Content-Security-Policy and
// X-Frame-Options are part of the digest, without nonce sources, which
// differ per render; a page without them keeps the digest of its head.
func TestHeadDigestPolicy(t *testing.T) {
	digest := func(header map[string]string) string {
		t.Helper()
		page := Page(func(*http.Request) templ.Component { return layoutPage("A", "one") })
		rec := httptest.NewRecorder()
		for k, v := range header {
			rec.Header().Set(k, v)
		}
		page.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		m := headAttr.FindStringSubmatch(rec.Body.String())
		if m == nil {
			t.Fatalf("no digest in %q", rec.Body)
		}
		return m[1]
	}
	csp := "Content-Security-Policy"
	none := digest(nil)
	self := digest(map[string]string{csp: "script-src 'self' 'nonce-abc'"})
	for name, tc := range map[string]struct {
		header map[string]string
		want   string
	}{
		"another nonce":     {map[string]string{csp: "script-src 'self' 'nonce-xyz'"}, self},
		"another policy":    {map[string]string{csp: "script-src 'none' 'nonce-abc'"}, ""},
		"frame options":     {map[string]string{"X-Frame-Options": "DENY"}, ""},
		"no policy headers": {map[string]string{"Cache-Control": "no-store"}, none},
	} {
		got := digest(tc.header)
		switch {
		case tc.want != "" && got != tc.want:
			t.Errorf("%s: digest %s, want %s", name, got, tc.want)
		case tc.want == "" && (got == none || got == self):
			t.Errorf("%s: digest %s, the same as another policy's", name, got)
		}
	}
	if self == none {
		t.Errorf("a policy leaves the digest %s unchanged", none)
	}
}

// TestHeadSpans: the scan reports the head's title and descriptive meta
// elements, as written, and where the head ends: its end tag, the body's
// start tag or the end of the document.
func TestHeadSpans(t *testing.T) {
	for _, test := range []struct {
		doc   string
		spans []string
		end   string // what follows the head's end
	}{
		{doc(`<meta charset="utf-8"><title>A</title><meta name="description" content="d"><meta name="viewport" content="x"><link rel="canonical" href="/">`),
			[]string{"<title>A</title>", `<meta name="description" content="d">`}, "</head><body>"},
		{"<HTML><HEAD><TITLE>K</TITLE ><META PROPERTY=og:title CONTENT=x></HEAD>", []string{"<TITLE>K</TITLE >", "<META PROPERTY=og:title CONTENT=x>"}, "</HEAD>"},
		{"<html><head><title>implicit</title><body><title>body</title></body>", []string{"<title>implicit</title>"}, "<body>"},
		{"<html><head><title>to the end</title>", []string{"<title>to the end</title>"}, ""},
		{"<title>before</title><head><script><title>raw</title></script></head>", nil, "</head>"},
	} {
		s := scanHead([]byte(test.doc))
		var spans []string
		for _, sp := range s.spans {
			spans = append(spans, test.doc[sp.start:sp.end])
		}
		if !s.found || !s.ok || strings.Join(spans, "|") != strings.Join(test.spans, "|") || !strings.HasPrefix(test.doc[s.end:], test.end) || (test.end == "" && s.end != len(test.doc)) {
			t.Errorf("%q: spans %q, end at %q", test.doc, spans, test.doc[s.end:])
		}
	}
}
