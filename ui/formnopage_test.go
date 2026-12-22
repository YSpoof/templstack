package ui

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// noPageChain is alikeChain with an error page, so that a page answer
// tells itself from the plain one.
var noPageChain = &link.Middleware{Package: alikeChain.Package, Own: alikeChain.Own, ErrorPages: errPages("hidden")}

// noPageTree serves, behind noPageChain, the page /hidden/x, a page
// /hidden/none whose function ends in NoPage, a page /hidden/fail whose
// function ends in Fail(404), each with its GET, its form POST (formPost)
// and its view navigation, and every other path below /hidden, which names
// no page.
func noPageTree(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	pages := noPageChain.ErrorPages
	mux := http.NewServeMux()
	for path, c := range map[string]templ.Component{"/hidden/x": text("<p>page</p>"), "/hidden/none": noPage, "/hidden/fail": Fail(http.StatusNotFound)} {
		page := behind(noPageChain, servePage(func(*http.Request) templ.Component { return c }, pages))
		mux.Handle("GET "+path, page)
		mux.Handle("POST "+path, formPost(page))
	}
	mux.Handle("/hidden/", behind(noPageChain, routeNotFound(pages)))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// Security: a placed form's POST, as a document and in place, to a path
// that names no page, to a page its guard refuses with ErrorPage(404), to a
// page whose function ends in NoPage and to one that ends in Fail(404),
// gets one answer: the plain no-store 404, never the error page; status,
// body and every header but Date alike. The runtime reports a failed
// submission with status 404 (browser/form.js answerOf) whatever the body.
func TestFormPostToNoPageAnswersAsUnknown(t *testing.T) {
	h := noPageTree(t)
	for _, runtime := range []bool{false, true} {
		pairs := []string{}
		if runtime {
			pairs = []string{requestHeader, "1"}
		}
		send := alikeSend(h, http.MethodPost, "application/x-www-form-urlencoded", "A=1", pairs...)
		status, body, header := alikeAnswer(send("/hidden/nothing?_form=uiAlikeTest.form", ""))
		if status != http.StatusNotFound || body != "404 page not found\n" || header.Get("Cache-Control") != "no-store" {
			t.Errorf("runtime %v, a path that names no page: %d %q %v", runtime, status, body, header)
		}
		for what, target := range map[string][2]string{
			"a page its guard refuses":   {"/hidden/x?_form=uiAlikeTest.form", "page"},
			"a page that ends in NoPage": {"/hidden/none?_form=uiAlikeTest.form", ""},
			"a page that ends in Fail":   {"/hidden/fail?_form=uiAlikeTest.form", ""},
		} {
			s, b, hd := alikeAnswer(send(target[0], target[1]))
			if s != status || b != body || !maps.EqualFunc(hd, header, slices.Equal) {
				t.Errorf("runtime %v, %s: %d %q %v\na path that names no page: %d %q %v", runtime, what, s, b, hd, status, body, header)
			}
		}
	}
}

// A view navigation, with Accept */* or none, to a path that names no
// page, a page its guard refuses with ErrorPage(404) and a page that ends
// in NoPage gets the error page in place, alike.
func TestViewNavigationToNoPageAnswersAlike(t *testing.T) {
	h := noPageTree(t)
	for _, accept := range [][]string{nil, {"*/*"}} {
		send := func(target, refuse string) (int, string, http.Header) {
			r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(errReads))
			for _, a := range accept {
				r.Header.Add("Accept", a)
			}
			errHeaders("Content-Type", "application/json", "Sec-Fetch-Site", "same-origin", requestHeader, "1", dataHeader, "1", navigateHeader, "1", frameHeader, "frame")(r)
			if refuse != "" {
				r.Header.Set("X-Refuse", refuse)
			}
			return acceptAnswer(h, r)
		}
		status, body, header := send("/hidden/nothing", "")
		if status != http.StatusNotFound || !strings.Contains(body, "hidden error 404") {
			t.Errorf("Accept %q, a path that names no page: %d %q %v", accept, status, body, header)
		}
		for what, target := range map[string][2]string{
			"a page its guard refuses":   {"/hidden/x", "page"},
			"a page that ends in NoPage": {"/hidden/none", ""},
		} {
			s, b, hd := send(target[0], target[1])
			if s != status || b != body || !maps.EqualFunc(hd, header, slices.Equal) {
				t.Errorf("Accept %q, %s: %d %q %v\na path that names no page: %d %q %v", accept, what, s, b, hd, status, body, header)
			}
		}
	}
}

// A render that ends past its deadline answers 503 with Vary: Accept, as
// a path that names no page does then.
func TestContextDoneVariesByAccept(t *testing.T) {
	h := noPageTree(t)
	for _, target := range []string{"/hidden/nothing", "/hidden/none"} {
		r := httptest.NewRequest(http.MethodGet, target, nil)
		ctx, cancel := context.WithDeadline(r.Context(), time.Unix(1, 0))
		defer cancel()
		status, _, header := acceptAnswer(h, r.WithContext(ctx))
		if status != http.StatusServiceUnavailable || !slices.Equal(header.Values("Vary"), []string{"Accept"}) {
			t.Errorf("%s, context done: %d %v", target, status, header)
		}
	}
}

// A Vary that already names Accept, in any case or among other names, is
// kept as it is.
func TestVaryAcceptNamedOnce(t *testing.T) {
	for _, vary := range [][]string{{"Accept, Cookie"}, {"accept"}, {"Cookie", " ACCEPT "}} {
		h := http.Header{"Vary": slices.Clone(vary)}
		answersPage(h, httptest.NewRequest(http.MethodGet, "/", nil))
		if !slices.Equal(h.Values("Vary"), vary) {
			t.Errorf("Vary %q: %q", vary, h.Values("Vary"))
		}
	}
}

// acceptAnswer serves r with h and returns its status, body with the token
// of a render read TOKEN, and every header but Date.
func acceptAnswer(h http.Handler, r *http.Request) (int, string, http.Header) {
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	header := rw.Result().Header.Clone()
	header.Del("Date")
	return rw.Code, renderToken.ReplaceAllString(rw.Body.String(), "TOKEN"), header
}
