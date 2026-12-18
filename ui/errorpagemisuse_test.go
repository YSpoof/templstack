package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// errChainTree serves the pages /x (behind a root directory whose
// middleware is rootOwn) and /admin/x (behind admin below it, whose
// middleware is adminOwn), each with the error pages of its directory and
// the root layout, as errorPageTree does; nil middleware hands on.
func errChainTree(t *testing.T, rootOwn, adminOwn func(http.Handler) http.Handler) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	pass := func(next http.Handler) http.Handler { return next }
	rootOwn, adminOwn = orPass(rootOwn, pass), orPass(adminOwn, pass)
	root := &link.Middleware{Package: "example.com/errchain", Own: []func(http.Handler) http.Handler{rootOwn}, ErrorPages: errPages("root")}
	admin := &link.Middleware{Parent: root, Package: "example.com/errchain/admin", Own: []func(http.Handler) http.Handler{adminOwn}, ErrorPages: errPages("admin", "root")}
	page := func(name string) func(*http.Request) templ.Component {
		return func(*http.Request) templ.Component { return Wrap(errRootLayout, text("<p>"+name+" page</p>")) }
	}
	mux := http.NewServeMux()
	for path, h := range map[string]http.Handler{
		"/x":       behind(root, servePage(page("root"), errPages("root"))),
		"/admin/x": behind(admin, servePage(page("admin"), errPages("admin", "root"))),
	} {
		mux.Handle("GET "+path, h)
		mux.Handle("HEAD "+path, h)
		mux.Handle("POST "+path, formPost(h))
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// orPass returns f, or pass when f is nil.
func orPass(f, pass func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	if f == nil {
		return pass
	}
	return f
}

// refusingWith returns a middleware that runs before and then answers with
// ErrorPage of each of statuses in turn.
func refusingWith(before func(w http.ResponseWriter), statuses ...int) func(http.Handler) http.Handler {
	return func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if before != nil {
				before(w)
			}
			for _, status := range statuses {
				ErrorPage(w, r, status)
			}
		})
	}
}

// misuseKinds sends the three page requests of /admin/x of h: a document
// load, a navigation in place and a view navigation.
func misuseKinds(h http.Handler) map[string]*httptest.ResponseRecorder {
	return errKinds(h, "/admin/x")
}

// A middleware that calls ErrorPage twice is answered by the first, once:
// the second call writes nothing and logs one warning for the request, so
// the page is not doubled, whatever the second status.
func TestErrorPageCalledTwice(t *testing.T) {
	log := captureCallLog(t)
	h := errChainTree(t, nil, refusingWith(nil, http.StatusNotFound, http.StatusServiceUnavailable))
	kinds := misuseKinds(h)
	for kind, rw := range kinds {
		if body := rw.Body.String(); rw.Code != http.StatusNotFound || strings.Count(body, "admin error") != 1 || !strings.Contains(body, "admin error 404") {
			t.Errorf("%s: %d\n%s", kind, rw.Code, body)
		}
	}
	if n := strings.Count(log.String(), "ui.ErrorPage: called again for a request it already answered"); n != len(kinds) || !strings.Contains(log.String(), "level=WARN") {
		t.Errorf("%d warnings for %d requests\n%s", n, len(kinds), log)
	}
}

// A middleware that wrote a status first keeps it: ErrorPage after
// WriteHeader(418) answers the error page under 418, headers set by it
// after that are too late, and after a body write (an implicit 200) the
// error page follows the body with that 200. Neither panics.
func TestErrorPageAfterTheMiddlewareWrote(t *testing.T) {
	for _, k := range []struct {
		what   string
		before func(w http.ResponseWriter)
		status int
		prefix string
	}{
		{"a header", func(w http.ResponseWriter) { w.Header().Set("X-Early", "1"); w.WriteHeader(http.StatusTeapot) }, http.StatusTeapot, ""},
		{"a body", func(w http.ResponseWriter) { io.WriteString(w, "early") }, http.StatusOK, "early"},
	} {
		h := errChainTree(t, nil, refusingWith(k.before, http.StatusNotFound))
		for kind, rw := range misuseKinds(h) {
			if body := rw.Body.String(); rw.Code != k.status || !strings.HasPrefix(body, k.prefix) || !strings.Contains(body, "admin error 404") {
				t.Errorf("after %s, %s: %d\n%s", k.what, kind, rw.Code, body)
			}
		}
	}
}

// With ui.AnswerWithPage called earlier by an outer middleware of the same
// chain, the error page of an inner middleware still shows in place for a
// view navigation: the same answer as without the call, no read run.
func TestErrorPageAfterAnswerWithPage(t *testing.T) {
	asking := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			AnswerWithPage(r.Context())
			next.ServeHTTP(w, r)
		})
	}
	refuse := refusingWith(nil, http.StatusNotFound)
	want := misuseKinds(errChainTree(t, nil, refuse))["view navigation"]
	reads := resourceRuns.Load()
	got := misuseKinds(errChainTree(t, asking, refuse))["view navigation"]
	if got.Code != http.StatusNotFound || !strings.Contains(got.Body.String(), "admin error 404") || !samePage(got, want) {
		t.Errorf("%d %v\n%s\nwithout the call: %d\n%s", got.Code, got.Header(), got.Body, want.Code, want.Body)
	}
	if r := resourceRuns.Load() - reads; r != 0 {
		t.Errorf("reads %d run", r)
	}
}

// A HEAD request is answered as the GET is: the status, the headers and the
// error page (net/http drops the body of a HEAD on the wire).
func TestErrorPageHead(t *testing.T) {
	h := errChainTree(t, nil, refusingWith(nil, http.StatusNotFound))
	get := getPage(h, "/admin/x", nil)
	head := httptest.NewRecorder()
	h.ServeHTTP(head, httptest.NewRequest(http.MethodHead, "/admin/x", nil))
	if head.Code != http.StatusNotFound || !samePage(head, get) || !reflect.DeepEqual(head.Header(), get.Header()) {
		t.Errorf("HEAD: %d %v\n%s\nGET: %d %v", head.Code, head.Header(), head.Body, get.Code, get.Header())
	}
	if get.Header().Get(pageHeader) != currentBuild() {
		t.Errorf("GET: %v", get.Header())
	}
}

// A guard that answers 503 sends no Retry-After and the page's cache
// headers (private, no-cache; no-store for a view navigation), as for any
// other status, and tells no error hook: it is the guard's choice, as
// Fail's.
func TestErrorPage503Headers(t *testing.T) {
	got := recordFailuresAgain(t)
	h := errChainTree(t, nil, refusingWith(nil, http.StatusServiceUnavailable))
	for kind, rw := range misuseKinds(h) {
		want := "private, no-cache"
		if kind == "view navigation" {
			want = "no-store"
		}
		if rw.Code != http.StatusServiceUnavailable || rw.Header().Get("Retry-After") != "" || rw.Header().Get("Cache-Control") != want || !strings.Contains(rw.Body.String(), "admin error 503") {
			t.Errorf("%s: %d %v", kind, rw.Code, rw.Header())
		}
	}
	if len(got()) != 0 {
		t.Errorf("told %+v", got())
	}
}
