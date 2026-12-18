package ui

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The live shards of the failing runs: uiLiveCookieTest.a0 is checked
// first; its audience panics while auditPanics is set.
var auditPanics atomic.Bool

var _ = NewShard0("uiLiveCookieTest.a0", func() templ.Component { return text("<p>0</p>") }, Live(Audience(func(ctx context.Context) string {
	if auditPanics.Load() {
		panic("audience broke")
	}
	return ""
})))

// A run that fails after its chain's middleware refreshed the token in
// OncePerRequest drops its own cookies, but not those of the kept refresh:
// the later runs reuse the kept identity without setting them again, so
// the connection's answer carries them once and the provider is asked once.
func TestLiveConnectFailedRunKeepsTheRefresh(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	access := "__Host-access=user-1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax"
	refresh := "__Host-refresh=new-r; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax"
	panicking := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("middleware broke") })
	}
	for _, c := range []struct {
		name     string
		audience bool
	}{{"audience panics", true}, {"chain panics", false}} {
		p := &testProvider{used: map[string]bool{}}
		var log runsLog
		tree := cookieTree(t, refreshing(p, true, &log))
		first := tree.root
		if !c.audience {
			first = &link.Middleware{Parent: tree.root, Package: "test runs/failing", Own: []func(http.Handler) http.Handler{panicking}}
		}
		withLink(t, shardEndpoint.key, "uiLiveCookieTest.a0", first)
		auditPanics.Store(c.audience)
		conn := connect(t, liveServer(t), cookieConnBody(append([]string{"uiLiveCookieTest.a0"}, cookieShards...), cookieResources), expired("r"))
		line := conn.next(t, 5*time.Second)
		auditPanics.Store(false)
		if line != cookieOpen {
			t.Errorf("%s: open %s", c.name, line)
		}
		if got, want := conn.res.Header.Values("Set-Cookie"), []string{access, refresh}; p.calls != 1 || !slices.Equal(got, want) {
			t.Errorf("%s: provider %d, Set-Cookie\n%q\nwant\n%q", c.name, p.calls, got, want)
		}
	}
}

// An update of a connection's names whose chain starts a session is
// answered 409 with the session's cookie, and the connection keeps its
// names: the page connects again with the new session, and an EndSession
// of it leaves no connection of this one listening for it.
func TestLiveNamesUpdateStartsASession(t *testing.T) {
	setDev(t, false)
	cookieTree(t)
	withItemChain(t, shardEndpoint.key, "uiLiveCookieTest.two", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			StartSession(r.Context(), time.Hour)
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	c, id := openRaw(t, server, liveBody(cookieShards[0]), nil)
	res := postNames(t, server, namesBody(id, cookieShards), nil)
	token := sentSession(res)
	if res.StatusCode != http.StatusConflict || token == "" {
		t.Fatalf("update: %d, Set-Cookie %q", res.StatusCode, res.Header.Values("Set-Cookie"))
	}
	c.nothingWithin(t, 100*time.Millisecond)
	if conn := liveByID(id); conn == nil || !slices.Equal(conn.names, cookieShards[:1]) || conn.session != "" {
		t.Errorf("connection after the update: %+v", conn)
	}
	if rw := postCallTo(Assets(), "uiLiveTest.end", "[]", withSession(token)); rw.Code != http.StatusOK {
		t.Fatalf("end: %d %q", rw.Code, rw.Body)
	}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if left := hub.bySession[sessionID(false, token)]; len(left) != 0 {
		t.Errorf("%d connections of the ended session", len(left))
	}
}

// A check whose chain answers 5xx is a failed run, as on the endpoints:
// its item is left out and its cookies, set or added as lines, are not
// sent; but the deletion of the session cookie, which any answer sends.
func TestLiveConnectServerErrorRun(t *testing.T) {
	setDev(t, false)
	cookieTree(t)
	withItemChain(t, shardEndpoint.key, "uiLiveCookieTest.two", func(http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			SetCookie(r.Context(), "half", "x", time.Hour)
			EndSession(r.Context())
			rw.Header().Add("Set-Cookie", "line=x")
			http.Error(rw, "502 bad gateway", http.StatusBadGateway)
		})
	})
	c := connect(t, liveServer(t), cookieConnBody(cookieShards, nil), withSession(plantedToken))
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveCookieTest.one"],[],30000,"ID"]` {
		t.Errorf("open frame %s", line)
	}
	if got, want := c.res.Header.Values("Set-Cookie"), []string{"__Host-session=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax"}; !slices.Equal(got, want) {
		t.Errorf("Set-Cookie %q, want %q", got, want)
	}
}

// manyShards are liveMaxNames live shards, for a connection that lists the
// most names.
var manyShards = func() []string {
	var names []string
	for i := range liveMaxNames {
		name := fmt.Sprintf("uiLiveCookieTest.many%02d", i)
		NewShard0(name, func() templ.Component { return text("<p>m</p>") }, Live())
		names = append(names, name)
	}
	return names
}()

// A middleware that sets a fresh value on every run, with SetCookie and as
// header lines of two paths, sends one line per cookie at a connection of
// the most names: the last value of each, the lines in the order of their
// last run.
func TestLiveConnectOneLinePerCookie(t *testing.T) {
	setDev(t, false)
	var runs atomic.Int64
	tree := newRunsTree(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			n := runs.Add(1)
			SetCookie(r.Context(), "fresh", fmt.Sprint(n), time.Hour)
			rw.Header().Add("Set-Cookie", fmt.Sprintf("sid=%d; Path=/", n))
			rw.Header().Add("Set-Cookie", fmt.Sprintf("sid=%d; Path=/sub", n))
			next.ServeHTTP(rw, r)
		})
	})
	for _, name := range manyShards {
		withLink(t, shardEndpoint.key, name, tree.root)
	}
	c := connect(t, liveServer(t), cookieConnBody(manyShards, nil), nil)
	c.next(t, 5*time.Second)
	want := []string{"sid=64; Path=/", "sid=64; Path=/sub", "__Host-fresh=64; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax"}
	if got := c.res.Header.Values("Set-Cookie"); runs.Load() != 64 || !slices.Equal(got, want) {
		t.Errorf("runs %d, Set-Cookie (%d lines) %.300q, want %q", runs.Load(), len(got), got, want)
	}
}

// The live shards of a session ended at connect: each one's audience is
// the session its check sees.
var endedShards = func() []string {
	var names []string
	for _, name := range []string{"uiLiveCookieTest.e1", "uiLiveCookieTest.e2", "uiLiveCookieTest.e3"} {
		NewShard0(name, func() templ.Component { return text("<p>e</p>") }, Live(Audience(func(ctx context.Context) string { return Session(ctx) })))
		names = append(names, name)
	}
	return names
}()

// A session ended at connect by the chain of one item, the second checked:
// every item stays on the connection; the one checked before keeps the
// audience of the ended session (docs/liveshards.md, the gaps), the ending
// one and those after it have none; the connection belongs to no session,
// and the answer deletes the session cookie.
func TestLiveConnectSessionEnded(t *testing.T) {
	setDev(t, false)
	withItemChain(t, shardEndpoint.key, endedShards[1], func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			EndSession(r.Context())
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	c, id := openRaw(t, server, liveBody(endedShards...), withSession(plantedToken))
	if token, cookies := sentSession(c.res), c.res.Header.Values("Set-Cookie"); token != "" || len(cookies) != 1 {
		t.Errorf("Set-Cookie %q", cookies)
	}
	conn := liveByID(id)
	hub.mu.Lock()
	defer hub.mu.Unlock()
	want := map[string]string{endedShards[0]: sessionID(false, plantedToken)}
	if conn == nil || !slices.Equal(conn.names, endedShards) || !maps.Equal(conn.audiences, want) || conn.session != "" {
		t.Errorf("connection %+v, want the names %q, the audiences %q, no session", conn, endedShards, want)
	}
}

// A chain that hands the check on from a goroutine of its own after its
// handler returned (http.TimeoutHandler past its deadline does): the item
// is left out, and what the late run gives is ignored (run with -race).
// The goroutine waits by sleeping, which orders nothing for the race
// detector: whatever the timing, a late run that writes the check's result
// unguarded is reported.
func TestLiveConnectLateHandOn(t *testing.T) {
	setDev(t, false)
	done := make(chan struct{})
	withItemChain(t, shardEndpoint.key, endedShards[0], func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			go func() {
				defer close(done)
				time.Sleep(50 * time.Millisecond)
				next.ServeHTTP(rw, r)
			}()
		})
	})
	c := connect(t, liveServer(t), liveBody(endedShards[0], endedShards[2]), nil)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveCookieTest.e3"],[],30000,"ID"]` {
		t.Errorf("open frame %s", line)
	}
	<-done
}
