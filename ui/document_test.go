package ui

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// documentPage is a page under the default document: its region holds
// content and a ui.Head that sets title.
func documentPage(title, content string) http.Handler {
	page := templ.Join(headBlock("<title>"+title+"</title>"), text(content))
	return servePage(func(*http.Request) templ.Component { return Document(PageRegion(page)) }, pages())
}

// Scenario "Default document": the page's region inside the framework's
// document, the title from ui.Head in the head region, on a document load
// and on a server navigation (no preload links); the head digest and the
// frame digest do not depend on the title or the region's content.
func TestDocument(t *testing.T) {
	setStyles(t, "")
	load := getPage(documentPage("First", "<p>one</p>"), "/x", nil)
	body := load.Body.String()
	token := render.PageToken(body)
	start := `<!DOCTYPE html><html lang="en-US"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">`
	if load.Code != http.StatusOK || !strings.HasPrefix(body, start+`<link rel="modulepreload"`) {
		t.Fatalf("%d\n%s", load.Code, body)
	}
	if got := regionOf(t, body); got != "<title>First</title>" {
		t.Errorf("head region %q", got)
	}
	region := `</head><body><!--ts& ` + token + ` page--><p>one</p><!--/ts& ` + token + `-->`
	if !strings.Contains(body, region) || !strings.HasSuffix(body, "</body></html>") || frameOf(body) == "" {
		t.Errorf("no region in the body, or no frame digest:\n%s", body)
	}
	nav, _ := navigation(documentPage("First", "<p>one</p>"), "/x", nil)
	if b := nav.Body.String(); !strings.HasPrefix(b, start+`<script type="module"`) || regionOf(t, b) != "<title>First</title>" {
		t.Errorf("navigation:\n%s", b)
	}
	other := getPage(documentPage("Second", "<p>two</p>"), "/x", nil).Body.String()
	if regionOf(t, other) != "<title>Second</title>" || frameOf(other) != frameOf(body) ||
		headDigestAttr.FindString(other) != headDigestAttr.FindString(body) || headDigestAttr.FindString(body) == "" {
		t.Errorf("the digests depend on the page:\n%s\n%s", body, other)
	}
}

// The program's stylesheet is linked before the framework's script.
func TestDocumentStyles(t *testing.T) {
	setStyles(t, testCSS)
	body := getPage(documentPage("First", ""), "/x", nil).Body.String()
	want := `<meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/_templstack/` + fingerprint() + `"><link rel="modulepreload"`
	if !strings.Contains(body, want) {
		t.Errorf("no stylesheet link:\n%s", body)
	}
}

// Scenario "Go page writes the document": children that start with a
// doctype or an html, head or body element, after white space and
// comments, fail the render; anything else is written as it is.
func TestDocumentRefusesADocument(t *testing.T) {
	setStyles(t, "")
	for _, c := range []string{"<!DOCTYPE html><html><body></body></html>", " \n\t<!doctype html>", "<HTML lang=en>", "<!-- x --> <html>", "<!--><html>", "<!---> <!doctype html>", "<!-- x --!><body>", "<html>",
		"<head><title>t</title></head>", "<!-- x -->\n<BODY class=x>", "<body>", "<head/>"} {
		var b strings.Builder
		err := Document(text(c)).Render(context.Background(), &b)
		if err == nil || err.Error() != documentWritten || b.Len() != 0 {
			t.Errorf("%q: %v, wrote %q", c, err, b.String())
		}
	}
	for _, c := range []string{"", "<p>a</p>", "<htmlx>", "<!-- <html> -->text", "<!--", "<header>", "<bodyx>", "<p><body></p>"} {
		var b strings.Builder
		err := Document(text(c)).Render(context.Background(), &b)
		if want := documentStart(false) + "</head><body>" + c + "</body></html>"; err != nil || b.String() != want {
			t.Errorf("%q: %v\n%s", c, err, b.String())
		}
	}
}

// documentStart is the default document up to the end of its head, out of
// a page render: no script attributes but the runtime's.
func documentStart(styles bool) string {
	var b strings.Builder
	io.WriteString(&b, `<!DOCTYPE html><html lang="en-US"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">`)
	if styles {
		_ = Styles().Render(context.Background(), &b)
	}
	_ = Scripts().Render(context.Background(), &b)
	return b.String()
}

// setLang sets the document's language for the test and restores the default.
func setLang(t *testing.T, tag string) {
	t.Helper()
	Lang(tag)
	t.Cleanup(func() { Lang("") })
}

// Scenario "Language of the default document": the html element carries
// lang="en-US" until ui.Lang sets another tag, escaped, and "" restores
// the default; no call writes the document without a lang.
func TestDocumentLang(t *testing.T) {
	setStyles(t, "")
	render := func() string {
		var b strings.Builder
		if err := Document(text("<p>a</p>")).Render(context.Background(), &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	plain := render()
	if !strings.HasPrefix(plain, `<!DOCTYPE html><html lang="en-US"><head>`) {
		t.Fatalf("without the option:\n%s", plain)
	}
	setLang(t, "pt-BR")
	if got, want := render(), strings.Replace(plain, `lang="en-US"`, `lang="pt-BR"`, 1); got != want {
		t.Errorf("with the option:\n%s\nwant\n%s", got, want)
	}
	Lang("")
	if got := render(); got != plain {
		t.Errorf("cleared:\n%s", got)
	}
}

// A tag outside the exact check panics at start-up and names the value;
// the document keeps its earlier language.
func TestLangInvalid(t *testing.T) {
	setLang(t, "en")
	for _, tag := range []string{" ", "pt_BR", "pt--BR", "-pt", "pt-", "pt BR", `"><x`, "pt-é", "abcdefghi", "en-abcdefghi", strings.Repeat("ab-", 11) + "abc"} {
		func() {
			defer func() {
				if r, _ := recover().(string); !strings.Contains(r, strconv.Quote(tag)) {
					t.Errorf("%q: panic %v", tag, r)
				}
			}()
			Lang(tag)
		}()
	}
	for _, tag := range []string{"en", "pt-BR", "zh-Hant-TW", "de-CH-1996", "x-private", "en-US-x-twain", "es-419", strings.Repeat("ab-", 11) + "ab"} {
		Lang(tag)
	}
	Lang("en")
	var b strings.Builder
	if err := Document(text("")).Render(context.Background(), &b); err != nil || !strings.Contains(b.String(), `<html lang="en">`) {
		t.Errorf("%v\n%s", err, b.String())
	}
}

// A page under a layout of its own is not touched by ui.Lang, which the
// layout's html element ignores; the digests of a page under the default
// document do not change with it except the frame digest, which counts the
// html tag: the head digest is of the head element alone.
func TestLangAndLayouts(t *testing.T) {
	setStyles(t, "")
	layout := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<!DOCTYPE html><html><head>"); err != nil {
			return err
		}
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		if _, err := io.WriteString(w, "</head><body>"); err != nil {
			return err
		}
		if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</body></html>")
		return err
	})
	page := func() templ.Component { return templ.Join(headBlock("<title>t</title>"), text("<p>one</p>")) }
	under := servePage(func(*http.Request) templ.Component { return Wrap(layout, PageRegion(page())) }, pages())
	plain := servePage(func(*http.Request) templ.Component { return Document(PageRegion(page())) }, pages())
	layoutBefore := getPage(under, "/x", nil)
	plainBefore := getPage(plain, "/x", nil).Body.String()

	setLang(t, "pt-BR")
	layoutAfter := getPage(under, "/x", nil)
	plainAfter := getPage(plain, "/x", nil).Body.String()
	if withoutToken(layoutAfter) != withoutToken(layoutBefore) || strings.Contains(layoutAfter.Body.String(), "lang=") {
		t.Errorf("a root layout's page changed:\n%s", layoutAfter.Body)
	}
	if !strings.Contains(plainAfter, `<html lang="pt-BR">`) {
		t.Fatalf("the default document:\n%s", plainAfter)
	}
	if got, want := headDigestAttr.FindString(plainAfter), headDigestAttr.FindString(plainBefore); got == "" || got != want {
		t.Errorf("head digest %q, without the option %q", got, want)
	}
	if frameOf(plainAfter) == "" || frameOf(plainAfter) == frameOf(plainBefore) {
		t.Errorf("frame digest %q, without the option %q: the html tag counts", frameOf(plainAfter), frameOf(plainBefore))
	}
}
