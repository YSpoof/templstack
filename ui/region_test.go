package ui

import (
	"context"
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// frame is what a test layout writes around its page: the html and body
// attributes, the nav's markup, a signal's initial value and the constant
// its marker captures, and what goes before the body's end. Every field
// is part of the frame.
type frame struct {
	html, body, nav, after string
	initial                string
	capture                int
}

var shownFrame = frame{html: `lang="en"`, body: `class="app"`, nav: `<a href="/a">A</a>`, initial: "x", capture: 1}

// layoutOf returns the layout f describes: a document whose body holds a
// signal's marker before and after the page, and a style element with the
// render's nonce.
func layoutOf(f frame) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		before := rx.State(ctx, f.initial)
		io.WriteString(w, `<!DOCTYPE html><html `+f.html+`><head><meta charset="utf-8"><link rel="stylesheet" href="/a.css">`)
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		io.WriteString(w, `</head><body `+f.body+`><style nonce="`+templ.GetNonce(ctx)+`">p{}</style><nav>`+f.nav+`</nav>`)
		if err := ref.TextRef("0000000a.0", f.initial, before, f.capture).Render(ctx, w); err != nil {
			return err
		}
		if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
			return err
		}
		after := rx.State(ctx, 7)
		if err := ref.TextRef("0000000a.1", 7, after).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, f.after+`</body></html>`)
		return err
	})
}

// regionPage is a page that declares signals signals, with markers, and
// writes content.
func regionPage(signals int, content string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for i := range signals {
			s := rx.State(ctx, i)
			if err := ref.TextRef("0000000a.2", i, s).Render(ctx, w); err != nil {
				return err
			}
		}
		_, err := io.WriteString(w, content)
		return err
	})
}

// framePage serves page in the layout of f, with a nonce of its own per
// request, and returns the page.
func framePage(t *testing.T, f frame, page templ.Component) string {
	t.Helper()
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	r = r.WithContext(templ.WithNonce(r.Context(), rand32()))
	Page(func(*http.Request) templ.Component { return Wrap(layoutOf(f), PageRegion(page)) }).ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

var nonces int

// rand32 returns a nonce that differs per call, of 32 random characters
// as a policy's nonce is: removed from the frame wherever it stands.
func rand32() string {
	nonces++
	return rand.Text()[:20] + strings.Repeat("Q", nonces%12)
}

var (
	framePattern   = regexp.MustCompile(` data-templstack-frame="([0-9a-f]{32})"`)
	regionStarts   = regexp.MustCompile(`<!--ts& [A-Z2-7]{26} page-->`)
	regionEnds     = regexp.MustCompile(`<!--/ts& [A-Z2-7]{26}-->`)
	headDigestAttr = regexp.MustCompile(` data-templstack-head="([0-9a-f]+)"`)
)

// frameOf returns the frame digest page announces, "" for none.
func frameOf(page string) string {
	m := framePattern.FindStringSubmatch(page)
	if m == nil {
		return ""
	}
	return m[1]
}

// Scenario "Region around the page": the page's output stands between the
// region's two comments, which carry the render's token; the script
// element announces the frame; a page without layouts has neither.
func TestPageRegionComments(t *testing.T) {
	page := framePage(t, shownFrame, regionPage(0, "<p>one</p>"))
	token := tokenPattern.FindStringSubmatch(page)[1]
	want := "<!--ts& " + token + " page--><p>one</p><!--/ts& " + token + "-->"
	if !strings.Contains(page, want) || len(regionStarts.FindAllString(page, -1)) != 1 || frameOf(page) == "" {
		t.Errorf("no region or frame:\n%s", page)
	}
	bare := framePageOf(t, layoutOf(shownFrame))
	if strings.Contains(bare, "ts&") || frameOf(bare) != "" || !strings.HasPrefix(bare, "<!DOCTYPE html>") {
		t.Errorf("a page without layouts:\n%s", bare)
	}
}

// framePageOf serves c as a whole page, without a region.
func framePageOf(t *testing.T, c templ.Component) string {
	t.Helper()
	return servePageHead(c).Body.String()
}

// Scenario "Frame digest equal": two pages of one layout chain with the
// same data share the digest, whatever their regions hold: content, size,
// identities; the token and the nonce differ per render.
func TestFrameDigestEqual(t *testing.T) {
	first := framePage(t, shownFrame, regionPage(0, "<p>one</p>"))
	want := frameOf(first)
	for name, page := range map[string]templ.Component{
		"same page again":       regionPage(0, "<p>one</p>"),
		"other content":         regionPage(0, "<main><h1>two</h1></main>"),
		"signals in the region": regionPage(40, "<p>three</p>"),
		"a large region":        regionPage(2, strings.Repeat("<p>row</p>", 50_000)),
		"forged end comment":    regionPage(0, "<!--/ts& AAAAAAAAAAAAAAAAAAAAAAAAAA--><p>x</p><!--ts& AAAAAAAAAAAAAAAAAAAAAAAAAA page-->"),
		"escaped visitor text":  templ.Join(regionPage(0, ""), templ.Raw(templ.EscapeString("<!--/ts& x-->"))),
	} {
		got := framePage(t, shownFrame, page)
		if frameOf(got) != want {
			t.Errorf("%s: frame %s, want %s", name, frameOf(got), want)
		}
	}
	if tokenPattern.FindStringSubmatch(first)[1] == tokenPattern.FindStringSubmatch(framePage(t, shownFrame, regionPage(0, "")))[1] {
		t.Error("two renders share a token")
	}
}

// Scenario "Frame digest differs": anything in the layouts' output that
// differs gives another digest, also what the layout read from the request
// or the session (here, its nav and attributes); the head digest stays.
func TestFrameDigestDiffers(t *testing.T) {
	base := framePage(t, shownFrame, regionPage(0, ""))
	for name, f := range map[string]frame{
		"a layout parameter":    {html: shownFrame.html, body: shownFrame.body, nav: `<a href="/b">A</a>`, initial: "x", capture: 1},
		"a text of the visitor": {html: shownFrame.html, body: shownFrame.body, nav: `<a href="/a">A</a><span>ana</span>`, initial: "x", capture: 1},
		"aria-current":          {html: shownFrame.html, body: shownFrame.body, nav: `<a href="/a" aria-current="page">A</a>`, initial: "x", capture: 1},
		"a nav item added":      {html: shownFrame.html, body: shownFrame.body, nav: `<a href="/a">A</a><a href="/c">C</a>`, initial: "x", capture: 1},
		"a signal's value":      {html: shownFrame.html, body: shownFrame.body, nav: shownFrame.nav, initial: "y", capture: 1},
		"a marker's capture":    {html: shownFrame.html, body: shownFrame.body, nav: shownFrame.nav, initial: "x", capture: 2},
		"the body attributes":   {html: shownFrame.html, body: `class="app dark"`, nav: shownFrame.nav, initial: "x", capture: 1},
		"the html attributes":   {html: `lang="pt"`, body: shownFrame.body, nav: shownFrame.nav, initial: "x", capture: 1},
		"markup after the page": {html: shownFrame.html, body: shownFrame.body, nav: shownFrame.nav, initial: "x", capture: 1, after: "<p>late</p>"},
	} {
		got := framePage(t, f, regionPage(0, ""))
		if frameOf(got) == frameOf(base) || frameOf(got) == "" {
			t.Errorf("%s: frame %q, the base's %q", name, frameOf(got), frameOf(base))
		}
		if name != "the html attributes" && headDigestAttr.FindString(got) != headDigestAttr.FindString(base) {
			t.Errorf("%s: the head digest changed", name)
		}
	}
}

// Scenario "Layout identities": the layouts' identities do not depend on
// the page; the region's are "0:N".
func TestRegionIdentities(t *testing.T) {
	nonce := regexp.MustCompile(`nonce="[^"]*"`)
	strip := func(page string) string {
		token := tokenPattern.FindStringSubmatch(page)[1]
		start, end, table := strings.Index(page, "<!--ts& "+token), strings.Index(page, "<!--/ts& "+token), strings.Index(page, "<!--ts= ")
		return nonce.ReplaceAllString(strings.ReplaceAll(page[strings.Index(page, "<body"):start]+page[end:table], token, "T"), "")
	}
	few, many := framePage(t, shownFrame, regionPage(1, "")), framePage(t, shownFrame, regionPage(30, ""))
	if a, b := strip(few), strip(many); a != b {
		t.Errorf("the layout's output depends on the page:\n%s\n%s", a, b)
	}
	for _, want := range []string{`<!--ts$ `, ` 0000000a.2 [["0:0"]]-->`, `["0:0","i","0"]`, `[1,"i","7"]`} {
		if !strings.Contains(few, want) {
			t.Errorf("no %s in\n%s", want, few)
		}
	}
}

// Scenario "Children twice or not at all": no frame is announced, and the
// browser replaces the body.
func TestFrameDigestNeedsOneRegion(t *testing.T) {
	twice := Wrap(layoutOf(shownFrame), templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		page := PageRegion(regionPage(1, "<p>x</p>"))
		if err := page.Render(ctx, w); err != nil {
			return err
		}
		return page.Render(ctx, w)
	}))
	got := servePageHead(twice).Body.String()
	if frameOf(got) != "" || len(regionStarts.FindAllString(got, -1)) != 2 {
		t.Errorf("twice: frame %q", frameOf(got))
	}
	if !strings.Contains(got, `["0:1","i","0"]`) {
		t.Errorf("the second copy repeats the first's identities:\n%s", got)
	}
	if got := servePageHead(layoutOf(shownFrame)).Body.String(); frameOf(got) != "" {
		t.Errorf("none: frame %q", frameOf(got))
	}
}

// Scenario "Huge layout" and the head's scan windows: the digest covers a
// layout of megabytes to its last byte, and a head across the windows of
// the head scan (headWindow) is found whole.
func TestFrameDigestWindows(t *testing.T) {
	old := headWindow
	t.Cleanup(func() { headWindow = old })
	huge := shownFrame
	huge.nav = strings.Repeat(`<a href="/x">x</a>`, 100_000)
	hugeOther := huge
	hugeOther.after = "!"
	if a, b := frameOf(framePage(t, huge, regionPage(0, ""))), frameOf(framePage(t, hugeOther, regionPage(0, ""))); a == "" || a == b {
		t.Errorf("huge layout: %q and %q", a, b)
	}
	want := frameOf(framePage(t, shownFrame, regionPage(0, "")))
	for _, size := range []int{16, 64, 100, 200, 300, 400} {
		headWindow = size
		for range 3 { // the token falls elsewhere each time
			if got := frameOf(framePage(t, shownFrame, regionPage(0, ""))); got != want {
				t.Errorf("head window %d: frame %s, want %s", size, got, want)
			}
		}
	}
}

// TestWriteWithout: every occurrence of each string is left out, the
// first one where two overlap; the bytes between come through as they are.
func TestWriteWithout(t *testing.T) {
	for _, c := range []struct {
		in      string
		removed []string
		want    string
	}{
		{"aTOKbTOKc", []string{"TOK"}, "abc"},
		{"aTOKbNONc", []string{"TOK", "NON"}, "abc"},
		{"aNONbTOKcNON", []string{"TOK", "NON"}, "abc"},
		{"abc", []string{"", "x"}, "abc"},
		{"TOKTOK", []string{"TOK"}, ""},
		{"aTONON", []string{"TON", "ONO"}, "aON"},
	} {
		var b strings.Builder
		writeWithout(&b, []byte(c.in), c.removed)
		if b.String() != c.want {
			t.Errorf("%q without %q: %q, want %q", c.in, c.removed, b.String(), c.want)
		}
	}
}

// TestFrameDigestSections: each section of the frame is hashed with its
// length, so no content can stand for a boundary: two documents whose bytes
// outside the region are the same but split differently around it hash
// differently, also when their text imitates a separator.
func TestFrameDigestSections(t *testing.T) {
	hs := &headState{regionStart: "<!--ts& T page-->", regionEnd: "<!--/ts& T-->", regions: 1}
	doc := func(before, after string) []byte {
		return []byte("<html><head></head><body>" + before + hs.regionStart + "<p>page</p>" + hs.regionEnd + after + "</body></html>")
	}
	for _, c := range [][4]string{
		{"a\x00region\x00b", "", "a", "b\x00region\x00"},
		{"ab", "c", "a", "bc"},
		{"", "x", "x", ""},
	} {
		if frameDigest(doc(c[0], c[1]), hs, "", nil) == frameDigest(doc(c[2], c[3]), hs, "", nil) {
			t.Errorf("%q|%q and %q|%q share a digest", c[0], c[1], c[2], c[3])
		}
	}
	if frameDigest(doc("a", "b"), hs, "x\n", nil) == frameDigest(doc("a", "bx\n"), hs, "", nil) {
		t.Error("the table and the bytes after the region share a boundary")
	}
}
