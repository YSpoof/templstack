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

// alikeGuard is the middleware of a hidden directory: with X-Refuse: page
// it answers ErrorPage with 404, as docs/middleware.md recommends for "not
// found for this visitor"; with X-Refuse: plain, http.NotFound; with
// X-Refuse: 401, 401; otherwise it hands the request on.
func alikeGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("X-Refuse") {
		case "page":
			ErrorPage(rw, r, http.StatusNotFound)
		case "plain":
			http.NotFound(rw, r)
		case "401":
			http.Error(rw, "Unauthorized", http.StatusUnauthorized)
		default:
			next.ServeHTTP(rw, r)
		}
	})
}

// alikeChain is the chain of the hidden directory, as generated: its
// error pages are none, so a page's answer is the plain one.
var alikeChain = &link.Middleware{
	Package:    "example.com/alike/hidden",
	Own:        []func(http.Handler) http.Handler{alikeGuard},
	ErrorPages: func(*http.Request, int) []func() templ.Component { return nil },
}

// The declarations of the hidden directory, each failing with 404 by its
// own choice when the guard lets the request pass.
var (
	_ = NewProc0("uiAlikeTest.proc", func(cx *Cx) int { cx.Fail(http.StatusNotFound); return 0 })
	_ = NewShard0("uiAlikeTest.shard", func() templ.Component { return Fail(http.StatusNotFound) })
	_ = NewStream0("uiAlikeTest.stream", func(cx *Cx, _ func(int) error) error { cx.Fail(http.StatusNotFound); return nil })
	_ = NewForm("uiAlikeTest.form", func(cx *Cx, _ struct{ A string }) error { cx.Fail(http.StatusNotFound); return nil })
	_ = NewForm("uiAlikeTest.direct", saveDirect, Direct(DirectUpload{
		Begin:    func(cx *Cx, _ FileInfo) (Parts, error) { cx.Fail(http.StatusNotFound); return Parts{}, nil },
		Complete: directHooks.Complete,
		Abort:    directHooks.Abort,
	}))
)

// withGuard serves the item name of kind behind m for the rest of the test.
func withGuard(t *testing.T, kind, name string, m *link.Middleware) {
	t.Helper()
	guards.Lock()
	defer guards.Unlock()
	it := item{kind, name}
	old := guards.items[it]
	guards.items[it] = &origin{chain: m}
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		guards.items[it] = old
	})
}

// alikeTree serves a tree as its generated handler does: the page
// /hidden/x behind alikeChain, its POST behind formPost; a path below
// /hidden that names no page behind alikeChain, any other unguarded; no
// error page anywhere. Pages have a view (routeView).
func alikeTree(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	page := behind(alikeChain, servePage(func(*http.Request) templ.Component { return text("<p>page</p>") }, alikeChain.ErrorPages))
	missing := routeNotFound(alikeChain.ErrorPages)
	mux := http.NewServeMux()
	mux.Handle("GET /hidden/x", page)
	mux.Handle("POST /hidden/x", formPost(page))
	mux.Handle("/hidden/", behind(alikeChain, missing))
	mux.Handle("/", missing)
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// alikeSend returns a sender of a request of the runtime to h: method,
// target, body of type kind, with X-Refuse: refuse when not empty and the
// headers of pairs.
func alikeSend(h http.Handler, method, kind, body string, pairs ...string) func(target, refuse string) *httptest.ResponseRecorder {
	return func(target, refuse string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		if kind != "" {
			r.Header.Set("Content-Type", kind)
		}
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		errHeaders(pairs...)(r)
		if refuse != "" {
			r.Header.Set("X-Refuse", refuse)
		}
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		return rw
	}
}

// alikeAnswer is what a client sees of an answer: its status, body and
// every header.
func alikeAnswer(rw *httptest.ResponseRecorder) (int, string, http.Header) {
	h := rw.Result().Header.Clone()
	h.Del("Date")
	return rw.Code, rw.Body.String(), h
}

// Security: a refused name and a name nothing declares answer alike. For
// every kind of request the framework answers without a page, a name of a
// hidden directory refused by its guard, with ErrorPage(404) as
// docs/middleware.md recommends or with http.NotFound, and one whose own
// function fails with 404 get the status, body and every header of a name
// nothing declares, which is what http.NotFound writes, so the answer tells
// no name the directory declares. A page with no error page answers alike
// too, a refused path as one that names no page; there a guard's own
// http.NotFound lacks the page's Cache-Control, which the page sets once the
// chain ran: ErrorPage is the guard's answer.
func TestRefusedNameAnswersAsUnknown(t *testing.T) {
	captureCallLog(t)
	tree := alikeTree(t)
	assets := Assets()
	withGuard(t, procEndpoint.key, "uiAlikeTest.proc", alikeChain)
	withGuard(t, shardEndpoint.key, "uiAlikeTest.shard", alikeChain)
	withGuard(t, streamEndpoint.key, "uiAlikeTest.stream", alikeChain)
	withGuard(t, resourceEndpoint.key, "uiResourceTest.how", alikeChain)
	endpoint := func(body string) func(target, refuse string) *httptest.ResponseRecorder {
		return alikeSend(assets, http.MethodPost, "application/json", body, requestHeader, "1")
	}
	form := alikeSend(tree, http.MethodPost, "application/x-www-form-urlencoded", "A=1")
	runtimeForm := alikeSend(tree, http.MethodPost, "application/x-www-form-urlencoded", "A=1", requestHeader, "1")
	upload := alikeSend(tree, http.MethodPost, "application/json", `{"field":"Cover","name":"a.png","type":"image/png","size":3}`, requestHeader, "1")
	data := alikeSend(tree, http.MethodPost, "application/json", errReads, requestHeader, "1", dataHeader, "1")
	view := alikeSend(tree, http.MethodPost, "application/json", errReads, requestHeader, "1", dataHeader, "1", navigateHeader, "1", frameHeader, "frame")
	document := alikeSend(tree, http.MethodGet, "", "")
	navigation := alikeSend(tree, http.MethodGet, "", "", navigateHeader, "1")

	// One request of a kind: its sender, target and X-Refuse.
	type ask struct {
		send           func(target, refuse string) *httptest.ResponseRecorder
		target, refuse string
	}
	for _, c := range []struct {
		kind    string
		unknown ask
		same    map[string]ask
	}{
		{"resource", ask{endpoint(`[["a"]]`), resourcePath + "uiAlikeTest.nothing", ""}, map[string]ask{
			"ErrorPage":     {endpoint(`[["a"]]`), resourcePath + "uiResourceTest.how", "page"},
			"http.NotFound": {endpoint(`[["a"]]`), resourcePath + "uiResourceTest.how", "plain"},
		}},
		{"procedure", ask{endpoint(`[]`), callPath + "uiAlikeTest.nothing", ""}, map[string]ask{
			"ErrorPage":     {endpoint(`[]`), callPath + "uiAlikeTest.proc", "page"},
			"http.NotFound": {endpoint(`[]`), callPath + "uiAlikeTest.proc", "plain"},
			"cx.Fail":       {endpoint(`[]`), callPath + "uiAlikeTest.proc", ""},
		}},
		{"shard", ask{endpoint(emptyShardBody), shardPath + "uiAlikeTest.nothing", ""}, map[string]ask{
			"ErrorPage":     {endpoint(emptyShardBody), shardPath + "uiAlikeTest.shard", "page"},
			"http.NotFound": {endpoint(emptyShardBody), shardPath + "uiAlikeTest.shard", "plain"},
			"ui.Fail":       {endpoint(emptyShardBody), shardPath + "uiAlikeTest.shard", ""},
		}},
		{"stream", ask{endpoint(`[]`), streamPath + "uiAlikeTest.nothing", ""}, map[string]ask{
			"ErrorPage":     {endpoint(`[]`), streamPath + "uiAlikeTest.stream", "page"},
			"http.NotFound": {endpoint(`[]`), streamPath + "uiAlikeTest.stream", "plain"},
			"cx.Fail":       {endpoint(`[]`), streamPath + "uiAlikeTest.stream", ""},
		}},
		{"form post", ask{form, "/hidden/x?_form=uiAlikeTest.nothing", ""}, map[string]ask{
			"ErrorPage, no page": {form, "/hidden/nothing?_form=uiAlikeTest.form", "page"},
			"ErrorPage":          {form, "/hidden/x?_form=uiAlikeTest.form", "page"},
			"http.NotFound":      {form, "/hidden/x?_form=uiAlikeTest.form", "plain"},
			"cx.Fail":            {form, "/hidden/x?_form=uiAlikeTest.form", ""},
		}},
		{"form post of the runtime", ask{runtimeForm, "/hidden/x?_form=uiAlikeTest.nothing", ""}, map[string]ask{
			"ErrorPage":     {runtimeForm, "/hidden/x?_form=uiAlikeTest.form", "page"},
			"http.NotFound": {runtimeForm, "/hidden/x?_form=uiAlikeTest.form", "plain"},
			"cx.Fail":       {runtimeForm, "/hidden/x?_form=uiAlikeTest.form", ""},
		}},
		{"upload hook", ask{upload, "/hidden/x?_form=uiAlikeTest.nothing&_upload=begin", ""}, map[string]ask{
			"a form without Direct": {upload, "/hidden/x?_form=uiAlikeTest.form&_upload=begin", ""},
			"ErrorPage":             {upload, "/hidden/x?_form=uiAlikeTest.direct&_upload=begin", "page"},
			"http.NotFound":         {upload, "/hidden/x?_form=uiAlikeTest.direct&_upload=begin", "plain"},
			"cx.Fail":               {upload, "/hidden/x?_form=uiAlikeTest.direct&_upload=begin", ""},
		}},
		{"page data request", ask{data, "/nothing", ""}, map[string]ask{
			"ErrorPage, no page": {data, "/hidden/nothing", "page"},
			"ErrorPage":          {data, "/hidden/x", "page"},
			"http.NotFound":      {data, "/hidden/x", "plain"},
		}},
		{"view navigation", ask{view, "/nothing", ""}, map[string]ask{
			"ErrorPage, no page": {view, "/hidden/nothing", "page"},
			"ErrorPage":          {view, "/hidden/x", "page"},
		}},
		{"document load", ask{document, "/nothing", ""}, map[string]ask{
			"ErrorPage, no page": {document, "/hidden/nothing", "page"},
			"ErrorPage":          {document, "/hidden/x", "page"},
		}},
		{"navigation in place", ask{navigation, "/nothing", ""}, map[string]ask{
			"ErrorPage, no page": {navigation, "/hidden/nothing", "page"},
			"ErrorPage":          {navigation, "/hidden/x", "page"},
		}},
	} {
		status, body, header := alikeAnswer(c.unknown.send(c.unknown.target, c.unknown.refuse))
		if status != http.StatusNotFound || body != "404 page not found\n" {
			t.Errorf("%s, a name nothing declares: %d %q %v", c.kind, status, body, header)
		}
		for _, what := range slices.Sorted(maps.Keys(c.same)) {
			a := c.same[what]
			s, b, h := alikeAnswer(a.send(a.target, a.refuse))
			if s != status || b != body || !maps.EqualFunc(h, header, slices.Equal) {
				t.Errorf("%s, %s: %d %q %v\na name nothing declares: %d %q %v", c.kind, what, s, b, h, status, body, header)
			}
		}
	}
}

// The plain answer of 404 is byte for byte the one of http.NotFound, which
// a ServeMux gives a path it does not serve; other statuses keep their
// status text.
func TestAnswerFailureNotFound(t *testing.T) {
	want := httptest.NewRecorder()
	http.NotFound(want, httptest.NewRequest(http.MethodGet, "/", nil))
	got := httptest.NewRecorder()
	answerFailure(got, http.StatusNotFound)
	if got.Code != want.Code || got.Body.String() != want.Body.String() || !maps.EqualFunc(got.Header(), want.Header(), slices.Equal) {
		t.Errorf("%d %q %v, http.NotFound's %d %q %v", got.Code, got.Body, got.Header(), want.Code, want.Body, want.Header())
	}
	forbidden := httptest.NewRecorder()
	answerFailure(forbidden, http.StatusForbidden)
	if forbidden.Body.String() != "Forbidden\n" {
		t.Errorf("403: %q", forbidden.Body)
	}
}
