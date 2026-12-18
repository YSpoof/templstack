package handlertest_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/middleware"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/realguard"
)

// The golden tree middleware runs its generated handler with the support
// stand-in: logRequests at the root adds X-Chain: log, RequireAdmin in
// admin answers 303 to /signin without X-Admin and adds X-Chain: admin,
// StaffOnly of the group staff answers 403 without X-Staff, Member of the
// parameter directory {team} adds X-Chain: team.

type guarded struct {
	method, path string
	header       []string
	status       int
	body         string   // checked when not empty
	chain        []string // the X-Chain values, in order
}

func TestMiddlewareHandler(t *testing.T) {
	admin := []string{"X-Admin", "1"}
	log, logAdmin := []string{"log"}, []string{"log", "admin"}
	h := middleware.Handler()
	for _, c := range []guarded{
		// Order of middleware: the root's first, then admin's; admin/users
		// has admin's chain.
		{"GET", "/admin/users", admin, 200, "app.Layout{users.Index}", logAdmin},
		// Refused before the page: nothing of it runs.
		{"GET", "/admin/users", nil, 303, "", log},
		{"GET", "/admin", admin, 200, "app.Layout{admin.Index}", logAdmin},
		// A bare page leaves layouts out, not middleware.
		{"GET", "/admin/print", nil, 303, "", log},
		{"GET", "/admin/print", admin, 200, "admin.Print", logAdmin},
		// An unknown path below admin is behind its middleware.
		{"GET", "/admin/nothing", nil, 303, "", log},
		{"GET", "/admin/nothing", admin, 404, "app.Layout{app.Oops 404}", logAdmin},
		// A page that fails renders its error page in the same request, behind
		// the same middleware, once.
		{"GET", "/admin/broken", admin, 500, "app.Layout{app.Oops 500}", logAdmin},
		// A value that does not parse: the middleware answers first.
		{"GET", "/admin/posts/x", nil, 303, "", log},
		{"GET", "/admin/posts/x", admin, 404, "app.Layout{app.Oops 404}", logAdmin},
		{"GET", "/admin/posts/7", admin, 200, "app.Layout{posts.Post 7}", logAdmin},
		// Endpoints: behind the middleware; a cross-site request is refused by
		// the protection behind it, before the endpoint.
		{"POST", "/admin/export", nil, 303, "", log},
		{"POST", "/admin/export", admin, 200, "admin.Export", logAdmin},
		{"POST", "/admin/export", append([]string{"Sec-Fetch-Site", "cross-site"}, admin...), 403, "", logAdmin},
		{"POST", "/admin/export", []string{"Sec-Fetch-Site", "cross-site"}, 303, "", log},
		{"GET", "/admin/feed", nil, 303, "", log},
		{"GET", "/admin/feed", admin, 200, "admin.Feed", logAdmin},
		// A group's middleware guards its pages without a segment; an unknown
		// path never selects the group's level.
		{"GET", "/dashboard", nil, 403, "staff only\n", log},
		{"GET", "/dashboard", []string{"X-Staff", "1"}, 200, "app.Layout{staff.Dashboard}", log},
		{"GET", "/nothing/else", nil, 404, "app.Layout{app.Oops 404}", []string{"log", "team"}},
		{"GET", "/about/nothing", nil, 404, "app.Layout{app.Oops 404}", log},
		{"GET", "/", nil, 200, "app.Layout{app.Home}", log},
		// Behind the page's own middleware, a group's too: the mux's 405 on a
		// page URL, the other form's 308.
		{"POST", "/admin", nil, 303, "", log},
		{"POST", "/admin", admin, 405, "", logAdmin},
		{"PUT", "/admin/posts/7", admin, 405, "", logAdmin},
		{"GET", "/admin/posts/7/", nil, 303, "", log},
		{"GET", "/admin/posts/7/", admin, 308, "", logAdmin},
		{"PUT", "/dashboard", nil, 403, "staff only\n", log},
		{"PUT", "/dashboard", []string{"X-Staff", "1"}, 405, "", log},
		{"GET", "/dashboard/", nil, 403, "staff only\n", log},
		{"GET", "/dashboard/", []string{"X-Staff", "1"}, 308, "", log},
		{"PUT", "/nothing/else", nil, 404, "app.Layout{app.Oops 404}", []string{"log", "team"}},
		{"PUT", "/red", nil, 405, "", []string{"log", "team"}},
		// Not behind middleware: the browser files, the clean-path redirect.
		{"GET", "/_templstack/runtime.js", nil, 200, "assets /_templstack/runtime.js", nil},
		{"GET", "/admin//users", nil, 307, "", nil},
	} {
		rec := request(h, c.method, c.path, c.header...)
		chain := rec.Header().Values("X-Chain")
		if rec.Code != c.status || c.body != "" && rec.Body.String() != c.body || !slices.Equal(chain, c.chain) {
			t.Errorf("%s %s %v: %d %q chain %v; want %d %q chain %v", c.method, c.path, c.header, rec.Code, rec.Body, chain, c.status, c.body, c.chain)
		}
		if c.status == 303 && rec.Header().Get("Location") != "/signin" {
			t.Errorf("%s %s: Location %q", c.method, c.path, rec.Header().Get("Location"))
		}
	}
	// What the root's middleware sees of the 405 and the 308 of a page: the
	// request's method, the page's pattern and its path values.
	for _, c := range []struct{ method, path, seen string }{
		{"GET", "/admin/posts/7", "GET GET /admin/posts/{id} 7"},
		{"PUT", "/admin/posts/7", "PUT GET /admin/posts/{id} 7"},
		{"GET", "/admin/posts/7/", "GET GET /admin/posts/{id} 7"},
		{"DELETE", "/red", "DELETE GET /{team} red"},
		{"GET", "/red/", "GET GET /{team} red"},
		{"PUT", "/dashboard", "PUT GET /dashboard "},
	} {
		if rec := request(h, c.method, c.path, "X-Admin", "1", "X-Staff", "1"); rec.Header().Get("X-Seen") != c.seen {
			t.Errorf("%s %s: %d, the middleware saw %q, want %q", c.method, c.path, rec.Code, rec.Header().Get("X-Seen"), c.seen)
		}
	}
}

// TestMiddlewareValues runs the golden tree realguard with the real ui:
// RequireAdmin hands on the user in the request's context, which the page,
// the root's layout and the error page read.
func TestMiddlewareValues(t *testing.T) {
	h := realguard.Handler()
	for _, c := range []struct {
		path   string
		status int
		body   string
	}{
		{"/admin", 200, "<main user=ana>[admin of ana]</main>"},
		{"/admin/broken", 500, "<main user=ana>[oops 500 for ana]</main>"},
		{"/admin/nothing", 404, "<main user=ana>[oops 404 for ana]</main>"},
		{"/", 200, "<main user=>[home]</main>"},
	} {
		rec := request(h, "GET", c.path, "X-Admin", "ana")
		if rec.Code != c.status || !strings.Contains(regions(rec.Body.String()), c.body) {
			t.Errorf("%s: %d %q, want %d with %q", c.path, rec.Code, regions(rec.Body.String()), c.status, c.body)
		}
	}
	// A redirect of the middleware: a document load gets it as written, a
	// page fetched for navigation in place the redirect answer.
	if rec := request(h, "GET", "/admin"); rec.Code != 303 || rec.Header().Get("Location") != "/signin" {
		t.Errorf("document load: %d %v", rec.Code, rec.Header())
	}
	rec := request(h, "GET", "/admin", "X-Templstack-Navigate", "1")
	if hd := rec.Header(); rec.Code != http.StatusNoContent || hd.Get("X-Templstack-Redirect") != "/signin" || hd.Get("X-Templstack-Page") == "" || hd.Get("Location") != "" {
		t.Errorf("page fetch: %d %v", rec.Code, hd)
	}
}

// TestMiddlewareSessions: the generated handler installs the request record
// before the first middleware, so RequireAdmin of realguard reads the
// session and sets a cookie, which both redirect answers carry; the page it
// guards by the session answers no-store.
func TestMiddlewareSessions(t *testing.T) {
	h := realguard.Handler()
	const next = "__Host-next=%2Fadmin; Path=/; HttpOnly; Secure; SameSite=Lax"
	for _, header := range [][]string{nil, {"X-Templstack-Navigate", "1"}} {
		rec := request(h, "GET", "/admin", header...)
		if got := rec.Header().Values("Set-Cookie"); rec.Code/100 != 3 && rec.Code != http.StatusNoContent || !slices.Equal(got, []string{next}) {
			t.Errorf("%v: %d, Set-Cookie %q", header, rec.Code, got)
		}
	}
	rec := request(h, "GET", "/admin", "Cookie", "__Host-session=abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQ")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "admin of session") || rec.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("signed in by the session: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
	if rec := request(h, "GET", "/"); rec.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("page without the session: Cache-Control %q", rec.Header().Get("Cache-Control"))
	}
}
