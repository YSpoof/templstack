package ui

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// viewAlikeTree serves, behind alikeGuard and readGuard with pages as its error pages,
// as a route tree's handler does: the page /hidden/x, a page /hidden/none
// whose function ends in NoPage, a page /hidden/fail whose function ends
// in Fail(404), each with its GET and its POST (formPost), every other
// path below /hidden behind the same chain, and every path outside it
// behind none.
func viewAlikeTree(t *testing.T, pages link.ErrorPages) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	chain := &link.Middleware{Package: alikeChain.Package, Own: []func(http.Handler) http.Handler{alikeGuard, readGuard}, ErrorPages: pages}
	mux := http.NewServeMux()
	for path, c := range map[string]templ.Component{"/hidden/x": text("<p>page</p>"), "/hidden/none": noPage, "/hidden/fail": Fail(http.StatusNotFound)} {
		page := behind(chain, route(func(*http.Request) templ.Component { return c }, pages))
		mux.Handle("GET "+path, page)
		mux.Handle("POST "+path, formPost(page))
	}
	mux.Handle("/hidden/", behind(chain, routeNotFound(pages)))
	mux.Handle("/", routeNotFound(pages))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// viewAlikeTrees are the trees of the tests below: with an error page and
// without one.
var viewAlikeTrees = map[string]link.ErrorPages{
	"with an error page": errPages("hidden"),
	"no error page":      alikeChain.ErrorPages,
}

// viewAsk sends to h a view navigation of path that reads errReads, with
// the headers of pairs, and returns status, body (the render's token
// reads TOKEN) and every header but Date.
func viewAsk(h http.Handler, path string, pairs ...string) (int, string, http.Header) {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(errReads))
	errHeaders(append([]string{"Content-Type", "application/json", "Sec-Fetch-Site", "same-origin", requestHeader, "1", dataHeader, "1", navigateHeader, "1", frameHeader, "frame"}, pairs...)...)(r)
	return acceptAnswer(h, r)
}

// Security: a view navigation to a page its guard refuses with
// ErrorPage(404) answers as one to a path that names nothing, in a tree with
// an error page and in one without: status, body and every header. A guard
// refusing with http.NotFound writes the plain text, which a view navigation
// to a path that names nothing never gets (docs/securityanswers.md, the
// table of what a guard writes): ErrorPage is the guard's answer.
func TestViewNavigationRefusedAnswersAsUnknown(t *testing.T) {
	for tree, pages := range viewAlikeTrees {
		h := viewAlikeTree(t, pages)
		us, ub, uh := viewAsk(h, "/nothing")
		if us != http.StatusNotFound {
			t.Fatalf("%s, a path that names nothing: %d", tree, us)
		}
		for _, target := range []string{"/hidden/x", "/hidden/none", "/hidden/nothing"} {
			s, b, hd := viewAsk(h, target, "X-Refuse", "page")
			if s != us || b != ub || !maps.EqualFunc(hd, uh, slices.Equal) {
				t.Errorf("%s, %s refused with ErrorPage: %d %q %v\nunknown: %d %q %v", tree, target, s, b, hd, us, ub, uh)
			}
		}
		if s, b, hd := viewAsk(h, "/hidden/x", "X-Refuse", "plain"); s != http.StatusNotFound || b != "404 page not found\n" || hd.Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Errorf("%s, refused with http.NotFound: %d %q %v", tree, s, b, hd)
		}
	}
}

// A view navigation to a page whose reads ran and whose function ends in
// NoPage or Fail(404): in a tree with an error page it answers as one to a
// path that names nothing, byte for byte. In a tree without one, the plain
// 404 of the page carries the build in X-Templstack-Page, set before its
// reads (viewnav.go serveViewNavigation), which the unknown path's lacks:
// the header tells that the path matches a page with a view, which
// pages.js tells every visitor past the directory's guards anyway; a page
// function is no guard (docs/sessions.md, "Guards belong in middleware").
// Nothing else differs.
func TestViewNavigationNoPageAnswers(t *testing.T) {
	for tree, pages := range viewAlikeTrees {
		h := viewAlikeTree(t, pages)
		us, ub, uh := viewAsk(h, "/hidden/nothing")
		for _, target := range []string{"/hidden/none", "/hidden/fail"} {
			s, b, hd := viewAsk(h, target)
			if tree == "no error page" {
				if hd.Get(pageHeader) != currentBuild() || uh.Get(pageHeader) != "" {
					t.Errorf("%s, %s: build %q, unknown %q", tree, target, hd.Get(pageHeader), uh.Get(pageHeader))
				}
				hd = hd.Clone()
				hd.Del(pageHeader)
			}
			if s != http.StatusNotFound || s != us || b != ub || !maps.EqualFunc(hd, uh, slices.Equal) {
				t.Errorf("%s, %s: %d %q %v\nunknown: %d %q %v", tree, target, s, b, hd, us, ub, uh)
			}
		}
	}
}

// readGuard refuses a read of a resource, never the page's own request, as
// X-Refuse-Read says: with ErrorPage(404) ("page") or http.NotFound
// ("plain").
func readGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch refuse := r.Header.Get("X-Refuse-Read"); {
		case !strings.HasPrefix(r.URL.Path, resourcePath):
			next.ServeHTTP(rw, r)
		case refuse == "page":
			ErrorPage(rw, r, http.StatusNotFound)
		case refuse == "plain":
			http.NotFound(rw, r)
		default:
			next.ServeHTTP(rw, r)
		}
	})
}

// A read's chain that refuses with ErrorPage inside a page data request
// and inside a view navigation answers as the same chain refusing with
// http.NotFound: both carry the build header the batch set before the
// reads (pagedata.go serveData, viewnav.go serveViewNavigation), status,
// body and every header alike.
func TestReadRefusalCarriesTheBuild(t *testing.T) {
	withGuard(t, resourceEndpoint.key, "uiResourceTest.how", &link.Middleware{Package: alikeChain.Package, Own: []func(http.Handler) http.Handler{alikeGuard, readGuard}})
	for tree, pages := range viewAlikeTrees {
		h := viewAlikeTree(t, pages)
		for kind, nav := range map[string]bool{"page data request": false, "view navigation": true} {
			ask := func(refuse string) (int, string, http.Header) {
				r := httptest.NewRequest(http.MethodPost, "/hidden/x", strings.NewReader(errReads))
				errHeaders("Content-Type", "application/json", "Sec-Fetch-Site", "same-origin", requestHeader, "1", dataHeader, "1", "X-Refuse-Read", refuse)(r)
				if nav {
					errHeaders(navigateHeader, "1", frameHeader, "frame")(r)
				}
				return acceptAnswer(h, r)
			}
			s, b, hd := ask("page")
			ps, pb, phd := ask("plain")
			if s != http.StatusNotFound || hd.Get(pageHeader) != currentBuild() || s != ps || b != pb || !maps.EqualFunc(hd, phd, slices.Equal) {
				t.Errorf("%s, %s: ErrorPage %d %q %v\nhttp.NotFound %d %q %v", tree, kind, s, b, hd, ps, pb, phd)
			}
		}
	}
}
