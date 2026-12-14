package ui

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// headSeeds are documents for FuzzHeadDigest: text that changes length
// under Unicode case mapping (İ, the Kelvin sign), invalid UTF-8, NUL,
// unclosed tags and very long attribute values.
var headSeeds = []string{
	doc(`<title>İİİİ</title><link rel="stylesheet" href="/a.css">`),
	doc("<title>KKK</title><link rel=\"stylesheet\" href=\"/a.css\">"),
	doc("<title>\xff\xff\xff\xff</title><link rel=\"stylesheet\" href=\"/a.css\">"),
	doc("<title>\x00</title><script>\x00</script>"),
	"<html><head><title>İ<link rel=",
	"<html><head><link href='" + strings.Repeat("x", 1<<16),
	"<head><" + strings.Repeat("İ", 1000) + ">",
	"<HEAD><TITLE>K</TITLE><LINK REL=STYLESHEET HREF=/a.css></HEAD>",
	"<head></head>",
	"",
	// Seeds the re-review asked for.
	"<html><head><link rel=\"stylesheet\" href=\"/a.css\"></head",
	"<html><head><link rel=\"stylesheet\" href=\"/a.css\"><",
	"<html><script>never closed<head><link rel=\"stylesheet\" href=\"/a.css\"></head>",
	"<html><!-- never closed <head></head>",
	"<html><script>'<head></head>'</script><head><title>t</title></head><body></body></html>",
	"<html><head><meta" + strings.Repeat(" a=b", 5000) + "></head>",
	"<html><head></head><head><link rel=\"stylesheet\" href=\"/b.css\"></head><body></body></html>",
	"<html><head><link rel=stylesheet href",
	"<html><head><input disabled",
	// Encoded attribute values.
	"<html><head><link rel=\"&#115;tylesheet\" href=\"/a.css\"><meta name=\"d&#101;scription\" content=\"x\"></head>",
	"<html><head><link rel=&#x53;tylesheet&amp href=/a.css></head>",
	// Templates in the head.
	"<html><head><template><title>in</title></template><title>out</title></head>",
	"<html><head><template><template></template><!-- </template> --><script>'</template>'</script></template></head>",
	"<html><head><template><title>never closed</head><body></body></html>",
}

// FuzzHeadDigest: the scanner never panics, and the digest of a head does
// not depend on the text of its title. Under the project's scripts it runs
// over its seeds as a normal test.
func FuzzHeadDigest(f *testing.F) {
	for _, s := range headSeeds {
		f.Add(s, "Plain title")
	}
	f.Fuzz(func(t *testing.T, document, title string) {
		headDigest([]byte(document))
		checkRegionKeepsDigest(t, document)
		if strings.Contains(title, "<") {
			return // a title holding markup ends the title early
		}
		with := func(text string) string {
			return "<!DOCTYPE html><html><head><title>" + text + `</title><link rel="stylesheet" href="/a.css"></head><body>` + document + "</body></html>"
		}
		a, _ := headDigest([]byte(with(title)))
		b, _ := headDigest([]byte(with("ascii")))
		if a != b {
			t.Errorf("title %q changes the digest: %s, %s", title, a, b)
		}
	})
}

// regionSeeds are documents and ui.Head blocks for FuzzHeadRegion.
var regionSeeds = [][2]string{
	{doc(`<title>Site</title><meta name="description" content="A"><link rel="stylesheet" href="/a.css">`), `<title>Post</title><meta name="description" content="B">`},
	{doc("<TITLE>K</TITLE>\n<META NAME=Description CONTENT=x>"), `<meta property="og:image" content="a"><meta property="og:image" content="b">`},
	{doc(`<title>İİ</title>`), "<title>\xff</head><body></title>"},
	{doc(`<meta name="a" content="-->">`), `<link rel="canonical" href="--><script>">`},
	{"<html><head><title>t</title>", "<title>x</title>"},
	{"<html><head><title>t</title><body>", "<!-- c --><title>x</title>"},
	{"<html><body></body></html>", "<title>x</title>"},
	{"<html><head><!-- open", "<title>x</title>"},
	{doc("a<title>t</title>b"), "<title>x</title>"},
	{doc(`<title>a</title>`), `<meta name="description" content="x"`},
}

// FuzzHeadRegion: the head step never panics; when it writes a region, the
// region ends the head and the digest is that of the document without it.
func FuzzHeadRegion(f *testing.F) {
	for _, s := range regionSeeds {
		f.Add(s[0], s[1])
	}
	f.Fuzz(func(t *testing.T, document, block string) {
		rc := &render.Context{}
		token := rc.Token()
		if strings.Contains(document, token) {
			return
		}
		hs := &headState{attr: "x", used: true}
		if b, err := readBlock([]byte(block), token); err == nil {
			hs.blocks = append(hs.blocks, b)
		}
		moved, err := placeHead([]byte(document), hs, rc)
		if err != nil {
			return
		}
		want, _ := headDigest([]byte(document))
		if got, _ := headDigest(bytes.ReplaceAll(moved, []byte(token), nil)); got != want {
			t.Errorf("the region changes the digest: %q", moved)
		}
		s := scanHead(moved)
		if end := []byte("<!--/" + headMarker + " " + token + "-->"); !s.found || !s.ok || !bytes.HasSuffix(moved[:s.end], end) || bytes.Count(moved, end) != 1 {
			t.Errorf("the region does not end the head: %q", moved)
		}
	})
}

// TestHeadTitleText: a title of İİİİ, of Kelvin signs or of invalid UTF-8
// before a stylesheet link renders with status 200 and the digest of an
// ASCII title.
func TestHeadTitleText(t *testing.T) {
	serve := func(title string) (int, string) {
		rec := httptest.NewRecorder()
		Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				if _, err := io.WriteString(w, "<!DOCTYPE html><html><head><title>"+title+`</title><link rel="stylesheet" href="/a.css">`); err != nil {
					return err
				}
				if err := Scripts().Render(ctx, w); err != nil {
					return err
				}
				_, err := io.WriteString(w, "</head><body><p>body</p></body></html>")
				return err
			})
		}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		m := headAttr.FindStringSubmatch(rec.Body.String())
		if m == nil {
			return rec.Code, ""
		}
		return rec.Code, m[1]
	}
	_, want := serve("ascii")
	for _, title := range []string{"İİİİ", "KKKK", "\xff\xff\xff\xff", "İ\xffKK"} {
		if status, got := serve(title); status != 200 || got != want {
			t.Errorf("title %q: status %d, digest %q, want 200 and %q", title, status, got, want)
		}
	}
	// The digest over the head alone does not reach into the body.
	for _, title := range []string{"İİİİ", "\xff\xff"} {
		a, _ := headDigest([]byte(doc("<title>" + title + `</title><link rel="stylesheet" href="/a.css">`)))
		b, _ := headDigest([]byte(strings.Replace(doc("<title>"+title+`</title><link rel="stylesheet" href="/a.css">`), "<p>body</p>", "<p>other</p>", 1)))
		if a != b {
			t.Errorf("title %q: the body changes the digest", title)
		}
	}
}
