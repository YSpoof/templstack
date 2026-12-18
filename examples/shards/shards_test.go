package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestPage renders the page: two instances of the shard, each starting from
// the empty query with its own limit, and the request state of the shard on
// the server, which is not busy and has not failed.
func TestPage(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	// The comments before each instance name the shard, its number and its
	// arguments: the query as the page's signal 0, the limit as it was placed.
	// They are the point, so they are read from Body.
	query := rendertest.Signal("0:0", "t", "")
	for _, want := range []string{
		`<!--ts# ` + token(answer.Body) + ` shards.results 0.1 [` + query.Marker() + `,"5"]-->`,
		`<!--ts# ` + token(answer.Body) + ` shards.results 0.2 [` + query.Marker() + `,"2"]-->`,
		rendertest.Table(token(answer.Body), query),
	} {
		if !strings.Contains(answer.Body, want) {
			t.Errorf("the page lacks %s:\n%s", want, answer.Body)
		}
	}
	page := answer.Clean()
	for _, want := range []string{
		`<div class="first"><ul class="matches"><li>go</li><li>gopher</li><li>goroutine</li><li>golang</li><li>generate</li></ul></div>`,
		`<div class="second"><ul class="matches"><li>go</li><li>gopher</li></ul></div>`,
		`<span class="spinner" hidden>`,
		`<span class="failed"></span>`,
	} {
		if answer.Status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("status %d; the page lacks %s:\n%s", answer.Status, want, page)
		}
	}
}

// TestRenderAgain asks for the shard as the browser does when the query
// changed: instance 1 or 2, with the current query and its own limit.
func TestRenderAgain(t *testing.T) {
	delay = 0
	c := uitest.New(t, Handler())
	page := c.Get("/")
	for _, tc := range []struct {
		instance int
		query    string
		limit    int
		want     string
	}{
		{1, "gol", 5, `<ul class="matches"><li>golang</li></ul>`},
		{2, "go", 2, `<ul class="matches"><li>go</li><li>gopher</li></ul>`},
		{1, "GO", 3, `<ul class="matches"><li>go</li><li>gopher</li><li>goroutine</li></ul>`},
	} {
		answer := c.Refresh(page.Shard(results, tc.instance), tc.query, tc.limit)
		if got := answer.Clean(); answer.Status != http.StatusOK || got != tc.want {
			t.Errorf("%d %q %d: %d %s, want %s", tc.instance, tc.query, tc.limit, answer.Status, got, tc.want)
		}
	}
}

// TestLimitClamped: the limit comes back from the browser. A huge one lists
// at most maxResults words, a negative one none.
func TestLimitClamped(t *testing.T) {
	delay = 0
	c := uitest.New(t, Handler())
	placed := c.Get("/").Shard(results, 1)
	for limit, want := range map[int]int{1000000: maxResults, -5: 0, 3: 3} {
		answer := c.Refresh(placed, "", limit)
		if got := strings.Count(answer.Body, "<li>"); answer.Status != http.StatusOK || got != want {
			t.Errorf("limit %d: status %d, %d words; want %d", limit, answer.Status, got, want)
		}
	}
	// A JSON number is not how a plain int travels: refused, nothing rendered.
	// No call site can send one, so the request is written by hand.
	r := httptest.NewRequest(http.MethodPost, "/_templstack/shard/shards.results", strings.NewReader(`{"instance":"1","args":[[0,"t",""],5],"signals":{}}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	if answer := c.Do(r); answer.Status != http.StatusBadRequest {
		t.Errorf("a JSON number for the limit: status %d, want 400", answer.Status)
	}
}

// TestFails: for the query "fail" the render again answers 502 with the
// status text alone, which the browser shows as Failed() "status 502" while
// the old list stays.
func TestFails(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Refresh(c.Get("/").Shard(results, 1), "fail", 5)
	if answer.Status != http.StatusBadGateway || answer.Body != "Bad Gateway\n" {
		t.Errorf("the query fail: %d %q, want 502 Bad Gateway", answer.Status, answer.Body)
	}
}

// token finds the marker token of a page, which every marker carries.
func token(page string) string {
	found := regexp.MustCompile(`data-templstack-token="([^"]+)"`).FindStringSubmatch(page)
	if found == nil {
		return ""
	}
	return found[1]
}
