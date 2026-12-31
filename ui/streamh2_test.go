package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// quietCancelled holds the keys of the quiet streams whose context ended
// before they sent.
var quietCancelled sync.Map

// shortWriteTimeout is a server's WriteTimeout that a stream outlasts in a
// test. It bounds the TLS handshake too (net/http), which a loaded machine
// needs time for: too short, and the client gets EOF before any stream
// starts.
const shortWriteTimeout = 500 * time.Millisecond

// quietGap is how long the quiet stream waits before each of its two
// values: longer than streamWriteTimeout and the server's WriteTimeout in
// TestStreamQuietOverHTTP2.
const quietGap = shortWriteTimeout * 3 / 2

// setWriteTimeout gives streamWriteTimeout the value d until the test ends.
func setWriteTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	old := streamWriteTimeout.Swap(int64(d))
	t.Cleanup(func() { streamWriteTimeout.Store(old) })
}

// quiet waits quietGap, sends 1, waits again and sends 2. Its argument is
// the key under which a cancelled context is recorded.
var _ = NewStream1("uiStreamH2.quiet", func(cx *Cx, key string, send func(int) error) error {
	for i := 1; i <= 2; i++ {
		select {
		case <-cx.Done():
			quietCancelled.Store(key, true)
			return cx.Err()
		case <-time.After(quietGap):
		}
		if err := send(i); err != nil {
			return err
		}
	}
	return nil
})

// A stream that stays quiet longer than the write deadline of a frame, and
// than the server's WriteTimeout, is not cut, over HTTP/1.1 and HTTP/2. On
// HTTP/2 a write deadline is a timer on the stream that resets it when it
// fires, a write under way or not, and the server's WriteTimeout arms one
// when the stream opens.
func TestStreamQuietOverHTTP2(t *testing.T) {
	setWriteTimeout(t, shortWriteTimeout)
	cases := []struct {
		name         string
		proto        int
		writeTimeout time.Duration
	}{
		{"http1", 1, 0},
		{"http1WriteTimeout", 1, shortWriteTimeout},
		{"http2", 2, 0},
		{"http2WriteTimeout", 2, shortWriteTimeout},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			quietCancelled.Delete(c.name)
			server := httptest.NewUnstartedServer(newStreamHandler())
			server.Config.WriteTimeout = c.writeTimeout
			server.EnableHTTP2 = c.proto == 2
			server.StartTLS()
			defer server.Close()
			body, proto := streamWith(t, server, "uiStreamH2.quiet", `["`+c.name+`"]`)
			_, cancelled := quietCancelled.Load(c.name)
			if want := "[\"value\",\"i\",\"1\"]\n[\"value\",\"i\",\"2\"]\n[\"end\"]\n"; body != want || cancelled || proto != c.proto {
				t.Errorf("HTTP/%d: %q, cancelled %v; want HTTP/%d, %q", proto, body, cancelled, c.proto, want)
			}
		})
	}
}

// Over HTTP/2 too, a client that never reads fills the stream's flow
// control window; the write deadline of the frame resets the stream, and
// send reports it.
func TestStreamClientNeverReadsOverHTTP2(t *testing.T) {
	setWriteTimeout(t, 200*time.Millisecond)
	server := httptest.NewUnstartedServer(newStreamHandler())
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	req, err := http.NewRequest(http.MethodPost, server.URL+streamPath+"uiStreamNet.flood", strings.NewReader("[]"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Templstack-Request", "1")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	answer, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer answer.Body.Close()
	if answer.ProtoMajor != 2 {
		t.Fatalf("served over HTTP/%d", answer.ProtoMajor)
	}
	select {
	case err := <-floodDone:
		if err == nil {
			t.Error("send gave no error")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the stream did not end for a client that never reads")
	}
}
