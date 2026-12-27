package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestLegacy sends a request to the tree when it serves the path, for a
// book that does not exist as well, to the old interface for its own paths
// in any spelling, and a GET of a path neither has to the tree's error page.
func TestLegacy(t *testing.T) {
	h := app(http.HandlerFunc(oldInterface))
	client := uitest.New(t, h)
	for _, c := range []struct {
		method, path string
		status       int
		want         string // in the body, or the Location of a redirect
	}{
		{"GET", "/books", 200, "<h1>Books</h1>"},
		{"GET", "/books/7", 404, "Not found"},
		{"GET", "/_templstack/pages.js", 200, "/books"},
		{"GET", "/%62ooks", 307, "/books"}, // the tree's: its redirect
		{"GET", "/reports/../books", 307, "/books"},
		{"GET", "/reports", 200, "the old interface answers /reports"},
		{"GET", "/reports/2024", 200, "the old interface answers /reports/2024"},
		{"GET", "/%72eports/2024", 200, "the old interface answers /reports/2024"},
		{"GET", "/reports/./2024", 200, "the old interface answers /reports/./2024"},
		{"GET", "//reports/x", 200, "the old interface answers //reports/x"},
		{"POST", "/%72eports/x", 200, "the old interface answers /reports/x"},
		// Not the old interface's: its router matches the raw path, where
		// %2F is no separator, so the tree's error page answers.
		{"GET", "/reports%2Fx", 404, "Not found"},
		{"GET", "/nowhere", 404, "Not found"},
		{"HEAD", "/nowhere", 404, ""},
		{"POST", "/nowhere", 200, "the old interface answers /nowhere"},
		{"GET", "/nowhere/../x", 200, "the old interface answers /nowhere/../x"},
	} {
		u, err := url.ParseRequestURI(c.path)
		if err != nil {
			t.Fatal(err)
		}
		// A browser's request: Accept names HTML, so a 404 shows the error page.
		answer := client.Do(&http.Request{Method: c.method, URL: u, Header: http.Header{"Accept": {"text/html"}}})
		got := answer.Body
		if c.status == http.StatusTemporaryRedirect {
			got = answer.Header.Get("Location")
		}
		if answer.Status != c.status || !strings.Contains(got, c.want) {
			t.Errorf("%s %s: %d %q\n%s\nwant %d %s", c.method, c.path, answer.Status, answer.Header.Get("Location"), answer.Body, c.status, c.want)
		}
	}
	// The old interface repeats the path, markup included, as plain text.
	if answer := client.Get("/reports/%3Cscript%3Ealert(1)%3C%2Fscript%3E"); answer.Header.Get("Content-Type") != "text/plain; charset=utf-8" || !strings.Contains(answer.Body, "<script>") {
		t.Errorf("a path with markup: Content-Type %q, body %q", answer.Header.Get("Content-Type"), answer.Body)
	}
	// An absolute-form request line without a path: the tree's / page is
	// its canonical form, so the tree redirects there.
	r := httptest.NewRequest("GET", "http://localhost", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if r.URL.Path != "" || rec.Code != http.StatusTemporaryRedirect || rec.Header().Get("Location") != "/" {
		t.Errorf("GET http://localhost (path %q): %d %q, want 307 to /", r.URL.Path, rec.Code, rec.Header().Get("Location"))
	}
}
