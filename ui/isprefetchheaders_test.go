package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The headers of the runtime's requests are the names the browser sends
// (browser/navigateFetch.js navigateHeaders, which the development check of
// a view navigation, browser/navigateCheck.js, sends too as a GET): that GET
// is a navigation and a prefetch, no view navigation and no data request.
func TestIsPrefetchRuntimeHeaders(t *testing.T) {
	if navigateHeader != "X-Templstack-Navigate" || prefetchHeader != "X-Templstack-Prefetch" {
		t.Fatalf("header names %q, %q", navigateHeader, prefetchHeader)
	}
	r := httptest.NewRequest(http.MethodGet, "/posts/3", nil)
	r.Header.Set("X-Templstack-Navigate", "1")
	r.Header.Set("X-Templstack-Prefetch", "1")
	if !IsPrefetch(r) || !IsNavigation(r) || IsViewNavigation(r) || IsDataRequest(r) {
		t.Errorf("prefetch %t navigation %t view navigation %t data %t", IsPrefetch(r), IsNavigation(r), IsViewNavigation(r), IsDataRequest(r))
	}
}

// What IsPrefetch reads of Sec-Purpose: the text before the first ";",
// trimmed, equal to "prefetch" exactly. "prerender" alone, another case, a
// list in another order or with another separator, an empty value and a
// header that is not the first are not a prefetch; the method is a GET or a
// HEAD; the runtime's prefetch header needs the value 1, with its navigate
// header or without.
func TestIsPrefetchHeaderShapes(t *testing.T) {
	type h = map[string][]string
	for _, c := range []struct {
		name   string
		method string
		header h
		want   bool
	}{
		{"prefetch", "GET", h{"Sec-Purpose": {"prefetch"}}, true},
		{"prefetch and prerender", "GET", h{"Sec-Purpose": {"prefetch;prerender"}}, true},
		{"spaces around the purpose", "GET", h{"Sec-Purpose": {" prefetch ; prerender"}}, true},
		{"prerender alone", "GET", h{"Sec-Purpose": {"prerender"}}, false},
		{"prerender and prefetch", "GET", h{"Sec-Purpose": {"prerender;prefetch"}}, false},
		{"comma list", "GET", h{"Sec-Purpose": {"prefetch,prerender"}}, false},
		{"capitals", "GET", h{"Sec-Purpose": {"Prefetch"}}, false},
		{"upper case", "GET", h{"Sec-Purpose": {"PREFETCH"}}, false},
		{"empty", "GET", h{"Sec-Purpose": {""}}, false},
		{"empty before a parameter", "GET", h{"Sec-Purpose": {";prefetch"}}, false},
		{"prefix of the word", "GET", h{"Sec-Purpose": {"prefetched"}}, false},
		{"two headers, the first one", "GET", h{"Sec-Purpose": {"prefetch", "prerender"}}, true},
		{"two headers, the second one", "GET", h{"Sec-Purpose": {"prerender", "prefetch"}}, false},
		{"POST", "POST", h{"Sec-Purpose": {"prefetch"}}, false},
		{"POST with prerender", "POST", h{"Sec-Purpose": {"prefetch;prerender"}}, false},
		{"PUT with the runtime's headers", "PUT", h{navigateHeader: {"1"}, prefetchHeader: {"1"}}, false},
		{"HEAD prerender alone", "HEAD", h{"Sec-Purpose": {"prerender"}}, false},
		{"POST with the runtime's headers", "POST", h{navigateHeader: {"1"}, prefetchHeader: {"1"}}, false},
		{"runtime, prefetch value true", "GET", h{navigateHeader: {"1"}, prefetchHeader: {"true"}}, false},
		{"runtime, value with a space", "GET", h{navigateHeader: {"1"}, prefetchHeader: {"1 "}}, false},
		{"runtime, navigate value 0", "GET", h{navigateHeader: {"0"}, prefetchHeader: {"1"}}, true},
		{"runtime, prefetch beside the purpose of a preview", "GET", h{navigateHeader: {"1"}, prefetchHeader: {"1"}, "Sec-Purpose": {"preview"}}, true},
		{"runtime header, the purpose a prerender alone", "GET", h{prefetchHeader: {"1"}, "Sec-Purpose": {"prerender"}}, true},
	} {
		r := httptest.NewRequest(c.method, "/posts/3", nil)
		for k, vs := range c.header {
			for _, v := range vs {
				r.Header.Add(k, v)
			}
		}
		if got := IsPrefetch(r); got != c.want {
			t.Errorf("%s: IsPrefetch %t, want %t", c.name, got, c.want)
		}
	}
}
