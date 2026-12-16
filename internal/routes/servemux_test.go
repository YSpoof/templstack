package routes_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// mark is a handler the test recognises by its type, as the form step of
// the generated handler recognises the routes it marks.
type mark struct{ http.Handler }

// TestServeMuxForTheFormStep pins what the form step of the generated
// handler relies on in http.ServeMux: mux.Handler never takes a path with a
// final slash for a pattern without one; for a path the mux would redirect
// itself it returns a handler of its own with a pattern, which a type
// assertion tells from a registered route; a {name...} wildcard matches the
// final slash with an empty value, and a {name} wildcard does not match an
// empty segment; and ServeHTTP sets the path values on the request it is
// given, so a copy made after the match keeps them.
func TestServeMuxForTheFormStep(t *testing.T) {
	ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	mux := http.NewServeMux()
	mux.Handle("GET /about", mark{ok})
	mux.Handle("GET /docs/{rest...}", mark{ok})
	mux.Handle("GET /posts/{id}", mark{ok})
	mux.Handle("GET /files", mark{ok})
	mux.Handle("GET /files/{rest...}", mark{ok})
	lookup := func(path string) (http.Handler, string) {
		return mux.Handler(&http.Request{Method: "GET", URL: &url.URL{Path: path}})
	}
	for _, c := range []struct {
		path, pattern string
		marked        bool
	}{
		{"/about", "GET /about", true},
		{"/about/", "", false},
		{"/posts/7", "GET /posts/{id}", true},
		{"/posts/", "", false},
		{"/files/", "GET /files/{rest...}", true},
		// The mux's own redirect to /docs/: a pattern, but not a marked route.
		{"/docs", "GET /docs/{rest...}", false},
		// The mux's own redirect of an unclean path.
		{"/x/../about", "GET /about", false},
	} {
		h, pattern := lookup(c.path)
		if _, marked := h.(mark); pattern != c.pattern || marked != c.marked {
			t.Errorf("%s: pattern %q, marked %v; want %q, %v", c.path, pattern, marked, c.pattern, c.marked)
		}
	}

	var got string
	values := http.NewServeMux()
	values.Handle("GET /posts/{id}", mark{http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		r = r.WithContext(r.Context())
		r.URL = &url.URL{Path: "/posts/7/"}
		got = r.PathValue("id") + " " + r.URL.Path
	})})
	values.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/posts/7", nil))
	if got != "7 /posts/7/" {
		t.Errorf("copy after the match: %q, want the value 7 and the path /posts/7/", got)
	}
	files := ""
	values.HandleFunc("GET /files/{rest...}", func(_ http.ResponseWriter, r *http.Request) { files = "[" + r.PathValue("rest") + "]" })
	values.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/files/", nil))
	if files != "[]" {
		t.Errorf("GET /files/ on /files/{rest...}: %q, want an empty value", files)
	}
}
