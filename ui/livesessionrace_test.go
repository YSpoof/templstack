package ui

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// A session ended while a connection of it is at its checks: the answer of
// another request (a sign-out in another tab) ends the connections of the
// session it carried, and a connection that had passed its checks with
// that session but was not registered yet is one of them. It is told to
// connect again right after its open frame, so no connection outlives its
// session by the checks' time.
func TestLiveSessionEndedDuringChecks(t *testing.T) {
	setDev(t, false)
	var once sync.Once
	withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			once.Do(func() { // the sign-out of another tab, during this connection's checks
				if end := postCallTo(Assets(), "uiLiveTest.end", "[]", withSession(plantedToken)); end.Header().Get(liveSessionHeader) != "reconnect" {
					t.Errorf("the sign-out: %d %v", end.Code, end.Header())
				}
			})
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	c, id := openRaw(t, server, liveBody("uiLiveTest.guarded"), withSession(plantedToken))
	if line := c.next(t, 5*time.Second); line != `["reconnect"]` {
		t.Errorf("after the open frame: %q, want the reconnect frame", line)
	}
	if line := c.next(t, 5*time.Second); line != "" {
		t.Errorf("%q after the reconnect frame", line)
	}
	if liveByID(id) != nil {
		t.Errorf("the hub still holds connection %s of the ended session", id)
	}
	// A connection of another session, or made after the sign-out, stays.
	later, _ := openRaw(t, server, liveBody("uiLiveTest.guarded"), withSession(plantedToken))
	later.nothingWithin(t, 200*time.Millisecond)
}

// A session ended while a connection of it still sends its body: the
// session is the one the cookie carried as the request arrived, so the
// connection is the session's from then on, before its body is read, which
// a client can hold back for liveBodyTimeout.
func TestLiveSessionEndedDuringBody(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	token := strings.Repeat("C", 42) + "E" // a token: 32 bytes in strict base64url
	session := sessionID(false, token)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	body, hold := io.Pipe()
	r := liveRequest(ctx, server.URL, "", withSession(token))
	r.Body, r.ContentLength, r.GetBody = body, -1, nil
	answer := make(chan *http.Response, 1)
	go func() {
		res, err := server.Client().Do(r)
		if err != nil {
			t.Error(err)
		}
		answer <- res
	}()
	// The request arrived: the hub lists its connection under the session.
	listed := func() bool {
		hub.mu.Lock()
		defer hub.mu.Unlock()
		return len(hub.bySession[session]) == 1
	}
	for end := time.Now().Add(2 * time.Second); !listed() && time.Now().Before(end); {
		time.Sleep(5 * time.Millisecond)
	}
	if !listed() {
		t.Error("the hub does not list the connection under its session while its body is read")
	}
	if end := postCallTo(Assets(), "uiLiveTest.end", "[]", withSession(token)); end.Header().Get(liveSessionHeader) != "reconnect" {
		t.Fatalf("the sign-out: %d %v", end.Code, end.Header())
	}
	_, _ = io.WriteString(hold, liveBody("uiLiveTest.public"))
	hold.Close()
	// A connection that stays open is cut, so that its frames are compared.
	defer time.AfterFunc(5*time.Second, cancel).Stop()
	res := <-answer
	if res == nil {
		t.FailNow()
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	var got []string
	for lines.Scan() {
		got = append(got, withoutConnID(lines.Text()))
	}
	if want := []string{`["open",["uiLiveTest.public"],[],30000,"ID"]`, `["reconnect"]`}; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("frames %q, want %q", got, want)
	}
}

// A session ended while a connection of it is at its checks, which then
// keep nothing (a sign-in in another tab replaced the session, and the
// chain refuses the old one): the answer ends without a frame, a loss to
// the page, which connects again with the session it has now. An open
// frame that keeps nothing would refuse the page for good, and the browser
// reads no frame after it.
func TestLiveSessionEndedDuringChecksKeepsNothing(t *testing.T) {
	setDev(t, false)
	token := strings.Repeat("D", 42) + "E" // a token: 32 bytes in strict base64url
	var once sync.Once
	withChain(t, "uiLiveTest.guarded", func(_ http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			once.Do(func() { // the sign-in of another tab, during this connection's checks
				if in := postCallTo(Assets(), "uiLiveTest.start", "[]", withSession(token)); in.Header().Get(liveSessionHeader) != "reconnect" {
					t.Errorf("the sign-in: %d %v", in.Code, in.Header())
				}
			})
			// What the chain sets goes out with the connection's answer,
			// also with one that carries no frame (docs/middlewareruns.md).
			SetCookie(r.Context(), "refresh", "rotated", time.Hour)
			http.Error(rw, "sign in", http.StatusUnauthorized) // the old session is no one's
		})
	})
	server := liveServer(t)
	for _, want := range []string{
		"",                                 // marked: no frame
		`["open",[],[],30000,"ID"]` + "\n", // a refusal as any other: the open frame that keeps nothing
	} {
		res, err := server.Client().Do(liveRequest(context.Background(), server.URL, liveBody("uiLiveTest.guarded"), withSession(token)))
		if err != nil {
			t.Fatal(err)
		}
		frames, err := io.ReadAll(res.Body)
		res.Body.Close()
		if got := withoutConnID(string(frames)); err != nil || res.StatusCode != http.StatusOK || got != want {
			t.Errorf("status %d, frames %q (%v), want %q", res.StatusCode, got, err, want)
		}
		if lines := strings.Join(res.Header.Values("Set-Cookie"), "\n"); !strings.Contains(lines, "refresh=rotated") {
			t.Errorf("frames %q: Set-Cookie %q, want the chain's cookie", want, lines)
		}
	}
}
