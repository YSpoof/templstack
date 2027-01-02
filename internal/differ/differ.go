// Package differ is the differential test of page views: for every page of
// an example route tree whose view navigates in the browser (templstack
// generate -explain says "SSR+CSR"), the page region after a
// server navigation (ui.ServerNavigation(true), the default) equals the
// region after a navigation the browser renders from the page's view
// (ui.ServerNavigation(false)), in headless Chrome, and stays equal after
// one interaction; so are the title, the address and the head region's
// elements, and neither run's page throws.
//
// Each example tree is a main package of its own, with its own route tree,
// so each holds a small differ_e2e_test.go that lists its navigable pages
// (Patterns, or a list of Page for a page that needs an address or a Skip)
// and calls Run; this package holds everything else and registers no tree.
// Every run serves the tree from a fresh child process of the test binary
// (the examples keep state in package variables).
//
// Three small trees (smoke) always run; the others when TEMPLSTACK_DIFF=1:
//
//	TEMPLSTACK_DIFF=1 CAP_TIMEOUT=3000 scripts/e2e.sh -run Differ -v -count=1 -timeout=40m
//
// The report, a table of every page, is logged and written to
// .templstack/differ-report.txt at the module's root.
package differ

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// Page is a page of a tree whose view navigates: its route pattern as
// templstack generate -explain prints it (/posts/{id}, /{$}), and, for a
// pattern with parameters, the address to visit when no link of the tree's
// pages leads to one. A page that cannot be compared (no start page, no
// address) fails the test unless Skip says why, which the report prints;
// a page with a Skip that can be compared fails too.
type Page struct {
	Pattern string
	URL     string
	Skip    string
}

// Patterns returns the pages of patterns, for a tree whose pages need no
// address and no Skip.
func Patterns(patterns ...string) []Page {
	pages := make([]Page, len(patterns))
	for i, p := range patterns {
		pages[i] = Page{Pattern: p}
	}
	return pages
}

// Tree is an example route tree: its directory's name under examples/, the
// handler its main serves, and its pages whose view navigates.
type Tree struct {
	Name    string
	Handler func() http.Handler
	Pages   []Page
	// Start is the address the scout begins at, "/" when empty. It must
	// answer 200 to the tree's visitor: a tree without a page at /, or
	// whose / redirects or answers 404, gives another.
	Start string
	// Visitor, when set, makes the visitor every request of the tree comes
	// from: given the tree's handler, fresh in each server (the scout's and
	// both runs' alike), it returns the Cookie header added to each request,
	// after the browser's own cookies: a fixed cookie, or a session it
	// signs in through the tree's own procedure.
	Visitor func(tree http.Handler) (cookie string, err error)
}

// smoke are the trees that run without TEMPLSTACK_DIFF=1: small, stable,
// equal.
var smoke = []string{"rules", "prefetch", "shared_funcs"}

// Run is the differential test of tree; in a child that serveEnv starts,
// it serves the tree instead.
func Run(t *testing.T, tree Tree) {
	if mode := os.Getenv(serveEnv); mode != "" {
		serve(t, tree, mode)
		return
	}
	if os.Getenv("TEMPLSTACK_DIFF") != "1" && !slices.Contains(smoke, tree.Name) {
		t.Skip("runs with TEMPLSTACK_DIFF=1")
	}
	begin := time.Now()
	sc := scoutTree(t, tree)
	c := startChrome(t, catchScript, 30*time.Minute)
	var rows []row
	for _, page := range tree.Pages {
		t.Run(page.Pattern, func(t *testing.T) {
			c.t = t
			r := runRow(c, sc, tree, page)
			rows = append(rows, r)
			checkRow(t, r)
		})
	}
	c.t = t
	report(t, tree.Name, rows, time.Since(begin))
}

// scoutTree learns the tree from a browser-mode server, which serves the
// scout until the test ends, and fails the test for a page pages.js names a
// view of that tree's list lacks.
func scoutTree(t *testing.T, tree Tree) *scout {
	t.Helper()
	srv, err := startServer(t, "browser", testscale.Limit(30*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.stop)
	var extra []string
	listed := map[string]bool{}
	for _, p := range tree.Pages {
		listed[listForm(p.Pattern)] = true
		if p.URL != "" {
			extra = append(extra, p.URL)
		}
	}
	sc, err := newScout(srv.url, tree.Start, extra)
	if err != nil {
		t.Fatal(err)
	}
	for pattern := range sc.views {
		// A page /files/{path...} has a route /files of its own, beside it.
		if !listed[pattern] && !listed[pattern+"/{...}"] {
			t.Errorf("pages.js names the view of %s, which the tree's list in differ_e2e_test.go lacks: add it", pattern)
		}
	}
	return sc
}

// row is a page's line of the report.
type row struct {
	page          string
	target, start string
	linked        bool
	skip          string // why the page was not compared
	listed        string // the page's Skip in the tree's list
	a, b          outcome
	cmp           comparison
	known         string // its entry in knownDifferences: why
	sometimes     bool   // its entry says the difference is driven by time: an equal row passes
	// beyond is what differs outside what the entry excuses: the runs'
	// failures and the comparison of the runs as the entry reads them.
	beyond []string
	key    string
}

// runRow runs page in both modes and compares them.
func runRow(c *cdp, sc *scout, tree Tree, page Page) row {
	r := row{page: page.Pattern, key: tree.Name + " " + page.Pattern, listed: page.Skip}
	k, isKnown := knownDifferences[r.key]
	r.known, r.sometimes = k.why, k.sometimes
	r.target, r.skip = sc.target(page)
	if r.skip != "" {
		return r
	}
	r.start, r.linked, r.skip = sc.start(r.target)
	if r.skip != "" {
		return r
	}
	view := sc.views[listForm(page.Pattern)]
	r.a = runPage(c, "server", r.start, r.target, view)
	r.b = runPage(c, "browser", r.start, r.target, view)
	csr := slices.Contains(sc.csr, listForm(page.Pattern))
	r.cmp = compare(r.a, r.b, csr)
	if isKnown {
		r.beyond = beyond(k, r.a, r.b, csr)
	}
	return r
}

// beyond returns what differs between runs a and b of a page outside what
// its entry k excuses: a run that failed or threw, and the comparison of the runs
// with what k reads replaced, without the render for an entry that excuses
// it.
func beyond(k known, a, b outcome, csr bool) []string {
	rest := row{a: a, b: b, cmp: compare(k.read(a), k.read(b), csr)}
	if k.render {
		rest.cmp.render = ""
	}
	return rest.defects()
}

// defects returns what makes the row a difference: a run that failed or
// whose page threw (an uncaught error, a rejection nothing handled), or
// what the comparison found.
func (r row) defects() []string {
	var out []string
	for _, run := range []struct {
		name string
		o    outcome
	}{{"server", r.a}, {"browser", r.b}} {
		if run.o.failure != "" {
			out = append(out, run.name+" run failed: "+run.o.failure)
		}
		if len(run.o.thrown) > 0 {
			out = append(out, run.name+" run threw: "+shortErrors(run.o.thrown))
		}
	}
	return append(out, r.cmp.defects()...)
}

// checkRow fails t for a difference knownDifferences does not list, for an
// entry whose page is equal now (unless the entry says the difference is
// driven by time, when equal passes) or differs beyond what the entry
// excuses, for a page that could not be compared without a Skip in the
// tree's list, and for a Skip whose page could.
func checkRow(t *testing.T, r row) {
	t.Helper()
	switch {
	case r.skip != "" && r.listed == "":
		t.Errorf("%s cannot be compared: %s; make it comparable, or give its entry in the tree's list Skip: \"why\"", r.page, r.skip)
		return
	case r.skip != "":
		t.Skipf("Skip %q: %s", r.listed, r.skip)
	case r.listed != "":
		t.Errorf("%s can be compared now: remove its Skip %q from the tree's list", r.page, r.listed)
	}
	defects := r.defects()
	switch {
	case len(defects) > 0 && r.known == "":
		t.Errorf("%s -> %s differs:\n  %s\n  requests: server run [%s], browser run [%s]\n  server run errors: %s\n  browser run errors: %s", r.start, r.target,
			strings.Join(defects, "\n  "), r.a.requests, r.b.requests, shortErrors(r.a.errors), shortErrors(r.b.errors))
	case len(defects) == 0 && r.known != "" && !r.sometimes:
		t.Errorf("%s is equal now: remove its entry %q from knownDifferences (internal/differ/known.go)", r.target, r.key)
	case len(r.beyond) > 0:
		t.Errorf("%s -> %s differs beyond its entry %q of knownDifferences (%s), which excuses only what it reads:\n  %s", r.start, r.target, r.key, r.known, strings.Join(r.beyond, "\n  "))
	case len(defects) > 0:
		t.Logf("known difference (%s):\n  %s", r.known, strings.Join(defects, "\n  "))
	case r.known != "":
		t.Logf("equal in this run; its entry %q lists the difference as time-driven (%s)", r.key, r.known)
	}
}
