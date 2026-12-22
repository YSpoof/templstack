package handlertest_test

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realhandler"
)

// badValueSend sends method to target in h with the headers of pairs, Accept
// only when accept is not "-", and returns what a client sees of the answer:
// its status, body and every header but Date. The token of a render, new
// for each, reads TOKEN.
func badValueSend(h http.Handler, method, target, accept string, pairs ...string) (int, string, http.Header) {
	body := ""
	if method == http.MethodPost {
		body = "{}"
	}
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if accept != "-" {
		r.Header.Set("Accept", accept)
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		r.Header.Set(pairs[i], pairs[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	header := rec.Result().Header.Clone()
	header.Del("Date")
	return rec.Code, renderToken.ReplaceAllString(rec.Body.String(), "TOKEN"), header
}

// renderToken matches the token of a render, which marks its page region.
var renderToken = regexp.MustCompile(`\b[A-Z2-7]{26}\b`)

// Security: a path value of a handler that does not decode (an escaped dot,
// slash or NUL, an int that does not parse) answers exactly as a path that
// names nothing under the same directory: status, body and every header but
// Date, for GET, HEAD, POST and a page data request, under each Accept,
// where a directory error page serves (admin, behind its middleware) and
// where none does (open, behind none). A guard that refuses answers first,
// alike for both. A path with a segment exactly %2F under a catch-all names
// nothing: it gets the same answer, behind the directory's middleware.
func TestBadHandlerValueAnswersAsUnknown(t *testing.T) {
	h := realhandler.Handler()
	kinds := []struct {
		name, method string
		pairs        []string
	}{
		{"GET", http.MethodGet, nil},
		{"HEAD", http.MethodHead, nil},
		{"POST", http.MethodPost, nil},
		{"navigation in place", http.MethodGet, []string{"X-Templstack-Navigate", "1"}},
		{"page data request", http.MethodPost, []string{"Content-Type", "application/json", "X-Templstack-Request", "1", "X-Templstack-Data", "1"}},
	}
	for _, c := range []struct{ unknown, bad string }{
		{"/admin/nothing", "/admin/files/%2E"},
		{"/admin/nothing", "/admin/files/a%2Fb"},
		{"/admin/nothing", "/admin/files/a%00"},
		{"/admin/nothing", "/admin/files/a/%2F"},
		{"/admin/users/1/nothing", "/admin/users/x1"},
		{"/open/nothing", "/open/files/%2E"},
		{"/open/nothing", "/open/files/a%2Fb"},
		{"/open/nothing", "/open/files/a%00"},
		{"/open/nothing", "/open/files/a/%2F"},
		{"/open/users/1/nothing", "/open/users/x1"},
	} {
		for _, k := range kinds {
			for _, accept := range []string{"-", "text/html", "*/*"} {
				for _, refuse := range []string{"", "admin"} {
					pairs := append(slices.Clone(k.pairs), "X-Refuse", refuse)
					status, body, header := badValueSend(h, k.method, c.unknown, accept, pairs...)
					if status != http.StatusNotFound {
						t.Errorf("%s %s, Accept %q, X-Refuse %q: %d, want 404", k.name, c.unknown, accept, refuse, status)
					}
					s, b, hd := badValueSend(h, k.method, c.bad, accept, pairs...)
					if s != status || b != body || !maps.EqualFunc(hd, header, slices.Equal) {
						t.Errorf("%s %s, Accept %q, X-Refuse %q: %d %q %v\nunknown %s: %d %q %v", k.name, c.bad, accept, refuse, s, b, hd, c.unknown, status, body, header)
					}
				}
			}
		}
	}
	// The values that decode reach the handlers.
	for target, want := range map[string]string{"/admin/files/a/b": "files [a|b]", "/admin/users/7": "user 7", "/open/files/a%20b": "files [a b]", "/open/users/7": "user 7"} {
		if s, b, _ := badValueSend(h, http.MethodGet, target, "-"); s != http.StatusOK || b != want {
			t.Errorf("GET %s: %d %q, want %q", target, s, b, want)
		}
	}
}

// A path with a segment exactly %2F under a handler's catch-all names
// nothing (templstackMatch): admin's middleware runs for it, its refusal
// with 403 answers, and without one it gets the unknown path's answer:
// admin's error page for a document load, the plain no-store 404 for a
// GET whose Accept names no HTML.
func TestEscapedSlashSegmentNamesNothing(t *testing.T) {
	h := realhandler.Handler()
	const target = "/admin/files/a/%2F"
	if s, b, _ := badValueSend(h, http.MethodGet, target, "text/html", "X-Refuse", "admin", "X-Status", "403"); s != http.StatusForbidden || !strings.Contains(b, "admin oops 403") {
		t.Errorf("refused by admin's middleware: %d %q", s, b)
	}
	if s, b, _ := badValueSend(h, http.MethodGet, target, "text/html"); s != http.StatusNotFound || !strings.Contains(b, "admin oops 404") {
		t.Errorf("Accept text/html: %d %q", s, b)
	}
	s, b, header := badValueSend(h, http.MethodGet, target, "*/*")
	if s != http.StatusNotFound || b != "404 page not found\n" || header.Get("Cache-Control") != "no-store" {
		t.Errorf("Accept */*: %d %q %v", s, b, header)
	}
}

// The 405 of a method a route does not take keeps its Allow and is never
// stored, as every error answer: a handler that lists GET, and a page.
func TestMethodNotAllowedIsNotStored(t *testing.T) {
	h := realhandler.Handler()
	for _, c := range []struct{ method, target string }{{"POST", "/open/ping"}, {"PUT", "/open/ping"}, {"PUT", "/"}, {"DELETE", "/"}} {
		s, _, header := badValueSend(h, c.method, c.target, "-")
		if s != http.StatusMethodNotAllowed || header.Get("Allow") == "" || header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s: %d %v", c.method, c.target, s, header)
		}
	}
}

// The documented difference: a handler that lists its methods answers
// another method with 405, Allow and no-store whatever the path value, a
// bad one included, where a path that names nothing answers 404; with its
// own method the bad value answers as the unknown path.
func TestListedMethodsShowThePattern(t *testing.T) {
	h := realhandler.Handler()
	if s, _, header := badValueSend(h, http.MethodPut, "/open/items/x1", "-"); s != http.StatusMethodNotAllowed || header.Get("Allow") != "GET, HEAD" || header.Get("Cache-Control") != "no-store" {
		t.Errorf("PUT, a bad value: %d %v", s, header)
	}
	if s, _, _ := badValueSend(h, http.MethodPut, "/open/items/1/nothing", "-"); s != http.StatusNotFound {
		t.Errorf("PUT, a path that names nothing: %d", s)
	}
	s, b, header := badValueSend(h, http.MethodGet, "/open/items/x1", "*/*")
	us, ub, uheader := badValueSend(h, http.MethodGet, "/open/items/1/nothing", "*/*")
	if s != us || b != ub || !maps.EqualFunc(header, uheader, slices.Equal) {
		t.Errorf("GET, a bad value: %d %q %v\nunknown: %d %q %v", s, b, header, us, ub, uheader)
	}
}
