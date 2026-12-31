package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

var _ = NewForm("uiCacheTest.invalid", func(cx *Cx, in struct{ Case string }) error { return Invalid("Case", "no") })

// fromQuery is a page that sets a cookie and redirects to the query's next.
func fromQuery(r *http.Request) templ.Component {
	SetCookie(r.Context(), "mark", "1", 0)
	return Redirect(r.URL.Query().Get("next"))
}

// wantMarked serves send behind a public chain, with a cookie the chain
// writes itself and with none: never stored either way.
func wantMarked(t *testing.T, what string, status int, send func(t *testing.T, public func(http.Handler) http.Handler) *httptest.ResponseRecorder) {
	t.Helper()
	wantCache(t, what+", a cookie", send(t, publicChain(publicCookies[3].set)), status, true, "no-store")
	wantCache(t, what+", none", send(t, publicChain(nil)), status, false, "no-store")
}

// The GET answers the framework writes for a failure without an error
// page: a redirect destination it refuses, a request a middleware hands on
// twice or on a context of its own.
func TestRefusedGetNeverStored(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	long := "/x?next=/" + strings.Repeat("a", 4096)
	rw := getPage(served(t, behind(pageChain(publicChain(nil)), route(fromQuery, nil))), long, nil)
	wantCache(t, "too long, the page's cookie", rw, http.StatusRequestURITooLong, true, "no-store")
	page := func(path string, page func(*http.Request) templ.Component, own ...func(http.Handler) http.Handler) func(*testing.T, func(http.Handler) http.Handler) *httptest.ResponseRecorder {
		return func(t *testing.T, public func(http.Handler) http.Handler) *httptest.ResponseRecorder {
			m := &link.Middleware{Package: "test page", Own: append([]func(http.Handler) http.Handler{public}, own...)}
			return getPage(served(t, behind(m, route(page, nil))), path, nil)
		}
	}
	away := pageFn(Redirect("https://evil.example/"))
	wantMarked(t, "refused destination", 500, page("/x", away))
	second := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(httptest.NewRecorder(), r)
			next.ServeHTTP(rw, r)
		})
	}
	wantMarked(t, "handed on twice", 500, page("/x", pageFn(text("page")), second))

	// The request record is lost with the context: the same.
	for _, cookie := range publicCookies[:3] {
		rw := page("/x", pageFn(text("page")), dropContext)(t, publicChain(cookie.set))
		wantCache(t, "dropped context, "+cookie.name, rw, 500, cookie.on5, "no-store")
	}
}

// The failures of a form's submission and of an upload hook after the
// page's chain, the 422 of field errors in place and as a page included.
func TestRefusedFormNeverStored(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	const edit = "/edit?_form=uiFormServe.edit"
	typed := func(name, value string) func(r *http.Request) {
		return func(r *http.Request) { r.Header.Set(name, value) }
	}
	json := typed("Content-Type", "application/json")
	for _, c := range []struct {
		name, target, body string
		runtime            bool
		edit               func(r *http.Request)
		status             int
	}{
		{"field errors, page", "/edit?_form=uiCacheTest.invalid", "Case=a", false, nil, 422},
		{"field errors, in place", "/edit?_form=uiCacheTest.invalid", "Case=a", true, nil, 422},
		{"panic", edit, "Email=panic", true, nil, 500},
		{"refused destination", edit, "Email=away", false, nil, 500},
		{"destination too long", edit, "Email=long", false, nil, 414},
		{"address too long", edit + "&q=" + strings.Repeat("a", 4100), "Email=a", false, nil, 414},
		{"multipart for a form without files", edit, "Email=a", false, typed("Content-Type", "multipart/form-data; boundary=x"), 415},
		{"no multipart for a form with files", "/edit?_form=formsUpload", "Case=a", false, nil, 415},
		{"unknown field", edit, "Nothing=a", false, nil, 400},
		{"body too large", edit, "Email=" + strings.Repeat("a", 2<<20), false, nil, 413},
		{"hook, no JSON", "/edit?_form=formsDirectNoSign&_upload=begin", "{", true, json, 400},
		{"hook, too large", "/edit?_form=formsDirectNoSign&_upload=begin", `{"name":"` + strings.Repeat("a", 2<<20) + `"}`, true, json, 413},
		{"hook without Sign", "/edit?_form=formsDirectNoSign&_upload=sign", `{"token":"","parts":[]}`, true, json, 404},
		{"hook, a field unknown", "/edit?_form=formsDirectNoSign&_upload=begin", `{"field":"None","name":"a","type":"","size":1}`, true, json, 400},
	} {
		wantMarked(t, c.name, c.status, func(t *testing.T, public func(http.Handler) http.Handler) *httptest.ResponseRecorder {
			return submit(served(t, formPost(behind(pageChain(public), editPage(false)))), c.target, c.body, c.runtime, c.edit)
		})
	}
}

// The failures of an endpoint after its chain.
func TestRefusedCallNeverStored(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	for _, c := range []struct {
		name string
		e    endpoint
		path string
		item string
		body string
		at   string // X-Templstack-Attach
		want int
	}{
		{"a panic", procEndpoint, callPath, "uiFailureTest.panic", `["x"]`, "", 500},
		{"a body", procEndpoint, callPath, "uiFailureTest.panic", `[`, "", 400},
		{"a body too large", procEndpoint, callPath, "uiFailureTest.panic", `["` + strings.Repeat("a", 2<<20) + `"]`, "", 413},
		{"a refused destination", procEndpoint, callPath, "uiFailureTest.away", `[]`, "", 500},
		{"refused events", procEndpoint, callPath, "uiFailureTest.emits", `[]`, "", 500},
		{"a panic", shardEndpoint, shardPath, "uiFailureTest.panic", failureShardBody, "", 500},
		{"a body", shardEndpoint, shardPath, "uiFailureTest.panic", `{"instance": "x"}`, "", 400},
		{"a body", resourceEndpoint, resourcePath, "uiEndedTest.fails", `[]`, "", 400},
		{"a panic", streamEndpoint, streamPath, "uiStreamTest.panicBefore", `[]`, "", 500},
		{"a status outside", streamEndpoint, streamPath, "uiEndedTest.stream", `["outside"]`, "", 500},
		{"an attach of no such form", streamEndpoint, streamPath, "uiStreamTest.panicBefore", `[]`, "x", 400},
		{"an attach to no connection", streamEndpoint, streamPath, "uiAttachTest.ticks", `["1"]`, strings.Repeat("0", 22) + ".1", 409},
	} {
		wantMarked(t, c.item+": "+c.name, c.want, func(t *testing.T, public func(http.Handler) http.Handler) *httptest.ResponseRecorder {
			withItemChain(t, c.e.key, c.item, public)
			return postRuntime(overNetwork(t, Assets()), c.path+c.item, c.body, func(r *http.Request) {
				if c.at != "" {
					r.Header.Set(attachHeader, c.at)
				}
			})
		})
	}
}

// The answers of a generated route handler behind the route's chain
// (routeAnswer): the mux's 405, as for a GET of a route of another method,
// and the 405 of a page's POST are never stored; the mux's redirect and the
// 308 to the other form of an address are no failures and keep what the
// chain set.
func TestRouteAnswerCache(t *testing.T) {
	setDev(t, false)
	mux := http.NewServeMux()
	none := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("the route itself was served") })
	mux.Handle("POST /admin/export", none)
	mux.Handle("GET /admin/dir/", none)
	fromMux := func(m *link.Middleware) http.Handler {
		h := behind(m, none)
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			answer, _ := mux.Handler(r)
			h.ServeHTTP(rw, routeAnswer(r, answer))
		})
	}
	otherForm := func(m *link.Middleware) http.Handler {
		h := behind(m, route(pageFn(text("page")), nil))
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			h.ServeHTTP(rw, routeAnswer(r, http.RedirectHandler("/x", http.StatusPermanentRedirect)))
		})
	}
	page := func(m *link.Middleware) http.Handler { return formPost(behind(m, route(pageFn(text("page")), nil))) }
	for _, c := range []struct {
		name, method, path string
		h                  func(m *link.Middleware) http.Handler
		status             int
		cache              string
	}{
		{"the mux's 405", "GET", "/admin/export", fromMux, 405, "no-store"},
		{"the mux's redirect", "GET", "/admin/dir", fromMux, 307, publicCache},
		{"the other form's 308", "GET", "/x/", otherForm, 308, publicCache},
		{"a page's 405", "POST", "/x", page, 405, "no-store"},
	} {
		for _, cookie := range publicCookies[:4] {
			rw := httptest.NewRecorder()
			served(t, c.h(pageChain(publicChain(cookie.set)))).ServeHTTP(rw, httptest.NewRequest(c.method, c.path, nil))
			wantCache(t, c.name+", "+cookie.name, rw, c.status, cookie.set != nil, c.cache)
		}
	}
}
