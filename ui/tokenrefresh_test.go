package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// The reported hazard: a root middleware that refreshes an expired access
// token at an identity provider runs again for each resource of a page
// data request, with the same expired cookie; the provider, which revokes
// a refresh token used twice, fails the second run, whose clearing of the
// cookies goes out with the page's answer and signs the visitor out.

// testProvider stands for an identity provider: a refresh token works
// once; used again, it fails (a provider's reuse detection).
type testProvider struct {
	mu    sync.Mutex
	used  map[string]bool
	calls int
}

// refresh returns the identity of a new access token for the refresh token,
// or false when it was used before.
func (p *testProvider) refresh(token string) (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.used[token] {
		return "", false
	}
	p.used[token] = true
	return fmt.Sprintf("user-%d", p.calls), true
}

// refreshKey is the key of the identity refreshing keeps.
type refreshKey struct{}

// refreshing returns a root middleware that hands on the identity of the
// access cookie the request carries, refreshing it at p when it is
// "expired": on success it sets the new cookies, on a failure it clears
// them with header lines, as the reporting application did. With once,
// the refresh is done once per request (OncePerRequest). Each run adds the
// identity it hands on to l.
func refreshing(p *testProvider, once bool, l *runsLog) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			identity := func() string {
				access, err := r.Cookie("access")
				if err == nil && access.Value != "expired" {
					return access.Value
				}
				refresh, err := r.Cookie("refresh")
				if err != nil {
					return ""
				}
				id, ok := p.refresh(refresh.Value)
				if !ok {
					rw.Header().Add("Set-Cookie", "access=; Path=/; Max-Age=0")
					rw.Header().Add("Set-Cookie", "refresh=; Path=/; Max-Age=0")
					return ""
				}
				SetCookie(r.Context(), "access", id, time.Hour)
				SetCookie(r.Context(), "refresh", "new-"+refresh.Value, 30*24*time.Hour)
				return id
			}
			var id string
			if once {
				id = OncePerRequest(r.Context(), refreshKey{}, identity)
			} else {
				id = identity()
			}
			l.add(id)
			next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), runsIdentityKey{}, id)))
		})
	}
}

// expired sends an expired access token with the refresh token.
func expired(refresh string) func(r *http.Request) {
	return func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: "access", Value: "expired"})
		r.AddCookie(&http.Cookie{Name: "refresh", Value: refresh})
	}
}

// signedOut reports whether the answer clears the access cookie.
func signedOut(rw *httptest.ResponseRecorder) bool {
	return slices.Contains(rw.Result().Header.Values("Set-Cookie"), "access=; Path=/; Max-Age=0")
}

// Without OncePerRequest the refresh runs twice in a page data request, a
// view navigation and a call whose answer carries a riding resource: the
// documented behaviour. The second run fails, the resource reads as no one
// and, but for the rider's run, whose writer goes nowhere, the answer
// clears the cookies. With it the provider is asked once, every run hands
// on the same identity and nothing is cleared.
func TestTokenRefreshOncePerRequest(t *testing.T) {
	read := "[" + runsRead1("uiRunsTest.root") + "]"
	for _, once := range []bool{false, true} {
		p := &testProvider{used: map[string]bool{}}
		var log runsLog
		tree := newRunsTree(t, refreshing(p, once, &log))
		for _, c := range []struct {
			name, item string
			do         func(refresh string) *httptest.ResponseRecorder
			cleared    bool
		}{
			{"page data request", `[["t","user-1"]]`, func(refresh string) *httptest.ResponseRecorder {
				return postData(dataHandler(t, tree.pages), "/posts/3", read, expired(refresh))
			}, true},
			{"view navigation", `"r":[["uiRunsTest.root",["1"],"t","user\u002d1"]]`, func(refresh string) *httptest.ResponseRecorder {
				vh := viewNavHandler(t, tree.pages) // after dataHandler, which names another view
				_, frame := navigation(vh, "/posts/3", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "access", Value: "user-0"}) })
				log.take()
				return postView(vh, "/posts/3", read, frame, "", expired(refresh))
			}, true},
			{"riding resource", `"resources":[["t","user-1"]]`, func(refresh string) *httptest.ResponseRecorder {
				return postCallTo(Assets(), "uiRunsTest.add", rideBody(`[]`, runsRead1("uiRunsTest.root")), expired(refresh))
			}, false},
		} {
			p.calls = 0
			rw := c.do(c.name[:4])
			runs := log.take()
			name := fmt.Sprintf("%s, once %v", c.name, once)
			if rw.Code != http.StatusOK {
				t.Errorf("%s: %d %q", name, rw.Code, rw.Body)
				continue
			}
			if !once {
				if p.calls != 2 || !slices.Equal(runs, []string{"user-1", ""}) || signedOut(rw) != c.cleared || strings.Contains(rw.Body.String(), c.item) {
					t.Errorf("%s: provider %d, runs %q, signed out %v\n%s", name, p.calls, runs, signedOut(rw), rw.Body)
				}
				continue
			}
			if p.calls != 1 || !slices.Equal(runs, []string{"user-1", "user-1"}) || signedOut(rw) || !strings.Contains(rw.Body.String(), c.item) {
				t.Errorf("%s: provider %d, runs %q, signed out %v\n%s", name, p.calls, runs, signedOut(rw), rw.Body)
			}
			if got := rw.Result().Header.Values("Set-Cookie"); !slices.Contains(got, "__Host-access=user-1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax") {
				t.Errorf("%s: Set-Cookie %q", name, got)
			}
		}
	}
}

// Two HTTP requests never share a kept value: each refreshes once.
func TestTokenRefreshTwoRequests(t *testing.T) {
	p := &testProvider{used: map[string]bool{}}
	var log runsLog
	tree := newRunsTree(t, refreshing(p, true, &log))
	h := dataHandler(t, tree.pages)
	read := "[" + runsRead1("uiRunsTest.root") + "]"
	for i, refresh := range []string{"r1", "r2"} {
		if rw := postData(h, "/posts/3", read, expired(refresh)); rw.Code != http.StatusOK {
			t.Fatalf("%s: %d %q", refresh, rw.Code, rw.Body)
		}
		want := fmt.Sprintf("user-%d", i+1)
		if runs := log.take(); !slices.Equal(runs, []string{want, want}) || p.calls != i+1 {
			t.Errorf("%s: runs %q, provider %d", refresh, runs, p.calls)
		}
	}
}
