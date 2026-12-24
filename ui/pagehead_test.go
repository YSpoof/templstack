package ui

import (
	"context"
	"fmt"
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

// headLayout is a document as a layout writes it: in the head the charset,
// head, the framework's script element and the layout's component before
// (nil for none), and in the body page.
func headLayout(head string, before, page templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, `<!DOCTYPE html><html><head><meta charset="utf-8">`+head); err != nil {
			return err
		}
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		if before != nil {
			if err := before.Render(ctx, w); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(w, "</head><body>"); err != nil {
			return err
		}
		if err := page.Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</body></html>")
		return err
	})
}

// headBlock is @ui.Head() { html }.
func headBlock(html string) templ.Component { return Wrap(Head(), text(html)) }

// servePageHead serves the page c, with errorPages as its error pages.
func servePageHead(c templ.Component, errorPages ...templ.Component) *httptest.ResponseRecorder {
	return get(servePage(func(*http.Request) templ.Component { return c }, pages(errorPages...)), http.MethodGet)
}

var (
	regionPattern = regexp.MustCompile(`<!--ts\^ ([A-Z2-7]{26})-->(.*?)<!--/ts\^ ([A-Z2-7]{26})--></head>`)
	tokenPattern  = regexp.MustCompile(`data-templstack-token="([A-Z2-7]{26})"`)
)

// regionOf returns what the head region of the page body holds, after
// checking that there is one region, at the end of the head, whose markers
// carry the token the page announces.
func regionOf(t *testing.T, body string) string {
	t.Helper()
	m := regionPattern.FindAllStringSubmatch(body, -1)
	token := tokenPattern.FindStringSubmatch(body)
	if len(m) != 1 || token == nil || m[0][1] != token[1] || m[0][3] != token[1] || strings.Count(body, "ts^") != 2 {
		t.Fatalf("no single region at the end of the head with the page's token in %q", body)
	}
	return m[0][2]
}

// Scenarios "Title set by a page" and "Go page function": the title lands
// in the head, and nothing of ui.Head where it stands.
func TestPageHeadTitle(t *testing.T) {
	rec := servePageHead(headLayout("", nil, templ.Join(text("<p>a"), headBlock("<title>First post</title>"), text("</p>"))))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body)
	}
	if got := regionOf(t, rec.Body.String()); got != "<title>First post</title>" {
		t.Errorf("region %q", got)
	}
	if !strings.Contains(rec.Body.String(), "<body><p>a</p></body>") {
		t.Errorf("body %q", rec.Body)
	}
}

// Scenario "Escaped value": a value is escaped as anywhere else, so it
// stays one attribute.
func TestPageHeadEscaped(t *testing.T) {
	d := `"><script>x</script>`
	rec := servePageHead(headLayout("", nil, headBlock(`<meta name="description" content="`+templ.EscapeString(d)+`">`)))
	got := regionOf(t, rec.Body.String())
	if strings.Count(got, "<meta") != 1 || strings.Contains(got, "<script") || strings.Contains(rec.Body.String(), "<script>x") {
		t.Errorf("region %q", got)
	}
}

// Scenario "Component rendered alone": outside a page render ui.Head
// writes nothing and does not fail, with a render context or without.
func TestPageHeadAlone(t *testing.T) {
	c := templ.Join(text("<p>a</p>"), headBlock("<title>x</title>"), headBlock("<div>refused in a page</div>"))
	for name, ctx := range map[string]context.Context{"plain": context.Background(), "NewContext": NewContext(context.Background())} {
		var b strings.Builder
		if err := c.Render(ctx, &b); err != nil || b.String() != "<p>a</p>" {
			t.Errorf("%s: %q, %v", name, b.String(), err)
		}
	}
}

// Scenario "Canonical and Open Graph accepted": both stay, the comment
// goes, and the digest is that of the page without ui.Head.
func TestPageHeadAccepted(t *testing.T) {
	with := servePageHead(headLayout("", nil, headBlock("\n\t<link rel=\"canonical\" href=\"/posts/1\"/>\n<!-- a note -->\n<meta property=\"og:title\" content=\"A\"/>\n")))
	if got := regionOf(t, with.Body.String()); got != `<link rel="canonical" href="/posts/1"/><meta property="og:title" content="A"/>` {
		t.Errorf("region %q", got)
	}
	without := servePageHead(headLayout("", nil, text("")))
	if a, b := headAttr.FindStringSubmatch(with.Body.String()), headAttr.FindStringSubmatch(without.Body.String()); a == nil || b == nil || a[1] != b[1] {
		t.Errorf("digests %v and %v differ", a, b)
	}
}

// Scenarios of "Refused page head content": each fails with an error that
// names it.
func TestPageHeadRefused(t *testing.T) {
	const token = "TOKENTOKENTOKENTOKENTOKEN2"
	for _, test := range []struct{ block, want string }{
		{`<link rel="stylesheet" href="/a.css"/>`, `ui.Head holds <link rel="stylesheet" ...>, which counts toward the head digest`},
		{`<link rel="preload" as="style" href="/a.css">`, `<link rel="preload" as="style" ...>, which counts toward the head digest`},
		{`<script src="/x.js"></script>`, "ui.Head holds <script>, which counts toward the head digest"},
		{`<script type="text/plain">x</script>`, "ui.Head holds <script>, which counts toward the head digest"},
		{`<script type="application/ld+json">{}</script>`, `ui.Head holds <script type="application/ld+json">, a data block; put it in the page's body: a head that differs from page to page makes every navigation a document load`},
		{`<SCRIPT TYPE="application&#47;json">{}</SCRIPT>`, `ui.Head holds <script type="application/json">, a data block; put it in the page's body`},
		{`<style>p{}</style>`, "<style>, which counts toward the head digest"},
		{`<base href="/">`, "<base>, which counts toward the head digest"},
		{`<meta http-equiv="refresh" content="5"/>`, `ui.Head holds <meta http-equiv="refresh" ...>, which counts toward the head digest`},
		{`<meta name="viewport" content="x">`, `<meta name="viewport" ...>, which counts`},
		{`<div>x</div>`, "ui.Head holds <div>; it may hold only title, descriptive meta and link elements that load no stylesheet"},
		{`<title>x</title> text`, `ui.Head holds the text "text"; it may hold only`},
		{`</div>`, "ui.Head holds </div> without its start tag; it may hold only"},
		{`<title>x`, "ui.Head holds an unclosed <title>"},
		{`<!-- x`, "ui.Head holds an unclosed comment"},
		{`<!--><link rel="stylesheet" href="/a.css"><!-- -->`, `ui.Head holds <link rel="stylesheet" ...>, which counts toward the head digest`},
		{`<!-- a --!><style>p{}</style><!-- -->`, "<style>, which counts toward the head digest"},
		{`<title>x</titles><link rel="canonical" href="/a">`, "ui.Head holds an unclosed <title>"},
		{`<meta name="description"`, "ui.Head holds an unclosed tag"},
		{`<meta name="description" content="` + token + ` b content 0000000a.0">`, "ui.Head holds a reactive value in <meta>, which the head does not update; pass a plain value"},
		{`<!--ts$ ` + token + ` 0000000a.0 []-->`, "ui.Head holds a reactive value, which the head does not update"},
	} {
		if _, err := readBlock([]byte(test.block), token); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: error %v, want %q", test.block, err, test.want)
		}
	}
}

// Scenario "Stylesheet refused": the page fails as any failing page.
func TestPageHeadRefusedPage(t *testing.T) {
	logged := captureCallLog(t)
	rec := servePageHead(headLayout("", nil, headBlock(`<link rel="stylesheet" href="/a.css"/>`)), text("<h1>failed</h1>"))
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != "<h1>failed</h1>" {
		t.Errorf("%d %q", rec.Code, rec.Body)
	}
	if log := logged.String(); !strings.Contains(log, `<link rel=\"stylesheet\"`) || !strings.Contains(log, "head digest") {
		t.Errorf("log %q", log)
	}
}

// Scenario "Reactive attribute refused": a signal's marker in ui.Head
// fails the render.
func TestPageHeadReactive(t *testing.T) {
	logged := captureCallLog(t)
	meta := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		s := rx.State(ctx, "a description")
		var b strings.Builder
		b.WriteString(`<meta name="description"`)
		for _, item := range ref.AttrRef(ctx, "content", "0000000a.0", s.Get()).Items() {
			b.WriteString(" " + item.Key + `="` + templ.EscapeString(fmt.Sprint(item.Value)) + `"`)
		}
		_, err := io.WriteString(w, b.String()+">")
		return err
	})
	rec := servePageHead(headLayout("", nil, Wrap(Head(), meta)))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(logged.String(), "reactive value in <meta>, which the head does not update") {
		t.Errorf("%d, log %q", rec.Code, logged)
	}
}

// The shard of TestPageHeadInShard: it sets the head, which it may not.
var shardHead = NewShard0("uiPageHeadTest.shard", func() templ.Component { return headBlock("<title>x</title>") })

// Scenarios "Shard in a page" and "Shard request": ui.Head in a shard
// fails the render, in the page and in the shard request.
func TestPageHeadInShard(t *testing.T) {
	logged := captureCallLog(t)
	rec := servePageHead(headLayout("", nil, shardHead.Component()))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(logged.String(), "a shard cannot change the head") {
		t.Errorf("page: %d, log %q", rec.Code, logged)
	}
	shard := postShard("uiPageHeadTest.shard", `{"instance":"1","args":[],"signals":{}}`, nil)
	if shard.Code == http.StatusOK || strings.Contains(shard.Body.String(), "<title>") {
		t.Errorf("shard request: %d %q", shard.Code, shard.Body)
	}
}

// Scenario "Nested": ui.Head inside ui.Head fails.
func TestPageHeadNested(t *testing.T) {
	logged := captureCallLog(t)
	rec := servePageHead(headLayout("", nil, Wrap(Head(), headBlock("<title>x</title>"))))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(logged.String(), "ui.Head inside ui.Head") {
		t.Errorf("%d, log %q", rec.Code, logged)
	}
}
