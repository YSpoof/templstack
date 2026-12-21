package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// withRouteMode makes every route of the rest of the test the page mode
// mode, as the mode lookup of a route tree's page does (routeMode).
func withRouteMode(t *testing.T, mode link.PageMode) {
	t.Helper()
	old := routeMode
	routeMode = func(*http.Request) link.PageMode { return mode }
	t.Cleanup(func() { routeMode = old })
}

// modeRuns counts the renders of the page component of modePage.
var modeRuns atomic.Int64

// modePage serves the page /x in the layout of shownFrame: its region
// declares a signal with a marker and writes <p>page</p>; it counts its
// renders in modeRuns.
func modePage() http.Handler {
	region := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		modeRuns.Add(1)
		return regionPage(1, "<p>page</p>").Render(ctx, w)
	})
	return Page(func(*http.Request) templ.Component { return Wrap(layoutOf(shownFrame), PageRegion(region)) })
}

// runtimeTraces are the bytes of a page that only the browser runtime
// reads: its script element and links, the head and frame attributes, the
// signal table and the region's comments.
var runtimeTraces = []string{"<script", "modulepreload", "data-templstack-", "<!--ts=", "<!--ts& ", "<!--/ts& "}

// Scenario "A page without the runtime": a route marked csr=false renders
// no script element, no preload link, no head or frame attribute, no
// signal table and no region comments; the markup of the layouts and the
// page stays, and the status is the page's. A page of another mode, the
// same render, has all of them.
func TestCSRFalseWritesNoRuntime(t *testing.T) {
	plain := getPage(modePage(), "/x", nil).Body.String()
	for _, trace := range runtimeTraces {
		if !strings.Contains(plain, trace) {
			t.Fatalf("a default page lacks %q:\n%s", trace, plain)
		}
	}
	withRouteMode(t, link.CSROff)
	for _, navigating := range []bool{false, true} {
		rw := getPage(modePage(), "/x", func(r *http.Request) {
			if navigating {
				r.Header.Set(navigateHeader, "1")
			}
		})
		body := rw.Body.String()
		if rw.Code != http.StatusOK {
			t.Errorf("navigating=%v: %d", navigating, rw.Code)
		}
		for _, trace := range runtimeTraces {
			if strings.Contains(body, trace) {
				t.Errorf("navigating=%v: %q in\n%s", navigating, trace, body)
			}
		}
		for _, kept := range []string{`<link rel="stylesheet" href="/a.css">`, `<nav><a href="/a">A</a></nav>`, "<p>page</p>", "</html>"} {
			if !strings.Contains(body, kept) {
				t.Errorf("navigating=%v: no %q in\n%s", navigating, kept, body)
			}
		}
	}
}

// Scenario "Navigating to a page without the runtime": the answer to the
// runtime's navigation holds no head attribute, so the runtime loads it as
// a document (browser/parsePage.js); the headers are a page's.
func TestCSRFalseNavigationIsADocument(t *testing.T) {
	withRouteMode(t, link.CSROff)
	rw, frame := navigation(modePage(), "/x", nil)
	if strings.Contains(rw.Body.String(), "data-templstack-head") || frame != "" {
		t.Errorf("the answer carries a head or frame attribute:\n%s", rw.Body)
	}
	if rw.Header().Get(pageHeader) != currentBuild() || !strings.Contains(rw.Header().Get("Vary"), navigateHeader) {
		t.Errorf("headers %v", rw.Header())
	}
	// Naming the head on screen, it is answered 204 No Content after its
	// render (the heads differ: it has none), with the build, no-store.
	before := modeRuns.Load()
	short, _ := navigation(modePage(), "/x", func(r *http.Request) { r.Header.Set(headHeader, "0123456789abcdef01234567") })
	if short.Code != http.StatusNoContent || short.Body.Len() != 0 || modeRuns.Load() != before+1 ||
		short.Header().Get(pageHeader) != currentBuild() || short.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("with the head named: %d, %d renders, %v\n%s", short.Code, modeRuns.Load()-before, short.Header(), short.Body)
	}
}

// A page that failed shows an error page of the application, not the
// route's mode: the error page loads the runtime as any other.
func TestCSRFalseErrorPageKeepsTheRuntime(t *testing.T) {
	withRouteMode(t, link.CSROff)
	errorPage := func(*http.Request, int) []func() templ.Component {
		return []func() templ.Component{func() templ.Component { return Wrap(layoutOf(shownFrame), PageRegion(text("<p>oops</p>"))) }}
	}
	h := servePage(failing("error"), errorPage)
	rw := getPage(h, "/x", nil)
	if rw.Code != http.StatusInternalServerError || !strings.Contains(rw.Body.String(), "<p>oops</p>") || !strings.Contains(rw.Body.String(), "<script") {
		t.Errorf("%d %s", rw.Code, rw.Body)
	}
	// A navigation naming another head gets the error page too: only a
	// page that rendered with 200 is answered short.
	nav, _ := navigation(h, "/x", func(r *http.Request) { r.Header.Set(headHeader, "0123456789abcdef01234567") })
	if nav.Code != http.StatusInternalServerError || !strings.Contains(nav.Body.String(), "<p>oops</p>") {
		t.Errorf("navigation: %d %s", nav.Code, nav.Body)
	}
}

// The mode of a route is the one its route tree lists for its pattern
// (without the method); no tree, no pattern or no entry is the default. A
// page of a csr=false route has no view: its page data request and view
// navigation are refused as for a page without one.
func TestRouteModeOfATree(t *testing.T) {
	tree := &link.Tree{Spec: link.TreeSpec{
		Views: map[string]string{"/a": viewIndex, "/b/{id}": viewIndex, "/c": viewIndex},
		Modes: map[string]link.PageMode{"/a": link.CSROff, "/b/{id}": link.SSROff},
	}}
	request := func(tree *link.Tree, pattern string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/a", nil)
		r.Pattern = pattern
		if tree != nil {
			r = r.WithContext(context.WithValue(r.Context(), treeKey{}, tree))
		}
		return r
	}
	for _, c := range []struct {
		what    string
		tree    *link.Tree
		pattern string
		mode    link.PageMode
		view    string
	}{
		{"csr=false", tree, "GET /a", link.CSROff, ""},
		{"ssr=false", tree, "GET /b/{id}", link.SSROff, viewIndex},
		{"no entry", tree, "GET /c", "", viewIndex},
		{"no pattern", tree, "", "", ""},
		{"no tree", nil, "GET /a", "", ""},
	} {
		r := request(c.tree, c.pattern)
		if mode, view := routeMode(r), routeView(r); mode != c.mode || view != c.view {
			t.Errorf("%s: mode %q view %q", c.what, mode, view)
		}
	}
}

// A csr=false page is never in the views pages.js names, even when the
// tree lists a view for it and views are on.
func TestCSRFalseIsNotInPagesViews(t *testing.T) {
	withPageData(t)
	var s treeSet
	spec := treeSpec(webRoot)
	spec.Pages = []string{"/a", "/b"}
	spec.Views = map[string]string{"/a": viewIndex, "/b": viewIndex}
	spec.Modes = map[string]link.PageMode{"/a": link.CSROff}
	tree := s.addTree(spec)
	if names := viewNames(tree); len(names) != 1 || names["/b"] == "" {
		t.Errorf("views %v", names)
	}
	if body := string(s.pagesOf(tree).body); strings.Contains(body, `"/a":`) || !strings.Contains(body, `"/b":`) {
		t.Errorf("pages.js %s", body)
	}
}

// An ssr=false page of a tree whose addresses end in a slash is rendered by
// the browser as any other: with the default ServerNavigation(true),
// pages.js names its view, says the tree's addresses end in a slash, and
// lists the page in csr.
func TestSSRFalseInASlashTree(t *testing.T) {
	var s treeSet
	spec := treeSpec(webRoot)
	spec.Pages, spec.Views, spec.Slash = []string{"/a", "/tool"}, map[string]string{"/a": viewIndex, "/tool": viewIndex}, true
	spec.Modes = map[string]link.PageMode{"/tool": link.SSROff}
	tree := s.addTree(spec)
	checkModes(tree)
	want := "export default [\"/a\",\"/tool\"];\nexport const views = {\"/tool\":\"" + viewName(viewIndex) + "\"};\nexport const slash = true;\nexport const csr = [\"/tool\"];\n"
	if got := pagesText(&s, tree); got != want {
		t.Errorf("pages.js:\n%s\nwant:\n%s", got, want)
	}
}

// withGuardedView puts the registered view key behind a chain of its own,
// for the rest of the test, and returns the chain, for a page to be behind.
func withGuardedView(t *testing.T, key string) *link.Middleware {
	t.Helper()
	m := &link.Middleware{Package: "test guarded " + key, Own: []func(http.Handler) http.Handler{passOn}}
	guards.Lock()
	it := item{viewKind, key}
	old := guards.items[it]
	guards.items[it] = &origin{chain: m}
	guards.Unlock()
	chainsVersion.Add(1)
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		guards.items[it] = old
		chainsVersion.Add(1)
	})
	return m
}

// A tree's ssr=false page needs a view the browser renders: without one,
// CheckModes panics at start, naming the route. A mode that is no mode, or
// a route that is no page of the tree, panics at registration.
func TestCheckModes(t *testing.T) {
	registerView("uiViewTest.NoReads", viewSource, "null", nil)
	tree := func(mode link.PageMode, view string, edit func(*link.TreeSpec)) *link.Tree {
		spec := treeSpec(webRoot)
		spec.Pages, spec.Views = []string{"/tool"}, map[string]string{"/tool": view}
		spec.Modes = map[string]link.PageMode{"/tool": mode}
		if edit != nil {
			edit(&spec)
		}
		var s treeSet
		return s.addTree(spec)
	}
	checkModes(tree(link.SSROff, viewIndex, nil))
	checkModes(tree(link.CSROff, "", nil))
	mustPanic(t, "no view", func() { checkModes(tree(link.SSROff, "uiViewTest.none", nil)) }, "route /tool", webRoot, "ssr=false", "no registered view")
	mustPanic(t, "a server view", func() { checkModes(tree(link.SSROff, "uiViewTest.NoReads", nil)) }, "route /tool", "navigates through the server")
	checkModes(tree(link.SSROff, viewIndex, func(s *link.TreeSpec) { s.Slash = true }))
	mustPanic(t, "an unknown mode", func() { tree("ssr=true", viewIndex, nil) }, "mode", "ssr=true", "/tool")
	mustPanic(t, "no such page", func() { tree(link.SSROff, viewIndex, func(s *link.TreeSpec) { s.Pages = []string{"/other"} }) }, "/tool")
}
