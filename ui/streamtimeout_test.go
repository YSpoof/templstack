package ui

import (
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// heldCancelled is set when the held stream's context ended before it
// sent.
var heldCancelled atomic.Bool

// held waits a second, longer than the server's ReadTimeout in
// TestStreamOutlastsReadTimeout, and then sends one value.
var _ = NewStream0("uiStreamTimeout.held", func(cx *Cx, send func(int) error) error {
	select {
	case <-cx.Done():
		heldCancelled.Store(true)
		return cx.Err()
	case <-time.After(time.Second):
	}
	return send(1)
})

// The server's ReadTimeout does not cut a stream, over HTTP/1.1 or HTTP/2:
// the request's body was read, and the value sent after it arrives, its
// context never cancelled.
func TestStreamOutlastsReadTimeout(t *testing.T) {
	for _, h2 := range []bool{false, true} {
		heldCancelled.Store(false)
		server := httptest.NewUnstartedServer(newStreamHandler())
		server.Config.ReadTimeout = 200 * time.Millisecond
		server.EnableHTTP2 = h2
		server.StartTLS()
		body, proto := streamWith(t, server, "uiStreamTimeout.held", "[]")
		if want := "[\"value\",\"i\",\"1\"]\n[\"end\"]\n"; body != want || heldCancelled.Load() {
			t.Errorf("HTTP/%d: %q, cancelled %v; want %q", proto, body, heldCancelled.Load(), want)
		}
		server.Close()
	}
}
