package ui

import (
	"cmp"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

var (
	_ = NewProc0("uiCacheTest.fails", func(cx *Cx) string { cx.Fail(http.StatusConflict); return "" })
	_ = NewShard0("uiCacheTest.fails", func() templ.Component { return Fail(http.StatusConflict) })
	_ = NewForm("uiCacheTest.fails", func(cx *Cx, in struct{ Case string }) error { cx.Fail(http.StatusConflict); return nil })
	_ = NewStream0("uiCacheTest.streamFails", func(cx *Cx, send func(int) error) error { cx.Fail(http.StatusConflict); return nil })
)

// publicCache is what publicChain sets as Cache-Control and as cdnField.
const (
	publicCache = "public, max-age=60"
	cdnField    = "CDN-Cache-Control"
)

// cacheKeptKey is the key of the kept function of publicChain.
type cacheKeptKey struct{}

// publicCookies are the ways publicChain gives the answer a cookie, and
// whether an answer with a 5xx status carries it.
var publicCookies = []struct {
	name string
	on5  bool
	set  func(rw http.ResponseWriter, r *http.Request)
}{
	{"no cookie", false, nil},
	{"ui.SetCookie", false, func(_ http.ResponseWriter, r *http.Request) { SetCookie(r.Context(), "mark", "1", time.Hour) }},
	{"kept ui.SetCookie", true, func(_ http.ResponseWriter, r *http.Request) {
		OncePerRequest(r.Context(), cacheKeptKey{}, func() bool { SetCookie(r.Context(), "mark", "1", time.Hour); return true })
	}},
	{"http.SetCookie", true, func(rw http.ResponseWriter, _ *http.Request) {
		http.SetCookie(rw, &http.Cookie{Name: "mark", Value: "1"})
	}},
	{"session's deletion", true, func(_ http.ResponseWriter, r *http.Request) { EndSession(r.Context()) }},
}

// publicChain returns a middleware that lets shared caches keep every
// answer and sets a cookie with set, nil for none.
func publicChain(set func(rw http.ResponseWriter, r *http.Request)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Cache-Control", publicCache)
			rw.Header().Set(cdnField, publicCache)
			rw.Header().Set("Expires", "Thu, 01 Jan 2099 00:00:00 GMT")
			if set != nil {
				set(rw, r)
			}
			next.ServeHTTP(rw, r)
		})
	}
}

// wantCache checks an answer behind publicChain: its status, whether it
// carries a cookie, its Cache-Control, the chain's Expires, and cdnField,
// which only an answer that keeps the chain's Cache-Control has.
func wantCache(t *testing.T, what string, rw *httptest.ResponseRecorder, status int, cookie bool, cache string) {
	t.Helper()
	h := rw.Header()
	if got := h.Values("Cache-Control"); rw.Code != status || (len(h.Values("Set-Cookie")) > 0) != cookie || len(got) != 1 || got[0] != cache || (h.Get(cdnField) != "") != (cache == publicCache) || !strings.HasSuffix(h.Get("Expires"), "2099 00:00:00 GMT") {
		t.Errorf("%s: %d %v, want %d, a cookie %t, Cache-Control %q", what, rw.Code, h, status, cookie, cache)
	}
}

// served serves h over a server of net/http, as a generated route handler
// does.
func served(t *testing.T, h http.Handler) http.Handler {
	return overNetwork(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(install(rw, r))
	}))
}

// An answer the framework writes for a failure, its plain body or an error
// page, is never stored, whatever Cache-Control the chain set, with a cookie
// or none.
func TestFailureNeverStored(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	shown := pages(text("<h1>oops</h1>"))
	for _, cookie := range publicCookies {
		public := publicChain(cookie.set)
		guard := func(http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { ErrorPage(rw, r, http.StatusForbidden) })
		}
		refused := &link.Middleware{Package: "test page", Own: []func(http.Handler) http.Handler{public, guard}, ErrorPages: shown}
		for _, c := range []struct {
			name   string
			h      http.Handler
			status int
		}{
			{"500, error page", behind(pageChain(public), route(failing("error"), shown)), 500},
			{"500, no error page", behind(pageChain(public), route(failing("error"), nil)), 500},
			{"Fail(403), error page", behind(pageChain(public), route(pageFn(Fail(403)), shown)), 403},
			{"Fail(403), no error page", behind(pageChain(public), route(pageFn(Fail(403)), nil)), 403},
			{"not found, error page", behind(pageChain(public), routeNotFound(shown)), 404},
			{"not found, no error page", behind(pageChain(public), routeNotFound(nil)), 404},
			{"ErrorPage(403) of a guard", behind(refused, route(pageFn(text("page")), shown)), 403},
		} {
			server := served(t, c.h)
			for _, accept := range []string{"text/html", "application/json"} {
				rw := getPage(server, "/x", func(r *http.Request) { r.Header.Set("Accept", accept) })
				sent := cookie.set != nil && (c.status < 500 || cookie.on5)
				wantCache(t, cookie.name+", "+c.name+", "+accept, rw, c.status, sent, "no-store")
			}
		}
	}
}

// The plain answer of a status a function chose follows the same rule at
// every endpoint.
func TestEndpointFailureNeverStored(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	for _, cookie := range publicCookies {
		public := publicChain(cookie.set)
		withItemChain(t, procEndpoint.key, "uiCacheTest.fails", public)
		withItemChain(t, shardEndpoint.key, "uiCacheTest.fails", public)
		withItemChain(t, streamEndpoint.key, "uiCacheTest.streamFails", public)
		for path, body := range map[string]string{
			callPath + "uiCacheTest.fails":         `[]`,
			shardPath + "uiCacheTest.fails":        failureShardBody,
			streamPath + "uiCacheTest.streamFails": `[]`,
		} {
			rw := postRuntime(overNetwork(t, Assets()), path, body, nil)
			wantCache(t, cookie.name+", "+path, rw, http.StatusConflict, cookie.set != nil, "no-store")
		}
		rw := submit(served(t, formPost(behind(pageChain(public), editPage(false)))), "/items?_form=uiCacheTest.fails", "Case=x", true, nil)
		wantCache(t, cookie.name+", form", rw, http.StatusConflict, cookie.set != nil, "no-store")
	}
}

// A page and what a middleware answers itself, a refusal or a success in
// place of the framework's failure, keep the chain's Cache-Control, a cookie
// beside it or not; ui.NotFound's page is a failure, never stored.
func TestOwnAnswerKeepsItsCache(t *testing.T) {
	setDev(t, false)
	refuses := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) { http.Error(rw, "no", http.StatusForbidden) })
	}
	replaces := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(httptest.NewRecorder(), r)
			_, _ = rw.Write([]byte("teapots are out"))
		})
	}
	for _, cookie := range publicCookies[:4] {
		public := publicChain(cookie.set)
		chain := func(own func(http.Handler) http.Handler) *link.Middleware {
			return &link.Middleware{Package: "test page", Own: []func(http.Handler) http.Handler{public, own}}
		}
		for _, c := range []struct {
			name   string
			h      http.Handler
			status int
			cache  string
		}{
			{"page", behind(pageChain(public), route(pageFn(text("page")), nil)), 200, publicCache},
			{"ui.NotFound", behind(pageChain(public), route(pageFn(NotFound(text("none"))), nil)), 404, "no-store"},
			{"a middleware's refusal", behind(chain(refuses), route(pageFn(text("page")), nil)), 403, publicCache},
			{"a middleware's answer in place of a failure", behind(chain(replaces), route(pageFn(Fail(403)), nil)), 200, publicCache},
		} {
			wantCache(t, cookie.name+", "+c.name, getPage(served(t, c.h), "/x", nil), c.status, cookie.set != nil, c.cache)
		}
	}
}

// ErrorPage for a request the framework does not serve, in a middleware
// around Handler(), writes past the framework's writer: the same rule.
func TestUnservedErrorPageNeverStored(t *testing.T) {
	captureCallLog(t)
	refuse := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { ErrorPage(rw, r, http.StatusForbidden) })
	wantCache(t, "a cookie", getPage(overNetwork(t, publicChain(publicCookies[3].set)(refuse)), "/x", nil), 403, true, "no-store")
	wantCache(t, "none", getPage(overNetwork(t, publicChain(nil)(refuse)), "/x", nil), 403, false, "no-store")
}

// The one no-store takes the place of every Cache-Control line the chain
// set, one with a no-store among them too, and the cache fields a CDN obeys
// in its place go, whatever the case of their names; Expires and Vary stay.
func TestFailureForEveryCache(t *testing.T) {
	setDev(t, false)
	cdn := []string{cdnField, "Cloudflare-CDN-Cache-Control", "Surrogate-Control", "Edge-Control"}
	for _, set := range [][]string{
		nil,
		{publicCache},
		{"private, max-age=60"},
		{"Private, No-Store"},
		{"public", "No-Store"},
		{"must-understand, no-store, max-age=60"},
	} {
		h := behind(pageChain(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				for _, line := range set {
					rw.Header().Add("Cache-Control", line)
				}
				for _, name := range cdn {
					rw.Header().Set(name, publicCache)
				}
				rw.Header()["cdn-cache-control"] = []string{publicCache}
				rw.Header().Set("Expires", "Thu, 01 Jan 2099 00:00:00 GMT")
				next.ServeHTTP(rw, r)
			})
		}), routeNotFound(pages(text("<h1>gone</h1>"))))
		header := getPage(served(t, h), "/x", nil).Header()
		if got := header.Values("Cache-Control"); !slices.Equal(got, []string{"no-store"}) || header.Get("Expires") == "" || !varies(header, "Accept") {
			t.Errorf("the chain's %q: %v, want Cache-Control no-store", set, header)
		}
		for _, name := range cdn {
			if got := header.Values(name); got != nil {
				t.Errorf("the chain's %q: %s %q", set, name, got)
			}
		}
	}
}

// lateCache writes what it wraps under status, its own when 0, and sets the
// Cache-Control of a shared cache as the header leaves.
type lateCache struct {
	http.ResponseWriter
	status int
}

func (w lateCache) WriteHeader(status int) {
	w.Header().Set("Cache-Control", publicCache)
	w.ResponseWriter.WriteHeader(cmp.Or(w.status, status))
}

// The rule holds when the header leaves: a middleware's writer that sets a
// Cache-Control only then, one that holds a header of its own and copies it
// over the chain's (http.TimeoutHandler), and one that changes the status
// undo nothing. A middleware's own failure in place of the framework's gets
// the rule too.
func TestFailureNeverStoredAsTheHeaderLeaves(t *testing.T) {
	setDev(t, false)
	late := func(status int) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { next.ServeHTTP(lateCache{rw, status}, r) })
		}
	}
	replaces := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(httptest.NewRecorder(), r)
			http.Error(rw, "the application's own", http.StatusForbidden)
		})
	}
	for _, c := range []struct {
		name   string
		own    func(http.Handler) http.Handler
		status int
		cache  string
	}{
		{"set late", late(0), 403, "no-store"},
		{"another failure status", late(http.StatusGone), 410, "no-store"},
		{"a success status", late(http.StatusOK), 200, publicCache},
		{"http.TimeoutHandler", func(next http.Handler) http.Handler { return http.TimeoutHandler(next, time.Minute, "") }, 403, "no-store"},
		{"replaced", replaces, 403, "no-store"},
	} {
		m := &link.Middleware{Package: "test page", Own: []func(http.Handler) http.Handler{publicChain(nil), c.own}}
		wantCache(t, c.name, getPage(served(t, behind(m, route(pageFn(Fail(403)), nil))), "/x", nil), c.status, false, c.cache)
	}
}

// A header rule on a failing path adds its header and changes nothing of
// the rule: it can set no cache field (ruleHeader).
func TestFailureBehindAPathRuleNeverStored(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	h := Rules(served(t, behind(pageChain(publicChain(nil)), route(failing("error"), nil))),
		Rule{Path: "/x", Header: http.Header{"X-Robots-Tag": {"noindex"}}})
	rw := getPage(h, "/x", nil)
	wantCache(t, "a failing path", rw, 500, false, "no-store")
	if rw.Header().Get("X-Robots-Tag") != "noindex" {
		t.Errorf("the rule's header is gone: %v", rw.Header())
	}
}

// What the framework refuses before any chain is never stored either,
// whatever a handler around the program's set.
func TestRefusalBeforeTheChainNeverStored(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	assets := publicChain(nil)(Assets())
	none := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("served") })
	header := func(name, value string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set(name, value) }
	}
	for _, path := range []string{callPath, shardPath, resourcePath, streamPath} {
		path += "uiCacheTest.none"
		wantCache(t, path, postRuntime(assets, path, `[]`, nil), 404, false, "no-store")
		wantCache(t, path+", another site", postRuntime(assets, path, `[]`, header("Sec-Fetch-Site", "cross-site")), 403, false, "no-store")
		wantCache(t, path+", not the runtime", postRuntime(assets, path, `[]`, header(requestHeader, "0")), 403, false, "no-store")
		wantCache(t, path+", another build", postRuntime(assets, path, `[]`, header(pageHeader, "old")), 412, false, "no-store")
		wantCache(t, path+", no JSON", postRuntime(assets, path, `[]`, header("Content-Type", "text/plain")), 415, false, "no-store")
		wantCache(t, path+", GET", getPage(assets, path, nil), 405, false, "no-store")
	}
	wantCache(t, "no file", getPage(assets, AssetsPath+"none.js", nil), 404, false, "no-store")
	form := publicChain(nil)(formPost(editPage(false)))
	wantCache(t, "no form", submit(form, "/x?_form=uiCacheTest.none", "", true, nil), 404, false, "no-store")
	wantCache(t, "a form's body", submit(form, "/x?_form=uiCacheTest.fails", "", true, header("Content-Type", "text/plain")), 415, false, "no-store")
	wantCache(t, "Hosts", getPage(publicChain(nil)(Hosts(none, "other.example")), "/x", nil), 403, false, "no-store")
	rule := publicChain(nil)(Rules(none, Rule{Path: "/old/{rest...}", Redirect: "/new/{rest...}", Status: 308}))
	wantCache(t, "a redirect rule", getPage(rule, "/old/"+strings.Repeat("a", 4100), nil), 414, false, "no-store")
}
