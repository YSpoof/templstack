package ui

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// Scenarios of "Precedence in the page head" and "Keys in the page head":
// the head's literal elements, the layout's block before the page, the
// page's blocks and the layout's block after the page, merged.
func TestPageHeadPrecedence(t *testing.T) {
	for _, test := range []struct {
		name, head, layout, page, after, want string
	}{
		{name: "page overrides the layout", layout: "<title>Site</title>", page: "<title>Post</title>", want: "<title>Post</title>"},
		{name: "default kept", layout: `<title>Site</title><meta name="description" content="A">`, page: "<title>Post</title>",
			want: `<meta name="description" content="A"><title>Post</title>`},
		{name: "literal title in the layout", head: "<title>Site</title>", page: "<title>Post</title>", want: "<title>Post</title>"},
		{name: "literal elements moved", head: "<TITLE>Site</TITLE>\n<meta name=\"description\" content=\"A\">", want: "<TITLE>Site</TITLE><meta name=\"description\" content=\"A\">"},
		{name: "literal link stays in place", head: `<link rel="canonical" href="/a">`, page: `<link rel="canonical" href="/b">`, want: `<link rel="canonical" href="/b">`},
		{name: "repeated property in one block",
			layout: `<meta property="og:image" content="a">`,
			page:   `<meta property="og:image" content="b"><meta property="og:image" content="c">`,
			want:   `<meta property="og:image" content="b"><meta property="og:image" content="c">`},
		{name: "one title per block, the last", page: "<title>A</title><title>B</title>", want: "<title>B</title>"},
		{name: "a block after the page overrides it", page: "<title>Post</title>", after: "<title>Forced</title>", want: "<title>Forced</title>"},
		{name: "name in another case", layout: `<meta name="Description" content="A">`, page: `<meta name="description" content="B">`, want: `<meta name="description" content="B">`},
		{name: "property and name differ", layout: `<meta property="og:title" content="A">`, page: `<meta name="title" content="B">`,
			want: `<meta property="og:title" content="A"><meta name="title" content="B">`},
		{name: "rel tokens", layout: `<link rel="alternate" hreflang="de" href="/de"><link rel="icon" href="/i">`, page: `<link rel=" ALTERNATE " hreflang="fr" href="/fr">`,
			want: `<link rel="icon" href="/i"><link rel=" ALTERNATE " hreflang="fr" href="/fr">`},
	} {
		var page []templ.Component
		for _, block := range []string{test.page, test.after} {
			if block != "" {
				page = append(page, headBlock(block))
			}
		}
		var before templ.Component
		if test.layout != "" {
			before = headBlock(test.layout)
		}
		rec := servePageHead(headLayout(test.head, before, templ.Join(page...)))
		if got := regionOf(t, rec.Body.String()); got != test.want {
			t.Errorf("%s: region %q, want %q", test.name, got, test.want)
		}
		if test.name == "literal link stays in place" && !strings.Contains(rec.Body.String(), `<meta charset="utf-8"><link rel="canonical" href="/a">`) {
			t.Errorf("%s: %q", test.name, rec.Body)
		}
	}
}

// childrenOf renders the children a layout was given.
var childrenOf = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	return templ.GetChildren(ctx).Render(templ.ClearChildren(ctx), w)
})

// Scenario "Nested layouts": the root layout, the posts layout and the
// page each set a title; the page's wins.
func TestPageHeadNestedLayouts(t *testing.T) {
	root := headLayout("", headBlock("<title>Root</title>"), childrenOf)
	posts := templ.Join(headBlock("<title>Posts</title>"), childrenOf)
	rec := servePageHead(Wrap(root, Wrap(posts, headBlock("<title>Page</title>"))))
	if got := regionOf(t, rec.Body.String()); got != "<title>Page</title>" {
		t.Errorf("region %q", got)
	}
}

// Scenarios of "Head region": the region is written once ui.Scripts or
// ui.Head ran, a render with neither is unchanged, and the region does
// not change the digest.
func TestPageHeadRegion(t *testing.T) {
	// ui.Scripts alone: the literal title moves to the end of the head.
	rec := servePageHead(layoutPage("A", "<p>one</p>"))
	body := rec.Body.String()
	if got := regionOf(t, body); got != "<title>A</title>" || strings.Count(body, "<title>") != 1 {
		t.Errorf("Scripts alone: %q", body)
	}
	// Neither: unchanged.
	const plain = `<!DOCTYPE html><html><head><title>A</title><meta name="description" content="x"></head><body>b</body></html>`
	if rec := servePageHead(text(plain)); rec.Body.String() != plain {
		t.Errorf("plain render: %q", rec.Body)
	}
	// ui.Head without ui.Scripts: a region still.
	rec = servePageHead(templ.Join(text("<html><head><title>A</title></head><body>"), headBlock("<title>B</title>"), text("</body></html>")))
	if m := regionPattern.FindStringSubmatch(rec.Body.String()); m == nil || m[2] != "<title>B</title>" || strings.Count(rec.Body.String(), "<title>") != 1 {
		t.Errorf("Head alone: %q", rec.Body)
	}
	// Scenario "Digest unchanged": two pages with other titles and
	// descriptions, and a page without ui.Head, have one digest.
	digests := map[string]bool{}
	for _, c := range []templ.Component{
		headLayout("<title>Site</title>", nil, headBlock(`<title>First</title><meta name="description" content="A">`)),
		headLayout("<title>Site</title>", nil, headBlock(`<title>Second</title><meta name="description" content="B"><meta property="og:image" content="x">`)),
		headLayout("<title>Site</title>", nil, text("")),
	} {
		m := headAttr.FindStringSubmatch(servePageHead(c).Body.String())
		if m == nil {
			t.Fatal("no digest")
		}
		digests[m[1]] = true
	}
	if len(digests) != 1 {
		t.Errorf("digests %v, want one", digests)
	}
}

// Scenarios of "Page head needs a readable head": ui.Head fails the render
// in a document without a readable head; without ui.Head such a document
// renders as before.
func TestPageHeadUnreadable(t *testing.T) {
	for _, test := range []struct{ name, head, want string }{
		{"unclosed comment", "<!-- never closed", "the head cannot be read"},
		{"text in the head", "text", "the head cannot be read"},
	} {
		logged := captureCallLog(t)
		rec := servePageHead(headLayout(test.head, headBlock("<title>x</title>"), text("")))
		if rec.Code != http.StatusInternalServerError || !strings.Contains(logged.String(), test.want) {
			t.Errorf("%s: %d, log %q", test.name, rec.Code, logged)
		}
		rec = servePageHead(headLayout(test.head+"<title>y</title>", nil, text("")))
		if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "ts^") {
			t.Errorf("%s without ui.Head: %d %q", test.name, rec.Code, rec.Body)
		}
	}
	logged := captureCallLog(t)
	rec := servePageHead(templ.Join(text("<p>bare</p>"), headBlock("<title>x</title>")))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(logged.String(), "the document has no head element") {
		t.Errorf("no head: %d, log %q", rec.Code, logged)
	}
}

// Scenarios of "Page head of error pages": an error page sets its own
// title, and the failed page's blocks are gone with it.
func TestPageHeadErrorPages(t *testing.T) {
	errorPage := headLayout("", nil, templ.Join(headBlock("<title>Not found</title>"), text("<h1>missing</h1>")))
	rec := servePageHead(noPage, errorPage)
	if rec.Code != http.StatusNotFound || regionOf(t, rec.Body.String()) != "<title>Not found</title>" {
		t.Errorf("not found: %d %q", rec.Code, rec.Body)
	}
	captureCallLog(t)
	failed := headLayout("", nil, templ.Join(headBlock("<title>Post</title>"), failingComponent("error")))
	rec = servePageHead(failed, headLayout("", nil, text("<h1>failed</h1>")))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "Post") || regionOf(t, rec.Body.String()) != "" {
		t.Errorf("failed: %d %q", rec.Code, rec.Body)
	}
}

// checkRegionKeepsDigest requires that moving the head's title and
// descriptive meta elements of d into a region leaves its digest as it is,
// and that a window does not change its scan (checkWindowKeepsScan). The
// digest tests call it for every document of theirs.
func checkRegionKeepsDigest(t *testing.T, d string) {
	t.Helper()
	checkWindowKeepsScan(t, d)
	rc := &render.Context{}
	moved, err := placeHead([]byte(d), &headState{attr: "x"}, rc)
	if err != nil {
		t.Fatalf("%q: %v", d, err)
	}
	want, _ := headDigest([]byte(d))
	if got, _ := headDigest(bytes.ReplaceAll(moved, []byte(rc.Token()), nil)); got != want {
		t.Errorf("the region changes the digest of %q: %q", d, moved)
	}
}
