package ui

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// dataPlainTree is noPageTree with its pages served as a route tree's
// handler does (route), so that a page data request reaches them.
func dataPlainTree(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	pages := noPageChain.ErrorPages
	mux := http.NewServeMux()
	for path, c := range map[string]templ.Component{"/hidden/x": text("<p>page</p>"), "/hidden/none": noPage} {
		page := behind(noPageChain, route(func(*http.Request) templ.Component { return c }, pages))
		mux.Handle("GET "+path, page)
		mux.Handle("POST "+path, formPost(page))
	}
	mux.Handle("/hidden/", behind(noPageChain, routeNotFound(pages)))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// A page data request that is no view navigation (the data header without
// the navigate and frame headers, or with only one of them), to a path that
// names no page and a page its guard refuses with ErrorPage(404) gets the
// plain no-store 404, never the error page, under every Accept, status, body
// and every header but Date alike (answersPage). A page that ends in NoPage
// is no exception to a rule but out of its reach: no page function runs for
// a data request (serveData), so the request is answered with the reads'
// items, status 200, not an error page of any kind.
func TestDataRequestWithoutNavigationGetsThePlainAnswer(t *testing.T) {
	h := dataPlainTree(t)
	for _, nav := range [][]string{
		nil,
		{navigateHeader, "1"},
		{frameHeader, "frame"},
	} {
		for _, accept := range [][]string{nil, {"*/*"}, {"text/html"}} {
			send := func(target, refuse string) (int, string, http.Header) {
				r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(errReads))
				for _, a := range accept {
					r.Header.Add("Accept", a)
				}
				errHeaders(append([]string{"Content-Type", "application/json", "Sec-Fetch-Site", "same-origin", requestHeader, "1", dataHeader, "1"}, nav...)...)(r)
				if refuse != "" {
					r.Header.Set("X-Refuse", refuse)
				}
				return acceptAnswer(h, r)
			}
			status, body, header := send("/hidden/nothing", "")
			if status != http.StatusNotFound || body != "404 page not found\n" || header.Get("Cache-Control") != "no-store" {
				t.Errorf("headers %v, Accept %q, a path that names no page: %d %q %v", nav, accept, status, body, header)
			}
			s, b, hd := send("/hidden/x", "page")
			if s != status || b != body || !maps.EqualFunc(hd, header, slices.Equal) {
				t.Errorf("headers %v, Accept %q, a page its guard refuses: %d %q %v\na path that names no page: %d %q %v", nav, accept, s, b, hd, status, body, header)
			}
			if s, b, hd := send("/hidden/none", ""); s != http.StatusOK || hd.Get("Content-Type") != "application/json" || strings.Contains(b, "error") {
				t.Errorf("headers %v, Accept %q, a page that ends in NoPage: %d %q %v", nav, accept, s, b, hd)
			}
		}
	}
}
