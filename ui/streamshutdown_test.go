package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// Streams at the server's shutdown, and the ends a shutdown must not
// change.
var (
	// stubbornOpen is told when the stubborn stream sent its value;
	// stubbornHold releases it.
	stubbornOpen = make(chan struct{}, 1)
	stubbornHold chan struct{}
)

var (
	// stubborn ignores its context, as a function blocked in I/O would.
	_ = NewStream0("uiStreamShutdown.stubborn", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		stubbornOpen <- struct{}{}
		<-stubbornHold
		return nil
	}, StreamLimits{Duration: NoLimit})
	// waits ends when its context does.
	_ = NewStream0("uiStreamShutdown.waits", func(cx *Cx, send func(int) error) error {
		<-cx.Done()
		return nil
	}, StreamLimits{Duration: NoLimit})
	// aborts panics with http.ErrAbortHandler when a ping comes due.
	_ = NewStream0("uiStreamShutdown.aborts", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		time.Sleep(streamPing)
		panic(http.ErrAbortHandler)
	})
)

// readBody posts an empty argument list to the stream name on server, in
// the background, and returns the channel of its body or error.
func readBody(server *httptest.Server, name string) <-chan string {
	bodies := make(chan string, 1)
	go func() {
		r, _ := http.NewRequest(http.MethodPost, server.URL+streamPath+name, strings.NewReader("[]"))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		answer, err := server.Client().Do(r)
		if err != nil {
			bodies <- err.Error()
			return
		}
		defer answer.Body.Close()
		body, _ := io.ReadAll(answer.Body)
		bodies <- string(body)
	}()
	return bodies
}

// A function that ignores its context at shutdown outlives the grace: the
// answer ends with ["shutdown"], logged at debug level, and the error hook
// is not told.
func TestStreamOutlivesShutdown(t *testing.T) {
	got := recordFailures(t)
	log := captureCallLog(t)
	stubbornHold = make(chan struct{})
	defer close(stubbornHold)
	server := httptest.NewServer(newStreamHandler())
	defer server.Close()
	bodies := readBody(server, "uiStreamShutdown.stubborn")
	select {
	case <-stubbornOpen:
	case <-time.After(10 * time.Second):
		t.Fatal("the stream did not start")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Config.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if body := <-bodies; body != "[\"value\",\"i\",\"1\"]\n[\"shutdown\"]\n" {
		t.Errorf("body %q", body)
	}
	wantFailures(t, "outlived at shutdown", got())
	if strings.Contains(log.String(), "outlived") {
		t.Errorf("logged above debug level: %s", log)
	}
}

// A server registered by an earlier request of Assets ends a stream that
// starts after its shutdown began, at once.
func TestStreamAfterShutdownBegan(t *testing.T) {
	srv := &http.Server{}
	at := func(r *http.Request) *http.Request {
		return r.WithContext(context.WithValue(r.Context(), http.ServerContextKey, srv))
	}
	Assets().ServeHTTP(httptest.NewRecorder(), at(httptest.NewRequest(http.MethodGet, AssetsPath+"runtime.js", nil)))
	if err := srv.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	ch, _ := shutdowns.Load(srv)
	select {
	case <-ch.(chan struct{}):
	case <-time.After(10 * time.Second):
		t.Fatal("the server's hook did not run")
	}
	rw := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, streamPath+"uiStreamShutdown.waits", strings.NewReader("[]"))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	Assets().ServeHTTP(rw, at(r))
	if rw.Body.String() != "[\"shutdown\"]\n" {
		t.Errorf("%d %q", rw.Code, rw.Body)
	}
}

// A function that returned ends as it returned: a shutdown that starts
// after it does not turn ["end"] into ["shutdown"].
func TestStreamShutdownAfterReturn(t *testing.T) {
	cancelled := false
	w := &streamWriter{closed: true, cancel: func() { cancelled = true }}
	w.shutDown()
	if w.closing || cancelled {
		t.Errorf("closing %v, cancelled %v", w.closing, cancelled)
	}
}

// A ping that comes due as the function panics with http.ErrAbortHandler
// writes nothing after the handler returned (run with -race too).
func TestStreamNoPingAfterAbort(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		captureCallLog(t)
		rw := httptest.NewRecorder()
		func() {
			defer func() {
				if v := recover(); v != http.ErrAbortHandler {
					t.Errorf("recovered %v", v)
				}
			}()
			r := httptest.NewRequest(http.MethodPost, streamPath+"uiStreamShutdown.aborts", strings.NewReader("[]"))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-Templstack-Request", "1")
			r.Header.Set("Sec-Fetch-Site", "same-origin")
			newStreamHandler().ServeHTTP(rw, r)
		}()
		at := rw.Body.String()
		synctest.Wait()
		time.Sleep(2 * streamPing)
		if rw.Body.String() != at {
			t.Errorf("at the abort %q, later %q", at, rw.Body)
		}
	})
}

// A NoLimit stream whose request has a deadline (a middleware's) is ended
// by it as by a client gone: nothing names a time limit it has not.
func TestStreamNoLimitRequestDeadline(t *testing.T) {
	log := captureCallLog(t)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	rw := postStream("uiStreamShutdown.waits", `[]`, func(r *http.Request) { *r = *r.WithContext(ctx) })
	if strings.Contains(log.String(), "-1ns") || strings.Contains(log.String(), "time of") {
		t.Errorf("%q, log %s", rw.Body, log)
	}
	// The deadline passing between the two checks of send.
	if got := (&streamWriter{limits: StreamLimits{Duration: NoLimit}}).timeOver(); strings.Contains(got, "-1") {
		t.Errorf("no limit: %q", got)
	}
}

// The readers of the test helpers show ["shutdown"] as a last frame that
// is no end, and read a body cut after a value when told it was cut.
func TestReadShutdownAndCutFrames(t *testing.T) {
	h := http.Header{"Content-Type": {"application/x-ndjson"}}
	one, two := `["value","i","1"]`+"\n", `["value","i","2"]`+"\n"
	for _, c := range []struct {
		body       string
		cut        bool
		values     int
		failed, ok bool
	}{
		{one + `["shutdown"]` + "\n", false, 1, true, true},
		{one + two, true, 2, false, true},
		{one + `["ping"]` + "\n", true, 1, false, true},
		{one + two, false, 0, false, false},
		{`["shutdown",1]` + "\n", false, 0, false, false},
	} {
		values, failed, err := readFrames(http.StatusOK, h, []byte(c.body), reflect.TypeFor[int](), c.cut)
		if len(values) != c.values || failed != c.failed || (err == nil) != c.ok {
			t.Errorf("%q cut %v: %d values, failed %v, %v", c.body, c.cut, len(values), failed, err)
		}
	}
	if !isValueFrame([]byte(`["value","i","1"]`)) || isValueFrame([]byte(`["ping"]`)) || isValueFrame([]byte(`x`)) {
		t.Error("isValueFrame")
	}
}
