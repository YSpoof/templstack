package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPageCarriesTheFirstSet renders the page: it carries the set of the
// list its block reads, equal to the endpoint's answer for the same
// arguments, and nothing of the count the server alone reads, nor any
// post's staff note.
func TestPageCarriesTheFirstSet(t *testing.T) {
	reset()
	c := uitest.New(t, Handler())
	page := c.Get("/")
	if page.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", page.Status)
	}
	rows, ok := uitest.Embedded[[]PostRow](page, listPosts, "", 1)
	if !ok || len(rows) != pageSize || rows[0].Title != "Notes on apple" {
		t.Fatalf("embedded first set: %v, %v", rows, ok)
	}
	if fetched := uitest.Value[[]PostRow](c.Resource(listPosts, "", 1)); !slices.Equal(fetched, rows) {
		t.Errorf("the endpoint answers %v, the page carries %v", fetched, rows)
	}
	if _, ok := uitest.Embedded[int](page, countPosts); ok {
		t.Error("the page carries the count, which the server alone reads")
	}
	if strings.Contains(page.Body, "staff only") {
		t.Error("a staff note is in the page")
	}
	if !strings.Contains(page.Clean(), `<p id="count">12 posts when the page loaded</p>`) {
		t.Errorf("the count is not shown:\n%s", page.Clean())
	}
}

// TestEndpoint reads the resources as the browser does: a search, a page
// past the end, a detail and a missing one, and a flaky search that fails
// every other time.
func TestEndpoint(t *testing.T) {
	reset()
	c := uitest.New(t, Handler())
	if rows := uitest.Value[[]PostRow](c.Resource(listPosts, "MAPLE", 1)); len(rows) != 1 || rows[0].Title != "Notes on maple" {
		t.Errorf("search maple: %v", rows)
	}
	if rows := uitest.Value[[]PostRow](c.Resource(listPosts, "", 99)); len(rows) != 0 {
		t.Errorf("a page past the end: %v", rows)
	}
	if d := uitest.Value[PostDetail](c.Resource(postDetail, "3")); d.Body != "A post about pepper." {
		t.Errorf("detail of 3: %+v", d)
	}
	if a := c.Resource(postDetail, "nope"); a.Status != http.StatusNotFound {
		t.Errorf("a missing post: status %d", a.Status)
	}
	if a := c.Resource(listPosts, "flaky", 1); a.Status != http.StatusInternalServerError {
		t.Errorf("the first flaky read: status %d", a.Status)
	}
	if a := c.Resource(listPosts, "flaky", 1); a.Status != http.StatusOK {
		t.Errorf("the second flaky read: status %d", a.Status)
	}
}

// TestAddRefreshesTheList adds a post: the answer names the list as stale,
// and the list's first set then starts with it.
func TestAddRefreshesTheList(t *testing.T) {
	reset()
	c := uitest.New(t, Handler())
	a := c.Call(addPost, "Fresh post")
	if uitest.Value[string](a) != "" || !a.Refreshes(listPosts) {
		t.Fatalf("add: %q, refreshes the list: %v", uitest.Value[string](a), a.Refreshes(listPosts))
	}
	if rows := uitest.Value[[]PostRow](c.Resource(listPosts, "", 1)); rows[0].Title != "Fresh post" {
		t.Errorf("the list after the add: %v", rows)
	}
	if got := uitest.Value[string](c.Call(addPost, "  ")); got == "" {
		t.Error("an empty title was added")
	}
}

// reset puts the store and the flaky search back as the program starts.
func reset() {
	store.Lock()
	store.posts = seed()
	store.Unlock()
	flaky.Store(0)
}
