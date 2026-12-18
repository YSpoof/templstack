package ui

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// errPageRuns counts the calls of the page functions of errorPageTree.
var errPageRuns atomic.Int64

// errHiddenKey is the key of the value the indirect form of a refusal hands
// on: the admin layout answers it with Fail(404).
type errHiddenKey struct{}

// errRootLayout is the root directory's layout of errorPageTree: the
// document, with the runtime.
var errRootLayout = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	io.WriteString(w, `<!DOCTYPE html><html><head>`)
	if err := Scripts().Render(ctx, w); err != nil {
		return err
	}
	io.WriteString(w, `</head><body><nav>root layout</nav>`)
	if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</body></html>`)
	return err
})

// errLayout returns the layout of the directory name; the admin layout
// fails with 404 for a request its middleware marked hidden.
func errLayout(name string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if name == "admin" && ctx.Value(errHiddenKey{}) != nil {
			return Fail(http.StatusNotFound).Render(ctx, w)
		}
		io.WriteString(w, "<div>"+name+" layout</div>")
		return templ.GetChildren(ctx).Render(ctx, w)
	})
}

// errPages returns the error pages of a directory: for each of dirs, the
// innermost first, its error page inside the root layout and the layouts
// of the directories from the root's down to it.
func errPages(dirs ...string) link.ErrorPages {
	return func(_ *http.Request, status int) []func() templ.Component {
		var out []func() templ.Component
		for i, dir := range dirs {
			out = append(out, func() templ.Component {
				c := text(fmt.Sprintf("<p>%s error %d</p>", dir, status))
				for _, above := range dirs[i:] {
					if above != "root" {
						c = Wrap(errLayout(above), c)
					}
				}
				return Wrap(errRootLayout, c)
			})
		}
		return out
	}
}

// errGuard is the middleware of the directory name: with X-Refuse: name it
// answers with ErrorPage, of the status X-Status gives (404 without), after
// setting a cookie for X-Signout; with X-Hide: name it hands on the
// request marked hidden, the indirect form, asking for the page.
func errGuard(name string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch name {
			case r.Header.Get("X-Refuse"):
				if r.Header.Get("X-Signout") != "" {
					SetCookie(r.Context(), "signout", "1", time.Hour)
				}
				status, _ := strconv.Atoi(cmp.Or(r.Header.Get("X-Status"), "404"))
				ErrorPage(w, r, status)
			case r.Header.Get("X-Hide"):
				AnswerWithPage(r.Context())
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), errHiddenKey{}, true)))
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}

// errorPageTree serves a tree as its generated handler does: a root with
// its middleware, layout and error page; admin below it with the same;
// admin/reports below admin with a layout and an error page, no
// middleware; a page in each, /x, /admin/x and /admin/reports/x, whose
// render fails with X-Status for X-Fail, and the page /admin/form taking
// form posts behind admin without formPost. Pages have a view (routeView).
func errorPageTree(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	root := &link.Middleware{Package: "example.com/errpage", Own: []func(http.Handler) http.Handler{errGuard("root")}, ErrorPages: errPages("root")}
	admin := &link.Middleware{Parent: root, Package: "example.com/errpage/admin", Own: []func(http.Handler) http.Handler{errGuard("admin")}, ErrorPages: errPages("admin", "root")}
	reports := &link.Middleware{Parent: admin, Package: "example.com/errpage/admin/reports", ErrorPages: errPages("reports", "admin", "root")}
	page := func(dirs ...string) func(r *http.Request) templ.Component {
		return func(r *http.Request) templ.Component {
			errPageRuns.Add(1)
			c := text("<p>page</p>")
			if s := r.Header.Get("X-Fail"); s != "" {
				status, _ := strconv.Atoi(s)
				c = Fail(status)
			}
			for _, dir := range dirs {
				c = Wrap(errLayout(dir), c)
			}
			return Wrap(errRootLayout, c)
		}
	}
	mux := http.NewServeMux()
	for path, h := range map[string]http.Handler{
		"/x":               behind(root, servePage(page(), errPages("root"))),
		"/admin/x":         behind(admin, servePage(page("admin"), errPages("admin", "root"))),
		"/admin/reports/x": behind(reports, servePage(page("reports", "admin"), errPages("reports", "admin", "root"))),
	} {
		mux.Handle("GET "+path, h)
		mux.Handle("POST "+path, formPost(h))
	}
	mux.Handle("POST /admin/form", behind(admin, servePage(page("admin"), errPages("admin", "root"))))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// errHeaders returns an edit that sets the pairs of headers.
func errHeaders(pairs ...string) func(r *http.Request) {
	return func(r *http.Request) {
		for i := 0; i+1 < len(pairs); i += 2 {
			r.Header.Set(pairs[i], pairs[i+1])
		}
	}
}

// errReads is the body of a view navigation of errorPageTree's pages.
const errReads = `[["uiResourceTest.how",["3"]]]`

// errKinds sends the three requests of a page in errorPageTree: a
// document load, a navigation in place and a view navigation, each with
// the headers of pairs.
func errKinds(h http.Handler, path string, pairs ...string) map[string]*httptest.ResponseRecorder {
	edit := errHeaders(pairs...)
	nav, _ := navigation(h, path, edit)
	return map[string]*httptest.ResponseRecorder{
		"document load":       getPage(h, path, edit),
		"navigation in place": nav,
		"view navigation":     postView(h, path, errReads, "frame", "", edit),
	}
}

// Requirement "A middleware answers with the error page": for a guard at
// the root and at admin, each kind of page request gets the error page of
// the guard's directory inside the layouts at and above it, never one
// below, with the status, the page marker on a navigation, the guard's
// cookie, no page function or read run, and the answer of a page there
// that fails with the status.
func TestErrorPageFromMiddleware(t *testing.T) {
	h := errorPageTree(t)
	for _, c := range []struct {
		guard, path, failAt string
		has, hasNot         []string
	}{
		{"root", "/x", "/x", []string{"root layout", "root error 404"}, []string{"admin"}},
		{"root", "/admin/x", "/x", []string{"root layout", "root error 404"}, []string{"admin"}},
		{"root", "/admin/reports/x", "/x", []string{"root error 404"}, []string{"admin", "reports"}},
		{"admin", "/admin/x", "/admin/x", []string{"root layout", "admin layout", "admin error 404"}, []string{"root error"}},
		{"admin", "/admin/reports/x", "/admin/x", []string{"admin layout", "admin error 404"}, []string{"reports"}},
	} {
		pages, reads := errPageRuns.Load(), resourceRuns.Load()
		got := errKinds(h, c.path, "X-Refuse", c.guard, "X-Signout", "1")
		if p, r := errPageRuns.Load()-pages, resourceRuns.Load()-reads; p != 0 || r != 0 {
			t.Errorf("%s at %s: page functions %d, reads %d run", c.guard, c.path, p, r)
		}
		want := errKinds(h, c.failAt, "X-Fail", "404")
		for kind, rw := range got {
			body := rw.Body.String()
			what := c.guard + " at " + c.path + ", " + kind
			if rw.Code != http.StatusNotFound || rw.Header().Get(pageHeader) != currentBuild() || !strings.Contains(rw.Header().Get("Set-Cookie"), "signout=1") {
				t.Errorf("%s: %d %v", what, rw.Code, rw.Header())
			}
			for _, s := range c.has {
				if !strings.Contains(body, s) {
					t.Errorf("%s: no %q in\n%s", what, s, body)
				}
			}
			for _, s := range c.hasNot {
				if strings.Contains(body, s) {
					t.Errorf("%s: %q in\n%s", what, s, body)
				}
			}
			if w := want[kind]; !samePage(rw, w) || rw.Header().Get("Cache-Control") != w.Header().Get("Cache-Control") {
				t.Errorf("%s: %d %q\n%s\na failing page's: %d %q\n%s", what, rw.Code, rw.Header().Get("Cache-Control"), body, w.Code, w.Header().Get("Cache-Control"), w.Body)
			}
		}
	}
}

// Requirement "A middleware answers with the error page": a request that
// expects no page gets the plain status: a page data request without
// navigation, a form post, and a request behind an endpoint's chain.
func TestErrorPageWhereNoPageIsRead(t *testing.T) {
	h := errorPageTree(t)
	refuse := errHeaders("X-Refuse", "admin", "X-Status", "403")
	form := httptest.NewRequest(http.MethodPost, "/admin/form", strings.NewReader("a=b"))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	refuse(form)
	posted := httptest.NewRecorder()
	h.ServeHTTP(posted, form)
	admin := &link.Middleware{Package: "example.com/errpage/admin", Own: []func(http.Handler) http.Handler{errGuard("admin")}, ErrorPages: errPages("admin")}
	endpoint := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		serveBehind(rw, r, admin, func(http.ResponseWriter, *http.Request) { t.Error("the endpoint ran") })
	})
	for what, rw := range map[string]*httptest.ResponseRecorder{
		"page data request": postData(h, "/admin/x", errReads, refuse),
		"form post":         posted,
		"endpoint's chain":  getPage(endpoint, "/admin/x", refuse),
	} {
		if rw.Code != http.StatusForbidden || rw.Body.String() != "Forbidden\n" || rw.Header().Get(pageHeader) != "" {
			t.Errorf("%s: %d %v\n%s", what, rw.Code, rw.Header(), rw.Body)
		}
	}
}

// Requirement "A middleware answers with the error page": behind no chain,
// a request of a route tree gets the root's error page; one of no tree the
// plain status; a request the framework does not serve, as a unit test
// builds it, the plain status too, its helpers telling by its headers; a
// status outside 400 to 599 panics.
func TestErrorPageBehindNoChain(t *testing.T) {
	inTreeWith := func(pages link.ErrorPages) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw, r = install(rw, r)
			if pages != nil {
				r = r.WithContext(context.WithValue(r.Context(), treeKey{}, &link.Tree{Spec: link.TreeSpec{ErrorPages: pages}}))
			}
			ErrorPage(rw, r, http.StatusUnauthorized)
		})
	}
	if rw := getPage(inTreeWith(errPages("root")), "/admin/x", nil); rw.Code != http.StatusUnauthorized ||
		!strings.Contains(rw.Body.String(), "<nav>root layout</nav><p>root error 401</p>") || rw.Header().Get(pageHeader) != currentBuild() {
		t.Errorf("in a tree: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	if rw := getPage(inTreeWith(nil), "/x", nil); rw.Code != http.StatusUnauthorized || rw.Body.String() != "Unauthorized\n" {
		t.Errorf("in no tree: %d\n%s", rw.Code, rw.Body)
	}
	for _, c := range []struct {
		header []string
		data   bool
	}{{nil, false}, {[]string{navigateHeader, "1"}, false}, {[]string{dataHeader, "1", navigateHeader, "1", frameHeader, "f"}, true}} {
		r := httptest.NewRequest(http.MethodGet, "/x", nil)
		if c.data {
			r.Method = http.MethodPost
		}
		errHeaders(c.header...)(r)
		rw := httptest.NewRecorder()
		ErrorPage(rw, r, http.StatusNotFound)
		if rw.Code != http.StatusNotFound || rw.Body.String() != "404 page not found\n" || rw.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("built by hand, %v: %d %v %q", c.header, rw.Code, rw.Header(), rw.Body)
		}
		if IsViewNavigation(r) || IsNavigation(r) != (len(c.header) == 2) || IsDataRequest(r) {
			t.Errorf("built by hand, %v: view %t, navigation %t, data %t", c.header, IsViewNavigation(r), IsNavigation(r), IsDataRequest(r))
		}
	}
	for status, want := range map[int]string{
		399: "ui.ErrorPage: status 399 is not from 400 to 599",
		600: "ui.ErrorPage: status 600 is not from 400 to 599",
	} {
		func() {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.HasPrefix(got, want) {
					t.Errorf("status %d: panic %q, want %q", status, got, want)
				}
			}()
			ErrorPage(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil), status)
		}()
	}
}

// Requirement "A middleware answers with the error page": the status is
// the middleware's choice, told to no hook and not logged, a 5xx too.
func TestErrorPageNotTold(t *testing.T) {
	h := errorPageTree(t)
	log := captureCallLog(t)
	got := recordFailuresAgain(t)
	for _, status := range []string{"404", "500", "503"} {
		rw := getPage(h, "/admin/x", errHeaders("X-Refuse", "admin", "X-Status", status))
		if strconv.Itoa(rw.Code) != status || !strings.Contains(rw.Body.String(), "admin error "+status) {
			t.Errorf("%s: %d\n%s", status, rw.Code, rw.Body)
		}
	}
	if len(got()) != 0 || log.Len() != 0 {
		t.Errorf("told %+v, log %s", got(), log)
	}
}

// Requirement "A middleware answers with the error page": a chain of a
// handler generated before ErrorPage, with no error pages, answers the
// plain status, and the process logs once that it is to be generated again.
func TestErrorPageOldChain(t *testing.T) {
	oldChainTold.Store(false)
	t.Cleanup(func() { oldChainTold.Store(false) })
	log := captureCallLog(t)
	old := &link.Middleware{Package: "example.com/errpage/old", Own: []func(http.Handler) http.Handler{errGuard("old")}}
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		behind(old, servePage(func(*http.Request) templ.Component { return text("page") }, errPages("root"))).ServeHTTP(rw, r)
	})
	for range 2 {
		if rw := getPage(h, "/x", errHeaders("X-Refuse", "old")); rw.Code != http.StatusNotFound || rw.Body.String() != "404 page not found\n" {
			t.Errorf("%d\n%s", rw.Code, rw.Body)
		}
	}
	if n := strings.Count(log.String(), "generated before ui.ErrorPage"); n != 1 || !strings.Contains(log.String(), "level=WARN") {
		t.Errorf("%d lines:\n%s", n, log)
	}
}

// The indirect form of a refusal (docs/middleware.md): the guard hands on
// a value that the admin layout answers with Fail(404), and asks for the
// page (AnswerWithPage). Every kind of page request gets the root's error
// page in place, the admin layout around the admin error page failing too;
// a view navigation runs none of its reads.
func TestErrorPageIndirectForm(t *testing.T) {
	h := errorPageTree(t)
	reads := resourceRuns.Load()
	for kind, rw := range errKinds(h, "/admin/x", "X-Hide", "admin") {
		body := rw.Body.String()
		if rw.Code != http.StatusNotFound || rw.Header().Get(pageHeader) != currentBuild() || !strings.Contains(body, "<nav>root layout</nav><p>root error 404</p>") || strings.Contains(body, "admin") {
			t.Errorf("%s: %d %v\n%s", kind, rw.Code, rw.Header(), body)
		}
	}
	if r := resourceRuns.Load() - reads; r != 0 {
		t.Errorf("reads %d run", r)
	}
}

// A request without the framework's request record, as a middleware
// wrapped outside a tree's Handler() passes it, gets the plain status, and
// the process logs the cause once, at WARN.
func TestErrorPageOutsideATreeWarnsOnce(t *testing.T) {
	unservedTold.Store(false)
	t.Cleanup(func() { unservedTold.Store(false) })
	log := captureCallLog(t)
	for range 2 {
		ErrorPage(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil), http.StatusNotFound)
	}
	const want = "ui.ErrorPage: the request is not served by a route tree's Handler, so the plain status is answered"
	if got := log.String(); strings.Count(got, want) != 1 || !strings.Contains(got, "level=WARN") {
		t.Errorf("log:\n%s", got)
	}
}
