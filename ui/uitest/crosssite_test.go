package uitest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/refresh"
	"github.com/yspoof/templstack/ui/uitest/internal/refresh/guarded"
)

// crossSend answers the request with method to target of the tree refresh,
// with the cookie refresh, user too when signed, Sec-Fetch-Site:
// same-origin, then the headers of pairs (an empty value deletes the
// header, presentEmpty sends it with an empty value), and reports whether
// the root's middleware and an endpoint ran.
func crossSend(method, target string, signed bool, pairs ...string) (rw *httptest.ResponseRecorder, chain, endpoint bool) {
	r := httptest.NewRequest(method, target, strings.NewReader("Text=a"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(&http.Cookie{Name: "refresh", Value: "token"})
	if signed {
		r.AddCookie(&http.Cookie{Name: "user", Value: "ann"})
	}
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	setPairs(r, pairs)
	runs, ran := refresh.Runs.Load(), refresh.Ran.Load()+guarded.Ran.Load()
	rw = httptest.NewRecorder()
	refresh.Handler().ServeHTTP(rw, r)
	return rw, refresh.Runs.Load() != runs, refresh.Ran.Load()+guarded.Ran.Load() != ran
}

// presentEmpty marks a header of crossSend's pairs sent with an empty
// value, where "" deletes it.
const presentEmpty = "\x00present and empty"

// setPairs sets the headers of pairs on r: an empty value deletes the
// header, presentEmpty sends it with an empty value.
func setPairs(r *http.Request, pairs []string) {
	for i := 0; i < len(pairs); i += 2 {
		r.Header.Del(pairs[i])
		switch pairs[i+1] {
		case "":
		case presentEmpty:
			r.Header[http.CanonicalHeaderKey(pairs[i])] = []string{""}
		default:
			r.Header.Set(pairs[i], pairs[i+1])
		}
	}
}

// crossFrom are the ways a browser's request says it comes from another
// site or origin.
var crossFrom = [][]string{
	{"Sec-Fetch-Site", "cross-site"},
	{"Sec-Fetch-Site", "same-site"},
	{"Sec-Fetch-Site", "", "Origin", "https://evil.example"},
}

// Security: a browser's request with an unsafe method from another site or
// origin reaches no application code of a route tree: a page, a path that
// names no page, an endpoint, a form post, under a guard or not, signed in
// or not, all answer the same 403 before any middleware, so the root's
// middleware, which refreshes a session token, never runs and sets no
// cookie. A form post gets the form's own refusal, before any middleware
// too.
func TestCrossSiteReachesNoChain(t *testing.T) {
	targets := []string{"/submit", "/", "/nothing", "/guarded/export", "/guarded", "/guarded/nothing", "/guarded/", "/submit/", "/hook/x"}
	for _, from := range crossFrom {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
			for _, signed := range []bool{false, true} {
				var first string
				for _, target := range append(targets, "/hook", "/guarded/hook") {
					if method == http.MethodPost && strings.HasSuffix(target, "hook") {
						continue // open: TestOpenEndpointTakesOtherSites
					}
					rw, chain, endpoint := crossSend(method, target, signed, from...)
					got := rw.Body.String()
					if rw.Code != http.StatusForbidden || chain || endpoint || rw.Header().Get("Set-Cookie") != "" {
						t.Errorf("%v %s %s, signed %t: %d %v %q, the chain ran %t, an endpoint %t", from, method, target, signed, rw.Code, rw.Header(), got, chain, endpoint)
					}
					if first == "" {
						first = got
					} else if got != first {
						t.Errorf("%v %s %s, signed %t: %q, another address %q", from, method, target, signed, got, first)
					}
				}
				for _, target := range []string{"/?_form=refresh.note", "/nothing?_form=refresh.note", "/guarded?_form=refresh.note", "/guarded/export?_form=refresh.note", "/hook?_form=refresh.note"} {
					if method != http.MethodPost {
						break
					}
					if rw, chain, endpoint := crossSend(method, target, signed, from...); rw.Code != http.StatusForbidden || chain || endpoint || rw.Header().Get("Set-Cookie") != "" {
						t.Errorf("%v form post %s, signed %t: %d %v %q, the chain ran %t, an endpoint %t", from, target, signed, rw.Code, rw.Header(), rw.Body, chain, endpoint)
					}
				}
			}
		}
	}
}

// A same-origin request reaches every middleware and what it serves: an
// endpoint, a page's 405 for a method it does not take, a path that names
// no page, a form post; a request without Sec-Fetch-Site and Origin, as
// from a program other than a browser, too; a safe method from another
// site too.
func TestSameOriginReachesTheChain(t *testing.T) {
	for _, c := range []struct {
		method, target string
		signed         bool
		pairs          []string
		status         int
		endpoint       bool
	}{
		{http.MethodPost, "/submit", false, nil, http.StatusOK, true},
		{http.MethodPost, "/submit", false, []string{"Sec-Fetch-Site", ""}, http.StatusOK, true},
		{http.MethodPost, "/submit", false, []string{"Sec-Fetch-Site", "", "Origin", "http://example.com"}, http.StatusOK, true},
		{http.MethodPost, "/guarded/export", true, nil, http.StatusOK, true},
		{http.MethodPost, "/guarded/export", false, nil, http.StatusNotFound, false},
		{http.MethodPost, "/", false, nil, http.StatusMethodNotAllowed, false},
		{http.MethodPut, "/", false, nil, http.StatusMethodNotAllowed, false},
		{http.MethodPut, "/guarded", true, nil, http.StatusMethodNotAllowed, false},
		{http.MethodDelete, "/guarded", false, nil, http.StatusNotFound, false},
		{http.MethodPost, "/nothing", false, nil, http.StatusNotFound, false},
		{http.MethodPost, "/?_form=refresh.note", false, nil, http.StatusSeeOther, false},
		{http.MethodPost, "/guarded/nothing", true, nil, http.StatusNotFound, false},
		{http.MethodGet, "/", false, []string{"Sec-Fetch-Site", "cross-site"}, http.StatusOK, false},
		{http.MethodGet, "/guarded", true, []string{"Sec-Fetch-Site", "cross-site"}, http.StatusOK, false},
		{http.MethodOptions, "/submit", false, []string{"Sec-Fetch-Site", "cross-site"}, http.StatusMethodNotAllowed, false},
	} {
		rw, chain, endpoint := crossSend(c.method, c.target, c.signed, c.pairs...)
		if rw.Code != c.status || !chain || endpoint != c.endpoint || !strings.Contains(rw.Header().Get("Set-Cookie"), "refresh=renewed") {
			t.Errorf("%s %s %v, signed %t: %d %v %q, the chain ran %t, an endpoint %t", c.method, c.target, c.pairs, c.signed, rw.Code, rw.Header(), rw.Body, chain, endpoint)
		}
	}
}

// An endpoint marked open takes another site's POST through its chain, as
// a same-origin one: the guard above it answers first. A method it does
// not take is refused before the chain as anywhere else.
func TestOpenEndpointTakesOtherSites(t *testing.T) {
	for _, from := range crossFrom {
		for _, c := range []struct {
			target string
			signed bool
			status int
		}{
			{"/hook", false, http.StatusOK},
			{"/guarded/hook", true, http.StatusOK},
			{"/guarded/hook", false, http.StatusNotFound},
		} {
			rw, chain, endpoint := crossSend(http.MethodPost, c.target, c.signed, from...)
			if rw.Code != c.status || !chain || endpoint != (c.status == http.StatusOK) {
				t.Errorf("%v POST %s, signed %t: %d %q, the chain ran %t, the endpoint %t", from, c.target, c.signed, rw.Code, rw.Body, chain, endpoint)
			}
		}
	}
}

// An origin ui.TrustOrigin admits reaches application code only at an
// endpoint, which admits it, protected or open: a page, a path that names
// no page, a method an endpoint does not take, a form post and a procedure
// call refuse a request its browser marks cross-site before any chain, as
// for any other site, so a guarded page and a path that names none answer
// it alike. Without Sec-Fetch-Site, its Origin passes everywhere, as behind
// a proxy that rewrites Host.
func TestTrustedOriginReachesOnlyEndpoints(t *testing.T) {
	const origin = "https://partner.trusted.example"
	if err := ui.TrustOrigin(origin); err != nil {
		t.Fatal(err)
	}
	marked := []string{"Sec-Fetch-Site", "cross-site", "Origin", origin}
	for _, c := range []struct {
		method, target string
		pairs          []string
		status         int
		chain          bool
	}{
		{http.MethodPost, "/submit", marked, http.StatusOK, true},
		{http.MethodPost, "/guarded/export", marked, http.StatusOK, true},
		{http.MethodPost, "/hook", marked, http.StatusOK, true},
		{http.MethodPost, "/guarded/hook", marked, http.StatusOK, true},
		{http.MethodPost, "/", marked, http.StatusForbidden, false},
		{http.MethodPost, "/nothing", marked, http.StatusForbidden, false},
		{http.MethodPost, "/guarded", marked, http.StatusForbidden, false},
		{http.MethodPut, "/submit", marked, http.StatusForbidden, false},
		{http.MethodPost, "/?_form=refresh.note", marked, http.StatusForbidden, false},
		{http.MethodPost, "/submit", []string{"Sec-Fetch-Site", "", "Origin", origin}, http.StatusOK, true},
		{http.MethodPost, "/", []string{"Sec-Fetch-Site", "", "Origin", origin}, http.StatusMethodNotAllowed, true},
		{http.MethodPost, "/nothing", []string{"Sec-Fetch-Site", "", "Origin", origin}, http.StatusNotFound, true},
		{http.MethodPost, "/?_form=refresh.note", []string{"Sec-Fetch-Site", "", "Origin", origin}, http.StatusSeeOther, true},
	} {
		rw, chain, _ := crossSend(c.method, c.target, true, c.pairs...)
		if rw.Code != c.status || chain != c.chain {
			t.Errorf("%v %s %s: %d %q, the chain ran %t", c.pairs, c.method, c.target, rw.Code, rw.Body, chain)
		}
	}
	page, _, _ := crossSend(http.MethodPost, "/guarded", false, marked...)
	nothing, _, _ := crossSend(http.MethodPost, "/guarded/nothing", false, marked...)
	if page.Code != nothing.Code || page.Body.String() != nothing.Body.String() {
		t.Errorf("a guarded page %d %q, no page %d %q", page.Code, page.Body, nothing.Code, nothing.Body)
	}
	call := httptest.NewRequest(http.MethodPost, "/_templstack/call/nothing.here", strings.NewReader("[]"))
	call.Header.Set("Content-Type", "application/json")
	call.Header.Set("X-Templstack-Request", "1")
	call.Header.Set("Sec-Fetch-Site", "cross-site")
	call.Header.Set("Origin", origin)
	rw := httptest.NewRecorder()
	refresh.Handler().ServeHTTP(rw, call)
	if rw.Code != http.StatusForbidden {
		t.Errorf("a procedure call: %d %q", rw.Code, rw.Body)
	}
}

// An endpoint's answer to a request the framework screened before the
// chain (a form post, a page data request) carries exactly the
// Cache-Control the chain and the endpoint set, whatever its value: none
// when neither set one.
func TestEndpointKeepsTheCacheItsChainSets(t *testing.T) {
	withPageData(t)
	for _, c := range []struct {
		pairs []string
		want  string
	}{
		{nil, ""},
		{[]string{"X-Middleware-Cache", "no-store"}, "no-store"},
		{[]string{"X-Middleware-Cache", "private, max-age=60"}, "private, max-age=60"},
		{[]string{"X-Endpoint-Cache", "max-age=30"}, "max-age=30"},
	} {
		form, _, endpoint := crossSend(http.MethodPost, "/submit?_form=refresh.note", false, c.pairs...)
		data, _, _ := crossSend(http.MethodPost, "/submit", false, append([]string{"X-Templstack-Data", "1", "X-Templstack-Request", "1", "Content-Type", "application/json"}, c.pairs...)...)
		for name, rw := range map[string]*httptest.ResponseRecorder{"form post": form, "page data request": data} {
			if rw.Code != http.StatusOK || rw.Header().Get("Cache-Control") != c.want || !endpoint {
				t.Errorf("%s %v: %d %v %q", name, c.pairs, rw.Code, rw.Header(), rw.Body)
			}
		}
	}
}
