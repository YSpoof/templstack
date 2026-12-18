package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// viewPageRuns counts the calls of the page function of viewNavHandler.
var viewPageRuns atomic.Int64

// viewNavHandler serves the page /posts/{id} as dataHandler does, in the
// layout of shownFrame: its region shows the flash and the result of the
// resource how for the path value id, read as a consumer; the id bad
// names no page, and the id bare is a page without a region.
func viewNavHandler(t *testing.T, m *link.Middleware) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	page := behind(m, Page(func(r *http.Request) templ.Component {
		viewPageRuns.Add(1)
		id := r.PathValue("id")
		region := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			kind, text := Flashed(ctx)
			_, err := io.WriteString(w, "<p>"+kind+text+"</p><p>"+resourceHow.Get(render.WithConsumer(ctx), id)+"</p>")
			return err
		})
		switch id {
		case "bad":
			return noPage
		case "bare":
			return region
		}
		return Wrap(layoutOf(shownFrame), PageRegion(region))
	}))
	mux := http.NewServeMux()
	mux.Handle("GET /posts/{id}", page)
	mux.Handle("POST /posts/{id}", formPost(page))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// navigation returns the runtime's GET navigation of path from h, edit
// changing the request first, and the frame digest its page announces.
func navigation(h http.Handler, path string, edit func(r *http.Request)) (*httptest.ResponseRecorder, string) {
	rw := getPage(h, path, func(r *http.Request) {
		r.Header.Set(navigateHeader, "1")
		if edit != nil {
			edit(r)
		}
	})
	return rw, frameOf(rw.Body.String())
}

// postView sends the view navigation of path with reads to h, from a page
// of frame and visitor on screen; edit changes the request first.
func postView(h http.Handler, path, reads, frame, visitor string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return postData(h, path, reads, func(r *http.Request) {
		r.Header.Set(navigateHeader, "1")
		r.Header.Set(frameHeader, frame)
		r.Header.Set(visitorHeader, visitor)
		if edit != nil {
			edit(r)
		}
	})
}

// framePart returns page, with its token replaced, without its region's
// content and its signal table: the layouts as they reach the browser. The
// separator of a frame document's head region (placeHead) goes too.
func framePart(t *testing.T, page string) string {
	t.Helper()
	token := render.PageToken(page)
	page = strings.Replace(page, "<!--ts^ "+token+" page-->", "", 1)
	start, end := "<!--ts& "+token+" page-->", "<!--/ts& "+token+"-->"
	i, j := strings.Index(page, start), strings.Index(page, end)
	table := strings.Index(page, "<!--ts= "+token+" ")
	if i < 0 || j < i || table < j {
		t.Fatalf("no region or table in\n%s", page)
	}
	tableEnd := table + strings.Index(page[table:], "-->") + len("-->")
	return strings.ReplaceAll(page[:i+len(start)]+page[j:table]+page[tableEnd:], token, "TOKEN")
}

// renderToken matches a render's token, also on a page without the
// framework's script element.
var renderToken = regexp.MustCompile(`\b[A-Z2-7]{26}\b`)

// samePage reports whether got and want answer alike: the same status and
// body, the render's token aside.
func samePage(got, want *httptest.ResponseRecorder) bool {
	body := func(rw *httptest.ResponseRecorder) string {
		return renderToken.ReplaceAllString(rw.Body.String(), "TOKEN")
	}
	return got.Code == want.Code && body(got) == body(want) && got.Header().Get(viewHeader) == ""
}

// Scenario "A navigation the browser renders": with the frame and the
// visitor on screen the server's, the answer is the frame document: the
// page's layouts, as its GET navigation has them byte for byte, around an
// empty page region, its table holding each read's result as a read of
// the region, the same frame digest. The page's chain runs once, its
// function once (it parses the parameters), and each read once.
func TestViewNavigationFrame(t *testing.T) {
	vh := viewNavHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{countChain}})
	get, frame := navigation(vh, "/posts/3", nil)
	if frame == "" {
		t.Fatalf("no frame digest:\n%s", get.Body)
	}
	pages, chains, runs := viewPageRuns.Load(), dataChainRuns.Load(), resourceRuns.Load()
	rw := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", nil)
	body := rw.Body.String()
	token := render.PageToken(body)
	if rw.Code != http.StatusOK || rw.Header().Get(viewHeader) != "1" || rw.Header().Get("Content-Type") != "text/html; charset=utf-8" ||
		rw.Header().Get(pageHeader) != currentBuild() || rw.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(body, "<!--ts& "+token+" page--><!--/ts& "+token+"-->") {
		t.Fatalf("%d %v\n%s", rw.Code, rw.Header(), body)
	}
	if want := `"r":[["uiResourceTest.how",["3"],"t","3"]]`; !strings.Contains(body, want) {
		t.Errorf("no %s in the table:\n%s", want, body)
	}
	if framePart(t, body) != framePart(t, get.Body.String()) || frameOf(body) != frame {
		t.Errorf("the frame:\n%s\nthe GET navigation's:\n%s", framePart(t, body), framePart(t, get.Body.String()))
	}
	if p, c, r := viewPageRuns.Load()-pages, dataChainRuns.Load()-chains, resourceRuns.Load()-runs; p != 1 || c != 1 || r != 1 {
		t.Errorf("page function %d, chain %d, reads %d runs, want 1 each", p, c, r)
	}
	none := postView(vh, "/posts/3", `[]`, frame, "", nil)
	if none.Code != http.StatusOK || none.Header().Get(viewHeader) != "1" || strings.Contains(none.Body.String(), `"r":`) {
		t.Errorf("no reads: %d %v\n%s", none.Code, none.Header(), none.Body)
	}
}

// Anything but the frame and visitor on screen answers the page as its GET
// navigation does, in the same request: another frame digest or none,
// another visitor, a read that failed (the page's status), a flash
// waiting, a parameter that does not parse (404), a page without a
// region; a redirect of a read answers the redirect, and the reads after
// it do not run.
func TestViewNavigationFallsBack(t *testing.T) {
	setDev(t, true)
	vh := viewNavHandler(t, nil)
	local := func(r *http.Request) { r.Host = "localhost" }
	_, frame := navigation(vh, "/posts/3", local)
	flash := func(r *http.Request) {
		local(r)
		r.Header.Set("Cookie", sealed("flash", "success%3ASaved"))
	}
	for _, c := range []struct {
		name, path, reads, frame, visitor string
		edit                              func(r *http.Request)
		status                            int
	}{
		{"another frame", "/posts/3", `[["uiResourceTest.how",["3"]]]`, "0123456789abcdef0123456789abcdef", "", local, http.StatusOK},
		{"no frame", "/posts/3", `[["uiResourceTest.how",["3"]]]`, "", "", local, http.StatusOK},
		{"another visitor", "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "someone", local, http.StatusOK},
		{"a failed read", "/posts/fail", `[["uiResourceTest.how",["fail"]]]`, frame, "", local, http.StatusNotFound},
		{"a flash waiting", "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", flash, http.StatusOK},
		{"no page", "/posts/bad", `[["uiResourceTest.how",["bad"]]]`, frame, "", local, http.StatusNotFound},
		{"no region", "/posts/bare", `[["uiResourceTest.how",["bare"]]]`, frame, "", local, http.StatusOK},
	} {
		want, _ := navigation(vh, c.path, c.edit)
		got := postView(vh, c.path, c.reads, c.frame, c.visitor, c.edit)
		if !samePage(got, want) || got.Code != c.status || got.Header().Get(pageHeader) != currentBuild() {
			t.Errorf("%s: %d %v\n%s\nthe GET navigation: %d\n%s", c.name, got.Code, got.Header(), got.Body, want.Code, want.Body)
		}
	}
	if got := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", flash); !strings.Contains(got.Body.String(), "<p>successSaved</p>") || len(setCookies(got)) != 1 {
		t.Errorf("the flash: %v\n%s", got.Header(), got.Body)
	}
	before := resourceRuns.Load()
	rw := postView(vh, "/posts/3", `[["uiResourceTest.how",["a"]],["uiResourceTest.how",["redirect"]],["uiResourceTest.how",["b"]]]`, frame, "", local)
	if rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/signin" || rw.Header().Get(pageHeader) != currentBuild() || rw.Body.Len() != 0 {
		t.Errorf("redirect: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	if runs := resourceRuns.Load() - before; runs != 2 {
		t.Errorf("redirect: %d runs, want 2", runs)
	}
}

// Without a frame on screen (X-Templstack-Frame empty), which the runtime
// never sends, the navigation is answered as its GET navigation before
// any read runs: the reads sent never run, the page function once.
func TestViewNavigationNoFrame(t *testing.T) {
	vh := viewNavHandler(t, nil)
	want, _ := navigation(vh, "/posts/3", nil)
	pages, runs := viewPageRuns.Load(), resourceRuns.Load()
	got := postView(vh, "/posts/3", `[["uiResourceTest.how",["sent"]]]`, "", "", nil)
	if !samePage(got, want) || got.Header().Get(pageHeader) != currentBuild() {
		t.Errorf("%d %v\n%s\nthe GET navigation:\n%s", got.Code, got.Header(), got.Body, want.Body)
	}
	if p, r := viewPageRuns.Load()-pages, resourceRuns.Load()-runs; p != 1 || r != 1 {
		t.Errorf("page function %d, reads %d runs, want 1 each (the page's own)", p, r)
	}
}

// A redirect a middleware of the page's chain writes to a view navigation
// is the redirect answer of a page fetched for navigation, as for its GET
// navigation: it names the build, so the runtime follows it as a page's.
func TestViewNavigationChainRedirect(t *testing.T) {
	redirect := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Test") == "redirect" {
				http.Redirect(rw, r, "/signin", http.StatusSeeOther)
				return
			}
			next.ServeHTTP(rw, r)
		})
	}
	vh := viewNavHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{redirect}})
	_, frame := navigation(vh, "/posts/3", nil)
	edit := func(r *http.Request) { r.Header.Set("X-Test", "redirect") }
	get, _ := navigation(vh, "/posts/3", edit)
	rw := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", edit)
	if rw.Code != get.Code || rw.Header().Get(redirectHeader) != "/signin" || rw.Header().Get(pageHeader) != currentBuild() || rw.Body.Len() != 0 {
		t.Errorf("%d %v %q; the GET navigation's: %d %v", rw.Code, rw.Header(), rw.Body, get.Code, get.Header())
	}
}

// A view navigation is answered for a view pages.js names alone: to a
// page whose view's reads are null, or where int is narrower than the
// browser reads, it is the page data request it also is.
func TestViewNavigationNamedViewsOnly(t *testing.T) {
	vh := viewNavHandler(t, nil)
	_, frame := navigation(vh, "/posts/3", nil)
	registerView(viewServer, `[() => (b) => "server", []]`, "null", nil)
	for name, edit := range map[string]func(){
		"reads null": func() { withRouteView(t, viewServer) },
		"narrow int": func() {
			wideInts = false
			t.Cleanup(func() { wideInts = true })
		},
	} {
		edit()
		pages := viewPageRuns.Load()
		rw := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", nil)
		if rw.Code != http.StatusOK || rw.Header().Get("Content-Type") != "application/json" || rw.Header().Get(viewHeader) != "" || viewPageRuns.Load() != pages {
			t.Errorf("%s: %d %v %q", name, rw.Code, rw.Header(), rw.Body)
		}
		withRouteView(t, viewIndex)
		wideInts = true
	}
}

// A route tree's page finds its view by the tree's list (routeView), not
// by the stand-in of these tests: the view navigation is told apart
// without holding the views' lock twice. In a tree whose addresses end in
// a slash, the route handler's form step serves the address with the slash
// as the route's (examples/slash): its page's view navigation is one too.
func TestViewNavigationOfATree(t *testing.T) {
	withPageData(t)
	for _, slash := range []bool{false, true} {
		var s treeSet
		spec := treeSpec(webRoot)
		spec.Pages, spec.Slash = []string{"/posts/{}"}, slash
		spec.Views = map[string]string{"/posts/{id}": viewIndex}
		r := httptest.NewRequest(http.MethodPost, "/posts/3/", nil)
		r.Pattern = "POST /posts/{id}"
		r.Header.Set(navigateHeader, "1")
		r.Header.Set(frameHeader, "f")
		r = r.WithContext(context.WithValue(r.Context(), treeKey{}, s.addTree(spec)))
		done := make(chan bool, 1)
		go func() { done <- viewNavigation(r) }()
		select {
		case got := <-done:
			if !got {
				t.Errorf("slash %t: not a view navigation", slash)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("viewNavigation did not return")
		}
	}
}

// The checks of the page data request come first, nothing run: 403
// without X-Templstack-Request or from another site, 412 for another
// build, 415, 413, 400 for a body that is no list of reads (an empty list
// is a view's that reads nothing); a chain's refusal, the page's or a
// read's, is the answer; a route without a view answers 404.
func TestViewNavigationRefusals(t *testing.T) {
	m := withResourceChain(t, "uiResourceTest.rows", markGuard)
	vh := viewNavHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{countChain}})
	_, frame := navigation(vh, "/posts/3", nil)
	read := `[["uiResourceTest.how",["3"]]]`
	for _, c := range []struct {
		name, body string
		edit       func(r *http.Request)
		status     int
	}{
		{"no request header", read, func(r *http.Request) { r.Header.Del(requestHeader) }, http.StatusForbidden},
		{"another site", read, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"another build", read, func(r *http.Request) { r.Header.Set(pageHeader, "old") }, http.StatusPreconditionFailed},
		{"not JSON", read, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		{"too large", `[["uiResourceTest.how",["` + strings.Repeat("1", maxBody) + `"]]]`, nil, http.StatusRequestEntityTooLarge},
		{"no body", ``, nil, http.StatusBadRequest},
		{"data after none", `[] []`, nil, http.StatusBadRequest},
		{"unknown name", `[["uiResourceTest.none",["1"]]]`, nil, http.StatusBadRequest},
		{"the page's chain refuses", read, func(r *http.Request) { r.Header.Set("X-Test", "refuse") }, http.StatusForbidden},
	} {
		before, pages := resourceRuns.Load(), viewPageRuns.Load()
		rw := postView(vh, "/posts/3", c.body, frame, "", c.edit)
		if rw.Code != c.status || rw.Header().Get("Cache-Control") != "no-store" || rw.Header().Get(viewHeader) != "" {
			t.Errorf("%s: %d %v %q, want %d", c.name, rw.Code, rw.Header(), rw.Body, c.status)
		}
		if runs, p := resourceRuns.Load()-before, viewPageRuns.Load()-pages; runs != 0 || p != 0 {
			t.Errorf("%s: %d runs, %d page calls", c.name, runs, p)
		}
	}
	// The page passes the guard by its path value, the read's endpoint
	// request does not.
	guarded := viewNavHandler(t, &link.Middleware{Parent: m, Package: "test child", Own: []func(http.Handler) http.Handler{passOn}})
	rw := postView(guarded, "/posts/good", `[["uiResourceTest.rows",["1"]]]`, frame, "", nil)
	if rw.Code != http.StatusForbidden || rw.Body.String() != "403 forbidden\n" {
		t.Errorf("a read's chain: %d %q", rw.Code, rw.Body)
	}
	withRouteView(t, "")
	if rw := postView(vh, "/posts/3", read, frame, "", nil); rw.Code != http.StatusNotFound || rw.Header().Get(pageHeader) != "" {
		t.Errorf("no view: %d %v", rw.Code, rw.Header())
	}
}
