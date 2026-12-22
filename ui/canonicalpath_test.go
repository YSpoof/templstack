package ui_test

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/basic"
	"github.com/yspoof/templstack/ui"
)

// TestCanonicalPath: for each spelling of browser/testdata/canonical.json,
// the table that canonicalPath, the generated templstackCanonical and the
// browser's matcher are tested against, and for the rows below,
// ui.CanonicalPath gives the path of the 307 that a generated handler and
// ui.Rules answer, and the escaped path itself where neither redirects. The
// query never appears in it. A request without a path (CONNECT, an
// absolute-form GET or HEAD) gives /, the generated handler's 307; Rules
// hands it on.
func TestCanonicalPath(t *testing.T) {
	data, err := os.ReadFile("../browser/testdata/canonical.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Method    string
		Path      string `json:"path"`
		Canonical string `json:"canonical"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range [][3]string{
		{"GET", "/about", "/about"},
		{"GET", "/%61bout", "/about"},
		{"POST", "//a//b", "/a/b"},
		{"GET", "/a/../b", "/b"},
		{"DELETE", "/a/./b/", "/a/b/"},
		{"GET", "/caf%c3%a9", "/caf%C3%A9"},
		{"GET", "/caf%C3%A9", "/caf%C3%A9"},
		{"GET", "/a%2Fb", "/a%2Fb"},
		{"GET", "/a%2fb", "/a%2Fb"},
		{"GET", "/%2E%2E/x", "/%2E%2E/x"},
		{"GET", "/%2e/x", "/%2E/x"},
		{"GET", "/tags/a$b", "/tags/a$b"},
		{"GET", "/tags/a%24b", "/tags/a%24b"},
		{"GET", "/", "/"},
		{"GET", "/x/", "/x/"},
		{"GET", "/_templstack%2fx", "/_templstack%2Fx"},
		{"OPTIONS", "*", "*"},
		{"CONNECT", "example.com:443", "/"},
		{"GET", "http://example.com", "/"},
		{"HEAD", "http://example.com", "/"},
	} {
		rows = append(rows, struct {
			Method    string
			Path      string `json:"path"`
			Canonical string `json:"canonical"`
		}{row[0], row[1], row[2]})
	}
	// Rules around a handler that never redirects, as a mux does for a
	// request without a path.
	handlers := map[string]http.Handler{"generated": basic.Handler(), "ui.Rules": ui.Rules(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))}
	for _, row := range rows {
		method, target := row.Method, row.Path
		if method == "" {
			method = "GET"
		}
		query := "?q=%2e"
		if method == http.MethodConnect || target == "*" {
			query = ""
		}
		target += query
		r := httptest.NewRequest(method, target, nil)
		got := ui.CanonicalPath(r)
		if got != row.Canonical {
			t.Errorf("%s %s: CanonicalPath %q, want %q", method, target, got, row.Canonical)
		}
		if strings.HasPrefix(target, "http:") && r.URL.Path != "" {
			t.Fatalf("%s %s: path %q, want none", method, target, r.URL.Path)
		}
		for name, h := range handlers {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
			switch {
			case r.URL.EscapedPath() == "" && name == "ui.Rules":
				// A request without a path: the generated handler sends it to
				// /, Rules hands it on untouched.
				if rec.Code == http.StatusTemporaryRedirect {
					t.Errorf("%s %s: %s answers 307 to %q, want no redirect", method, target, name, rec.Header().Get("Location"))
				}
			case rec.Code == http.StatusTemporaryRedirect && got == r.URL.EscapedPath():
				t.Errorf("%s %s: %s answers 307 to %q, a path CanonicalPath calls canonical", method, target, name, rec.Header().Get("Location"))
			case rec.Code == http.StatusTemporaryRedirect && rec.Header().Get("Location") != got+query:
				t.Errorf("%s %s: %s answers 307 to %q, CanonicalPath %q", method, target, name, rec.Header().Get("Location"), got)
			case rec.Code != http.StatusTemporaryRedirect && got != r.URL.EscapedPath():
				t.Errorf("%s %s: %s answers %d, CanonicalPath %q", method, target, name, rec.Code, got)
			}
		}
	}
}

// TestCanonicalPathAfterStripPrefix: on a request http.StripPrefix has
// rewritten (its Path and RawPath cut of the prefix, as docs/routing.md
// says), CanonicalPath answers for the stripped path, and it is the path of
// the 307 that a generated handler mounted behind the same StripPrefix
// answers, without the prefix, or the stripped escaped path itself where the
// handler does not redirect. A prefix with nothing after it is no path: /.
func TestCanonicalPathAfterStripPrefix(t *testing.T) {
	for _, c := range []struct{ target, stripped, canonical string }{
		{"/app/about", "/about", "/about"},
		{"/app/%61bout", "/%61bout", "/about"},
		{"/app/a%2Fb/c", "/a%2Fb/c", "/a%2Fb/c"},
		{"/app/a%2fb/c", "/a%2fb/c", "/a%2Fb/c"},
		{"/app//a//b", "//a//b", "/a/b"},
		{"/app/x/", "/x/", "/x/"},
		{"/app/a/../b", "/a/../b", "/b"},
		{"/app", "", "/"},
	} {
		const query = "?q=%2e"
		var seen, escaped string
		probe := http.StripPrefix("/app", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			seen, escaped = ui.CanonicalPath(r), r.URL.EscapedPath()
		}))
		probe.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", c.target+query, nil))
		if escaped != c.stripped || seen != c.canonical {
			t.Errorf("%s: stripped %q, CanonicalPath %q; want %q, %q", c.target, escaped, seen, c.stripped, c.canonical)
		}
		rec := httptest.NewRecorder()
		http.StripPrefix("/app", basic.Handler()).ServeHTTP(rec, httptest.NewRequest("GET", c.target+query, nil))
		switch {
		case rec.Code == http.StatusTemporaryRedirect && rec.Header().Get("Location") != seen+query:
			t.Errorf("%s: the tree answers 307 to %q, CanonicalPath %q", c.target, rec.Header().Get("Location"), seen)
		case rec.Code == http.StatusTemporaryRedirect && seen == escaped:
			t.Errorf("%s: the tree answers 307 to %q, a path CanonicalPath calls canonical", c.target, rec.Header().Get("Location"))
		case rec.Code != http.StatusTemporaryRedirect && seen != escaped:
			t.Errorf("%s: the tree answers %d, CanonicalPath %q is not the path %q", c.target, rec.Code, seen, escaped)
		}
	}
}

// TestCanonicalPathNoPanic: no request with a URL makes CanonicalPath panic,
// a malformed path or raw path included: it reads the escaped path, which
// net/url always gives with valid escapes. A request without a URL panics, as
// in every handler of net/http.
func TestCanonicalPathNoPanic(t *testing.T) {
	for _, c := range []struct {
		u    url.URL
		want string
	}{
		{url.URL{Path: "%zz"}, "/%25zz"},
		{url.URL{Path: "/%"}, "/%25"},
		{url.URL{Path: "%"}, "/%25"},
		{url.URL{Path: "/a", RawPath: "/%zz"}, "/a"},
		{url.URL{Path: "/a", RawPath: "/%"}, "/a"},
		{url.URL{Path: "/a", RawPath: "/%62"}, "/a"},
		{url.URL{Path: "/b", RawPath: "/%62"}, "/b"},
		{url.URL{Path: "/a b", RawPath: "/a%2"}, "/a%20b"},
		{url.URL{Path: ""}, "/"},
		{url.URL{Path: "*"}, "/*"},
		{url.URL{Opaque: "%zz"}, "/"},
		{url.URL{Path: "/\x00/%00"}, "/%00/%2500"},
	} {
		u := c.u
		if got := ui.CanonicalPath(&http.Request{URL: &u}); got != c.want {
			t.Errorf("%#v: %q, want %q", c.u, got, c.want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a request without a URL: no panic")
		}
	}()
	ui.CanonicalPath(&http.Request{})
}
