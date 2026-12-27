package differ

import (
	"strings"
	"testing"
)

// Two runs that both show no page region compared nothing: the row is a
// difference, not an equal page.
func TestDifferNoRegionInEitherRun(t *testing.T) {
	serverRender, browserRender := "server", "browser"
	a := outcome{nav: navigation{Swap: "region", Render: &serverRender}}
	b := outcome{nav: navigation{Swap: "region", Render: &browserRender}}
	got := compare(a, b, false).defects()
	if len(got) != 1 || got[0] != "markup: no page region in either run: nothing was compared" {
		t.Errorf("no region in either run: %q", got)
	}
}

// What a page threw in a run (an uncaught error, a rejection nothing
// handled) is a defect of the row, with the run's name, also when the
// regions are equal; an entry of knownDifferences does not excuse it. What
// the page wrote with console.error is not: the development mode reports
// with it.
func TestDifferThrownFailsTheRow(t *testing.T) {
	serverRender, browserRender := "server", "browser"
	before := &snap{Raw: `<p>1</p>`, Markup: text(`<p>1</p>`), Title: "Page", Path: "/p"}
	run := func(render *string) outcome {
		return outcome{nav: navigation{Swap: "region", Render: render}, before: before}
	}
	r := row{a: run(&serverRender), b: run(&browserRender)}
	r.b.errors = []string{"templstack: a report"}
	r.cmp = compare(r.a, r.b, false)
	if got := r.defects(); len(got) != 0 {
		t.Errorf("equal runs, a console.error: %q", got)
	}
	r.b.thrown = []string{"TypeError: x is not a function"}
	if got := r.defects(); len(got) != 1 || got[0] != "browser run threw: TypeError: x is not a function" {
		t.Errorf("the browser run threw: %q", got)
	}
	r.a.thrown = []string{"Error: a\n  second line", "Error: b"}
	if got := r.defects(); len(got) != 2 || got[0] != "server run threw: Error: a second line | Error: b" {
		t.Errorf("the server run threw: %q", got)
	}
	if got := beyond(known{why: "a cause"}, r.a, r.b, false); len(got) != 2 || !strings.HasPrefix(got[0], "server run threw: ") {
		t.Errorf("beyond a known entry: %q", got)
	}
}

// The page's part of the head (viewHead.js: what stands between the head
// region's comments) is compared as the title is: one meta element that
// differs is a difference, the tokens of its comments aside.
func TestDifferHeadRegion(t *testing.T) {
	server := &snap{Raw: `<p>1</p>`, Markup: text(`<p>1</p>`), Title: "Page", Path: "/p", Head: `<title>Page</title><meta name="description" content="a">`}
	browser := *server
	if got := differs(server, &browser); got != "" {
		t.Errorf("equal heads: %q", got)
	}
	browser.Head = `<title>Page</title><meta name="description" content="b">`
	if got := differs(server, &browser); !strings.HasPrefix(got, "title head region at byte 34:") {
		t.Errorf("a meta element that differs: %q", got)
	}
	browser.Head = `<meta content="a" name="description"><title>Page</title>`
	if got := differs(server, &browser); !strings.HasPrefix(got, "title head region at byte 1:") {
		t.Errorf("the elements in another order: %q", got)
	}
	browser.Head = `<title>Page</title><meta content="a" name="description">`
	if got := differs(server, &browser); got != "" {
		t.Errorf("the attributes in another order: %q", got)
	}
}
