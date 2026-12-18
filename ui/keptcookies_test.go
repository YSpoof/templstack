package ui

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The items of these tests: a resource whose chain answers 500 and a
// procedure that panics, after the root's middleware ran.
var (
	_ = NewResource0("uiKeptTest.fails", func(cx *Cx) (int, error) { return 1, nil })
	_ = NewProc0("uiKeptTest.panics", func(cx *Cx) int { panic("procedure broke") })
)

// The cookies of the kept refresh of these tests, and the one a middleware
// sets outside OncePerRequest.
const (
	keptAccess  = "__Host-access=user-1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax"
	keptRefresh = "__Host-refresh=new-r; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax"
)

// setsDirect is a middleware that sets a cookie outside OncePerRequest.
func setsDirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		SetCookie(r.Context(), "direct", "1", time.Hour)
		next.ServeHTTP(rw, r)
	})
}

// An answer of 500 after a root middleware refreshed the token inside
// OncePerRequest carries the refresh's cookies, which no later request can
// set again (the provider revoked the used token), but not the cookie the
// middleware set outside it: a resource endpoint whose function fails and
// a procedure that panics.
//
// The resource endpoint answers a failed read inside its 200: its 500 is
// its chain's, a middleware behind the root that answers it.
func TestKeptCookiesOnAFailedAnswer(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	for _, c := range []struct {
		name string
		do   func() (int, []string)
	}{
		{"resource endpoint", func() (int, []string) {
			r := httptest.NewRequest(http.MethodPost, resourcePath+"uiKeptTest.fails", strings.NewReader(`[[]]`))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set(requestHeader, "1")
			r.Header.Set("Sec-Fetch-Site", "same-origin")
			expired("r")(r)
			rw := serveRecorded(r, newResourceHandler().ServeHTTP)
			return rw.Code, setCookies(rw)
		}},
		{"procedure", func() (int, []string) {
			rw := postCallTo(Assets(), "uiKeptTest.panics", `[]`, expired("r"))
			return rw.Code, setCookies(rw)
		}},
	} {
		p := &testProvider{used: map[string]bool{}}
		var log runsLog
		tree := newRunsTree(t, refreshing(p, true, &log), setsDirect)
		failing := func(http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
				http.Error(rw, "500 internal server error", http.StatusInternalServerError)
			})
		}
		withLink(t, resourceEndpoint.key, "uiKeptTest.fails", &link.Middleware{Parent: tree.root, Package: "test kept/failing", Own: []func(http.Handler) http.Handler{failing}})
		withLink(t, procEndpoint.key, "uiKeptTest.panics", tree.root)
		code, got := c.do()
		if want := []string{keptAccess, keptRefresh}; code != http.StatusInternalServerError || !slices.Equal(got, want) || p.calls != 1 {
			t.Errorf("%s: %d, provider %d, Set-Cookie\n%q\nwant 500, 1,\n%q", c.name, code, p.calls, got, want)
		}
	}
}

// A live connection whose every check fails after the kept refresh (each
// item's chain panics) keeps no item, and its answer still carries the
// refresh's cookies once, not the one set outside OncePerRequest.
func TestKeptCookiesOnARefusedLiveConnect(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	p := &testProvider{used: map[string]bool{}}
	var log runsLog
	panicking := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("middleware broke") })
	}
	cookieTree(t, refreshing(p, true, &log), setsDirect, panicking)
	conn := connect(t, liveServer(t), cookieConnBody(cookieShards, cookieResources), expired("r"))
	conn.next(t, 5*time.Second)
	if got, want := conn.res.Header.Values("Set-Cookie"), []string{keptAccess, keptRefresh}; p.calls != 1 || !slices.Equal(got, want) {
		t.Errorf("provider %d, Set-Cookie\n%q\nwant\n%q", p.calls, got, want)
	}
}
