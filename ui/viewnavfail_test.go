package ui

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// failStatuses are the statuses of the pages of failTree.
var failStatuses = map[string]int{"/hidden/fail": http.StatusNotFound, "/hidden/forbid": http.StatusForbidden}

// failTree serves, behind noPageChain and as a route tree's handler does
// (route), the pages /hidden/fail and /hidden/forbid whose functions end in
// Fail(404) and Fail(403), each with its GET and its POST (formPost), and
// the paths below /hidden that name no page.
func failTree(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	pages := noPageChain.ErrorPages
	mux := http.NewServeMux()
	for path, status := range failStatuses {
		page := behind(noPageChain, route(func(*http.Request) templ.Component { return Fail(status) }, pages))
		mux.Handle("GET "+path, page)
		mux.Handle("POST "+path, formPost(page))
	}
	mux.Handle("/hidden/", behind(noPageChain, routeNotFound(pages)))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// A view navigation to a page whose function ends in Fail(status) is
// answered, under every Accept, as the page's navigation in place is
// (docs/errorpage.md: "a view navigation gets the page as before"): the
// error page of the failure's status, with its body (the render's token
// aside) and every header alike but three that differ by design:
// Cache-Control (every answer of the view navigation is no-store, the GET's
// page private, no-cache), Vary (the GET's names Accept as well: only it
// decides by it) and X-Templstack-Page. The answer is also that of a view
// navigation to a path that names no page of the same status. The document
// GET of the page differs in what a document needs (the modulepreload links
// of its head) and, with Accept */* or none, answers the plain no-store
// status (answersPage), which the view navigation never does: it asks for
// the page in place whatever it accepts.
func TestViewNavigationToFailAnswersAsNavigation(t *testing.T) {
	h := failTree(t)
	view := func(path string, accept ...string) (int, string, http.Header) {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(errReads))
		for _, a := range accept {
			r.Header.Add("Accept", a)
		}
		errHeaders("Content-Type", "application/json", "Sec-Fetch-Site", "same-origin", requestHeader, "1", dataHeader, "1", navigateHeader, "1", frameHeader, "frame")(r)
		return acceptAnswer(h, r)
	}
	for path, want := range failStatuses {
		nr := httptest.NewRequest(http.MethodGet, path, nil)
		errHeaders("Accept", "text/html", navigateHeader, "1")(nr)
		ns, nb, nh := acceptAnswer(h, nr)
		if ns != want || !strings.Contains(nb, fmt.Sprintf("hidden error %d", want)) {
			t.Fatalf("%s, navigation in place: %d %q %v", path, ns, nb, nh)
		}
		gr := httptest.NewRequest(http.MethodGet, path, nil)
		gr.Header.Set("Accept", "*/*")
		if gs, gb, gh := acceptAnswer(h, gr); gs != want || strings.Contains(gb, "hidden error") || gh.Get("Cache-Control") != "no-store" {
			t.Fatalf("%s, document GET Accept */*: %d %q %v", path, gs, gb, gh)
		}
		for _, accept := range [][]string{nil, {"*/*"}, {"text/html"}} {
			s, b, hd := view(path, accept...)
			if s != ns || b != nb || hd.Get(pageHeader) == "" || hd.Get(viewHeader) != "" {
				t.Errorf("%s, view navigation Accept %q: %d %q %v\nnavigation in place: %d %q %v", path, accept, s, b, hd, ns, nb, nh)
			}
			if hd.Get("Cache-Control") != "no-store" || nh.Get("Cache-Control") != "private, no-cache" {
				t.Errorf("%s, Accept %q, Cache-Control: view navigation %q, navigation in place %q", path, accept, hd.Get("Cache-Control"), nh.Get("Cache-Control"))
			}
			hd, nh := hd.Clone(), nh.Clone()
			for _, name := range []string{"Cache-Control", "Vary", pageHeader} {
				hd.Del(name)
				nh.Del(name)
			}
			if !maps.EqualFunc(hd, nh, slices.Equal) {
				t.Errorf("%s, Accept %q, headers differ beyond Cache-Control, Vary and %s:\n%v\n%v", path, accept, pageHeader, hd, nh)
			}
		}
	}
	// Fail(404) answers as a path that names no page does.
	us, ub, _ := view("/hidden/nothing", "*/*")
	fs, fb, _ := view("/hidden/fail", "*/*")
	if us != fs || ub != fb {
		t.Errorf("a path that names no page: %d %q\nFail(404): %d %q", us, ub, fs, fb)
	}
}

// A bare page data request (the data header, no navigation header or no
// frame digest) to a page whose function ends in Fail(status) runs no page
// function (serveData): it answers the reads' items, status 200 with
// application/json, never the error page nor the status of the failure, under
// every Accept. Only a view navigation runs the page and so meets its
// failure.
func TestBareDataRequestToFailAnswersItems(t *testing.T) {
	h := failTree(t)
	for path := range failStatuses {
		for _, nav := range [][]string{nil, {navigateHeader, "1"}, {frameHeader, "frame"}} {
			for _, accept := range [][]string{nil, {"*/*"}, {"text/html"}} {
				r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(errReads))
				for _, a := range accept {
					r.Header.Add("Accept", a)
				}
				errHeaders(append([]string{"Content-Type", "application/json", "Sec-Fetch-Site", "same-origin", requestHeader, "1", dataHeader, "1"}, nav...)...)(r)
				s, b, hd := acceptAnswer(h, r)
				if s != http.StatusOK || hd.Get("Content-Type") != "application/json" || hd.Get("Cache-Control") != "no-store" || strings.Contains(b, "hidden error") {
					t.Errorf("%s, headers %v, Accept %q: %d %q %v", path, nav, accept, s, b, hd)
				}
			}
		}
	}
}
