package main

import (
	"net/http"
	"slices"
	"strconv"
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

// TestAddBoundsThePosts: anyone who can load the page can call addPost, as
// often as they like, so the store keeps maxPosts posts at most, the newest,
// and a post's id is never given twice.
func TestAddBoundsThePosts(t *testing.T) {
	reset()
	t.Cleanup(reset)
	c := uitest.New(t, Handler())
	for i := range maxPosts + 5 {
		if got := uitest.Value[string](c.Call(addPost, "Post "+strconv.Itoa(i))); got != "" {
			t.Fatalf("add %d: %q", i, got)
		}
	}
	if n := uitest.Value[int](c.Resource(countPosts)); n != maxPosts {
		t.Errorf("after %d adds: %d posts, want %d", maxPosts+5, n, maxPosts)
	}
	seen := map[string]bool{}
	for page := 1; ; page++ {
		rows := uitest.Value[[]PostRow](c.Resource(listPosts, "", page))
		if len(rows) == 0 {
			break
		}
		if page == 1 && rows[0].Title != "Post "+strconv.Itoa(maxPosts+4) {
			t.Errorf("the first row: %q, want the newest post", rows[0].Title)
		}
		for _, r := range rows {
			if seen[r.ID] {
				t.Errorf("the id %s is given twice", r.ID)
			}
			seen[r.ID] = true
		}
	}
}

// reset puts the store and the flaky search back as the program starts.
func reset() {
	store.Lock()
	store.posts = seed()
	store.next = len(store.posts) + 1
	store.Unlock()
	flaky.Store(0)
}
