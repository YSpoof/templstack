package ui

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

// A live connection is one HTTP request like the others: the chain runs of
// its listed items share one request record, and the cookies they set go
// out with the connection's answer, before its first frame.

// The live shards of these tests.
var (
	_ = NewShard0("uiLiveCookieTest.one", func() templ.Component { return text("<p>1</p>") }, Live())
	_ = NewShard0("uiLiveCookieTest.two", func() templ.Component { return text("<p>2</p>") }, Live())
)

// cookieConnBody lists the shards and the resources, nil for none, each
// with generation 0: a frame may follow the open frame, which these tests
// do not read.
func cookieConnBody(shards, resources []string) string {
	gens := func(names []string) string {
		var parts []string
		for _, name := range names {
			parts = append(parts, fmt.Sprintf("%q:0", name))
		}
		return strings.Join(parts, ",")
	}
	if resources == nil {
		return `{"shards":{` + gens(shards) + `}}`
	}
	return `{"shards":{` + gens(shards) + `},"resources":{` + gens(resources) + `}}`
}

// The shards and resources a connection of these tests lists, behind the
// root of newRunsTree but uiRunsTest.liveA, behind its directory a.
var (
	cookieShards    = []string{"uiLiveCookieTest.one", "uiLiveCookieTest.two"}
	cookieResources = []string{"uiRunsTest.live", "uiRunsTest.liveA"}
	cookieOpen      = `["open",["uiLiveCookieTest.one","uiLiveCookieTest.two"],[],30000,"ID",["uiRunsTest.live","uiRunsTest.liveA"]]`
)

// cookieTree is newRunsTree with the shards of these tests behind its
// root.
func cookieTree(t *testing.T, mw ...func(http.Handler) http.Handler) runsTree {
	tree := newRunsTree(t, mw...)
	for _, name := range cookieShards {
		withLink(t, shardEndpoint.key, name, tree.root)
	}
	return tree
}

// sentSession returns the token of the session cookie res sets, "" for
// none.
func sentSession(res *http.Response) string {
	for _, cookie := range res.Header.Values("Set-Cookie") {
		if v, ok := strings.CutPrefix(cookie, wireName(false, sessionCookie)+"="); ok {
			token, _, _ := strings.Cut(v, ";")
			return token
		}
	}
	return ""
}

// count returns how many of lines are line.
func count(lines []string, line string) int {
	n := 0
	for _, l := range lines {
		if l == line {
			n++
		}
	}
	return n
}

// The reported hazard at a live connect: a root middleware refreshing an
// expired access token runs once per listed item. With OncePerRequest the
// provider is asked once, every run hands on the refreshed identity and the
// new cookies go out with the connection's answer, once each. Without it
// the provider is asked once per item, the later runs fail and clear the
// cookies with header lines; every cookie set goes out, each line once,
// the record's last value of each name among them.
func TestLiveConnectTokenRefresh(t *testing.T) {
	access := "__Host-access=user-1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax"
	refresh := "__Host-refresh=new-r; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax"
	clearAccess, clearRefresh := "access=; Path=/; Max-Age=0", "refresh=; Path=/; Max-Age=0"
	setDev(t, false)
	for _, once := range []bool{true, false} {
		p := &testProvider{used: map[string]bool{}}
		var log runsLog
		cookieTree(t, refreshing(p, once, &log))
		c := connect(t, liveServer(t), cookieConnBody(cookieShards, cookieResources), expired("r"))
		line := c.next(t, 5*time.Second)
		cookies := c.res.Header.Values("Set-Cookie")
		runs := log.take()
		name := fmt.Sprintf("once %v", once)
		if c.res.StatusCode != http.StatusOK || c.res.Header.Get("Cache-Control") != "no-cache, no-transform" {
			t.Errorf("%s: %d, Cache-Control %q", name, c.res.StatusCode, c.res.Header.Get("Cache-Control"))
		}
		if once {
			if p.calls != 1 || !slices.Equal(runs, []string{"user-1", "user-1", "user-1", "user-1"}) || line != cookieOpen {
				t.Errorf("%s: provider %d, runs %q, open %s", name, p.calls, runs, line)
			}
			if want := []string{access, refresh}; !slices.Equal(cookies, want) {
				t.Errorf("%s: Set-Cookie\n%q\nwant\n%q", name, cookies, want)
			}
			continue
		}
		if p.calls != 4 || !slices.Equal(runs, []string{"user-1", "", "", ""}) {
			t.Errorf("%s: provider %d, runs %q", name, p.calls, runs)
		}
		for _, want := range []string{access, refresh, clearAccess, clearRefresh} {
			if count(cookies, want) != 1 {
				t.Errorf("%s: Set-Cookie %q, want %q once", name, cookies, want)
			}
		}
	}
}

// The runs of a connect share its record: a later run reads the cookie an
// earlier one set and the session it started, and the connection's answer
// sets both, once each. The connection belongs to the session its answer started: an
// update of its names carrying that session is taken.
func TestLiveConnectSharesTheRecord(t *testing.T) {
	setDev(t, false)
	var log runsLog
	cookieTree(t, stating(&log))
	server := liveServer(t)
	c, id := openRaw(t, server, cookieConnBody(cookieShards, nil), nil)
	later := "record same, seen 1, carried -, session same"
	if got, want := log.take(), []string{"first", later}; !slices.Equal(got, want) {
		t.Errorf("runs %q, want %q", got, want)
	}
	cookies := c.res.Header.Values("Set-Cookie")
	session := sentSession(c.res)
	if len(cookies) != 2 || cookies[0] != "__Host-seen=1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax" || session == "" {
		t.Fatalf("Set-Cookie %q", cookies)
	}
	res := postNames(t, server, `{"conn":"`+id+`","token":"`+namesToken+`","shards":{}}`, func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: wireName(false, sessionCookie), Value: session})
		r.AddCookie(&http.Cookie{Name: wireName(false, "seen"), Value: "1"})
	})
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("update with the session the connection started: %d", res.StatusCode)
	}
}

// signingOut returns a middleware that ends the session, deletes the
// cookie access with SetCookie, clears the cookie refresh with a header
// line, adds another header line and refuses with 401.
func signingOut(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		EndSession(r.Context())
		SetCookie(r.Context(), "access", "", -1)
		rw.Header().Add("Set-Cookie", "refresh=; Path=/; Max-Age=0")
		rw.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(rw, "401 unauthorized", http.StatusUnauthorized)
	})
}

// A refused item is left out of the open frame, as before; the cookies its
// chain set before refusing go out with the connection's answer, a header
// line it added but Set-Cookie does not. A run that panics sends none of
// its own cookies; the session's deletion, which any answer sends, goes
// last.
func TestLiveConnectRefusedItemCookies(t *testing.T) {
	setDev(t, false)
	cookieTree(t)
	withItemChain(t, shardEndpoint.key, "uiLiveCookieTest.two", signingOut)
	withItemChain(t, resourceEndpoint.key, "uiRunsTest.liveA", func(http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			SetCookie(r.Context(), "broken", "x", time.Hour)
			rw.Header().Add("Set-Cookie", "broken2=x")
			panic("middleware broke")
		})
	})
	captureCallLog(t)
	c := connect(t, liveServer(t), cookieConnBody(cookieShards, cookieResources), func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: wireName(false, sessionCookie), Value: strings.Repeat("A", 43)})
	})
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveCookieTest.one"],[],30000,"ID",["uiRunsTest.live"]]` {
		t.Errorf("open frame %s", line)
	}
	if c.res.StatusCode != http.StatusOK || c.res.Header.Get("WWW-Authenticate") != "" {
		t.Errorf("%d %v", c.res.StatusCode, c.res.Header)
	}
	want := []string{
		"refresh=; Path=/; Max-Age=0",
		"__Host-access=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax",
		wireName(false, sessionCookie) + "=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax",
	}
	if got := c.res.Header.Values("Set-Cookie"); !slices.Equal(got, want) {
		t.Errorf("Set-Cookie\n%q\nwant\n%q", got, want)
	}
}

// Every chain of a connection runs before its answer's header: an item
// added later comes in an update of its names, an HTTP request of its own,
// whose answer carries the cookies its chains set.
func TestLiveNamesUpdateCookies(t *testing.T) {
	setDev(t, false)
	cookieTree(t)
	withItemChain(t, shardEndpoint.key, "uiLiveCookieTest.two", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			SetCookie(r.Context(), "later", "1", time.Hour)
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	c, id := openRaw(t, server, cookieConnBody(cookieShards[:1], nil), nil)
	if cookies := c.res.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Errorf("connect: Set-Cookie %q", cookies)
	}
	res := postNames(t, server, `{"conn":"`+id+`","token":"`+namesToken+`","shards":{"uiLiveCookieTest.one":0,"uiLiveCookieTest.two":0}}`, nil)
	if got := res.Header.Values("Set-Cookie"); res.StatusCode != http.StatusNoContent || !slices.Equal(got, []string{"__Host-later=1; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax"}) {
		t.Errorf("update: %d, Set-Cookie %q", res.StatusCode, got)
	}
}
