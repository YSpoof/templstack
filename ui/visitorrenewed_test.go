package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/a-h/templ"
)

// pageFetches are the page fetches of the runtime, as edits of a GET.
var pageFetches = map[string]func(r *http.Request){
	"navigation":           func(r *http.Request) { r.Header.Set(navigateHeader, "1") },
	"prefetch":             func(r *http.Request) { r.Header.Set(navigateHeader, "1"); r.Header.Set(prefetchHeader, "1") },
	"prefetch, one header": func(r *http.Request) { r.Header.Set(prefetchHeader, "1") },
	"check":                func(r *http.Request) { r.Header.Set(navigateHeader, "1"); r.Method = http.MethodHead },
	"view navigation": func(r *http.Request) {
		r.Method = http.MethodPost
		for _, name := range []string{requestHeader, navigateHeader, dataHeader} {
			r.Header.Set(name, "1")
		}
		r.Header.Set(frameHeader, "x")
		r.Header.Set(visitorHeader, wantTag("whatever it sends"))
	},
}

// acting returns a middleware that runs act and hands the request on.
func acting(act func(ctx context.Context)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { act(r.Context()); next.ServeHTTP(rw, r) })
	}
}

// fetchRenewed sends a page fetch, with the session of token ("" for none),
// to page behind middleware.
func fetchRenewed(page http.Handler, token string, edit func(r *http.Request), middleware ...func(http.Handler) http.Handler) *httptest.ResponseRecorder {
	h := page
	for _, m := range slices.Backward(middleware) {
		h = m(h)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if token != "" {
		withSession(token)(r)
	}
	edit(r)
	return serveRecorded(r, h.ServeHTTP)
}

// answers is a handler that answers status itself, as a shared cache may
// keep it.
func answers(status int) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Cache-Control", "public, max-age=60")
		rw.Header().Set("Surrogate-Control", "max-age=60")
		rw.WriteHeader(status)
	})
}

// wantRenewed checks both headers of a renewal, or that there is neither.
func wantRenewed(t *testing.T, what string, h http.Header, renewed bool) {
	t.Helper()
	if !renewed {
		wantNewTag(t, what, h, "")
		if got := h.Values("X-Templstack-Visitor-From"); got != nil {
			t.Errorf("%s: X-Templstack-Visitor-From %q", what, got)
		}
		return
	}
	wantNewTag(t, what, h, "session")
	if got, want := h.Values("X-Templstack-Visitor-From"), wantTag(sessionID(false, plantedToken)); len(got) != 1 || got[0] != want {
		t.Errorf("%s: X-Templstack-Visitor-From %q, want %s", what, got, want)
	}
	if got := h.Values("Cache-Control"); len(got) != 1 || got[0] != "no-store" || h["Cdn-Cache-Control"] != nil || h["surrogate-control"] != nil {
		t.Errorf("%s: %v, want it kept nowhere", what, h)
	}
}

// A session renewed while the runtime fetches a page is told with the tag
// of the one the request carried, so that the page on screen can adopt it
// when that is its own, in an answer no cache keeps: a page, a redirect, which
// is not followed for a page fetched ahead, or a refusal.
func TestVisitorRenewedByAPageFetch(t *testing.T) {
	setDev(t, false)
	public := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Cache-Control", "public, max-age=60")
			rw.Header().Set("CDN-Cache-Control", "max-age=60")
			rw.Header()["surrogate-control"] = []string{"max-age=60"}
			next.ServeHTTP(rw, r)
		})
	}
	renewing := Page(func(r *http.Request) templ.Component { RenewSession(r.Context(), time.Hour); return text("<p>x</p>") })
	for name, edit := range pageFetches {
		if name != "view navigation" { // no page of a tree here
			wantRenewed(t, name, fetchRenewed(visitorPage, plantedToken, edit, renews).Result().Header, true)
			wantRenewed(t, name+", a page shared caches may keep", fetchRenewed(visitorPage, plantedToken, edit, public, renews).Result().Header, true)
			wantRenewed(t, name+", by the page", fetchRenewed(renewing, plantedToken, edit).Result().Header, true)
		}
		wantRenewed(t, name+", a 200 of its own", fetchRenewed(answers(200), plantedToken, edit, renews).Result().Header, true)
		for what, h := range map[string]http.Handler{
			"a 204": answers(204), "a 404": answers(404), "a page's 404": Page(func(*http.Request) templ.Component { return Fail(404) }),
			"a page's redirect":  Page(func(*http.Request) templ.Component { return Redirect("/login") }),
			"a middleware's 303": http.HandlerFunc(answer303), "a guard's 401": http.HandlerFunc(answer401),
		} {
			wantRenewed(t, name+", "+what, fetchRenewed(h, plantedToken, edit, renews).Result().Header, true)
		}
	}
}

// Any other page fetch, and a document load, tells nothing.
func TestVisitorNotRenewedByAPageFetch(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	end := acting(EndSession)
	for name, c := range map[string]struct {
		token string
		page  http.Handler
		chain []func(http.Handler) http.Handler
	}{
		"no renewal":                 {plantedToken, visitorPage, nil},
		"sign-in":                    {"", visitorPage, []func(http.Handler) http.Handler{renews}},
		"a cookie that is no token":  {"short", visitorPage, []func(http.Handler) http.Handler{renews}},
		"sign-out":                   {plantedToken, visitorPage, []func(http.Handler) http.Handler{end}},
		"another started":            {plantedToken, visitorPage, []func(http.Handler) http.Handler{swaps}},
		"renewed, another started":   {plantedToken, visitorPage, []func(http.Handler) http.Handler{renews, swaps}},
		"another started, renewed":   {plantedToken, visitorPage, []func(http.Handler) http.Handler{swaps, renews}},
		"renewed, then signed out":   {plantedToken, visitorPage, []func(http.Handler) http.Handler{renews, end}},
		"a sign-in that redirects":   {"", http.HandlerFunc(answer303), []func(http.Handler) http.Handler{renews}},
		"a 500":                      {plantedToken, answers(500), []func(http.Handler) http.Handler{renews}},
		"two names, no session":      {"", visitorPage, []func(http.Handler) http.Handler{naming("u1"), naming("u2")}},
		"two names beside a session": {plantedToken, visitorPage, []func(http.Handler) http.Handler{naming("u1"), naming("u2")}},
	} {
		for kind, edit := range pageFetches {
			wantRenewed(t, name+", "+kind, fetchRenewed(c.page, c.token, edit, c.chain...).Result().Header, false)
		}
	}
	for name, edit := range map[string]func(r *http.Request){
		"document load":          func(*http.Request) {},
		"the browser's prefetch": func(r *http.Request) { r.Header.Set("Sec-Purpose", "prefetch") },
	} {
		wantRenewed(t, name, fetchRenewed(visitorPage, plantedToken, edit, renews).Result().Header, false)
	}
	// The answer to a part of the page names no other tag: the request did.
	rw := postRuntime(Assets(), callPath+"uiVisitorTold.proc", `["renew"]`, arriving(plantedToken, wantTag(sessionID(false, plantedToken))))
	if got := rw.Result().Header.Values("X-Templstack-Visitor-From"); got != nil || rw.Header().Get(visitorHeader) == "" {
		t.Errorf("a call: X-Templstack-Visitor-From %q, tag %q", got, rw.Header().Get(visitorHeader))
	}
}
