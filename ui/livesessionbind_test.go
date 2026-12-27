package ui

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// openRaw opens a live connection to server with body and returns it and
// the id its open frame names, failing the test on another first line.
func openRaw(t *testing.T, server *httptest.Server, body string, edit func(r *http.Request)) (*liveConnection, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	res, err := server.Client().Do(liveRequest(ctx, server.URL, body, edit))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		res.Body.Close()
	})
	scanner := bufio.NewScanner(res.Body)
	if !scanner.Scan() {
		t.Fatalf("no open frame: %d", res.StatusCode)
	}
	var open []any
	if err := json.Unmarshal(scanner.Bytes(), &open); err != nil || len(open) != 5 || open[0] != "open" {
		t.Fatalf("open frame %s", scanner.Text())
	}
	id, _ := open[4].(string)
	c := &liveConnection{res: res, lines: make(chan string, 100), cancel: cancel}
	go func() {
		defer close(c.lines)
		for scanner.Scan() {
			c.lines <- scanner.Text()
		}
	}()
	return c, id
}

// liveByID returns the connection of the hub with id, or nil.
func liveByID(id string) *liveConn {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	return hub.byID[id]
}

// otherToken is a session token other than plantedToken: 32 bytes in strict
// base64url, as a token is; another text carries no session at all.
var otherToken = strings.Repeat("B", 42) + "A"

// withSession adds the session cookie of token, in the secure form.
func withSession(token string) func(r *http.Request) {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: wireName(false, sessionCookie), Value: token}) }
}

// The connection's id: 22 characters of base64url, 16 random bytes, one
// per connection, known to the hub while the connection is open.
func TestLiveConnectionID(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	_, a := openRaw(t, server, liveBody("uiLiveTest.public"), nil)
	_, b := openRaw(t, server, liveBody("uiLiveTest.public"), nil)
	for _, id := range []string{a, b} {
		raw, err := base64.RawURLEncoding.Strict().DecodeString(id)
		if len(id) != 22 || err != nil || len(raw) != 16 {
			t.Errorf("id %q: %d bytes, %v", id, len(raw), err)
		}
		if liveByID(id) == nil {
			t.Errorf("id %q is not the hub's", id)
		}
	}
	if a == b {
		t.Errorf("two connections share the id %s", a)
	}
}

// Requirement "A connection bound to its session": the session its answer
// leaves the browser with, the one the cookie carried as it arrived unless
// a chain of the checks started one, whose cookie goes out with the
// answer.
func TestLiveConnectionSession(t *testing.T) {
	setDev(t, false)
	withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			StartSession(r.Context(), time.Hour)
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	_, carried := openRaw(t, server, liveBody("uiLiveTest.public"), withSession(plantedToken))
	c, started := openRaw(t, server, liveBody("uiLiveTest.guarded"), nil)
	_, none := openRaw(t, server, liveBody("uiLiveTest.public"), withSession("not a token"))
	token := sentSession(c.res)
	if token == "" {
		t.Fatalf("started: Set-Cookie %q", c.res.Header.Values("Set-Cookie"))
	}
	for id, want := range map[string]string{carried: sessionID(false, plantedToken), started: sessionID(false, token), none: ""} {
		if c := liveByID(id); c == nil || c.session != want {
			t.Errorf("connection %s: session %+v, want %q", id, c, want)
		}
	}
}

// Scenario "Sign-out in another tab": an answer that ends or starts a
// session ends the other connections of the session the request carried,
// with ["reconnect"], and no connection of another session or of none.
func TestLiveSessionEndedReconnects(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	other := otherToken
	for _, proc := range []string{"uiLiveTest.end", "uiLiveTest.start"} {
		a1, _ := openRaw(t, server, liveBody("uiLiveTest.public"), withSession(plantedToken))
		a2, _ := openRaw(t, server, liveBody("uiLiveTest.public"), withSession(plantedToken))
		b, _ := openRaw(t, server, liveBody("uiLiveTest.public"), withSession(other))
		n, _ := openRaw(t, server, liveBody("uiLiveTest.public"), nil)
		rw := postCallTo(Assets(), proc, "[]", withSession(plantedToken))
		if rw.Header().Get(liveSessionHeader) != "reconnect" {
			t.Fatalf("%s: %d %v", proc, rw.Code, rw.Header())
		}
		for _, c := range []*liveConnection{a1, a2} {
			if line := c.next(t, 5*time.Second); line != `["reconnect"]` {
				t.Errorf("%s: %q, want the reconnect frame", proc, line)
			}
			if line := c.next(t, 5*time.Second); line != "" {
				t.Errorf("%s: %q after the reconnect frame", proc, line)
			}
		}
		b.nothingWithin(t, 200*time.Millisecond)
		n.nothingWithin(t, 200*time.Millisecond)
	}
}

// Scenario "Session ended by the connect checks": a live connection's own
// answer ends no other connection of the session.
func TestLiveSessionEndedByConnectChecks(t *testing.T) {
	setDev(t, false)
	withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			EndSession(r.Context())
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	open, _ := openRaw(t, server, liveBody("uiLiveTest.public"), withSession(plantedToken))
	ending, _ := openRaw(t, server, liveBody("uiLiveTest.guarded"), withSession(plantedToken))
	if ending.res.Header.Get(liveSessionHeader) != "reconnect" {
		t.Fatalf("the connection's answer: %v", ending.res.Header)
	}
	open.nothingWithin(t, 300*time.Millisecond)
	ending.nothingWithin(t, 100*time.Millisecond)
}
