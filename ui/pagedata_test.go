package ui

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

var (
	// dataPageRuns counts the calls of the page function of dataHandler,
	// dataChainRuns the runs of countChain.
	dataPageRuns, dataChainRuns atomic.Int64

	// dataRequestSeen returns what its argument names of the request it
	// runs with.
	dataRequestSeen = NewResource1("uiDataTest.seen", func(cx *Cx, what string) (string, error) {
		switch what {
		case "id":
			return cx.Request().PathValue("id"), nil
		case "query":
			return cx.Request().URL.RawQuery, nil
		case "member":
			return cx.Request().Header.Get("X-Member"), nil
		}
		return what, nil
	})
)

// countChain is middleware that counts its runs in dataChainRuns, and
// refuses a request with X-Test: refuse.
func countChain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		dataChainRuns.Add(1)
		if r.Header.Get("X-Test") == "refuse" {
			http.Error(rw, "403 forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(rw, r)
	})
}

// withPageData turns the page data request on (ServerNavigation(false))
// for the rest of the test.
func withPageData(tb testing.TB) {
	ServerNavigation(false)
	tb.Cleanup(func() { ServerNavigation(true) })
}

// dataHandler serves the page /posts/{id} as a route tree's handler does,
// its POST behind formPost and m, as a page with a view (routeView), with
// the page data request on (withPageData), for the rest of the test; the
// page function counts its calls in dataPageRuns.
func dataHandler(t *testing.T, m *link.Middleware) http.Handler {
	withRouteView(t, "uiDataTest.page")
	withPageData(t)
	page := behind(m, route(func(*http.Request) templ.Component {
		dataPageRuns.Add(1)
		return text("<p>post</p>")
	}, nil))
	mux := http.NewServeMux()
	mux.Handle("GET /posts/{id}", page)
	mux.Handle("POST /posts/{id}", formPost(page))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// postData sends the page data request of path with body to h, with the
// headers the runtime sends; edit changes the request first.
func postData(h http.Handler, path, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(requestHeader, "1")
	r.Header.Set(dataHeader, "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if edit != nil {
		edit(r)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// Scenario "Reads of a page": one item per read, in order, the bytes the
// resource endpoint answers for the same sets; the page's function and
// render do not run, its chain runs once, and the resources see their
// endpoint's request, without the page's path values and query.
func TestPageDataAnswer(t *testing.T) {
	h := dataHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{countChain}})
	pages, chains, runs := dataPageRuns.Load(), dataChainRuns.Load(), resourceRuns.Load()
	rw := postData(h, "/posts/3?sort=new", `[["uiResourceTest.rows",["2"]],["uiResourceTest.how",["fail"]],["uiDataTest.seen",["id"]],["uiDataTest.seen",["query"]],["uiResourceTest.rows",["0"]]]`, nil)
	if n := resourceRuns.Load() - runs; n != 3 {
		t.Errorf("%d runs, want 3", n)
	}
	rows := postResource("uiResourceTest.rows", `[["2"],["0"]]`, nil).Body.String()
	rows = strings.TrimSuffix(strings.TrimPrefix(rows, "["), "]")
	first, last, _ := strings.Cut(rows, `]],[`)
	want := `[` + first + `]],[404],["t",""],["t",""],[` + last + `]`
	if rw.Code != http.StatusOK || rw.Body.String() != want {
		t.Errorf("%d %s\nwant %s", rw.Code, rw.Body, want)
	}
	h2 := rw.Header()
	if h2.Get("Content-Type") != "application/json" || h2.Get("Cache-Control") != "no-store" || h2.Get("X-Content-Type-Options") != "nosniff" || h2.Get(pageHeader) != currentBuild() {
		t.Errorf("headers %v", h2)
	}
	if n := dataPageRuns.Load() - pages; n != 0 {
		t.Errorf("the page function ran %d times", n)
	}
	if n := dataChainRuns.Load() - chains; n != 1 {
		t.Errorf("the chain ran %d times", n)
	}
}

// Every check before the chain, then the body's, with nothing run: the
// statuses of the resource endpoint, and 400 for a read the page may not
// make, whatever the reason.
func TestPageDataRefusals(t *testing.T) {
	m := withResourceChain(t, "uiResourceTest.how", countChain)
	h := dataHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{passOn}})
	read := func(n int) string { return `["uiResourceTest.rows",["` + fmt.Sprint(n) + `"]]` }
	many := make([]string, maxResourceSets+1)
	for i := range many {
		many[i] = read(i)
	}
	for _, c := range []struct {
		name, body string
		edit       func(r *http.Request)
		status     int
	}{
		{"no request header", `[` + read(1) + `]`, func(r *http.Request) { r.Header.Del(requestHeader) }, http.StatusForbidden},
		{"another site", `[` + read(1) + `]`, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"another origin", `[` + read(1) + `]`, func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "https://evil.example")
		}, http.StatusForbidden},
		{"another build", `[` + read(1) + `]`, func(r *http.Request) { r.Header.Set(pageHeader, "old") }, http.StatusPreconditionFailed},
		{"not JSON", `[` + read(1) + `]`, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		{"too large", `[["uiResourceTest.rows",["` + strings.Repeat("1", maxBody) + `"]]]`, nil, http.StatusRequestEntityTooLarge},
		{"empty", `[]`, nil, http.StatusBadRequest},
		{"no body", ``, nil, http.StatusBadRequest},
		{"33 reads", "[" + strings.Join(many, ",") + "]", nil, http.StatusBadRequest},
		{"a read twice", `[` + read(1) + `,` + read(2) + `,` + read(1) + `]`, nil, http.StatusBadRequest},
		{"unknown name", `[["uiResourceTest.none",["1"]]]`, nil, http.StatusBadRequest},
		{"a procedure's name", `[["uiCallTest.count",["1"]]]`, nil, http.StatusBadRequest},
		{"behind another chain", `[["uiResourceTest.how",["a"]]]`, nil, http.StatusBadRequest},
		{"a bad read after good ones", `[` + read(1) + `,["uiResourceTest.how",["a"]]]`, nil, http.StatusBadRequest},
		{"too many arguments", `[["uiResourceTest.rows",["1","2"]]]`, nil, http.StatusBadRequest},
		{"a number", `[["uiResourceTest.rows",[1]]]`, nil, http.StatusBadRequest},
		{"not canonical", `[["uiResourceTest.rows",["01"]]]`, nil, http.StatusBadRequest},
		{"arguments not an array", `[["uiResourceTest.rows","1"]]`, nil, http.StatusBadRequest},
		{"a name not a string", `[[1,["1"]]]`, nil, http.StatusBadRequest},
		{"a tuple of three", `[["uiResourceTest.rows",["1"],1]]`, nil, http.StatusBadRequest},
		{"an object", `{"uiResourceTest.rows":["1"]}`, nil, http.StatusBadRequest},
		{"data after the body", `[` + read(1) + `] []`, nil, http.StatusBadRequest},
	} {
		before := resourceRuns.Load()
		rw := postData(h, "/posts/1", c.body, c.edit)
		if rw.Code != c.status {
			t.Errorf("%s: %d %q, want %d", c.name, rw.Code, rw.Body, c.status)
		}
		if runs := resourceRuns.Load() - before; runs != 0 {
			t.Errorf("%s: %d runs", c.name, runs)
		}
		if rw.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: Cache-Control %q", c.name, rw.Header().Get("Cache-Control"))
		}
		if strings.Contains(rw.Body.String(), "test uiResourceTest.how") {
			t.Errorf("%s: the answer names the guard: %q", c.name, rw.Body)
		}
	}
	// 32 reads pass; behind the resource's chain, the guarded read does.
	if rw := postData(h, "/posts/1", "["+strings.Join(many[:maxResourceSets], ",")+"]", nil); rw.Code != http.StatusOK {
		t.Errorf("32 reads: %d %q", rw.Code, rw.Body)
	}
	guarded := dataHandler(t, &link.Middleware{Parent: m, Package: "test child", Own: []func(http.Handler) http.Handler{passOn}})
	if rw := postData(guarded, "/posts/1", `[["uiResourceTest.how",["a"]]]`, nil); rw.Code != http.StatusOK || rw.Body.String() != `[["t","a"]]` {
		t.Errorf("behind the resource's chain: %d %q", rw.Code, rw.Body)
	}
	// The page's middleware refuses with its own answer.
	refusing := dataHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{countChain}})
	if rw := postData(refusing, "/posts/1", `[`+read(1)+`]`, func(r *http.Request) { r.Header.Set("X-Test", "refuse") }); rw.Code != http.StatusForbidden || rw.Body.String() != "403 forbidden\n" {
		t.Errorf("middleware: %d %q", rw.Code, rw.Body)
	}
}

// A redirect ends the request with the redirect answer: the reads after it
// do not run. A deadline that passes answers 503. A flash waiting in its
// cookie answers 204 with nothing run, and leaves the cookie.
func TestPageDataEnds(t *testing.T) {
	h := dataHandler(t, nil)
	before := resourceRuns.Load()
	rw := postData(h, "/posts/1", `[["uiResourceTest.how",["a"]],["uiResourceTest.how",["redirect"]],["uiResourceTest.how",["b"]]]`, nil)
	if rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/signin" || rw.Body.Len() != 0 {
		t.Errorf("redirect: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	if runs := resourceRuns.Load() - before; runs != 2 {
		t.Errorf("redirect: %d runs, want 2", runs)
	}

	// The resource's own chain sets the deadline: one of the page's chain
	// is not the endpoint's, and does not reach the resource.
	timeout := dataHandler(t, withResourceChain(t, "uiResourceTest.how", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 20*time.Millisecond)
			defer cancel()
			next.ServeHTTP(rw, r.WithContext(ctx))
		})
	}))
	before = resourceRuns.Load()
	if rw := postData(timeout, "/posts/1", `[["uiResourceTest.how",["a"]],["uiResourceTest.how",["wait"]],["uiResourceTest.how",["b"]]]`, nil); rw.Code != http.StatusServiceUnavailable {
		t.Errorf("deadline: %d %q", rw.Code, rw.Body)
	}
	if runs := resourceRuns.Load() - before; runs != 2 {
		t.Errorf("deadline: %d runs, want 2", runs)
	}

	setDev(t, true)
	before = resourceRuns.Load()
	rw = postData(h, "/posts/1", `[["uiResourceTest.how",["a"]]]`, func(r *http.Request) {
		r.Host = "localhost"
		r.Header.Set("Cookie", sealed("flash", "success%3ASaved"))
	})
	if rw.Code != http.StatusNoContent || rw.Body.Len() != 0 || len(setCookies(rw)) != 0 || rw.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("flash: %d %q %v", rw.Code, rw.Body, rw.Header())
	}
	if runs := resourceRuns.Load() - before; runs != 0 {
		t.Errorf("flash: %d runs", runs)
	}
}

// Scenario "Not a data request": GET and HEAD with the header render the
// page as without it; a POST without it is a form submission as before
// (405 without _form, the form's answer with one).
func TestPageDataOnlyPosts(t *testing.T) {
	h := dataHandler(t, nil)
	withToken := func(rw *httptest.ResponseRecorder) string {
		return strings.ReplaceAll(rw.Body.String(), render.PageToken(rw.Body.String()), "TOKEN")
	}
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		plain := getPage(h, "/posts/1", func(r *http.Request) { r.Method = method })
		marked := getPage(h, "/posts/1", func(r *http.Request) {
			r.Method = method
			r.Header.Set(dataHeader, "1")
			r.Header.Set(requestHeader, "1")
		})
		if plain.Code != http.StatusOK || marked.Code != plain.Code || withToken(marked) != withToken(plain) {
			t.Errorf("%s: %d %q, without the header %d %q", method, marked.Code, marked.Body, plain.Code, plain.Body)
		}
	}
	for _, value := range []string{"", "0", "true"} {
		rw := postData(h, "/posts/1", `[["uiResourceTest.rows",["1"]]]`, func(r *http.Request) {
			r.Header.Del(dataHeader)
			if value != "" {
				r.Header.Set(dataHeader, value)
			}
		})
		if rw.Code != http.StatusMethodNotAllowed || rw.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("%q: %d %v", value, rw.Code, rw.Header())
		}
	}
	formRuns.Store(0)
	form := formPost(editPage(false))
	if rw := submit(form, "/edit?_form=uiFormServe.edit", "Email=a@example.com", true, nil); rw.Code != http.StatusNoContent || formRuns.Load() != 1 {
		t.Errorf("a form submission: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
}

// A page mounted by hand, outside a route tree, answers no data request:
// 404 no-store, whatever its checks, with its function and every resource
// left alone.
func TestPageDataHandMounted(t *testing.T) {
	withPageData(t)
	pages, before := dataPageRuns.Load(), resourceRuns.Load()
	page := Page(func(r *http.Request) templ.Component {
		dataPageRuns.Add(1)
		return text("home")
	})
	for _, c := range []struct {
		path string
		edit func(r *http.Request)
	}{
		{"/", nil},
		{"/missing", nil},
		{"/", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }},
	} {
		if rw := postData(page, c.path, `[["uiResourceTest.rows",["1"]]]`, c.edit); rw.Code != http.StatusNotFound || rw.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", c.path, rw.Code, rw.Header())
		}
	}
	if runs, pages := resourceRuns.Load()-before, dataPageRuns.Load()-pages; runs != 0 || pages != 0 {
		t.Errorf("%d runs, %d page calls", runs, pages)
	}
	notFound := routeNotFound(nil)
	if rw := postData(notFound, "/nowhere", `[["uiResourceTest.rows",["1"]]]`, nil); rw.Code != http.StatusNotFound {
		t.Errorf("not found: %d %q", rw.Code, rw.Body)
	}
}

// Each resource of a data request passes its own chain once, against its
// endpoint's request, however many of its sets the request reads: the
// page's chain and then the resource's each run once here.
func TestPageDataChainPerResource(t *testing.T) {
	withResourceChain(t, "uiResourceTest.rows", countChain)
	h := dataHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{countChain}})
	chains := dataChainRuns.Load()
	rw := postData(h, "/posts/3", `[["uiResourceTest.rows",["1"]],["uiDataTest.seen",["x"]],["uiResourceTest.rows",["2"]]]`, nil)
	if rw.Code != http.StatusOK || !strings.HasPrefix(rw.Body.String(), `[["[{ID:i,Title:t}]",[{"ID":"1"`) {
		t.Errorf("%d %s", rw.Code, rw.Body)
	}
	if n := dataChainRuns.Load() - chains; n != 2 {
		t.Errorf("the chains ran %d times, want 2", n)
	}
}

// markKey is the context key of the mark markGuard sets.
type markKey struct{}

// markGuard passes a request already marked, or one of a valid path token
// (the path value id is good), marking it; it refuses any other with 403.
func markGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Context().Value(markKey{}) == nil && r.PathValue("id") != "good" {
			http.Error(rw, "403 forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), markKey{}, true)))
	})
}

// An answer sent by a resource's chain when it returns, before the items
// are written (http.TimeoutHandler, here around resource requests only),
// is JSON and nosniff all the same: both are set before any chain runs.
func TestPageDataHeadersFirst(t *testing.T) {
	m := withResourceChain(t, "uiResourceTest.rows", func(next http.Handler) http.Handler {
		limited := http.TimeoutHandler(next, time.Minute, "503 timeout")
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, resourcePath) {
				limited.ServeHTTP(rw, r)
				return
			}
			next.ServeHTTP(rw, r)
		})
	})
	rw := postData(dataHandler(t, m), "/posts/1", `[["uiResourceTest.rows",["1"]]]`, nil)
	sent := rw.Result().Header
	if rw.Code != http.StatusOK || sent.Get("Content-Type") != "application/json" || sent.Get("X-Content-Type-Options") != "nosniff" || sent.Get("Cache-Control") != "no-store" {
		t.Errorf("%d %v", rw.Code, sent)
	}
}

// seenRuns counts the runs of seenCookie.
var seenRuns atomic.Int64

// seenCookie is middleware that sets the cookie seen=1 and adds its run's
// number as X-Run on every run.
func seenCookie(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		http.SetCookie(rw, &http.Cookie{Name: "seen", Value: "1"})
		rw.Header().Add("X-Run", fmt.Sprint(seenRuns.Add(1)))
		next.ServeHTTP(rw, r)
	})
}

// A header line each chain run adds alike, the page's and each
// resource's, goes out once; lines that differ all go.
func TestPageDataHeaderLinesOnce(t *testing.T) {
	h := dataHandler(t, withResourceChain(t, "uiResourceTest.rows", seenCookie))
	withResourceChain(t, "uiDataTest.seen", seenCookie)
	n := seenRuns.Load()
	rw := postData(h, "/posts/1", `[["uiResourceTest.rows",["1"]],["uiDataTest.seen",["x"]]]`, nil)
	sent, runs := rw.Result().Header, []string{fmt.Sprint(n + 1), fmt.Sprint(n + 2), fmt.Sprint(n + 3)}
	if rw.Code != http.StatusOK || !slices.Equal(sent["Set-Cookie"], []string{"seen=1"}) || !slices.Equal(sent["X-Run"], runs) {
		t.Errorf("%d %v", rw.Code, sent)
	}
}

// pageChain returns a page's chain of the middleware mw, below no other.
func pageChain(mw func(http.Handler) http.Handler) *link.Middleware {
	return &link.Middleware{Package: "test page", Own: []func(http.Handler) http.Handler{mw}}
}

// What a page's middleware stored from the page's request reaches no
// resource of a data request, which answers exactly as the endpoint: a
// guard that passes on its own mark, set by its run for the page's path
// (its token); a value a page's middleware puts in the context (an admin
// section's); a header it adds to the request in place.
func TestPageDataNeverThePageChainsState(t *testing.T) {
	for _, c := range []struct {
		name, resource, args string
		chain                func(t *testing.T) *link.Middleware
		want                 string
	}{
		{"a guard's own mark", "uiResourceTest.how", `["a"]`, func(t *testing.T) *link.Middleware {
			return withResourceChain(t, "uiResourceTest.how", markGuard)
		}, "403 forbidden\n"},
		{"a context value", "uiResourceTest.how", `["value"]`, func(*testing.T) *link.Middleware {
			return pageChain(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
					next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), resourceKey{}, "admin")))
				})
			})
		}, `[["t",""]]`},
		{"a header added in place", "uiDataTest.seen", `["member"]`, func(*testing.T) *link.Middleware {
			return pageChain(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
					r.Header.Set("X-Member", "1")
					next.ServeHTTP(rw, r)
				})
			})
		}, `[["t",""]]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := dataHandler(t, c.chain(t))
			endpoint := postResource(c.resource, `[`+c.args+`]`, nil)
			if endpoint.Body.String() != c.want {
				t.Fatalf("the endpoint: %d %q, want %q", endpoint.Code, endpoint.Body, c.want)
			}
			if rw := postData(h, "/posts/good", `[["`+c.resource+`",`+c.args+`]]`, nil); rw.Code != endpoint.Code || rw.Body.String() != c.want {
				t.Errorf("the data request: %d %q, want %d %q", rw.Code, rw.Body, endpoint.Code, c.want)
			}
		})
	}
}

// Scenario "Off by default": while navigations are the server's only
// (ServerNavigation(true), the default), X-Templstack-Data is ignored: a
// POST that carries it is answered byte for byte as without it, by a
// tree's page (405 without _form, the form's answer with one) and by a
// page mounted by hand, also with the headers of a view navigation
// (viewnav.go), and no resource runs.
func TestPageDataOffByDefault(t *testing.T) {
	tree := dataHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{countChain}})
	ServerNavigation(true) // dataHandler turned it on
	formRuns.Store(0)
	form := formPost(editPage(false))
	hand := Page(func(*http.Request) templ.Component { return text("home") })
	reads := `[["uiResourceTest.rows",["1"]]]`
	before := resourceRuns.Load()
	for _, c := range []struct {
		name string
		send func(edit func(r *http.Request)) *httptest.ResponseRecorder
	}{
		{"a tree's page", func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			return postData(tree, "/posts/1", reads, edit)
		}},
		{"a form", func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			return submit(form, "/edit?_form=uiFormServe.edit", "Email=a@example.com", true, edit)
		}},
		{"a page mounted by hand", func(edit func(r *http.Request)) *httptest.ResponseRecorder { return postData(hand, "/", reads, edit) }},
	} {
		body := func(rw *httptest.ResponseRecorder) string {
			return strings.ReplaceAll(rw.Body.String(), render.PageToken(rw.Body.String()), "TOKEN")
		}
		for _, view := range []bool{false, true} {
			headers := func(data bool) func(r *http.Request) {
				return func(r *http.Request) {
					r.Header.Del(dataHeader)
					if data {
						r.Header.Set(dataHeader, "1")
					}
					if view {
						r.Header.Set(navigateHeader, "1")
						r.Header.Set(frameHeader, "0123456789abcdef0123456789abcdef")
						r.Header.Set(visitorHeader, "")
					}
				}
			}
			with, without := c.send(headers(true)), c.send(headers(false))
			if with.Code != without.Code || !maps.EqualFunc(with.Header(), without.Header(), slices.Equal) || body(with) != body(without) {
				t.Errorf("%s (view %v): %d %v %q, without the header %d %v %q", c.name, view, with.Code, with.Header(), with.Body, without.Code, without.Header(), without.Body)
			}
		}
	}
	if runs := resourceRuns.Load() - before; runs != 0 {
		t.Errorf("%d runs", runs)
	}
	if formRuns.Load() != 4 {
		t.Errorf("the form ran %d times, want 4", formRuns.Load())
	}
	ServerNavigation(false)
	if rw := postData(tree, "/posts/1", `[["uiResourceTest.rows",["1"]]]`, nil); rw.Code != http.StatusOK {
		t.Errorf("turned on: %d %q", rw.Code, rw.Body)
	}
}

// withRouteView makes every page request one of a route whose view is key
// (routeView), for the rest of the test.
func withRouteView(t *testing.T, key string) {
	t.Helper()
	old := routeView
	routeView = func(*http.Request) string { return key }
	t.Cleanup(func() { routeView = old })
}
