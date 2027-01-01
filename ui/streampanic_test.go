package ui

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Panics of the application's code on a stream's goroutines, outside the
// stream's function: each test's body runs in a process of its own
// (inChild), which a panic nobody recovers ends.

// streamPanicGo releases uiStreamPanic.errs once its attach request is
// answered: its failure is then logged on the stream's own goroutine.
var streamPanicGo = make(chan struct{})

var (
	_ = NewStream0("uiStreamPanic.errs", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		<-streamPanicGo
		panic("the function's own")
	}, Restart)
	// It ends only once its attach request is answered (streamPanicGo): its
	// last frame is then written on the stream's own goroutine.
	_ = NewStream0("uiStreamPanic.ends", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		<-streamPanicGo
		return nil
	}, Restart)
	_ = NewStream0("uiStreamPanic.nil", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		panic(nil)
	}, Restart)
)

// panickingLog is a log handler that panics on a stream's failure.
type panickingLog struct{ slog.Handler }

func (l panickingLog) Enabled(context.Context, slog.Level) bool { return true }

func (l panickingLog) Handle(ctx context.Context, line slog.Record) error {
	if line.Message == "ui: stream failed" {
		panic("the log broke")
	}
	return l.Handler.Handle(ctx, line)
}

// panickingWriter is a middleware's writer that panics on the frames of
// kind, left times.
type panickingWriter struct {
	http.ResponseWriter
	kind string
	left *atomic.Int64
}

func (w panickingWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w panickingWriter) Write(b []byte) (int, error) {
	if bytes.HasPrefix(b, []byte(`["`+w.kind+`"`)) && w.left.Add(-1) >= 0 {
		panic("the writer broke")
	}
	return w.ResponseWriter.Write(b)
}

// panickingServer serves Assets behind a panickingWriter.
func panickingServer(t *testing.T, kind string, times int64) *httptest.Server {
	left := new(atomic.Int64)
	left.Store(times)
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		Assets().ServeHTTP(panickingWriter{rw, kind, left}, r)
	}))
	t.Cleanup(server.Close)
	return server
}

// wantFrames checks the next frames of c.
func wantFrames(t *testing.T, c *liveConnection, want ...string) {
	t.Helper()
	for _, w := range want {
		if line := c.next(t, 5*time.Second); line != w {
			t.Errorf("%s, want %s", line, w)
		}
	}
}

// wantStderr checks that a child's standard error has value, a panic on a
// goroutine of the stream name, in a line of its own each time.
func wantStderr(t *testing.T, out, name, value string) {
	t.Helper()
	said := 0
	for line := range strings.Lines(out) {
		if strings.HasPrefix(line, "ui: stream goroutine panicked") && strings.Contains(line, "stream="+name) && strings.Contains(line, "panic: "+value) {
			said++
		}
	}
	if said == 0 {
		t.Errorf("the panic %q of %s is not on the standard error:\n%s", value, name, out)
	}
}

// A log handler that panics on the failure of an attached stream: the page
// still gets the last frame, and the program serves on.
func TestStreamLogPanics(t *testing.T) {
	out, parent := inChild(t, func(t *testing.T) {
		old := slog.Default()
		slog.SetDefault(slog.New(panickingLog{slog.DiscardHandler}))
		defer slog.SetDefault(old)
		server := liveServer(t)
		c, id := openRaw(t, server, `{"shards":{}}`, nil)
		wantAttach(t, "attach", attachTo(t, server, "uiStreamPanic.errs", `[]`, id+".3", nil), http.StatusOK, attachAttached)
		streamPanicGo <- struct{}{}
		wantFrames(t, c, `["attach",3,"i"]`, `["value",3,"1"]`, `["fail",3]`)
		wantAttach(t, "the next", attachTo(t, server, "uiAttachTest.ticks", `["1"]`, id+".4", nil), http.StatusOK, attachAttached)
	})
	if parent {
		wantStderr(t, out, "uiStreamPanic.errs", "the log broke")
	}
}

// A writer that panics on an attached stream's last frame: the page gets
// ["fail"] when the writer takes it.
func TestStreamWriterPanicsOnce(t *testing.T) {
	out, parent := inChild(t, func(t *testing.T) {
		server := panickingServer(t, "end", 1)
		c, id := openRaw(t, server, `{"shards":{}}`, nil)
		wantAttach(t, "attach", attachTo(t, server, "uiStreamPanic.ends", `[]`, id+".3", nil), http.StatusOK, attachAttached)
		streamPanicGo <- struct{}{}
		wantFrames(t, c, `["attach",3,"i"]`, `["value",3,"1"]`, `["fail",3]`)
	})
	if parent {
		wantStderr(t, out, "uiStreamPanic.ends", "the writer broke")
	}
}

// A writer that panics on ["fail"] each time: the stream's id is free again
// and the program serves on.
func TestStreamWriterPanicsAlways(t *testing.T) {
	out, parent := inChild(t, func(t *testing.T) {
		server := panickingServer(t, "fail", 2)
		c, id := openRaw(t, server, `{"shards":{}}`, nil)
		wantAttach(t, "attach", attachTo(t, server, "uiStreamPanic.errs", `[]`, id+".3", nil), http.StatusOK, attachAttached)
		streamPanicGo <- struct{}{}
		wantFrames(t, c, `["attach",3,"i"]`, `["value",3,"1"]`)
		for end := time.Now().Add(5 * time.Second); streamsOf(id) != 0 && time.Now().Before(end); {
			time.Sleep(5 * time.Millisecond)
		}
		wantAttach(t, "the next", attachTo(t, server, "uiAttachTest.ticks", `["1"]`, id+".3", nil), http.StatusOK, attachAttached)
		wantFrames(t, c, `["attach",3,"{Pos:i}"]`, `["value",3,{"Pos":"1"}]`, `["end",3]`)
	})
	if parent {
		wantStderr(t, out, "uiStreamPanic.errs", "the writer broke")
	}
}

// A writer that panics on a ping, on the idle timer's goroutine: the
// function's context ends, and the stream ends failed.
func TestStreamPingPanics(t *testing.T) {
	out, parent := inChild(t, func(t *testing.T) {
		liveBubble(t, func(t *testing.T) {
			left := new(atomic.Int64)
			left.Store(1)
			r := httptest.NewRequest(http.MethodPost, streamPath+"uiAttachTest.hold", strings.NewReader(`["quiet, its ping panics"]`))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-Templstack-Request", "1")
			r.Header.Set("Sec-Fetch-Site", "same-origin")
			rw := httptest.NewRecorder()
			Assets().ServeHTTP(panickingWriter{rw, "ping", left}, r)
			if body := rw.Body.String(); body != "[\"fail\"]\n" {
				t.Errorf("body %q", body)
			}
			<-attachDone
		})
	})
	if parent {
		wantStderr(t, out, "uiAttachTest.hold", "the writer broke")
	}
}

// panic(nil) in a program that runs with GODEBUG=panicnil=1, where recover
// returns nil: a failure, logged as one.
func TestStreamPanicsNil(t *testing.T) {
	inChild(t, func(t *testing.T) {
		log := captureCallLog(t)
		server := liveServer(t)
		c, id := openRaw(t, server, `{"shards":{}}`, nil)
		wantAttach(t, "attach", attachTo(t, server, "uiStreamPanic.nil", `[]`, id+".3", nil), http.StatusOK, attachAttached)
		wantFrames(t, c, `["attach",3,"i"]`, `["value",3,"1"]`, `["fail",3]`)
		if strings.Count(log.String(), "ui: stream failed") != 1 || !strings.Contains(log.String(), "panicnil") {
			t.Errorf("log %s", log)
		}
	}, "GODEBUG=panicnil=1")
}
