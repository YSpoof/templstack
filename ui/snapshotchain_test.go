package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// snapCalls counts the returns of ui.SnapshotVisitor in snapChain.
var snapCalls atomic.Int64

// snapChain is a directory's middleware that names the visitor for
// snapshots, as an application with a session cookie of its own does, on a
// request marked X-Snap: 1 (so the same request is sent without the call).
func snapChain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Snap") == "1" {
			SnapshotVisitor(r.Context(), "u1")
			snapCalls.Add(1)
		}
		next.ServeHTTP(rw, r)
	})
}

// snapMark marks a request for snapChain's call.
func snapMark(r *http.Request) { r.Header.Set("X-Snap", "1") }

// visitorElement matches the visitor's tag in a page's script element, the
// space before it included.
var visitorElement = regexp.MustCompile(` data-templstack-visitor="([^"]*)"`)

// visitorTagOf returns the visitor's tag a page names in its script
// element.
func visitorTagOf(page string) string {
	m := visitorElement.FindStringSubmatch(page)
	if m == nil {
		return ""
	}
	return m[1]
}

// sameAnswer reports whether a and b are the same answer: status, header
// and body, the render's token and the visitor's tag aside.
func sameAnswer(a, b *httptest.ResponseRecorder) bool {
	body := func(rw *httptest.ResponseRecorder) string {
		return visitorElement.ReplaceAllString(renderToken.ReplaceAllString(rw.Body.String(), "TOKEN"), "")
	}
	return a.Code == b.Code && reflect.DeepEqual(a.Header(), b.Header()) && body(a) == body(b)
}

// Scenario "SnapshotVisitor in a directory's middleware, outside a page
// render": a chain that names the visitor runs on the resource endpoint, in
// a page data request, in a view navigation and on the riders of a
// procedure's and a form's answer without a panic, and the answer is the
// one of the same request without the call: the same status, header (no
// Set-Cookie, nothing written) and body. A view navigation names the
// visitor the page on screen was rendered for, so the page's frame matches.
func TestSnapshotVisitorInChainOutsideARender(t *testing.T) {
	m := withResourceChain(t, "uiCtxTest.read", snapChain)
	s := newCtxServer(t, func(h http.Handler) http.Handler { return h }, m)
	for _, p := range ctxPaths {
		if p.name == "inline render" {
			continue
		}
		t.Run(p.name, func(t *testing.T) {
			told := recordFailures(t)
			plain := p.send(s, "x", nil)
			calls := snapCalls.Load()
			edit := snapMark
			if p.name == "view navigation" {
				get, _ := navigation(s.page, "/posts/x", snapMark)
				tag := visitorTagOf(get.Body.String())
				if tag == "" {
					t.Fatalf("the page of the visitor names no tag:\n%s", get.Body)
				}
				calls = snapCalls.Load()
				edit = func(r *http.Request) {
					snapMark(r)
					r.Header.Set(visitorHeader, tag)
				}
			}
			named := p.send(s, "x", edit)
			if snapCalls.Load() == calls {
				t.Fatal("the middleware did not call SnapshotVisitor")
			}
			if !sameAnswer(plain, named) || len(setCookies(named)) != 0 {
				t.Errorf("%d %v\n%s\nwithout the call: %d %v\n%s", named.Code, named.Header(), named.Body, plain.Code, plain.Header(), plain.Body)
			}
			if len(told()) != 0 {
				t.Errorf("told %v", told())
			}
		})
	}
}

// A view navigation to a page whose chain names a visitor, sent as from a
// page of no visitor (X-Templstack-Visitor empty), is answered as the page's
// GET navigation: the visitors differ, so the browser shows the server's
// page and the snapshots of one visitor are not restored into another's.
func TestSnapshotVisitorInChainViewNavigationOfAnotherVisitor(t *testing.T) {
	m := withResourceChain(t, "uiCtxTest.read", snapChain)
	s := newCtxServer(t, func(h http.Handler) http.Handler { return h }, m)
	get, _ := navigation(s.page, "/posts/x", snapMark)
	got := postView(s.page, "/posts/x", `[["uiCtxTest.read",["x"]]]`, s.frame, "", snapMark)
	if !samePage(got, get) || got.Code != http.StatusOK {
		t.Errorf("%d %v\n%s\nthe GET navigation:\n%s", got.Code, got.Header(), got.Body, get.Body)
	}
}

// At a live connect that lists a resource the resource's chain runs, once,
// with the request: a chain that names the visitor returns without a panic,
// and the open frame is the one of the same connection without the call.
func TestSnapshotVisitorInChainAtLiveConnect(t *testing.T) {
	withResourceChain(t, "uiCtxTest.read", snapChain)
	server := liveServer(t)
	body := resourcesBody(-1, "aud-", "uiCtxTest.read")
	want := ""
	for _, c := range []struct {
		name string
		edit func(r *http.Request)
	}{{"without the call", nil}, {"with the call", snapMark}} {
		calls := snapCalls.Load()
		line := withoutConnID(connect(t, server, body, c.edit).next(t, 5*time.Second))
		if c.edit != nil && snapCalls.Load() == calls {
			t.Errorf("%s: the middleware did not call SnapshotVisitor", c.name)
		}
		if want == "" {
			want = line
		}
		if line != want || !strings.Contains(line, `"uiCtxTest.read"`) {
			t.Errorf("%s: open frame %s, want %s", c.name, line, want)
		}
	}
}

// Scenario "A wrapper around Handler()": it runs before the framework's
// request record exists, so SnapshotVisitor in it panics, naming itself and
// saying the context belongs to no request the framework serves, before any
// answer is written.
func TestSnapshotVisitorInWrapperPanics(t *testing.T) {
	s := newCtxServer(t, func(h http.Handler) http.Handler { return h }, nil)
	wrap := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			SnapshotVisitor(r.Context(), "u1")
			h.ServeHTTP(rw, r)
		})
	}
	for name, h := range map[string]http.Handler{"Assets": wrap(Assets()), "a page": wrap(s.page)} {
		rw := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/posts/x", nil)
		msg := func() (msg string) {
			defer func() { msg = fmt.Sprint(recover()) }()
			h.ServeHTTP(rw, r)
			return "no panic"
		}()
		if !strings.HasPrefix(msg, "ui.SnapshotVisitor: the context belongs to no request the framework serves") || rw.Body.Len() != 0 || len(rw.Header()) != 0 {
			t.Errorf("%s: %q, body %q, header %v", name, msg, rw.Body, rw.Header())
		}
	}
}
