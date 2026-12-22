package handlertest_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/basic"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/beside"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/brokenerror"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/endpoints"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/errorpages"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/fallback"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/groups"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/noerror"
	_ "github.com/yspoof/templstack/internal/routes/testdata/golden/pagelistonly" // for its initializer only
	"github.com/yspoof/templstack/internal/routes/testdata/golden/rootparam"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/siblingerror"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/tails"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/typed"
	"github.com/yspoof/templstack/internal/routes/testdata/support"
)

// The golden trees basic and rootparam hold their generated routes_templstack.go,
// which TestGolden keeps equal to the generator's output, so these tests
// run the generated source as written. Their pages render through the
// recording stand-ins in testdata/templ and testdata/support: a body such as
// basic.Layout{posts.Layout{posts.Post 42}} says which functions ran, nested
// how, with which arguments.

type exchange struct {
	method, path string
	status       int
	body         string // checked when not empty
}

func serve(t *testing.T, h http.Handler, cases []exchange) {
	t.Helper()
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "/", nil)
		r.URL.Path = c.path // set directly, so paths like //about stay as written
		if strings.Contains(c.path, "%") {
			// Escapes are read as a server reads the request line.
			u, err := url.ParseRequestURI(c.path)
			if err != nil {
				t.Fatal(err)
			}
			r.URL = u
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != c.status || c.body != "" && rec.Body.String() != c.body {
			t.Errorf("%s %s: %d %q, want %d %q", c.method, c.path, rec.Code, rec.Body.String(), c.status, c.body)
		}
	}
}

const missing = "basic.Layout{basic.Missing 404}"

func TestBasicHandler(t *testing.T) {
	serve(t, basic.Handler(), []exchange{
		// Every page, inside its layouts, root layout outermost.
		{"GET", "/", 200, "basic.Layout{basic.home}"},
		{"GET", "/about", 200, "basic.Layout{basic.About}"},
		{"GET", "/release-notes", 200, "basic.Layout{basic.Notes}"},
		{"GET", "/posts", 200, "basic.Layout{posts.Layout{posts.Index}}"},
		{"GET", "/posts/new", 200, "basic.Layout{posts.Layout{posts.New}}"}, // static beats parameter
		{"GET", "/posts/42", 200, "basic.Layout{posts.Layout{posts.Post 42}}"},
		{"GET", "/posts/-3", 200, "basic.Layout{posts.Layout{posts.Post -3}}"},
		{"GET", "/users/ana", 200, "basic.Layout{user.Layout(ana){user.Profile}}"},
		{"GET", "/users/ana/settings", 200, "basic.Layout{user.Layout(ana){user.Settings ana}}"},
		{"GET", "/items/7/edit", 200, "basic.Layout{item.Edit}"},
		{"GET", "/items/7/3", 200, "basic.Layout{item.Show 7 3}"},
		// int values: only the canonical decimal form names a page.
		{"GET", "/posts/042", 404, missing},
		{"GET", "/posts/+42", 404, missing},
		{"GET", "/posts/-0", 404, missing},
		{"GET", "/posts/abc", 404, missing},
		{"GET", "/items/x/edit", 404, missing},
		// Methods: HEAD with GET, 405 for others on a page's URL, even with
		// a value of the wrong type; not found elsewhere.
		{"HEAD", "/about", 200, ""},
		{"POST", "/about", 405, ""},
		{"OPTIONS", "/about", 405, ""},
		{"POST", "/posts/abc", 405, ""},
		{"POST", "/nothing", 404, missing},
		// Unknown and unclean paths.
		{"GET", "/nothing", 404, missing},
		{"GET", "/nothing/", 404, missing},
		// The browser files, for any method.
		{"GET", "/_templstack/runtime.js", 200, "assets /_templstack/runtime.js"},
		{"POST", "/_templstack/call/x", 200, "assets /_templstack/call/x"},
		{"GET", "/_templstack", 200, "assets /_templstack"},
	})
}

// TestUncleanPathRedirects: an unclean path is redirected to its clean form
// before anything else, for every method, and never reaches the browser
// files or a page.
func TestUncleanPathRedirects(t *testing.T) {
	for name, h := range map[string]http.Handler{"basic": basic.Handler(), "rootparam": rootparam.Handler(), "basic behind rules": behindRules(basic.Handler())} {
		for path, want := range map[string]string{
			"//about":                   "/about",
			"/a/../nothing":             "/nothing",
			"/_templstack/../about":     "/about",
			"//_templstack/runtime.js":  "/_templstack/runtime.js",
			"/_templstack/./runtime.js": "/_templstack/runtime.js",
			"/posts//42":                "/posts/42",
			"/nothing/../":              "/",
		} {
			for _, method := range []string{"GET", "POST"} {
				r := httptest.NewRequest(method, "/", nil)
				r.URL.Path = path
				r.URL.RawQuery = "q=1"
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, r)
				if got := rec.Header().Get("Location"); rec.Code != 307 || got != want+"?q=1" {
					t.Errorf("%s %s %s: %d, Location %q; want 307 and %q", name, method, path, rec.Code, got, want+"?q=1")
				}
			}
		}
	}
}

// TestOptionsStar: the request target * of OPTIONS * is no path to clean,
// so it is not redirected to /*; the mux answers it with 400.
func TestOptionsStar(t *testing.T) {
	for name, h := range map[string]http.Handler{"basic": basic.Handler(), "rootparam": rootparam.Handler(), "basic behind rules": behindRules(basic.Handler())} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("OPTIONS", "*", nil))
		if rec.Code != 400 || rec.Header().Get("Location") != "" {
			t.Errorf("%s OPTIONS *: %d, Location %q; want 400 and none", name, rec.Code, rec.Header().Get("Location"))
		}
	}
}

// TestParameterFirstHandler runs the tree whose page pattern starts with a
// parameter and has two segments, which a mux holding the browser files
// refuses with a panic.
func TestParameterFirstHandler(t *testing.T) {
	serve(t, rootparam.Handler(), []exchange{
		{"GET", "/", 200, "rootparam.Home"},
		{"GET", "/ana/members", 200, "team.Members ana"},
		{"GET", "/posts/members", 200, "posts.Members"},
		{"GET", "/_templstack/runtime.js", 200, "assets /_templstack/runtime.js"},
		{"GET", "/_templstack/members", 200, "assets /_templstack/members"},
		{"GET", "/_templstack", 200, "assets /_templstack"}, // not a value for a root parameter
		// Another spelling is redirected; an encoded slash makes one segment,
		// the parameter's value, which a string parameter refuses.
		{"GET", "/%5Ftemplstack", 307, ""},
		{"GET", "/%5ftemplstack/runtime.js", 307, ""},
		{"GET", "/_templstack%2Fmembers", 404, ""},
		{"GET", "/ana", 200, "rootparam.Post ana"},
		{"GET", "/nothing/at/all", 404, ""},
	})
}

// TestRedirectIsPathOnly: the target of the redirect is built from the
// cleaned path and the query alone. A request line with an absolute URL, as
// a proxy sends it, must not give the target a host, and a path starting
// with two slashes must not become a target a browser reads as a host.
func TestRedirectIsPathOnly(t *testing.T) {
	for name, h := range map[string]http.Handler{"basic": basic.Handler(), "rootparam": rootparam.Handler(), "basic behind rules": behindRules(basic.Handler())} {
		for _, c := range []struct{ url, want string }{
			{"http://evil.example/a/../b?q=1", "/b?q=1"},
			{"http://evil.example//about", "/about"},
			{"https://evil.example/_templstack/../about", "/about"},
			{"//evil.example/x", "/evil.example/x"},
			{"///evil.example/x", "/evil.example/x"},
			{"/a/..//evil.example/x?y=2", "/evil.example/x?y=2"},
			{"/%2F%2Fevil.example/../x", "/x"},
		} {
			r := httptest.NewRequest("GET", c.url, nil)
			if strings.HasPrefix(c.url, "/") {
				// A path that starts with two slashes cannot be a request
				// target as written; set the path as a handler sees it.
				r = httptest.NewRequest("GET", "/", nil)
				u, err := url.ParseRequestURI(c.url)
				if err != nil {
					r.URL.Path, r.URL.RawQuery = strings.SplitN(c.url, "?", 2)[0], ""
				} else {
					r.URL = u
				}
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			got := rec.Header().Get("Location")
			if rec.Code != 307 || got != c.want {
				t.Errorf("%s %s: %d, Location %q; want 307 and %q", name, c.url, rec.Code, got, c.want)
			}
			if strings.Contains(got, "evil.example") && !strings.HasPrefix(got, "/") || strings.HasPrefix(got, "//") {
				t.Errorf("%s %s: Location %q could be read as a host", name, c.url, got)
			}
		}
	}
}

// TestPageListMatchesTheHandler: the patterns a generated handler registers
// for the browser runtime are exactly its pages. Each pattern, with 1 for
// every parameter (a valid value of any parameter type), answers 200; a
// path outside the list answers 404.
func TestPageListMatchesTheHandler(t *testing.T) {
	for _, c := range []struct {
		name    string
		h       http.Handler
		want    []string
		outside []string
	}{
		{"basic", basic.Handler(), []string{"/", "/about", "/items/{}/edit", "/items/{}/{}", "/posts", "/posts/new", "/posts/{}",
			"/release-notes", "/users/{}", "/users/{}/settings"}, []string{"/nothing", "/posts/1/more", "/users", "/items/1"}},
		{"rootparam", rootparam.Handler(), []string{"/", "/posts/members", "/{}", "/{}/members"},
			[]string{"/a/b/c", "/posts/members/x"}},
	} {
		got := support.Pages("/golden/" + c.name + "/")
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: registered %q, want %q", c.name, got, c.want)
		}
		for _, pattern := range got {
			path := strings.ReplaceAll(pattern, "{}", "1")
			rec := httptest.NewRecorder()
			c.h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
			if rec.Code != 200 {
				t.Errorf("%s: pattern %s as %s: status %d", c.name, pattern, path, rec.Code)
			}
		}
		for _, path := range c.outside {
			rec := httptest.NewRecorder()
			c.h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
			if rec.Code != 404 {
				t.Errorf("%s: %s outside the list: status %d", c.name, path, rec.Code)
			}
		}
	}
}

// TestErrorPages runs the tree with error pages at several depths: the
// nearest error page renders inside the layouts of its directory and above,
// with 404 for a path that names no page and 500 for a page that fails.
func TestErrorPages(t *testing.T) {
	const (
		root = "app.Layout{app.Oops 404}"
		shop = "app.Layout{shop.Layout{shop.Oops 404}}"
		item = "app.Layout{shop.Layout{item.Layout(7){item.Oops 404}}}"
	)
	serve(t, errorpages.Handler(), []exchange{
		{"GET", "/", 200, "app.Layout{app.Home}"},
		{"GET", "/shop/7", 200, "app.Layout{shop.Layout{item.Layout(7){item.Show 7}}}"},
		// A path that names no page: the deepest directory whose URL starts
		// the path decides.
		{"GET", "/nothing", 404, root},
		{"GET", "/docs/nothing", 404, root}, // docs has none: the root's
		{"GET", "/shop/nothing/more", 404, shop},
		{"GET", "/shop/7/nothing", 404, item},
		{"POST", "/shop/7/nothing", 404, item},
		// The item's layout cannot take abc: the next error page up.
		{"GET", "/shop/abc/nothing", 404, shop},
		// A page whose parameter does not parse names no page either.
		{"GET", "/shop/abc", 404, shop},
		// A page that fails: the nearest error page from its directory,
		// with 500.
		{"GET", "/boom", 500, "app.Layout{app.Oops 500}"},
		{"GET", "/shop/fail", 500, "app.Layout{shop.Layout{shop.Oops 500}}"},
		{"GET", "/shop/7/broken", 500, "app.Layout{shop.Layout{item.Layout(7){item.Oops 500}}}"},
		{"GET", "/docs/guide", 500, "app.Layout{app.Oops 500}"},
		// A page's URL with another method keeps its 405.
		{"POST", "/boom", 405, ""},
	})
}

// TestFailingErrorPage: an error page that fails itself gives the plain
// answers.
func TestFailingErrorPage(t *testing.T) {
	serve(t, brokenerror.Handler(), []exchange{
		{"GET", "/", 500, "internal error\n"},
		{"GET", "/nothing", 404, "404 page not found\n"}, // a path that names no page stays a 404
	})
	serve(t, noerror.Handler(), []exchange{
		{"GET", "/", 200, "noerror.Home"},
		{"GET", "/nothing", 404, "404 page not found\n"},
		{"GET", "/boom", 500, "internal error\n"},
	})
}

// TestTails runs rest and optional parameters.
func TestTails(t *testing.T) {
	const missing = "app.Layout{app.Oops 404}"
	serve(t, tails.Handler(), []exchange{
		{"GET", "/files", 200, "app.Layout{app.Files 0 []}"},
		{"GET", "/files/a", 200, "app.Layout{app.Files 1 [a]}"},
		{"GET", "/files/a/b%3Fc/d%20e", 200, "app.Layout{app.Files 3 [a|b?c|d e]}"},
		{"GET", "/files/new", 200, "app.Layout{files.New}"}, // more specific
		{"GET", "/files/new/x", 200, "app.Layout{app.Files 2 [new|x]}"},
		{"GET", "/files/", 308, "<a href=\"/files\">Permanent Redirect</a>.\n\n"}, // the other form of the page /files
		{"GET", "/docs", 200, "app.Layout{app.Docs nil}"},
		{"GET", "/docs/en", 200, "app.Layout{app.Docs en}"},
		{"GET", "/docs/intro", 200, "app.Layout{docs.Intro}"},
		{"GET", "/docs/en/more", 404, missing},
		{"GET", "/posts/7", 200, "app.Layout{posts.Post 7 nil}"},
		{"GET", "/posts/7/2", 200, "app.Layout{posts.Post 7 2}"},
		{"GET", "/posts/7/two", 404, missing},
		{"GET", "/wiki", 200, "app.Layout{wiki.Index []}"},
		{"GET", "/wiki/a/b", 200, "app.Layout{wiki.Index [a|b]}"},
		{"POST", "/files/a/b", 405, ""},
		{"HEAD", "/docs/en", 200, ""},
	})
	// The page list: an optional parameter gives both URLs, a rest
	// parameter one pattern ending in {...}.
	want := []string{"/", "/docs", "/docs/intro", "/docs/{}", "/files/new", "/files/{...}", "/posts/{}", "/posts/{}/{}", "/wiki/{...}"}
	if got := support.Pages("/golden/tails/"); !slices.Equal(got, want) {
		t.Errorf("page list %q, want %q", got, want)
	}
}

// TestTyped runs parameters of the application's own types: a value its
// UnmarshalText refuses names no page.
func TestTyped(t *testing.T) {
	const missing = "app.Layout{app.Oops 404}"
	serve(t, typed.Handler(), []exchange{
		{"GET", "/hello", 200, "app.Layout{app.Post hello}"},
		{"GET", "/Hello", 404, missing},
		{"GET", "/tags/go", 200, "app.Layout{tags.Tag go}"},
		{"GET", "/tags/golang", 404, missing},
		{"GET", "/tags/a%20b", 200, "app.Layout{tags.Tag a b}"}, // decoded first
		{"GET", "/colors/shade", 200, "app.Layout{colors.Shade nil}"},
		{"GET", "/colors/shade/red", 200, "app.Layout{colors.Shade red}"},
		{"GET", "/colors/shade/blue", 404, missing},
		{"GET", "/palette/green", 200, "app.Layout{pick.Layout(green){pick.Index green}}"},
		{"GET", "/palette/blue", 404, missing},
		// The error page of pick, inside the layout that takes the color.
		{"GET", "/palette/red/nothing", 404, "app.Layout{pick.Layout(red){pick.Oops 404}}"},
		{"GET", "/palette/blue/nothing", 404, missing},
	})
}

// TestGroups runs groups, which add no segment, and pages and layouts that
// leave the layouts above them out.
func TestGroups(t *testing.T) {
	serve(t, groups.Handler(), []exchange{
		{"GET", "/", 200, "app.Layout{app.Home}"},
		{"GET", "/about", 200, "app.Layout{marketing.Layout{marketing.About}}"},
		{"GET", "/pricing", 200, "app.Layout{marketing.Layout{marketing.Pricing}}"},
		{"GET", "/cart", 200, "app.Layout{shop.Layout{shop.Cart}}"},
		{"GET", "/notes", 200, "app.Layout{blog.Notes}"},
		{"GET", "/docs", 200, "app.Layout{docs.Index}"},
		{"GET", "/docs/faq", 200, "app.Layout{marketing.Layout{docs.Faq}}"},
		{"GET", "/docs/nothing", 404, "app.Layout{app.Oops 404}"},
		{"GET", "/products", 200, "app.Layout{shop.Layout{products.Index}}"},
		{"GET", "/marketing", 404, "app.Layout{app.Oops 404}"}, // a group's name is no segment
		{"GET", "/shop/cart", 404, "app.Layout{app.Oops 404}"},
		// Below the group, its error page serves unknown paths.
		{"GET", "/products/nothing", 404, "app.Layout{shop.Layout{shop.Oops 404}}"},
		// A page marked root fails: the error page of its directory, in
		// its own layouts.
		{"GET", "/receipt", 500, "app.Layout{shop.Layout{shop.Oops 500}}"},
		{"GET", "/print", 200, "app.Print"},
		{"GET", "/admin", 200, "admin.Layout{admin.Index}"},
		{"GET", "/admin/users", 200, "admin.Layout{users.Layout{users.Index}}"},
		{"GET", "/section", 200, "app.Layout{section.Layout{section.Index}}"},
		{"GET", "/section/docs", 200, "app.Layout{docs.Layout{docs.Index}}"},
	})
	// Groups add nothing to the page list.
	want := []string{"/", "/about", "/admin", "/admin/users", "/cart", "/docs", "/docs/faq", "/notes", "/pricing", "/print", "/products", "/receipt", "/section", "/section/docs"}
	if got := support.Pages("/golden/groups/"); !slices.Equal(got, want) {
		t.Errorf("page list %q, want %q", got, want)
	}
}

// TestEndpoints runs handlers: URL and parameters like a page's, no
// layouts, every method or those listed, the answer of a path that names
// nothing for a parameter that does not convert.
func TestEndpoints(t *testing.T) {
	serve(t, endpoints.Handler(), []exchange{
		{"GET", "/", 200, "app.Layout{app.Home}"},
		{"GET", "/api/stats", 200, "stats GET"},
		{"DELETE", "/api/stats", 200, "stats DELETE"},
		{"PATCH", "/api/stats", 200, "stats PATCH"},
		{"GET", "/health", 200, "health GET"},
		{"HEAD", "/health", 200, ""},
		{"POST", "/health", 405, ""},
		{"POST", "/upload", 200, "upload POST"},
		{"GET", "/upload", 405, ""},
		{"GET", "/api/users/7", 200, "user GET 7"},
		{"POST", "/api/users/7", 200, "user POST 7"},
		{"PUT", "/api/users/7", 405, ""},
		{"GET", "/api/users/x", 404, "app.Layout{app.Oops 404}"}, // as /api/nothing
		{"GET", "/api/files", 200, "files []"},
		{"GET", "/api/files/a/b", 200, "files [a|b]"},
		{"GET", "/posts/feed", 200, "feed"},
		{"GET", "/posts/7", 200, "app.Layout{posts.Post 7}"},
		{"POST", "/posts/feed", 405, ""},
		{"GET", "/nothing", 404, "app.Layout{app.Oops 404}"},
		{"GET", "/api/nothing", 404, "app.Layout{app.Oops 404}"},
		{"HEAD", "/api/ping", 200, ""},
		{"GET", "/api/ping", 405, ""},
		{"GET", "/api/both", 200, "both GET"},
		{"HEAD", "/api/both", 200, ""},
		{"POST", "/api/both", 405, ""},
		{"GET", "/api/item", 200, "item read"},
		{"POST", "/api/item", 200, "item write"},
		{"PUT", "/api/item", 405, ""},
		{"GET", "/albums", 200, "albums"}, // albums/index.go: the directory's URL
		{"GET", "/albums/index", 404, ""},
		{"GET", "/service-orders/list", 200, "service orders"}, // the directory service_orders
		{"GET", "/service_orders/list", 404, ""},
	})
	for path, allow := range map[string]string{"/health": "GET, HEAD", "/upload": "POST", "/api/users/7": "GET, HEAD, POST"} {
		rec := httptest.NewRecorder()
		endpoints.Handler().ServeHTTP(rec, httptest.NewRequest("PUT", path, nil))
		if rec.Code != 405 || rec.Header().Get("Allow") != allow {
			t.Errorf("PUT %s: %d, Allow %q, want 405 and %q", path, rec.Code, rec.Header().Get("Allow"), allow)
		}
	}
	// Handlers are not pages; /posts/feed, which the page pattern /posts/{}
	// covers, is listed as never a page.
	if got := support.Pages("/golden/endpoints/"); !slices.Equal(got, []string{"!/posts/feed", "/", "/posts/{}"}) {
		t.Errorf("page list %q", got)
	}
}

// TestHandlerBesideDirectory runs p/token/photos.go, /p/{token}/photos for
// POST, beside the directory photos, whose p/token/photos/photo/file.go is
// /p/{token}/photos/{photo}/file for GET: the two URLs differ, so both serve.
// p/token/albums.go (GET) and albums/index.go (HEAD) share a URL; GET is
// more general than HEAD, so both serve too.
func TestHandlerBesideDirectory(t *testing.T) {
	serve(t, beside.Handler(), []exchange{
		{"POST", "/p/abc/photos", 200, "photos POST abc"},
		{"GET", "/p/abc/photos/x/file", 200, "file GET abc x"},
		{"GET", "/p/abc/photos", 405, ""},
		{"POST", "/p/abc/photos/x/file", 405, ""},
		{"GET", "/p/abc/albums", 200, "albums GET abc"},
	})
	// albums/index.go takes HEAD at the URL of albums.go, which takes GET.
	rec := httptest.NewRecorder()
	beside.Handler().ServeHTTP(rec, httptest.NewRequest("HEAD", "/p/abc/albums", nil))
	if rec.Code != 200 || rec.Header().Get("X-Albums") != "index abc" {
		t.Errorf("HEAD /p/abc/albums: %d, X-Albums %q", rec.Code, rec.Header().Get("X-Albums"))
	}
}

// TestPageListWithoutHandler: the page list is registered by the generated
// file's initializer, so a program that imports a route tree and never
// calls its Handler still has it.
func TestPageListWithoutHandler(t *testing.T) {
	if got := support.Pages("/golden/pagelistonly/"); !slices.Equal(got, []string{"/", "/a/{}"}) {
		t.Errorf("page list %q", got)
	}
}

// TestEscapedPaths: encoded slashes and dots are data inside a segment, not
// structure. A string or rest parameter whose decoded value is . or .., or
// holds a slash, a backslash or a NUL byte, names no page; a typed
// parameter's UnmarshalText decides.
func TestEscapedPaths(t *testing.T) {
	const missing = "app.Layout{app.Oops 404}"
	serve(t, tails.Handler(), []exchange{
		{"GET", "/docs/a%20b", 200, "app.Layout{app.Docs a b}"},
		{"GET", "/files/a%3Fb", 200, "app.Layout{app.Files 1 [a?b]}"},
		// Optional string parameter.
		{"GET", "/docs/https%3A%2F%2Fexample.com", 404, missing},
		{"GET", "/docs/a%2Fb", 404, missing},
		{"GET", "/docs/a%5Cb", 404, missing},
		{"GET", "/docs/a%00b", 404, missing},
		// One element of a rest parameter.
		{"GET", "/files/a%2F%2Fb", 404, missing},
		{"GET", "/files/a%2F..%2Fb", 404, missing},
		{"GET", "/files/a/b%2Fc", 404, missing},
		{"GET", "/files/a/b%5Cc", 404, missing},
		{"GET", "/files/a/b%00c/d", 404, missing},
		{"GET", "/docs/%2E%2E", 404, missing},
		{"GET", "/docs/%2E", 404, missing},
		{"GET", "/files/a/%2E%2E", 404, missing},
		{"GET", "/posts/7/%2E%2E", 404, missing},
	})
	serve(t, basic.Handler(), []exchange{
		// Directory parameter of type string.
		{"GET", "/users/https%3A%2F%2Fexample.com/settings", 404, "basic.Layout{basic.Missing 404}"},
		{"GET", "/users/a%5Cb/settings", 404, "basic.Layout{basic.Missing 404}"},
		{"GET", "/users/a%00b", 404, "basic.Layout{basic.Missing 404}"},
		{"GET", "/users/%2E%2E/settings", 404, "basic.Layout{basic.Missing 404}"},
	})
	serve(t, rootparam.Handler(), []exchange{
		// String parameter of a page.
		{"GET", "/a%2Fb", 404, ""},
		{"GET", "/a%5Cb", 404, ""},
		{"GET", "/a%00b", 404, ""},
		{"GET", "/a%20b", 200, "rootparam.Post a b"},
	})
	serve(t, typed.Handler(), []exchange{
		{"GET", "/tags/%2E%2E", 404, "app.Layout{app.Oops 404}"},
		// UnmarshalText decides: Name takes any one to five bytes.
		{"GET", "/tags/a%2Fb", 200, "app.Layout{tags.Tag a/b}"},
		{"GET", "/tags/a%5Cb", 200, "app.Layout{tags.Tag a\\b}"},
	})
	// A dot element written as such is structure: the path is redirected.
	// Another spelling of an encoded dot is redirected to %2E.
	for path, want := range map[string]string{
		"/files/a/../b":    "/files/b",
		"/files/a/./b":     "/files/a/b",
		"/files/a%2F/../b": "/files/b",
		"/docs/%2e":        "/docs/%2E",
		"/files/a/%2e.":    "/files/a/%2E%2E",
	} {
		r := httptest.NewRequest("GET", path, nil)
		rec := httptest.NewRecorder()
		tails.Handler().ServeHTTP(rec, r)
		if rec.Code != 307 || rec.Header().Get("Location") != want {
			t.Errorf("GET %s: %d, Location %q, want 307 and %q", path, rec.Code, rec.Header().Get("Location"), want)
		}
	}
}

// TestErrorPageFallsBack: when the nearest error page fails, here because
// its layout does, the next one up renders, keeping the status: 500 for a
// page that fails, 404 for a path that names no page, also when that is a
// parameter that does not parse.
func TestErrorPageFallsBack(t *testing.T) {
	serve(t, fallback.Handler(), []exchange{
		{"GET", "/", 200, "app.Layout{app.Home}"},
		{"GET", "/broken", 500, "app.Layout{app.Oops 500}"},
		{"GET", "/broken/7", 500, "app.Layout{app.Oops 500}"},
		{"GET", "/broken/abc", 404, "app.Layout{app.Oops 404}"},
		{"GET", "/broken/7/nothing", 404, "app.Layout{app.Oops 404}"},
		{"GET", "/nothing", 404, "app.Layout{app.Oops 404}"},
	})
}

// TestSiblingErrorPage: an unknown path below a literal directory without
// an error page gets the nearest error page up the tree from that directory,
// here none, not the one of a directory parameter beside it.
func TestSiblingErrorPage(t *testing.T) {
	serve(t, siblingerror.Handler(), []exchange{
		{"GET", "/docs", 200, "docs.Index"},
		{"GET", "/ana", 200, "user.Profile ana"},
		{"GET", "/docs/x", 404, "404 page not found\n"},
		{"GET", "/ana/x", 404, "user.Oops 404"},
		{"GET", "/docs/x/y", 404, "404 page not found\n"},
	})
}

// request serves one request with headers through h, asking for HTML as a
// browser does (Accept: text/html), unless header names another Accept.
func request(h http.Handler, method, path string, header ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("Accept", "text/html")
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}
