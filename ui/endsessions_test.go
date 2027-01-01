package ui

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// A sign-in that returns what the application stores: the session's id.
var _ = NewProc0("uiEndSessionsTest.signIn", func(cx *Cx) string {
	StartSession(cx, 0)
	return Session(cx)
})

// tokenFrom returns a session token that starts with the letter c: 32 bytes in
// strict base64url.
func tokenFrom(c string) string { return strings.Repeat(c, 42) + "A" }

// wantReconnect checks that c gets the reconnect frame and ends.
func wantReconnect(t *testing.T, what string, c *liveConnection) {
	t.Helper()
	if line := c.next(t, 5*time.Second); line != `["reconnect"]` {
		t.Errorf("%s: %q, want the reconnect frame", what, line)
	}
	if line := c.next(t, 5*time.Second); line != "" {
		t.Errorf("%s: %q after the reconnect frame", what, line)
	}
}

// EndSessions ends every connection of the ids it is given, outside any
// request, and none of another session or of no session; an unknown id, an
// empty one and no id at all end nothing.
func TestEndSessions(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	open := func(edit func(r *http.Request)) *liveConnection {
		c, _ := openRaw(t, server, liveBody("uiLiveTest.public"), edit)
		return c
	}
	a, b, stays := tokenFrom("F"), tokenFrom("G"), tokenFrom("H")
	a1, a2, b1 := open(withSession(a)), open(withSession(a)), open(withSession(b))
	other, none := open(withSession(stays)), open(nil)

	EndSessions()
	EndSessions("", sessionID(false, tokenFrom("I")), a) // a is a token, never an id
	for _, c := range []*liveConnection{a1, b1, other, none} {
		c.nothingWithin(t, 50*time.Millisecond)
	}

	idA, idB := sessionID(false, a), sessionID(false, b)
	EndSessions(idA, "", idB, idA)
	wantReconnect(t, "first of A", a1)
	wantReconnect(t, "second of A", a2)
	wantReconnect(t, "B", b1)
	other.nothingWithin(t, 200*time.Millisecond)
	none.nothingWithin(t, 50*time.Millisecond)

	// It ends connections, not the session: the cookie still opens one.
	open(withSession(a)).nothingWithin(t, 50*time.Millisecond)
}

// The id the application got from Session at the sign-in is the one that
// ends the connections of that session, for the cookie of the secure form
// and for that of a plain HTTP listener, whose id is another digest.
func TestEndSessionsOfSignIn(t *testing.T) {
	setDev(t, false)
	for _, form := range []struct {
		name, cookie string
		handler      func(host string) http.Handler
	}{
		{"secure", "__Host-session", func(string) http.Handler { return Assets() }},
		{"plain HTTP", "session", func(host string) http.Handler { return PlainHTTP(Assets(), host) }},
	} {
		t.Run(form.name, func(t *testing.T) {
			server := httptest.NewUnstartedServer(nil)
			server.Config.Handler = form.handler(server.Listener.Addr().String())
			server.Start()
			t.Cleanup(server.Close)

			id, cookie := signInOver(t, server, form.cookie)
			c, _ := openRaw(t, server, liveBody("uiLiveTest.public"), func(r *http.Request) { r.AddCookie(cookie) })
			c.nothingWithin(t, 50*time.Millisecond)
			EndSessions(id)
			wantReconnect(t, form.name, c)
		})
	}
}

// signInOver signs in over server and returns the id the application got
// and the session's cookie, which the answer sets under name.
func signInOver(t *testing.T, server *httptest.Server, name string) (id string, cookie *http.Cookie) {
	t.Helper()
	target, _ := url.JoinPath(server.URL, callPath, "uiEndSessionsTest.signIn")
	r, _ := http.NewRequest(http.MethodPost, target, strings.NewReader("[]"))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(requestHeader, "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	res, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	var answer []string // a kind and the id
	if err := json.Unmarshal(body, &answer); err != nil || len(answer) != 2 || len(answer[1]) != 64 {
		t.Fatalf("sign-in: %d %s (%v), want the session's id", res.StatusCode, body, err)
	}
	id = answer[1]
	for _, c := range res.Cookies() {
		if c.Name == name {
			return id, &http.Cookie{Name: c.Name, Value: c.Value}
		}
	}
	t.Fatalf("sign-in: Set-Cookie %q, want %s", res.Header.Values("Set-Cookie"), name)
	return "", nil
}

// A session ended by EndSessions while a connection of it is at its checks:
// the application deleted its row after the guard had read it, so the
// connection is told to connect again right after its open frame.
func TestEndSessionsDuringChecks(t *testing.T) {
	setDev(t, false)
	token := tokenFrom("J")
	withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			EndSessions(sessionID(false, token))
			next.ServeHTTP(rw, r)
		})
	})
	c, _ := openRaw(t, liveServer(t), liveBody("uiLiveTest.guarded"), withSession(token))
	wantReconnect(t, "at its checks", c)
}

// A session the connection's own chain starts (a renewal in middleware) is
// the connection's from that call on, before the hub registers it: ended
// between the chain and the registration, or later from another goroutine,
// it ends the connection, and so does the session the request carried.
func TestEndSessionsStartedInChain(t *testing.T) {
	setDev(t, false)
	carried := sessionID(false, tokenFrom("O"))
	started := make(chan string, 1)
	for _, test := range []struct {
		name   string
		during func(id string) // in the chain, with the started id
		after  func(id string) // after the open frame
	}{
		{"started, in the chain", func(id string) { EndSessions(id) }, nil},
		{"carried, in the chain", func(string) { EndSessions(carried) }, nil},
		{"started, after open", nil, func(id string) { EndSessions(id) }},
		{"carried, after open", nil, func(string) { EndSessions(carried) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
					id := StartSession(r.Context(), 0)
					if test.during != nil {
						test.during(id)
					}
					started <- id
					next.ServeHTTP(rw, r)
				})
			})
			c, _ := openRaw(t, liveServer(t), liveBody("uiLiveTest.guarded"), withSession(tokenFrom("O")))
			id := <-started
			if test.after != nil {
				c.nothingWithin(t, 50*time.Millisecond)
				go test.after(id)
			}
			wantReconnect(t, test.name, c)
		})
	}
}

// A chain that starts a session after its connection left the hub lists
// nothing: no entry outlives the connection.
func TestEndSessionsStartedAfterRelease(t *testing.T) {
	c := hubConn("")
	hub.release(c)
	hub.started(c, "late")
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if left := hub.bySession["late"]; len(left) != 0 {
		t.Errorf("%d connections left under the session", len(left))
	}
}

// EndSessions from several goroutines beside connects and sign-outs (run it
// with -race): every connection of an ended session ends, and one of another
// session stays.
func TestEndSessionsConcurrent(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	stays, _ := openRaw(t, server, liveBody("uiLiveTest.public"), withSession(tokenFrom("K")))
	tokens := []string{tokenFrom("L"), tokenFrom("M"), tokenFrom("N")}
	var ids []string
	for _, token := range tokens {
		ids = append(ids, sessionID(false, token))
	}
	var opened []*liveConnection
	var wg sync.WaitGroup
	body := liveBody("uiLiveTest.public")
	for i := range 24 {
		token := tokens[i%len(tokens)]
		c := connect(t, server, body, withSession(token))
		opened = append(opened, c)
		wg.Go(func() { EndSessions(ids...) })
		if token != tokens[0] { // the first session's end is EndSessions' alone
			wg.Go(func() { postCallTo(Assets(), "uiLiveTest.end", "[]", withSession(token)) })
		}
		wg.Go(func() { hub.release(hubConn(ids[i%len(ids)])) }) // connects and leaves meanwhile
	}
	wg.Wait()
	EndSessions(ids...)
	for i, c := range opened {
		if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["open"`) {
			t.Errorf("connection %d: first line %q", i, line)
		}
		wantReconnect(t, fmt.Sprintf("connection %d", i), c)
	}
	stays.nothingWithin(t, 100*time.Millisecond)
}

// hubConn counts and registers a connection of session without a request.
func hubConn(session string) *liveConn {
	hub.acquire()
	return hub.register(liveKept{names: map[string]uint64{}, session: session, w: &liveWriter{}})
}
