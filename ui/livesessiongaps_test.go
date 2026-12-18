package ui

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// An update of a connection's names whose chain ends the session the
// connection belongs to: the answer tells the page to connect again
// (X-Templstack-Live: reconnect), and what its status is.
func TestLiveNamesSessionEndedStatus(t *testing.T) {
	setDev(t, false)
	withItemChain(t, eventKey, "uiNamesTest:new", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			EndSession(r.Context())
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	c, id := openRaw(t, server, namesBody("", nil, "uiNamesTest:old"), withSession(plantedToken))
	res := postNames(t, server, namesBody(id, nil, "uiNamesTest:new"), withSession(plantedToken))
	if res.StatusCode != http.StatusConflict || res.Header.Get(liveSessionHeader) != "reconnect" {
		t.Errorf("answer %d, X-Templstack-Live %q; want 409 and reconnect (docs/middleware.md)", res.StatusCode, res.Header.Get(liveSessionHeader))
	}
	for line := c.next(t, 5*time.Second); line != `["reconnect"]`; line = c.next(t, 5*time.Second) {
		if !strings.HasPrefix(line, `["names",`) {
			t.Fatalf("%s, want the reconnect frame", line)
		}
	}
}

// A connect whose chain starts a session carries X-Templstack-Live:
// reconnect with the session's cookie, in the answer's header before the
// open frame, so the page connects again with the session; a connect that
// starts none, or whose chain ends no session the request carried, carries
// none.
func TestLiveConnectSessionHeader(t *testing.T) {
	setDev(t, false)
	for _, c := range []struct {
		name   string
		chain  func(next http.Handler) http.Handler
		edit   func(r *http.Request)
		reconn bool
	}{
		{"starts a session", func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				StartSession(r.Context(), time.Hour)
				next.ServeHTTP(rw, r)
			})
		}, nil, true},
		{"ends a carried session", func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				EndSession(r.Context())
				next.ServeHTTP(rw, r)
			})
		}, withSession(plantedToken), true},
		{"ends no session", func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				EndSession(r.Context())
				next.ServeHTTP(rw, r)
			})
		}, nil, false},
		{"reads the session", func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				Session(r.Context())
				next.ServeHTTP(rw, r)
			})
		}, withSession(plantedToken), false},
	} {
		cookieTree(t)
		withItemChain(t, shardEndpoint.key, "uiLiveCookieTest.one", c.chain)
		conn := connect(t, liveServer(t), cookieConnBody(cookieShards[:1], nil), c.edit)
		line := conn.next(t, 5*time.Second)
		got := conn.res.Header.Get(liveSessionHeader)
		if (got == "reconnect") != c.reconn || (got != "" && got != "reconnect") || !strings.HasPrefix(line, `["open"`) {
			t.Errorf("%s: X-Templstack-Live %q, first line %s; want reconnect %v", c.name, got, line, c.reconn)
		}
		if started := c.name == "starts a session"; started && (sentSession(conn.res) == "" || !slices.ContainsFunc(conn.res.Header.Values("Set-Cookie"), func(v string) bool { return strings.Contains(v, "Max-Age=3600") })) {
			t.Errorf("%s: Set-Cookie %q", c.name, conn.res.Header.Values("Set-Cookie"))
		}
	}
}
