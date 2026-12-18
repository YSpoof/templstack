package ui

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// splitLayout is a layout whose head holds a title and a description,
// with a ui.Head of before ahead of { children... } and one of after
// behind it ("" for none).
func splitLayout(before, after string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		io.WriteString(w, `<!DOCTYPE html><html><head><meta charset="utf-8"><title>Literal</title><meta name="description" content="lit">`)
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		io.WriteString(w, `</head><body>`)
		parts := []templ.Component{templ.GetChildren(ctx)}
		if before != "" {
			parts = append([]templ.Component{headBlock(before)}, parts...)
		}
		if after != "" {
			parts = append(parts, headBlock(after))
		}
		if err := templ.Join(parts...).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, `</body></html>`)
		return err
	})
}

// splitHandler serves /posts/{id} in layout, its region a page whose
// ui.Head holds page, to GET navigations and view navigations.
func splitHandler(t *testing.T, layout templ.Component, page string) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	h := behind(&link.Middleware{Package: "test data"}, Page(func(r *http.Request) templ.Component {
		return Wrap(layout, PageRegion(templ.Join(text("<p>page</p>"), headBlock(page))))
	}))
	mux := http.NewServeMux()
	mux.Handle("GET /posts/{id}", h)
	mux.Handle("POST /posts/{id}", formPost(h))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// headRegionOf returns what the head region of page holds between its two
// comments, the separator of a frame document included.
func headRegionOf(t *testing.T, page string) string {
	t.Helper()
	token := regexp.QuoteMeta(render.PageToken(page))
	m := regexp.MustCompile(`<!--ts\^ ` + token + `-->(.*?)<!--/ts\^ ` + token + `--></head>`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no head region in\n%s", page)
	}
	return m[1]
}

// elements returns the head elements of html, as one ui.Head would read
// them.
func elements(t *testing.T, html string) []headElement {
	t.Helper()
	out, err := readBlock([]byte(html), "NOTOKEN")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// joined returns the markup of list, in order.
func joined(list []headElement) string {
	var b strings.Builder
	for _, e := range list {
		b.Write(e.html)
	}
	return b.String()
}

// Scenario "Head in a view navigation's frame document": its head region
// holds the head's elements merged with the layout's blocks before the page
// region, the separator, then the blocks after it merged; the page's own
// blocks never render. Merging the two parts around the page's block, as the
// browser does, gives the GET navigation's region, which has no separator.
func TestFrameDocumentHeadSplit(t *testing.T) {
	const (
		before = `<title>Default</title><meta property="og:type" content="site">`
		page   = `<title>Page</title><meta name="description" content="page">`
		after  = `<meta property="og:type" content="article"><link rel="canonical" href="/c">`
	)
	cases := []struct {
		name           string
		before, after  string
		prefix, suffix string
	}{
		{"before and after", before, after, `<meta name="description" content="lit"><title>Default</title><meta property="og:type" content="site">`, after},
		{"no block after", before, "", `<meta name="description" content="lit"><title>Default</title><meta property="og:type" content="site">`, ""},
		{"only after", "", after, `<title>Literal</title><meta name="description" content="lit">`, after},
	}
	for _, c := range cases {
		h := splitHandler(t, splitLayout(c.before, c.after), page)
		get, frame := navigation(h, "/posts/3", nil)
		if frame == "" {
			t.Fatalf("%s: no frame digest:\n%s", c.name, get.Body)
		}
		rw := postView(h, "/posts/3", `[]`, frame, "", nil)
		body := rw.Body.String()
		if rw.Header().Get(viewHeader) != "1" {
			t.Fatalf("%s: no frame document: %d\n%s", c.name, rw.Code, body)
		}
		separator := "<!--ts^ " + render.PageToken(body) + " page-->"
		if got, want := headRegionOf(t, body), c.prefix+separator+c.suffix; got != want {
			t.Errorf("%s: frame document's region\n%s\nwant\n%s", c.name, got, want)
		}
		region := headRegionOf(t, get.Body.String())
		merged := mergeHead([][]headElement{elements(t, c.prefix), elements(t, page), elements(t, c.suffix)})
		if strings.Contains(region, " page-->") || joined(merged) != region {
			t.Errorf("%s: GET region\n%s\nthe browser's merge\n%s", c.name, region, joined(merged))
		}
	}
}

// splitCase is one case of the merge's equivalence: the head's own elements,
// the layouts' blocks before the page region, the page's, those after.
type splitCase struct {
	name                string
	literal             string
	before, page, after []string
}

// splitCases are the cases of TestMergeHeadSplitEquivalence: duplicate keys
// across the three parts, two titles, a title only after the region, repeats
// inside one block, empty parts.
var splitCases = []splitCase{
	{name: "all empty"},
	{name: "literal only", literal: `<title>L</title><meta name="description" content="l">`},
	{name: "page only", page: []string{`<title>P</title>`}},
	{name: "title in each part", literal: `<title>L</title>`, before: []string{`<title>B</title>`}, page: []string{`<title>P</title>`}, after: []string{`<title>A</title>`}},
	{name: "a title only after the region", literal: `<meta name="description" content="l">`, page: []string{`<meta name="description" content="p">`}, after: []string{`<title>A</title>`}},
	{name: "two titles in one page block", before: []string{`<title>B</title>`}, page: []string{`<title>P1</title><title>P2</title>`}},
	{name: "two titles in one block after", page: []string{`<title>P</title>`}, after: []string{`<title>A1</title><title>A2</title>`}},
	{name: "two titles in the head", literal: `<title>L1</title><title>L2</title>`, page: []string{`<meta name="description" content="p">`}},
	{name: "repeats inside one block", before: []string{`<meta property="og:image" content="1"><meta property="og:image" content="2">`}, page: []string{`<meta property="og:image" content="3"><meta property="og:image" content="4">`}, after: []string{`<link rel="alternate" href="/a"><link rel="alternate" href="/b">`}},
	{name: "the same key before and after", literal: `<meta name="description" content="l">`, before: []string{`<meta name="description" content="b">`}, page: []string{`<title>P</title>`}, after: []string{`<meta name="description" content="a">`}},
	{name: "the page's key only before", before: []string{`<meta name="robots" content="index"><link rel="canonical" href="/b">`}, page: []string{`<link rel="canonical" href="/p">`}},
	{name: "several blocks per part", before: []string{`<title>B1</title>`, `<meta name="keywords" content="b">`, `<title>B2</title>`}, page: []string{`<meta name="keywords" content="p">`, `<title>P</title>`, `<meta name="keywords" content="p2"><meta name="keywords" content="p3">`}, after: []string{`<meta property="og:title" content="a">`, `<meta property="og:title" content="a2"><title>A</title>`}},
	{name: "empty blocks", before: []string{"", `<title>B</title>`, ""}, page: []string{""}, after: []string{"", ""}},
	{name: "after repeats a key the page repeats", page: []string{`<meta property="og:image" content="1"><meta property="og:image" content="2">`}, after: []string{`<meta property="og:image" content="3">`}},
	{name: "page empty, before and after", literal: `<title>L</title>`, before: []string{`<meta name="author" content="b">`}, after: []string{`<meta name="author" content="a"><title>A</title>`}},
}

// Rule "the split merge equals the merge": mergeHead folded over the head's
// elements and every block in render order equals folding the merged prefix
// (head and blocks before the region), the page's blocks, then the merged
// suffix (blocks after it) as one block.
func TestMergeHeadSplitEquivalence(t *testing.T) {
	for _, c := range splitCases {
		blocks := func(list []string) [][]headElement {
			var out [][]headElement
			for _, html := range list {
				out = append(out, elements(t, html))
			}
			return out
		}
		literal := elements(t, c.literal)
		var all [][]headElement
		all = append(all, literal)
		all = append(all, blocks(c.before)...)
		all = append(all, blocks(c.page)...)
		all = append(all, blocks(c.after)...)
		prefix := mergeHead(append([][]headElement{literal}, blocks(c.before)...))
		suffix := mergeHead(blocks(c.after))
		split := mergeHead(append(append([][]headElement{prefix}, blocks(c.page)...), suffix))
		if got, want := joined(split), joined(mergeHead(all)); got != want {
			t.Errorf("%s: split %s, whole %s", c.name, got, want)
		}
	}
}
