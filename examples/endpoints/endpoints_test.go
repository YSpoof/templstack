package main

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestFeed: the JSON feed answers as a handler, beside the page of the same
// directory.
func TestFeed(t *testing.T) {
	response := uitest.New(t, Handler()).Get("/posts/feed")
	var feed []struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal([]byte(response.Body), &feed); err != nil || response.Status != http.StatusOK || len(feed) != 3 || feed[1].Title != "Endpoints" {
		t.Errorf("/posts/feed: status %d, %v, feed %+v", response.Status, err, feed)
	}
	if got := response.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("/posts/feed: Content-Type %q", got)
	}
}

// TestSwatch: the image is SVG, and a value its type refuses answers exactly
// as a path that names nothing under /swatches: the error page Missing with
// 404 for a document load (Get sends Accept: text/html), the plain 404 for
// Accept: */*.
func TestSwatch(t *testing.T) {
	c := uitest.New(t, Handler())
	response := c.Get("/swatches/e8590c")
	if response.Status != http.StatusOK || response.Header.Get("Content-Type") != "image/svg+xml" || !strings.Contains(response.Body, `fill="#e8590c"`) {
		t.Errorf("/swatches/e8590c: status %d, headers %v, body %s", response.Status, response.Header, response.Body)
	}
	unknown := c.Get("/swatches/e8590c/more")
	if unknown.Status != http.StatusNotFound || !strings.Contains(unknown.Body, `<h1 class="missing">Not found</h1>`) {
		t.Fatalf("/swatches/e8590c/more: status %d, body %s; want the error page", unknown.Status, unknown.Body)
	}
	plainUnknown := getAccepting(c, "/swatches/e8590c/more", "*/*")
	if plainUnknown.Status != http.StatusNotFound || strings.Contains(plainUnknown.Body, "missing") {
		t.Fatalf("/swatches/e8590c/more with Accept */*: status %d, body %q; want the plain 404", plainUnknown.Status, plainUnknown.Body)
	}
	for _, path := range []string{"/swatches/E8590C", "/swatches/e859"} {
		if response := c.Get(path); response.Status != unknown.Status || response.Clean() != unknown.Clean() {
			t.Errorf("%s: status %d, body %s; want the unknown path's %d, %s", path, response.Status, response.Clean(), unknown.Status, unknown.Clean())
		}
		if response := getAccepting(c, path, "*/*"); response.Status != plainUnknown.Status || response.Body != plainUnknown.Body || response.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s with Accept */*: status %d, headers %v, body %q; want the plain %d, %q", path, response.Status, response.Header, response.Body, plainUnknown.Status, plainUnknown.Body)
		}
	}
}

// getAccepting is a GET of path that sends accept as its Accept header.
func getAccepting(c *uitest.Client, path, accept string) *uitest.Answer {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.Header.Set("Accept", accept)
	return c.Do(r)
}

// TestEndpointsAreNotPages: an endpoint's answer is not marked as a page, so
// the browser never shows it in place; a page's is. The method list gives 405
// with Allow, and HEAD works.
func TestEndpointsAreNotPages(t *testing.T) {
	c := uitest.New(t, Handler())
	if response := c.Get("/posts/1"); response.Header.Get("X-Templstack-Page") == "" {
		t.Error("/posts/1: a page's answer is not marked as a page")
	}
	for _, path := range []string{"/posts/feed", "/swatches/e8590c"} {
		if response := c.Get(path); response.Header.Get("X-Templstack-Page") != "" {
			t.Errorf("%s: an endpoint's answer is marked as a page", path)
		}
		if response := c.Do(httptest.NewRequest(http.MethodHead, path, nil)); response.Status != http.StatusOK {
			t.Errorf("HEAD %s: status %d", path, response.Status)
		}
		response := c.Do(httptest.NewRequest(http.MethodPost, path, nil))
		if response.Status != http.StatusMethodNotAllowed || response.Header.Get("Allow") != "GET, HEAD" {
			t.Errorf("POST %s: status %d, Allow %q; want 405, GET, HEAD", path, response.Status, response.Header.Get("Allow"))
		}
	}
}

// TestPageList: the page list the browser reads names the feed, which the
// page /posts/{id} covers, as never a page, so a link to it loads as a
// document. The swatch is covered by no page and is not listed.
func TestPageList(t *testing.T) {
	list := uitest.New(t, Handler()).Get("/_templstack/pages.js").Body
	for _, want := range []string{`"!/posts/feed"`, `"/posts/{}"`} {
		if !strings.Contains(list, want) {
			t.Errorf("pages.js lacks %s:\n%s", want, list)
		}
	}
	if strings.Contains(list, "swatches") {
		t.Errorf("pages.js lists the swatch:\n%s", list)
	}
}

// TestPages: the pages beside the endpoints, inside the layout; a post that
// does not exist gets the error page, which an endpoint never does.
func TestPages(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		path   string
		status int
		want   string
	}{
		{"/", 200, `<img class="swatch" src="/swatches/e8590c"`},
		{"/posts/2", 200, `<h1 class="title">Endpoints</h1>`},
		{"/posts/7", 404, `<h1 class="missing">`},
	} {
		page := client.Get(c.path)
		if page.Status != c.status || !strings.Contains(page.Body, c.want) {
			t.Errorf("GET %s: status %d, want %d with %s:\n%s", c.path, page.Status, c.status, c.want, page.Body)
		}
	}
}
