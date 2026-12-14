package ui

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Live connections over a real connection, with shortened times.

// withLiveTimes sets the ping interval and the maximum age for the rest of
// the test.
func withLiveTimes(t *testing.T, ping, age time.Duration) {
	t.Helper()
	oldPing, oldAge := livePing, liveMaxAge
	livePing, liveMaxAge = ping, age
	t.Cleanup(func() { livePing, liveMaxAge = oldPing, oldAge })
}

// counted returns the number of live connections the program counts.
func countedConns() int {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	return hub.conns
}

// waitFor fails the test unless ok holds within wait.
func waitFor(t *testing.T, wait time.Duration, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(wait); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%s: not within %v", what, wait)
		}
	}
}

// Scenario "Idle connection": 40 s without an invalidation give the open
// frame and two pings (with a ping every 150 ms instead of 15 s, 400 ms).
func TestLiveNetIdle(t *testing.T) {
	withLiveTimes(t, 150*time.Millisecond, time.Hour)
	c := connect(t, liveServer(t), liveBody("uiLiveTest.public"), nil)
	var lines []string
	deadline := time.After(400 * time.Millisecond)
	for collecting := true; collecting; {
		select {
		case line := <-c.lines:
			lines = append(lines, line)
		case <-deadline:
			collecting = false
		}
	}
	if want := []string{`["open",["uiLiveTest.public"]]`, `["ping"]`, `["ping"]`}; strings.Join(lines, " ") != strings.Join(want, " ") {
		t.Errorf("lines %q, want %q", lines, want)
	}
}

// Scenarios "Shown after a change" and "Shown with nothing changed": the
// refresh frames after the open frame name what moved since the page's
// generations, and nothing else.
func TestLiveNetFramesForWhatMoved(t *testing.T) {
	server := liveServer(t)
	// A trailing frame of an earlier test fires first, and the frames
	// below are each at once.
	time.Sleep(2 * liveFrameEvery)
	seen := hub.generation("uiLiveTest.public")
	Invalidate(livePublic)
	time.Sleep(liveFrameEvery)
	Invalidate(livePublic)
	now := hub.generation("uiLiveTest.public")
	if now == seen {
		t.Fatal("no frame moved the generation")
	}
	body := fmt.Sprintf(`{"shards":{"uiLiveTest.public":%d,"uiLiveTest.guarded":%d}}`, seen, hub.generation("uiLiveTest.guarded"))
	c := connect(t, server, body, nil)
	c.next(t, 5*time.Second) // open
	if line, want := c.next(t, 5*time.Second), fmt.Sprintf(`["refresh","uiLiveTest.public",%d]`, now); line != want {
		t.Errorf("frame %s, want %s", line, want)
	}
	c.nothingWithin(t, 200*time.Millisecond)

	c = connect(t, server, liveBody("uiLiveTest.public", "uiLiveTest.guarded"), nil)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.guarded","uiLiveTest.public"]]` {
		t.Errorf("open %s", line)
	}
	c.nothingWithin(t, 200*time.Millisecond)
}

// Scenarios "Job progress" and "Slow client": a job goroutine's
// invalidation reaches two connections; a third whose client stopped
// reading does not hold it.
func TestLiveNetJobProgress(t *testing.T) {
	withLiveTimes(t, time.Hour, time.Hour)
	time.Sleep(2 * liveFrameEvery) // a trailing frame of an earlier test fires first
	server := liveServer(t)
	one := connect(t, server, liveBody("uiLiveTest.public"), nil)
	two := connect(t, server, liveBody("uiLiveTest.public"), nil)
	stuck := stopReading(t, server, liveBody("uiLiveTest.public"))
	defer stuck.Close()
	one.next(t, 5*time.Second)
	two.next(t, 5*time.Second)
	for i := range 3 {
		done := make(chan struct{})
		go func() {
			defer close(done)
			Invalidate(livePublic)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("Invalidate waited")
		}
		want := fmt.Sprintf(`["refresh","uiLiveTest.public",%d]`, hub.generation("uiLiveTest.public"))
		for _, c := range []*liveConnection{one, two} {
			if line := c.next(t, 5*time.Second); line != want {
				t.Errorf("frame %d: %s, want %s", i, line, want)
			}
		}
		time.Sleep(liveFrameEvery)
	}
}

// stopReading opens a connection that sends its request and never reads.
func stopReading(t *testing.T, server *httptest.Server, body string) net.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	r := liveRequest(context.Background(), "http://"+server.Listener.Addr().String(), body, nil)
	if err := r.Write(conn); err != nil {
		t.Fatal(err)
	}
	return conn
}

// Scenarios "Maximum connection age" and "Causes of an end" (the log): the
// server writes ["reconnect"] and ends the answer at the age, plus up to a
// tenth, and logs the cause.
func TestLiveNetMaxAge(t *testing.T) {
	var log bytes.Buffer
	debugLog(t, &log)
	withLiveTimes(t, time.Hour, 300*time.Millisecond)
	c := connect(t, liveServer(t), liveBody("uiLiveTest.public"), nil)
	start := time.Now()
	c.next(t, 5*time.Second)
	if line := c.next(t, 5*time.Second); line != `["reconnect"]` {
		t.Errorf("frame %s", line)
	}
	if elapsed := time.Since(start); elapsed < 250*time.Millisecond || elapsed > 2*time.Second {
		t.Errorf("reconnect after %v", elapsed)
	}
	if line, ok := <-c.lines; ok {
		t.Errorf("a line after reconnect: %s", line)
	}
	waitFor(t, 5*time.Second, "log", func() bool { return strings.Contains(log.String(), "cause=reconnect") })
}

// Scenarios "Server stopping" and "Server shutting down" (the server's
// side): Shutdown ends three connections at once with ["shutdown"].
func TestLiveShutdown(t *testing.T) {
	var log bytes.Buffer
	debugLog(t, &log)
	withLiveTimes(t, time.Hour, time.Hour)
	server := httptest.NewServer(Assets())
	t.Cleanup(server.Close) // after the connections' own cleanups
	var conns []*liveConnection
	for range 3 {
		c := connect(t, server, liveBody("uiLiveTest.public"), nil)
		c.next(t, 5*time.Second)
		conns = append(conns, c)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	start := time.Now()
	if err := server.Config.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v; the live connections kept the server", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Shutdown took %v", elapsed)
	}
	for i, c := range conns {
		if line := c.next(t, time.Second); line != `["shutdown"]` {
			t.Errorf("connection %d: %s", i, line)
		}
	}
	if n := strings.Count(log.String(), "cause=shutdown"); n != 3 {
		t.Errorf("%d ends logged with cause shutdown:\n%s", n, log.String())
	}
}

// Scenario "Client vanished": a client that stops reading counts toward
// the limit until its connection ends, at the latest at the maximum age
// plus the write deadline.
func TestLiveNetClientVanished(t *testing.T) {
	withLiveTimes(t, 20*time.Millisecond, 300*time.Millisecond)
	oldDeadline := streamWriteTimeout
	streamWriteTimeout = 200 * time.Millisecond
	t.Cleanup(func() { streamWriteTimeout = oldDeadline })
	server := liveServer(t)
	before := countedConns()
	conn := stopReading(t, server, liveBody("uiLiveTest.public"))
	defer conn.Close()
	waitFor(t, 5*time.Second, "counted", func() bool { return countedConns() == before+1 })
	start := time.Now()
	waitFor(t, 5*time.Second, "ended", func() bool { return countedConns() == before })
	if elapsed := time.Since(start); elapsed > 330*time.Millisecond+streamWriteTimeout+200*time.Millisecond {
		t.Errorf("ended after %v", elapsed)
	}
}

// Scenario "Server with a read timeout": a connection outlives the
// server's ReadTimeout once its body was read, and receives frames.
func TestLiveNetReadTimeout(t *testing.T) {
	withLiveTimes(t, time.Hour, time.Hour)
	server := httptest.NewUnstartedServer(Assets())
	server.Config.ReadTimeout = time.Second
	server.Start()
	t.Cleanup(server.Close)
	c := connect(t, server, liveBody("uiLiveTest.public"), nil)
	c.next(t, 5*time.Second)
	for range 5 {
		time.Sleep(time.Second)
		Invalidate(livePublic)
		if line := c.next(t, 2*time.Second); !strings.HasPrefix(line, `["refresh","uiLiveTest.public",`) {
			t.Fatalf("frame %s", line)
		}
	}
}

// A request body split in two parts, the second after the ReadTimeout,
// is cut by it as any request's: the timeout still guards the body.
func TestLiveNetReadTimeoutGuardsTheBody(t *testing.T) {
	server := httptest.NewUnstartedServer(Assets())
	server.Config.ReadTimeout = 300 * time.Millisecond
	server.Start()
	t.Cleanup(server.Close)
	conn, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	body := liveBody("uiLiveTest.public")
	fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nX-Templstack-Request: 1\r\nSec-Fetch-Site: same-origin\r\nContent-Length: %d\r\n\r\n%s",
		livePath, server.Listener.Addr(), len(body), body[:5])
	time.Sleep(600 * time.Millisecond)
	fmt.Fprint(conn, body[5:])
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err == nil && res.StatusCode == http.StatusOK {
		t.Errorf("a body that came after the read timeout was served: %d", res.StatusCode)
	}
}

// Scenario "Session ended during a connection": after the maximum age the
// page connects again, the checks run again, and a name the visitor may no
// longer see is left out and gets no frame.
func TestLiveNetSessionEnded(t *testing.T) {
	withLiveTimes(t, time.Hour, 200*time.Millisecond)
	var seen []string
	var mu sync.Mutex
	withChain(t, "uiLiveTest.guarded", signInChain(&seen, &mu))
	server := liveServer(t)
	signedIn := func(r *http.Request) { r.Header.Set("X-User", "ann") }
	c := connect(t, server, liveBody("uiLiveTest.guarded"), signedIn)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.guarded"]]` {
		t.Fatalf("open %s", line)
	}
	if line := c.next(t, 5*time.Second); line != `["reconnect"]` {
		t.Fatalf("frame %s", line)
	}
	// The session ended: the page's next connection carries no user.
	c = connect(t, server, liveBody("uiLiveTest.guarded"), nil)
	if line := c.next(t, 5*time.Second); line != `["open",[]]` {
		t.Errorf("open after the session ended: %s", line)
	}
	Invalidate(liveGuarded)
	c.nothingWithin(t, 200*time.Millisecond)
}
