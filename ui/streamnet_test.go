package ui

import (
	"bufio"
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Streams over a real connection and under load.
var (
	// floodDone gets the error send gave the flood stream.
	floodDone = make(chan error, 1)
	// ignored counts the errors the ignoring stream did not heed.
	ignored atomic.Int64
)

var (
	// flood sends large values until send fails: a client that never reads
	// fills the connection, and the write deadline ends it.
	_ = NewStream0("uiStreamNet.flood", func(cx *Cx, send func(string) error) error {
		value := strings.Repeat("x", 64<<10)
		for {
			if err := send(value); err != nil {
				floodDone <- err
				return err
			}
		}
	})
	// slowThree sends three values 100 ms apart: longer than the server's
	// WriteTimeout in TestStreamOutlastsWriteTimeout.
	_ = NewStream0("uiStreamNet.slowThree", func(cx *Cx, send func(int) error) error {
		for i := range 3 {
			time.Sleep(100 * time.Millisecond)
			if err := send(i); err != nil {
				return err
			}
		}
		return nil
	})
	// concurrent sends from eight goroutines at once.
	_ = NewStream0("uiStreamNet.concurrent", func(cx *Cx, send func(string) error) error {
		var wg sync.WaitGroup
		for g := range 8 {
			wg.Go(func() {
				for i := range 25 {
					_ = send(strings.Repeat(string(rune('a'+g)), 100+i))
				}
			})
		}
		wg.Wait()
		return nil
	})
	// ignoring goes on sending after send failed, and returns nil.
	_ = NewStream0("uiStreamNet.ignoring", func(cx *Cx, send func(int) error) error {
		for i := range 1000 {
			if send(i) != nil {
				ignored.Add(1)
			}
		}
		return nil
	}, StreamLimits{Values: 2})
)

// A client that sends a stream request and never reads: once the
// connection's buffers are full, a write waits for its deadline, fails, and
// send reports it.
func TestStreamClientNeverReads(t *testing.T) {
	old := streamWriteTimeout
	streamWriteTimeout = 200 * time.Millisecond
	t.Cleanup(func() { streamWriteTimeout = old })
	server := httptest.NewServer(newStreamHandler())
	defer server.Close()
	conn, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	request := "POST " + streamPath + "uiStreamNet.flood HTTP/1.1\r\nHost: " + server.Listener.Addr().String() +
		"\r\nContent-Type: application/json\r\nX-Templstack-Request: 1\r\nSec-Fetch-Site: same-origin\r\nContent-Length: 2\r\n\r\n[]"
	if _, err := io.WriteString(conn, request); err != nil {
		t.Fatal(err)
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

// The server's WriteTimeout would cut the response after 150 ms; the write
// deadline of each frame replaces it, so the 300 ms stream arrives whole.
func TestStreamOutlastsWriteTimeout(t *testing.T) {
	server := httptest.NewUnstartedServer(newStreamHandler())
	server.Config.WriteTimeout = 150 * time.Millisecond
	server.Start()
	defer server.Close()
	body := streamOver(t, server, "uiStreamNet.slowThree")
	if want := "[\"value\",\"i\",\"0\"]\n[\"value\",\"i\",\"1\"]\n[\"value\",\"i\",\"2\"]\n[\"end\"]\n"; body != want {
		t.Errorf("%q, want %q", body, want)
	}
}

// Sends from several goroutines at once: every frame whole, on its own
// line, none lost.
func TestStreamConcurrentSends(t *testing.T) {
	server := httptest.NewServer(newStreamHandler())
	defer server.Close()
	body := streamOver(t, server, "uiStreamNet.concurrent")
	lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	if len(lines) != 201 || lines[200] != `["end"]` {
		t.Fatalf("%d lines, last %q", len(lines), lines[len(lines)-1])
	}
	for _, line := range lines[:200] {
		var frame []string
		if err := json.Unmarshal([]byte(line), &frame); err != nil || len(frame) != 3 || frame[0] != "value" {
			t.Fatalf("frame %.40q: %v", line, err)
		}
	}
}

// A function that ignores send's errors goes on in vain: nothing more is
// written, the stream ends with ["fail"].
func TestStreamIgnoringSendErrors(t *testing.T) {
	captureCallLog(t)
	ignored.Store(0)
	rw := postStream("uiStreamNet.ignoring", `[]`, nil)
	if got := frames(rw); len(got) != 3 || got[2] != `["fail"]` || ignored.Load() != 998 {
		t.Errorf("%q, %d errors ignored", rw.Body, ignored.Load())
	}
}

// streamOver posts an empty argument list to the stream name on server and
// returns the body.
func streamOver(t *testing.T, server *httptest.Server, name string) string {
	t.Helper()
	body, _ := streamWith(t, server, name, "[]")
	return body
}

// streamWith posts the arguments args to the stream name on server through
// the server's client and returns the body and the major version of the
// protocol that served it.
func streamWith(t *testing.T, server *httptest.Server, name, args string) (string, int) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, server.URL+streamPath+name, strings.NewReader(args))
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
	var b strings.Builder
	if _, err := io.Copy(&b, bufio.NewReader(answer.Body)); err != nil && !errors.Is(err, io.EOF) {
		t.Fatalf("HTTP/%d: %v after %q", answer.ProtoMajor, err, b.String())
	}
	return b.String(), answer.ProtoMajor
}
