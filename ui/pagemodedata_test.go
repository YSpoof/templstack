package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/internal/link"
)

// markedHandler serves the route /posts/{id} marked ssr=false, as
// dataHandler serves a page with a view, but with ServerNavigation(true),
// the default: behind formPost and m, its page in the layout of shownFrame,
// its function counted in dataPageRuns.
func markedHandler(t *testing.T, m *link.Middleware) http.Handler {
	withRouteView(t, viewIndex)
	withRouteMode(t, link.SSROff)
	page := behind(m, route(func(*http.Request) templ.Component {
		dataPageRuns.Add(1)
		return Wrap(layoutOf(shownFrame), PageRegion(text("<p>post</p>")))
	}, nil))
	mux := http.NewServeMux()
	mux.Handle("GET /posts/{id}", page)
	mux.Handle("POST /posts/{id}", formPost(page))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// Scenario "The page data request of an ssr=false page": answered with the
// default ServerNavigation(true), as for a page with views on (the
// endpoint's items, nothing of the page run, the page's chain once); a page
// of another mode is still asked in vain (TestPageDataOffByDefault).
func TestPageDataOfAMarkedRoute(t *testing.T) {
	h := markedHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{countChain}})
	pages, chains := dataPageRuns.Load(), dataChainRuns.Load()
	rw := postData(h, "/posts/3", `[["uiResourceTest.rows",["2"]],["uiResourceTest.how",["fail"]]]`, nil)
	want := postResource("uiResourceTest.rows", `[["2"]]`, nil).Body.String()
	want = `[` + strings.TrimSuffix(strings.TrimPrefix(want, "["), "]") + `,[404]]`
	if rw.Code != http.StatusOK || rw.Body.String() != want || rw.Header().Get("Cache-Control") != "no-store" || rw.Header().Get(pageHeader) != currentBuild() {
		t.Errorf("%d %v %s\nwant %s", rw.Code, rw.Header(), rw.Body, want)
	}
	if dataPageRuns.Load() != pages || dataChainRuns.Load()-chains != 1 {
		t.Errorf("the page ran %d times, its chain %d", dataPageRuns.Load()-pages, dataChainRuns.Load()-chains)
	}
	withRouteMode(t, "")
	if rw := postData(h, "/posts/3", `[["uiResourceTest.rows",["2"]]]`, nil); rw.Code != http.StatusMethodNotAllowed {
		t.Errorf("the same route, not marked: %d %q", rw.Code, rw.Body)
	}
}

// Scenario "A marked route's data request is never more than the endpoint's":
// every check of the page data request holds for it with the default, the
// page's middleware answers its own refusal, and a resource behind a chain
// the page's does not start with is no read of the page.
func TestPageDataOfAMarkedRouteChecks(t *testing.T) {
	m := withResourceChain(t, "uiResourceTest.how", countChain)
	h := markedHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{passOn}})
	read := `[["uiResourceTest.rows",["1"]]]`
	for _, c := range []struct {
		name, body string
		edit       func(r *http.Request)
		status     int
	}{
		{"no request header", read, func(r *http.Request) { r.Header.Del(requestHeader) }, http.StatusForbidden},
		{"another site", read, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"another build", read, func(r *http.Request) { r.Header.Set(pageHeader, "old") }, http.StatusPreconditionFailed},
		{"not JSON", read, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		{"empty", `[]`, nil, http.StatusBadRequest},
		{"unknown name", `[["uiResourceTest.none",["1"]]]`, nil, http.StatusBadRequest},
		{"a procedure's name", `[["uiCallTest.count",["1"]]]`, nil, http.StatusBadRequest},
		{"behind another chain", `[["uiResourceTest.how",["a"]]]`, nil, http.StatusBadRequest},
	} {
		before := resourceRuns.Load()
		rw := postData(h, "/posts/1", c.body, c.edit)
		if rw.Code != c.status || resourceRuns.Load() != before {
			t.Errorf("%s: %d %q, want %d; %d runs", c.name, rw.Code, rw.Body, c.status, resourceRuns.Load()-before)
		}
	}
	refusing := markedHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{countChain}})
	if rw := postData(refusing, "/posts/1", read, func(r *http.Request) { r.Header.Set("X-Test", "refuse") }); rw.Code != http.StatusForbidden || rw.Body.String() != "403 forbidden\n" {
		t.Errorf("middleware: %d %q", rw.Code, rw.Body)
	}
	guarded := markedHandler(t, &link.Middleware{Parent: m, Package: "test child", Own: []func(http.Handler) http.Handler{passOn}})
	if rw := postData(guarded, "/posts/1", `[["uiResourceTest.how",["a"]]]`, nil); rw.Code != http.StatusOK || rw.Body.String() != `[["t","a"]]` {
		t.Errorf("behind the resource's chain: %d %q", rw.Code, rw.Body)
	}
	if rw := postData(guarded, "/posts/1", `[["uiResourceTest.how",["a"]]]`, func(r *http.Request) { r.Header.Set("X-Test", "refuse") }); rw.Code != http.StatusForbidden {
		t.Errorf("the resource's chain refuses: %d %q", rw.Code, rw.Body)
	}
}

// Scenario "A view navigation to an ssr=false page": with the default
// ServerNavigation(true), the page data request in its navigation form is
// answered with the frame document, as with views on.
func TestViewNavigationOfAMarkedRoute(t *testing.T) {
	h := markedHandler(t, nil)
	_, frame := navigation(h, "/posts/1", nil)
	if frame == "" {
		t.Fatal("no frame digest")
	}
	rw := postView(h, "/posts/1", `[]`, frame, "", nil)
	if rw.Code != http.StatusOK || rw.Header().Get(viewHeader) != "1" || !strings.Contains(rw.Body.String(), "<!--ts& ") {
		t.Errorf("%d %v %s", rw.Code, rw.Header(), rw.Body)
	}
	withRouteMode(t, "")
	if rw := postView(h, "/posts/1", `[]`, frame, "", nil); rw.Code != http.StatusMethodNotAllowed {
		t.Errorf("the same route, not marked: %d", rw.Code)
	}
}

// A csr=false route has no view: its page data request, whatever
// ServerNavigation says, is refused as for a page without one (404,
// no-store), and nothing of the page or any resource runs.
func TestPageDataOfACSRFalseRoute(t *testing.T) {
	withPageData(t)
	tree := &link.Tree{Spec: link.TreeSpec{
		Views: map[string]string{"/posts/{id}": viewIndex},
		Modes: map[string]link.PageMode{"/posts/{id}": link.CSROff},
	}}
	r := httptest.NewRequest(http.MethodPost, "/posts/1", strings.NewReader(`[["uiResourceTest.rows",["1"]]]`))
	r.Pattern = "POST /posts/{id}"
	ctx := context.WithValue(r.Context(), treeKey{}, tree)
	r = r.WithContext(context.WithValue(ctx, dataKey{}, r))
	before := resourceRuns.Load()
	rw := httptest.NewRecorder()
	serveData(rw, r)
	if rw.Code != http.StatusNotFound || rw.Header().Get("Cache-Control") != "no-store" || resourceRuns.Load() != before {
		t.Errorf("%d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	if viewNavigation(r) {
		t.Error("a view navigation to a csr=false route")
	}
}

// A form's failed submission answers the full document (422), whatever the
// route's mode: with csr=false it carries no runtime; with ssr=false the
// page renders whole, for the failure to show, not an empty region.
func TestFormFailureOfAMarkedRoute(t *testing.T) {
	captureCallLog(t)
	withRouteView(t, viewIndex)
	for _, mode := range []link.PageMode{link.CSROff, link.SSROff} {
		withRouteMode(t, mode)
		h := formPost(Page(func(r *http.Request) templ.Component {
			return Wrap(layoutOf(shownFrame), PageRegion(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				_, err := io.WriteString(w, "<p>"+ref.FormError(ctx, formEdit, "Email")+"</p>")
				return err
			})))
		}))
		rw := submit(h, "/edit?_form=uiFormServe.edit", "Email=taken", false, nil)
		body := rw.Body.String()
		if rw.Code != http.StatusUnprocessableEntity || !strings.Contains(body, "<p>is taken</p>") {
			t.Errorf("%s: %d %s", mode, rw.Code, body)
		}
		if has := strings.Contains(body, "<script"); has != (mode == link.SSROff) {
			t.Errorf("%s: script element %v", mode, has)
		}
	}
}
