package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Live connections and write deadlines (security review finding 1): the
// deadline of a frame's write must not outlive the write. On HTTP/2 a
// deadline is a timer on the stream that resets it with no write pending.

// deadlineServer serves Assets over HTTP/2 with TLS when h2 is set, over
// plain HTTP/1.1 otherwise, with the server's WriteTimeout writeTimeout.
func deadlineServer(t *testing.T, h2 bool, writeTimeout time.Duration) *httptest.Server {
	t.Helper()
	server := httptest.NewUnstartedServer(Assets())
	server.Config.WriteTimeout = writeTimeout
	if h2 {
		server.EnableHTTP2 = true
		server.StartTLS()
	} else {
		server.Start()
	}
	t.Cleanup(server.Close)
	return server
}

// wantPings checks that c, served with protocol major version proto,
// receives the open frame and then two pings.
func wantPings(t *testing.T, what string, c *liveConnection, proto int) {
	t.Helper()
	if c.res.ProtoMajor != proto {
		t.Fatalf("%s: HTTP/%d, want HTTP/%d", what, c.res.ProtoMajor, proto)
	}
	if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["open",`) {
		t.Fatalf("%s: first frame %s", what, line)
	}
	for i := range 2 {
		select {
		case line, ok := <-c.lines:
			if !ok || line != `["ping"]` {
				t.Fatalf("%s: frame %d after open: %q (open %v)", what, i+1, line, ok)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: no ping %d", what, i+1)
		}
	}
}

// liveProtocols are the protocols each test of the deadlines serves over.
var liveProtocols = []struct {
	what  string
	h2    bool
	proto int
}{{"HTTP/2", true, 2}, {"HTTP/1.1", false, 1}}

// A connection stays open across pings spaced wider than the write
// deadline, over HTTP/2 and HTTP/1.1.
func TestLiveDeadlineBetweenFrames(t *testing.T) {
	withLiveTimes(t, 500*time.Millisecond, time.Hour)
	old := streamWriteTimeout
	streamWriteTimeout = 200 * time.Millisecond
	t.Cleanup(func() { streamWriteTimeout = old })
	for _, tc := range liveProtocols {
		t.Run(tc.what, func(t *testing.T) {
			c := connect(t, deadlineServer(t, tc.h2, 0), liveBody("uiLiveTest.public"), nil)
			wantPings(t, tc.what, c, tc.proto)
		})
	}
}

// The server's WriteTimeout does not end a held connection: the first
// frame's deadline replaces it, and the deadline is cleared after it.
func TestLiveDeadlineServerWriteTimeout(t *testing.T) {
	withLiveTimes(t, 500*time.Millisecond, time.Hour)
	for _, tc := range liveProtocols {
		t.Run(tc.what, func(t *testing.T) {
			c := connect(t, deadlineServer(t, tc.h2, 300*time.Millisecond), liveBody("uiLiveTest.public"), nil)
			wantPings(t, tc.what+" with WriteTimeout", c, tc.proto)
		})
	}
}

// Checks that take longer than the server's WriteTimeout: the connection
// clears the deadline when it starts, so the first frame still goes out.
func TestLiveDeadlineSlowChecks(t *testing.T) {
	withLiveTimes(t, 500*time.Millisecond, time.Hour)
	withChain(t, "uiLiveTest.guarded", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			time.Sleep(500 * time.Millisecond)
			next.ServeHTTP(rw, r)
		})
	})
	for _, tc := range liveProtocols {
		t.Run(tc.what, func(t *testing.T) {
			c := connect(t, deadlineServer(t, tc.h2, 300*time.Millisecond), liveBody("uiLiveTest.guarded"), nil)
			wantPings(t, tc.what+" with slow checks", c, tc.proto)
		})
	}
}
