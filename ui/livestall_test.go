package ui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// A connection's body has a read deadline of its own: a client that sends
// the headers and stalls the body does not hold its place in the count on
// a server without ReadTimeout.

// withLiveBodyTimeout sets the body's read deadline for the rest of the
// test.
func withLiveBodyTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	old := liveBodyTimeout
	liveBodyTimeout = d
	t.Cleanup(func() { liveBodyTimeout = old })
}

// wantReleased checks that a stalled connection is counted, then that its
// place is given back within the body's deadline and a margin.
func wantReleased(t *testing.T, before int, start time.Time) {
	t.Helper()
	waitFor(t, 5*time.Second, "counted", func() bool { return countedConns() >= before+1 })
	waitFor(t, 5*time.Second, "released", func() bool { return countedConns() == before })
	if elapsed := time.Since(start); elapsed > liveBodyTimeout+time.Second {
		t.Errorf("released after %v", elapsed)
	}
}

// Scenario "Stalled body", over HTTP/1.1: the headers and half the body,
// then nothing.
func TestLiveStalledBodyHTTP1(t *testing.T) {
	withLiveBodyTimeout(t, 300*time.Millisecond)
	server := deadlineServer(t, false, 0)
	before := countedConns()
	conn, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	body := liveBody("uiLiveTest.public")
	start := time.Now()
	fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nX-Templstack-Request: 1\r\nSec-Fetch-Site: same-origin\r\nContent-Length: %d\r\n\r\n%s",
		livePath, server.Listener.Addr(), len(body), body[:len(body)/2])
	wantReleased(t, before, start)
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err == nil && res.StatusCode == http.StatusOK {
		t.Errorf("a stalled body was served: %d", res.StatusCode)
	}
}

// Scenario "Stalled body", over HTTP/2: the stream's body stalls half way.
func TestLiveStalledBodyHTTP2(t *testing.T) {
	withLiveBodyTimeout(t, 300*time.Millisecond)
	server := deadlineServer(t, true, 0)
	before := countedConns()
	pr, pw := io.Pipe()
	defer pw.Close()
	body := liveBody("uiLiveTest.public")
	go func() { _, _ = io.WriteString(pw, body[:len(body)/2]) }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r, _ := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+livePath, pr)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	start := time.Now()
	answered := make(chan *http.Response, 1)
	go func() {
		res, err := server.Client().Do(r)
		if err != nil {
			close(answered)
			return
		}
		answered <- res
	}()
	wantReleased(t, before, start)
	select {
	case res, ok := <-answered:
		if !ok {
			t.Fatal("no answer")
		}
		res.Body.Close()
		if res.ProtoMajor != 2 || res.StatusCode == http.StatusOK {
			t.Errorf("HTTP/%d %d, want HTTP/2 and a refusal", res.ProtoMajor, res.StatusCode)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no answer")
	}
}

// A connection whose body came in time lives past the body's deadline,
// over HTTP/2 and HTTP/1.1.
func TestLiveBodyDeadlineCleared(t *testing.T) {
	withLiveBodyTimeout(t, 200*time.Millisecond)
	withLiveTimes(t, 500*time.Millisecond, time.Hour)
	for _, tc := range []struct {
		what  string
		h2    bool
		proto int
	}{{"HTTP/2", true, 2}, {"HTTP/1.1", false, 1}} {
		t.Run(tc.what, func(t *testing.T) {
			c := connect(t, deadlineServer(t, tc.h2, 0), liveBody("uiLiveTest.public"), nil)
			wantPings(t, tc.what, c, tc.proto)
		})
	}
}
