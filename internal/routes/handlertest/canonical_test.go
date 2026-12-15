package handlertest_test

import (
	"bufio"
	"encoding/json/v2"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/basic"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/endpoints"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/middleware"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/rootparam"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/typed"
)

// spelling is a request target as a client writes it on the request line,
// and the answer: the status, the Location of a redirect, the body when it
// is not empty, and Serves.
type spelling struct {
	method, target string
	status         int
	location, body string
	serves         bool
}

// TestCanonicalSpelling: a tree answers each path under one spelling. Any
// other percent-encoding of the same segments is redirected to it, as an
// unclean path is, in one step with the cleaning; an encoded slash stays
// inside its segment.
func TestCanonicalSpelling(t *testing.T) {
	for _, tr := range []struct {
		name   string
		h      http.Handler
		serves func(*http.Request) bool
		cases  []spelling
	}{
		{"basic", basic.Handler(), basic.Serves, []spelling{
			{"GET", "/about", 200, "", "", true},
			{"GET", "/%61bout", 307, "/about", "", true},
			{"GET", "/%61%62%6F%75%74", 307, "/about", "", true},
			{"HEAD", "/%61bout", 307, "/about", "", true},
			{"POST", "/%61bout", 307, "/about", "", true},
			{"GET", "/%61bout?x=1&y=%2F", 307, "/about?x=1&y=%2F", "", true},
			{"GET", "/posts/%37", 307, "/posts/7", "", true},
			{"GET", "/posts/7", 200, "", "", true},
			{"GET", "/users/caf%c3%a9/settings", 307, "/users/caf%C3%A9/settings", "", true},
			{"GET", "/users/caf%C3%A9/settings", 200, "", "", true},
			{"GET", "/users/caf%C3%A9/settings?x=%c3", 200, "", "", true}, // the query is not the path
			{"GET", "/users/a%7Eb/settings", 307, "/users/a~b/settings", "", true},
			// A reserved character raw or escaped: RFC 3986 tells them apart,
			// so both are canonical, and the page gets the same value.
			{"GET", "/users/a,b/settings", 200, "", "basic.Layout{user.Layout(a,b){user.Settings a,b}}", true},
			{"GET", "/users/a%2Cb/settings", 200, "", "basic.Layout{user.Layout(a,b){user.Settings a,b}}", true},
			{"GET", "/users/a%2cb/settings", 307, "/users/a%2Cb/settings", "", true},
			{"GET", "/users/a$b/settings", 200, "", "basic.Layout{user.Layout(a$b){user.Settings a$b}}", true},
			{"GET", "/users/a%24b/settings", 200, "", "basic.Layout{user.Layout(a$b){user.Settings a$b}}", true},
			{"GET", "/users/a!'()*:@&=+b/settings", 200, "", "basic.Layout{user.Layout(a!'()*:@&=+b){user.Settings a!'()*:@&=+b}}", true},
			// Unclean and not canonical: one redirect.
			{"GET", "/posts/../%61bout", 307, "/about", "", true},
			// An encoded dot is data, as the mux reads it: the value .. names no page.
			{"GET", "/users/%2E%2E/settings", 404, "", "basic.Layout{basic.Missing 404}", true},
			{"GET", "/users/%2e./settings", 307, "/users/%2E%2E/settings", "", true},
			{"GET", "/posts/7/%2E%2E", 404, "", "basic.Layout{basic.Missing 404}", false},
			// An encoded slash is not the end of the path.
			{"GET", "/%2F", 404, "", "", false},
			{"GET", "/%2f", 307, "/%2F", "", false},
			{"GET", "/posts/%2F", 404, "", "", false},
			// The framework's files are matched on segments too.
			{"GET", "/_templstack/exprs.js", 200, "", "assets /_templstack/exprs.js", true},
			{"GET", "/%5Ftemplstack/exprs.js", 307, "/_templstack/exprs.js", "", true},
			{"GET", "/_templstack/%65xprs.js", 307, "/_templstack/exprs.js", "", true},
			{"GET", "/_templstack%2Fexprs.js", 404, "", "", false},
			{"GET", "/%5Ftemplstack", 307, "/_templstack", "", true},
			{"POST", "/_templstack/c%61ll/x", 307, "/_templstack/call/x", "", true},
			{"GET", "/_templstack/l%69ve", 307, "/_templstack/live", "", true},
		}},
		{"endpoints", endpoints.Handler(), endpoints.Serves, []spelling{
			{"GET", "/h%65alth", 307, "/health", "", true},
			{"PATCH", "/api/stat%73", 307, "/api/stats", "", true},
			{"GET", "/api%2Fstats", 404, "", "", false},
		}},
		{"rootparam", rootparam.Handler(), rootparam.Serves, []spelling{
			{"GET", "/posts/members", 200, "", "posts.Members", true},
			// One segment: the root parameter's value posts/members, which
			// a string parameter refuses.
			{"GET", "/posts%2Fmembers", 404, "", "", true},
		}},
		{"typed", typed.Handler(), typed.Serves, []spelling{
			{"GET", "/tags/a%2Fb", 200, "", "app.Layout{tags.Tag a/b}", true},
			{"GET", "/tags/a%2fb", 307, "/tags/a%2Fb", "", true},
		}},
	} {
		t.Run(tr.name, func(t *testing.T) {
			for _, c := range tr.cases {
				r := httptest.NewRequest(c.method, c.target, nil) // parsed as a server parses the request line
				if got := tr.serves(r); got != c.serves {
					t.Errorf("%s %s: Serves %v, want %v", c.method, c.target, got, c.serves)
				}
				rec := httptest.NewRecorder()
				tr.h.ServeHTTP(rec, httptest.NewRequest(c.method, c.target, nil))
				if rec.Code != c.status || rec.Header().Get("Location") != c.location || c.body != "" && rec.Body.String() != c.body {
					t.Errorf("%s %s: %d, Location %q, %q; want %d, %q, %q", c.method, c.target,
						rec.Code, rec.Header().Get("Location"), rec.Body.String(), c.status, c.location, c.body)
				}
			}
		})
	}
}

// TestCanonicalRawPath: the requests of TestCanonicalSpelling carry the
// escaped path as a server sets it: RawPath holds a spelling that differs
// from Go's own escaping of the decoded path, and is empty otherwise.
func TestCanonicalRawPath(t *testing.T) {
	for target, raw := range map[string]string{
		"/users/caf%c3%a9/settings": "/users/caf%c3%a9/settings",
		"/users/caf%C3%A9/settings": "",
		"/%61bout":                  "/%61bout",
		"/_templstack%2Fexprs.js":   "/_templstack%2Fexprs.js",
		"/users/a,b/settings":       "",
	} {
		if got := httptest.NewRequest("GET", target, nil).URL.RawPath; got != raw {
			t.Errorf("%s: RawPath %q, want %q", target, got, raw)
		}
	}
}

// TestCanonicalOnTheWire sends raw request lines to a real server, which
// clients would normalise first. A malformed escape is refused by net/http
// before the handler.
func TestCanonicalOnTheWire(t *testing.T) {
	srv := httptest.NewServer(basic.Handler())
	defer srv.Close()
	for _, c := range []struct {
		target   string
		status   int
		location string
	}{
		{"/about", 200, ""},
		{"/%61bout", 307, "/about"},
		{"/%2F", 404, ""},
		{"/_templstack%2Fexprs.js", 404, ""},
		{"/%5Ftemplstack/exprs.js", 307, "/_templstack/exprs.js"},
		{"/posts/../%61bout?q=1", 307, "/about?q=1"},
		{"/users/a$b/settings", 200, ""},
		{"/users/a%24b/settings", 200, ""},
		{"/users/a%7Eb/settings", 307, "/users/a~b/settings"},
		{"/users/caf%c3%a9/settings", 307, "/users/caf%C3%A9/settings"},
		{"/%zz", 400, ""},
		{"/posts/%7", 400, ""},
	} {
		res := rawGet(t, srv.Listener.Addr().String(), c.target)
		if res.StatusCode != c.status || res.Header.Get("Location") != c.location {
			t.Errorf("GET %s: %d, Location %q; want %d, %q", c.target, res.StatusCode, res.Header.Get("Location"), c.status, c.location)
		}
	}
}

// rawGet writes a GET request line with target as written.
func rawGet(t *testing.T, addr, target string) *http.Response {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if _, err := io.WriteString(conn, "GET "+target+" HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("GET %s: %v", target, err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

// TestCanonicalMiddleware: no spelling of a guarded directory's page
// reaches it behind another chain, or without the guard. Another spelling
// is redirected before any middleware runs; an encoded slash makes one
// segment, which is the parameter directory's, not admin's.
func TestCanonicalMiddleware(t *testing.T) {
	h := middleware.Handler()
	for _, c := range []guarded{
		{"GET", "/%61dmin/users", nil, 307, "", nil},
		{"GET", "/admin/%75sers", []string{"X-Admin", "1"}, 307, "", nil},
		{"GET", "/admin%2Fusers", []string{"X-Admin", "1"}, 404, "app.Layout{app.Oops 404}", []string{"log", "team"}},
	} {
		r := httptest.NewRequest(c.method, c.path, nil)
		for i := 0; i+1 < len(c.header); i += 2 {
			r.Header.Set(c.header[i], c.header[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != c.status || c.body != "" && rec.Body.String() != c.body || !slices.Equal(rec.Header().Values("X-Chain"), c.chain) {
			t.Errorf("%s %s: %d %q, chain %q; want %d %q, chain %q", c.method, c.path, rec.Code, rec.Body.String(), rec.Header().Values("X-Chain"), c.status, c.body, c.chain)
		}
	}
}

// TestCanonicalTable: the generated helper answers each row of the table
// the browser's matcher shares (browser/testdata/canonical.json) as the
// table says: a path in another spelling is redirected with 307 to its
// canonical form, and a canonical one is not redirected.
func TestCanonicalTable(t *testing.T) {
	data, err := os.ReadFile("../../../browser/testdata/canonical.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Path      string `json:"path"`
		Canonical string `json:"canonical"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) < 20 {
		t.Fatalf("%d rows, want at least 20", len(rows))
	}
	h := basic.Handler()
	for _, row := range rows {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", row.Path, nil))
		switch {
		case row.Path != row.Canonical && (rec.Code != http.StatusTemporaryRedirect || rec.Header().Get("Location") != row.Canonical):
			t.Errorf("GET %s: %d, Location %q; want 307 to %s", row.Path, rec.Code, rec.Header().Get("Location"), row.Canonical)
		case row.Path == row.Canonical && rec.Code == http.StatusTemporaryRedirect:
			t.Errorf("GET %s: 307 to %q; want no redirect", row.Path, rec.Header().Get("Location"))
		}
	}
}
