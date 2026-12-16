package handlertest_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/basic"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/dotted"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/endpoints"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/postbeside"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/realslash"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/slash"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/slash/links"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/slash/tags"
	"github.com/yspoof/templstack/ui/uitest"
)

// form is a request of the form tests and the answer: the status, the
// destination of a redirect (Location, or X-Templstack-Redirect of the 204
// redirect answer), the body when it is not empty, the path the tree's
// middleware saw when it is not empty, and Serves. Every redirect varies
// on X-Templstack-Navigate.
type form struct {
	method, target string
	header         []string
	status         int
	location, body string
	path           string
	serves         bool
}

// navigate is the header of the runtime's navigation in place.
var navigate = []string{"X-Templstack-Navigate", "1"}

// checkForms sends each request to h and compares the answer, and Serves.
func checkForms(t *testing.T, h http.Handler, serves func(*http.Request) bool, cases []form) {
	t.Helper()
	for _, c := range cases {
		if got := serves(httptest.NewRequest(c.method, c.target, nil)); got != c.serves {
			t.Errorf("%s %s: Serves %v, want %v", c.method, c.target, got, c.serves)
		}
		r := httptest.NewRequest(c.method, c.target, nil)
		for i := 0; i+1 < len(c.header); i += 2 {
			r.Header.Set(c.header[i], c.header[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		to := rec.Header().Get("Location")
		if rec.Code == http.StatusNoContent {
			to = rec.Header().Get("X-Templstack-Redirect")
		}
		if rec.Code != c.status || to != c.location || c.body != "" && rec.Body.String() != c.body ||
			c.path != "" && rec.Header().Get("X-Path") != c.path {
			t.Errorf("%s %s: %d to %q, %q, path %q; want %d, %q, %q, %q", c.method, c.target,
				rec.Code, to, rec.Body.String(), rec.Header().Get("X-Path"), c.status, c.location, c.body, c.path)
		}
		if to != "" && rec.Header().Get("Vary") != "X-Templstack-Navigate" {
			t.Errorf("%s %s: Vary %q, want X-Templstack-Navigate", c.method, c.target, rec.Header().Get("Vary"))
		}
	}
}

// TestSlashForm: a tree with //templstack:slash answers its pages at the
// address with the final slash and redirects the other form with 308, for
// every method, the query kept; endpoints that are not file-like answer
// both forms; file-like routes keep their address; middleware and pages
// see the address as sent.
func TestSlashForm(t *testing.T) {
	const missing = "slash.Layout{slash.Missing 404}"
	cross := []string{"Sec-Fetch-Site", "cross-site"}
	checkForms(t, slash.Handler(), slash.Serves, []form{
		{"GET", "/", nil, 200, "", "slash.Layout{slash.Home}", "/", true},
		{"GET", "/about/", nil, 200, "", "slash.Layout{slash.About}", "/about/", true},
		{"GET", "/about", nil, 308, "/about/", "", "", true},
		{"GET", "/about?x=1&y=%2F", nil, 308, "/about/?x=1&y=%2F", "", "", true},
		{"HEAD", "/about", nil, 308, "/about/", "", "", true},
		{"POST", "/about?_form=f", nil, 308, "/about/?_form=f", "", "", true},
		{"PUT", "/about", nil, 308, "/about/", "", "", true},
		{"PUT", "/about/", nil, 405, "", "", "", true},
		{"POST", "/about/?_form=f", nil, 200, "", "slash.Layout{slash.About}", "/about/", true},
		{"POST", "/about/", nil, 405, "", "", "", true},
		// Another spelling and the other form: one redirect, 307.
		{"GET", "/%61bout", nil, 307, "/about/", "", "", true},
		{"GET", "/%61bout/", nil, 307, "/about/", "", "", true},
		{"GET", "/posts/../about?q=1", nil, 307, "/about/?q=1", "", "", true},
		{"POST", "/%61bout?_form=f", nil, 307, "/about/?_form=f", "", "", true},
		// Navigation in place gets the framework's redirect answer.
		{"GET", "/about", navigate, 204, "/about/", "", "", true},
		{"GET", "/about?x=1", navigate, 204, "/about/?x=1", "", "", true},
		{"GET", "/%61bout", navigate, 204, "/about/", "", "", true},
		{"HEAD", "/about", navigate, 204, "/about/", "", "", true},
		{"POST", "/about?_form=f", navigate, 308, "/about/?_form=f", "", "", true},
		// Parameters.
		{"GET", "/posts/", nil, 200, "", "slash.Layout{posts.Index}", "/posts/", true},
		{"GET", "/posts", nil, 308, "/posts/", "", "", true},
		{"GET", "/posts/7/", nil, 200, "", "slash.Layout{posts.Post 7}", "/posts/7/", true},
		{"GET", "/posts/7", nil, 308, "/posts/7/", "", "", true},
		{"GET", "/posts/x/", nil, 404, "", missing, "/posts/x/", true},
		{"GET", "/docs/", nil, 200, "", "slash.Layout{slash.Docs}", "", true},
		{"GET", "/docs/en/", nil, 200, "", "slash.Layout{slash.Docs en}", "/docs/en/", true},
		{"GET", "/docs", nil, 308, "/docs/", "", "", true},
		{"GET", "/docs/en", nil, 308, "/docs/en/", "", "", true},
		// A rest page: the final slash is the form, not a value.
		{"GET", "/files/", nil, 200, "", "slash.Layout{slash.Files []}", "/files/", true},
		{"GET", "/files/a/", nil, 200, "", "slash.Layout{slash.Files [a]}", "", true},
		{"GET", "/files/a/b%20c/", nil, 200, "", "slash.Layout{slash.Files [a|b c]}", "/files/a/b%20c/", true},
		{"GET", "/files", nil, 308, "/files/", "", "", true},
		{"GET", "/files/a/b", nil, 308, "/files/a/b/", "", "", true},
		// Endpoints beside the page /posts/{id}, whose GET pattern matches
		// their addresses too: the request's own method decides, so a POST
		// endpoint is never redirected, and a form post to the page still
		// reaches the page.
		{"POST", "/posts/hook", nil, 200, "", "posts.Hook", "/posts/hook", true},
		{"POST", "/posts/hook/", nil, 200, "", "posts.Hook", "/posts/hook/", true},
		{"POST", "/posts/7/?_form=f", nil, 200, "", "slash.Layout{posts.Post 7}", "/posts/7/", true},
		{"POST", "/posts/7?_form=f", nil, 308, "/posts/7/?_form=f", "", "", true},
		{"POST", "/posts/feed.json", nil, 200, "", "posts.Feed", "/posts/feed.json", true},
		{"POST", "/posts/feed.json/", nil, 404, "", missing, "", false},
		{"GET", "/posts/feed.json/", nil, 404, "", missing, "/posts/feed.json/", true}, // the page /posts/{id}: no int
		// File-like routes keep their address.
		{"GET", "/feed.xml", nil, 200, "", "slash.Layout{slash.Feed}", "/feed.xml", true},
		{"GET", "/feed.xml/", nil, 404, "", missing, "", false},
		{"GET", "/robots.txt", nil, 200, "", "robots", "/robots.txt", true},
		{"GET", "/robots.txt/", nil, 404, "", missing, "", false},
		// Endpoints answer both forms, behind the cross-origin protection.
		{"POST", "/api/x", nil, 200, "", "api.X", "/api/x", true},
		{"POST", "/api/x/", nil, 200, "", "api.X", "/api/x/", true},
		{"POST", "/api/x", cross, 403, "", "", "", true},
		{"POST", "/api/x/", cross, 403, "", "", "", true},
		{"GET", "/api/x/", nil, 405, "", "", "", true},
		{"GET", "/api/ping", nil, 200, "", "api.Ping", "", true},
		{"GET", "/api/ping/", nil, 200, "", "api.Ping", "/api/ping/", true},
		{"GET", "/api/files/", nil, 200, "", "api.Files []", "", true},
		{"GET", "/api/files/a/b/", nil, 200, "", "api.Files [a|b]", "/api/files/a/b/", true},
		{"GET", "/api/files/a/b", nil, 200, "", "api.Files [a|b]", "/api/files/a/b", true},
		// An endpoint /a beside the page /a/b.
		{"GET", "/a", nil, 200, "", "a", "", true},
		{"GET", "/a/", nil, 200, "", "a", "/a/", true},
		{"GET", "/a/b/", nil, 200, "", "slash.Layout{a.B}", "", true},
		{"GET", "/a/b", nil, 308, "/a/b/", "", "", true},
		// Unknown paths: the error page, no redirect.
		{"GET", "/nothing", nil, 404, "", missing, "", false},
		{"GET", "/nothing/", nil, 404, "", missing, "", false},
		{"GET", "/about/x/", nil, 404, "", missing, "", false},
		// An encoded slash or dot is never redirected by the form step.
		{"GET", "/tags/a%2Fb", nil, 200, "", "slash.Layout{tags.Tag a/b}", "", true},
		{"GET", "/tags/a%2Fb/", nil, 200, "", "slash.Layout{tags.Tag a/b}", "/tags/a%2Fb/", true},
		{"GET", "/tags/%2E%2E", nil, 404, "", missing, "", true},
		{"GET", "/tags/b", nil, 308, "/tags/b/", "", "", true},
		{"GET", "/posts/a%2Fb", nil, 404, "", missing, "", true},
		{"GET", "/%2F", nil, 404, "", "", "", false},
		// The browser files.
		{"GET", "/_templstack/exprs.js", nil, 200, "", "assets /_templstack/exprs.js", "", true},
		{"GET", "/_templstack/", nil, 200, "", "assets /_templstack/", "", true},
		{"GET", "/_templstack", nil, 200, "", "assets /_templstack", "", true},
	})
}

// TestDefaultForm: a tree without the directive redirects the slash form of
// a page with 308 to its address; an endpoint answers its address only.
func TestDefaultForm(t *testing.T) {
	checkForms(t, basic.Handler(), basic.Serves, []form{
		{"GET", "/", nil, 200, "", "basic.Layout{basic.home}", "", true},
		{"GET", "/about/", nil, 308, "/about", "", "", true},
		{"GET", "/about/?x=1&y=%2F", nil, 308, "/about?x=1&y=%2F", "", "", true},
		{"HEAD", "/about/", nil, 308, "/about", "", "", true},
		{"POST", "/about/?_form=f", nil, 308, "/about?_form=f", "", "", true},
		{"PUT", "/about/", nil, 308, "/about", "", "", true},
		{"GET", "/about/", navigate, 204, "/about", "", "", true},
		// The 307 to the canonical spelling answers navigation in place too.
		{"GET", "/%61bout", navigate, 204, "/about", "", "", true},
		{"HEAD", "/%61bout?x=1", navigate, 204, "/about?x=1", "", "", true},
		{"GET", "/%61bout", nil, 307, "/about", "", "", true},
		{"GET", "/%61bout/", nil, 307, "/about", "", "", true},
		{"GET", "/posts/7/", nil, 308, "/posts/7", "", "", true},
		{"GET", "/posts/", nil, 308, "/posts", "", "", true},
		{"GET", "/nothing/", nil, 404, "", "basic.Layout{basic.Missing 404}", "", false},
		{"GET", "/posts/%2F/", nil, 404, "", "", "", false},
		{"GET", "/users/a%2Fb/settings/", nil, 404, "", "", "", false},
	})
	checkForms(t, endpoints.Handler(), endpoints.Serves, []form{
		{"GET", "/health", nil, 200, "", "", "", true},
		{"GET", "/health/", nil, 404, "", "", "", false},
		{"PATCH", "/api/stats/", nil, 404, "", "", "", false},
	})
	checkForms(t, dotted.Handler(), dotted.Serves, []form{
		{"GET", "/about.v2/", nil, 308, "/about.v2", "", "", true},
		{"GET", "/feed.xml/", nil, 404, "", "", "", false},
	})
	// POST endpoints beside the page /posts/{id}: each answers its address
	// as declared; the slash form of a page is redirected for a form post.
	checkForms(t, postbeside.Handler(), postbeside.Serves, []form{
		{"POST", "/posts/hook", nil, 200, "", "posts.Hook", "", true},
		{"POST", "/posts/hook/", nil, 404, "", "postbeside.Missing 404", "", false},
		{"GET", "/posts/hook/", nil, 308, "/posts/hook", "", "", true}, // the page's slash form, under GET
		{"POST", "/posts/feed.json", nil, 200, "", "posts.Feed", "", true},
		{"POST", "/posts/feed.json/", nil, 404, "", "postbeside.Missing 404", "", false},
		{"POST", "/posts/7?_form=f", nil, 200, "", "posts.Post 7", "", true},
		{"POST", "/posts/7/?_form=f", nil, 308, "/posts/7?_form=f", "", "", true},
	})
	checkForms(t, linked.Handler(), linked.Serves, []form{
		{"GET", "/files/", nil, 308, "/files", "", "", true},
		{"GET", "/files/a/", nil, 308, "/files/a", "", "", true},
		{"GET", "/files/a/b/", nil, 308, "/files/a/b", "", "", true},
	})
}

// TestSlashLinks: the typed links of a slash tree end in a slash, but the
// root's and those of file-like routes, and each is served without a
// redirect; the companions agree.
func TestSlashLinks(t *testing.T) {
	en, name := "en", tags.Name("a/b")
	for _, c := range []struct{ got, want string }{
		{string(links.Home()), "/"},
		{string(links.About()), "/about/"},
		{string(links.PostsIndex()), "/posts/"},
		{string(links.PostsPost(7)), "/posts/7/"},
		{string(links.Docs(nil)), "/docs/"},
		{string(links.Docs(&en)), "/docs/en/"},
		{string(links.Files()), "/files/"},
		{string(links.Files("a", "b c")), "/files/a/b%20c/"},
		{string(links.Feed()), "/feed.xml"},
		{string(links.Robots()), "/robots.txt"},
		{string(links.ApiPing()), "/api/ping/"},
		{string(links.ApiFiles()), "/api/files/"},
		{string(links.ApiFiles("a")), "/api/files/a/"},
		{string(links.A()), "/a/"},
		{string(links.AB()), "/a/b/"},
		{string(links.TagsTag(name)), "/tags/a%2Fb/"},
	} {
		if c.got != c.want {
			t.Errorf("link %q, want %q", c.got, c.want)
		}
	}
	for _, c := range []struct {
		got  func() (string, bool)
		want string
	}{
		{func() (string, bool) { u, ok := links.PostsPostOK(7); return string(u), ok }, "/posts/7/"},
		{func() (string, bool) { u, ok := links.DocsOK(nil); return string(u), ok }, "/docs/"},
		{func() (string, bool) { u, ok := links.DocsOK(&en); return string(u), ok }, "/docs/en/"},
		{func() (string, bool) { u, ok := links.FilesOK(); return string(u), ok }, "/files/"},
		{func() (string, bool) { u, ok := links.FilesOK("a"); return string(u), ok }, "/files/a/"},
		{func() (string, bool) { u, ok := links.TagsTagOK(name); return string(u), ok }, "/tags/a%2Fb/"},
	} {
		if u, ok := c.got(); u != c.want || !ok {
			t.Errorf("companion %q %v, want %q true", u, ok, c.want)
		}
	}
	if u, ok := links.FilesOK("a/b"); u != "" || ok {
		t.Errorf("FilesOK(a/b) %q %v, want refused", u, ok)
	}
	follow(t, slash.Handler(), []linkCase{
		{links.Home(), "slash.Layout{slash.Home}"},
		{links.About(), "slash.Layout{slash.About}"},
		{links.PostsPost(7), "slash.Layout{posts.Post 7}"},
		{links.Docs(nil), "slash.Layout{slash.Docs}"},
		{links.Docs(&en), "slash.Layout{slash.Docs en}"},
		{links.Files(), "slash.Layout{slash.Files []}"},
		{links.Files("a", "b c"), "slash.Layout{slash.Files [a|b c]}"},
		{links.Feed(), "slash.Layout{slash.Feed}"},
		{links.Robots(), "robots"},
		{links.ApiPing(), "api.Ping"},
		{links.ApiFiles("a"), "api.Files [a]"},
		{links.A(), "a"},
		{links.AB(), "slash.Layout{a.B}"},
		{links.TagsTag(name), "slash.Layout{tags.Tag a/b}"},
	})
}

// TestSlashRealUI: with the real package ui, a page of a slash tree renders
// its form's action at the address as sent, a submission there is not
// redirected by the form step and its 303 goes back to the slash address;
// the other form answers 308 to a document load and to a submission, and
// the framework's redirect answer to navigation in place; an endpoint is
// behind the cross-origin protection in both forms.
func TestSlashRealUI(t *testing.T) {
	c := uitest.New(t, realslash.Handler())
	if a := c.Get("/about/"); a.Status != 200 || a.Body != "action /about/?_form=realslash.probe" {
		t.Errorf("GET /about/: %d %q", a.Status, a.Body)
	}
	if a := c.Get("/about"); a.Status != 308 || a.Redirect() != "/about/" {
		t.Errorf("GET /about: %d to %q, want 308 to /about/", a.Status, a.Redirect())
	}
	if a := c.Navigate("/about"); a.Status != 204 || a.Redirect() != "/about/" {
		t.Errorf("navigate /about: %d to %q, want 204 to /about/", a.Status, a.Redirect())
	}
	if a := c.Navigate("/about/"); a.Status != 200 {
		t.Errorf("navigate /about/: %d, want 200", a.Status)
	}
	values := url.Values{"Text": {"x"}}
	if a := c.Submit("/about/", realslash.Probe, values); a.Status != 303 || a.Redirect() != "/about/" {
		t.Errorf("submit on /about/: %d to %q, want 303 to /about/", a.Status, a.Redirect())
	}
	if a := c.Submit("/about/", realslash.Probe, values, uitest.InPlace()); a.Status != 204 || a.Redirect() != "/about/" {
		t.Errorf("submit in place on /about/: %d to %q, want 204 to /about/", a.Status, a.Redirect())
	}
	if a := c.Submit("/about", realslash.Probe, values); a.Status != 308 || a.Redirect() != "/about/?_form=realslash.probe" {
		t.Errorf("submit on /about: %d to %q, want 308 to /about/?_form=realslash.probe", a.Status, a.Redirect())
	}
	if a := c.Get("/nothing/"); a.Status != 404 || a.Redirect() != "" {
		t.Errorf("GET /nothing/: %d to %q, want 404", a.Status, a.Redirect())
	}
	for _, path := range []string{"/hook", "/hook/"} {
		r := httptest.NewRequest("POST", path, nil)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		if a := c.Do(r); a.Status != 403 {
			t.Errorf("cross-site POST %s: %d, want 403", path, a.Status)
		}
		if a := c.Do(httptest.NewRequest("POST", path, nil)); a.Status != 200 || a.Body != "hook "+path {
			t.Errorf("POST %s: %d %q", path, a.Status, a.Body)
		}
	}
}
