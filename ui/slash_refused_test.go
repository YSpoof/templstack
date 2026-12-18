package ui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// redirectOf returns the answer of routeRedirect to a GET of /posts/ for
// to, as the runtime's navigation in place when navigate is set, else as a
// document load.
func redirectOf(to string, navigate bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "/posts/", nil)
	if navigate {
		r.Header.Set(navigateHeader, "1")
	}
	w := httptest.NewRecorder()
	routeRedirect(w, r, to, http.StatusPermanentRedirect)
	return w
}

// A destination the form rule refuses (a backslash in the query, more than
// MaxDestination bytes) is no redirect answer, which the runtime would
// refuse: the HTTP redirect, which its fetch sees as an opaque redirect
// and loads as a document.
func TestRouteRedirectOfARefusedFormIsAnHTTPRedirect(t *testing.T) {
	for _, to := range []string{`/posts?q=a\b`, "/posts?q=" + strings.Repeat("x", 5000)} {
		w := redirectOf(to, true)
		if w.Code != http.StatusPermanentRedirect || w.Header().Get("Location") == "" || w.Header().Get(redirectHeader) != "" {
			t.Errorf("to %.20q: status %d, Location %.20q, %s %.20q: want the HTTP redirect", to, w.Code, w.Header().Get("Location"), redirectHeader, w.Header().Get(redirectHeader))
		}
	}
}

// A destination of an accepted form is the redirect answer to a navigation
// in place, and the HTTP redirect to a document load, whatever its form.
func TestRouteRedirectOfAnAcceptedFormIsUnchanged(t *testing.T) {
	to := "/posts?q=a%5Cb"
	if w := redirectOf(to, true); w.Code != http.StatusNoContent || w.Header().Get(redirectHeader) != to || w.Header().Get("Location") != "" {
		t.Errorf("navigation: status %d, %s %q, Location %q: want the redirect answer", w.Code, redirectHeader, w.Header().Get(redirectHeader), w.Header().Get("Location"))
	}
	for _, to := range []string{to, `/posts?q=a\b`, "/posts?q=" + strings.Repeat("x", 5000)} {
		if w := redirectOf(to, false); w.Code != http.StatusPermanentRedirect || w.Header().Get("Location") == "" || w.Header().Get(redirectHeader) != "" {
			t.Errorf("document, to %.20q: status %d, Location %.20q: want the HTTP redirect", to, w.Code, w.Header().Get("Location"))
		}
	}
}

// No query the route handler builds a destination with names another
// host, in either answer: hostile queries stay queries of the same address.
// The paths are slashguard_hostile_test.go's, through the generated handler
// that builds them.
func TestRouteRedirectOfAHostileQueryStaysOnThisHost(t *testing.T) {
	for _, q := range []string{`q=a\b`, "q=" + strings.Repeat("x", 5000), "q=a%0D%0ALocation:%20//evil.example", "q=//evil.example", `q=\\evil.example`} {
		to := (&url.URL{Path: "/posts", RawQuery: q}).String()
		for _, navigate := range []bool{true, false} {
			w := redirectOf(to, navigate)
			dest := w.Header().Get("Location") + w.Header().Get(redirectHeader)
			if !strings.HasPrefix(dest, "/posts?") {
				t.Errorf("to %.40q, navigate %v: destination %.40q", to, navigate, dest)
			}
		}
	}
}
