package ui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

type streamRow struct {
	N    int
	Name string
}

// What the streams of these tests saw of send, for the tests to read.
var (
	streamSendErr atomic.Pointer[error]
	streamSent    atomic.Int64
	streamRelease = make(chan struct{})
	streamHold    chan struct{}
	streamWaiting = make(chan struct{})
)

// sendErr returns the last error send gave, or nil.
func sendErr() error {
	if p := streamSendErr.Load(); p != nil {
		return *p
	}
	return nil
}

func recordSend(err error) error {
	if err != nil {
		streamSendErr.Store(&err)
	} else {
		streamSent.Add(1)
	}
	return err
}

// The streams of these tests, with names unique in the package's tests.
var (
	_ = NewStream1("uiStreamTest.rows", func(cx *Cx, n int, send func(streamRow) error) error {
		for i := range n {
			if err := send(streamRow{N: i, Name: "r" + strconv.Itoa(i)}); err != nil {
				return err
			}
		}
		return nil
	})
	_ = NewStream0("uiStreamTest.none", func(cx *Cx, send func(int) error) error { return nil })
	_ = NewStream0("uiStreamTest.errAfter", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		return errors.New("secret detail")
	})
	_ = NewStream0("uiStreamTest.panicBefore", func(cx *Cx, send func(int) error) error { panic("secret panic") })
	_ = NewStream0("uiStreamTest.panicAfter", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		panic("secret panic")
	})
	_ = NewStream0("uiStreamTest.redirectBefore", func(cx *Cx, send func(int) error) error {
		cx.Redirect("/login")
		return nil
	})
	_ = NewStream0("uiStreamTest.redirectAfter", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		cx.Redirect("/login")
		return nil
	})
	_ = NewStream0("uiStreamTest.emit", func(cx *Cx, send func(int) error) error {
		cx.Emit("app:toast")
		return nil
	})
	_ = NewStream0("uiStreamTest.values", func(cx *Cx, send func(int) error) error {
		for i := range 3 {
			if recordSend(send(i)) != nil {
				return nil // the stream ends failed all the same
			}
		}
		return nil
	}, StreamLimits{Values: 2})
	_ = NewStream0("uiStreamTest.big", func(cx *Cx, send func(string) error) error {
		_ = send("short")
		return recordSend(send(strings.Repeat("x", 100)))
	}, StreamLimits{ValueBytes: 64})
	_ = NewStream0("uiStreamTest.slow", func(cx *Cx, send func(int) error) error {
		for i := 0; ; i++ {
			if err := recordSend(send(i)); err != nil {
				return err
			}
			time.Sleep(300 * time.Millisecond)
		}
	}, StreamLimits{Duration: time.Second})
	_ = NewStream0("uiStreamTest.quiet", func(cx *Cx, send func(int) error) error {
		<-cx.Context().Done()
		return nil
	}, StreamLimits{Duration: time.Second})
	_ = NewStream0("uiStreamTest.gone", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		streamWaiting <- struct{}{}
		<-streamRelease
		return recordSend(send(2))
	})
	streamShard = NewShard0("uiStreamTest.shard", func() templ.Component { return templ.NopComponent })
	_           = NewStream0("uiStreamTest.refresh", func(cx *Cx, send func(int) error) error {
		cx.Refresh(streamShard)
		return nil
	})
	_ = NewStream0("uiStreamTest.failBefore", func(cx *Cx, send func(int) error) error {
		cx.Fail(http.StatusForbidden)
		return nil
	})
	_ = NewStream0("uiStreamTest.failAfter", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		cx.Fail(http.StatusForbidden)
		return nil
	})
	// stuck sends a value and then blocks on streamHold, ignoring its
	// context, as a function blocked in I/O would.
	_ = NewStream0("uiStreamTest.stuck", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		<-streamHold
		return nil
	}, StreamLimits{Duration: time.Second})
	_ = NewStream0("uiStreamTest.overlap", func(cx *Cx, send func(int) error) error { return nil }, Overlap)
	_ = NewStream1("uiStreamTest.latest", func(cx *Cx, q string, send func(string) error) error { return send(q) }, Latest)
	_ = NewProc0("uiStreamTest.proc", func(cx *Cx) int { return 1 })
)

// postStream sends body to the stream name as the runtime does; edit
// changes the request first.
func postStream(name, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return postRuntime(newStreamHandler(), streamPath+name, body, edit)
}

func frames(rw *httptest.ResponseRecorder) []string {
	return strings.Split(strings.TrimSuffix(rw.Body.String(), "\n"), "\n")
}

// Scenario "Three rows".
func TestStreamFrames(t *testing.T) {
	rw := postStream("uiStreamTest.rows", `["3"]`, nil)
	h := rw.Header()
	if rw.Code != http.StatusOK || h.Get("Content-Type") != "application/x-ndjson" || h.Get("Cache-Control") != "no-store" ||
		h.Get("X-Accel-Buffering") != "no" || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("%d %v", rw.Code, h)
	}
	row := `"{N:i,Name:t}"`
	want := []string{
		`["value",` + row + `,{"N":"0","Name":"r0"}]`,
		`["value",` + row + `,{"N":"1","Name":"r1"}]`,
		`["value",` + row + `,{"N":"2","Name":"r2"}]`,
		`["end"]`,
	}
	if got := frames(rw); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("frames\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !rw.Flushed {
		t.Error("not flushed")
	}
	if rw := postStream("uiStreamTest.none", `[]`, nil); rw.Code != http.StatusOK || rw.Body.String() != "[\"end\"]\n" {
		t.Errorf("no value: %d %q", rw.Code, rw.Body)
	}
}

// Scenario "Error after a value", and a panic after a value: the body
// ends with ["fail"], without detail; the log has it.
func TestStreamFailAfterValue(t *testing.T) {
	for _, name := range []string{"uiStreamTest.errAfter", "uiStreamTest.panicAfter"} {
		log := captureCallLog(t)
		rw := postStream(name, `[]`, nil)
		if got := frames(rw); rw.Code != http.StatusOK || len(got) != 2 || got[1] != `["fail"]` || strings.Contains(rw.Body.String(), "secret") {
			t.Errorf("%s: %d %q", name, rw.Code, rw.Body)
		}
		if !strings.Contains(log.String(), "secret") || !strings.Contains(log.String(), name) {
			t.Errorf("%s: log %s", name, log)
		}
	}
}

// Scenarios "Redirect before a value" and "Redirect after a value", a
// panic before a value (500 as a call), and cx.Emit, refused in a stream.
func TestStreamRedirectsAndPanics(t *testing.T) {
	log := captureCallLog(t)
	rw := postStream("uiStreamTest.redirectBefore", `[]`, nil)
	if rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/login" || rw.Body.Len() != 0 {
		t.Errorf("redirect before: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	rw = postStream("uiStreamTest.redirectAfter", `[]`, nil)
	if got := frames(rw); rw.Code != http.StatusOK || got[len(got)-1] != `["fail"]` || !strings.Contains(log.String(), "redirect refused") {
		t.Errorf("redirect after: %d %q, log %s", rw.Code, rw.Body, log)
	}
	rw = postStream("uiStreamTest.panicBefore", `[]`, nil)
	if rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), "secret") {
		t.Errorf("panic before: %d %q", rw.Code, rw.Body)
	}
	if !strings.Contains(log.String(), "stream=uiStreamTest.panicBefore") || !strings.Contains(log.String(), "secret panic") {
		t.Errorf("panic before: the log does not hold the panic: %s", log)
	}
	rw = postStream("uiStreamTest.refresh", `[]`, nil)
	if rw.Body.String() != "[\"fail\"]\n" || rw.Header().Get(refreshHeader) != "" {
		t.Errorf("refresh: %q %v", rw.Body, rw.Header())
	}
	// cx.Fail: as a call before the first value, refused after it.
	if rw := postStream("uiStreamTest.failBefore", `[]`, nil); rw.Code != http.StatusForbidden {
		t.Errorf("fail before: %d %q", rw.Code, rw.Body)
	}
	rw = postStream("uiStreamTest.failAfter", `[]`, nil)
	if got := frames(rw); rw.Code != http.StatusOK || got[len(got)-1] != `["fail"]` || !strings.Contains(log.String(), "failure status refused") {
		t.Errorf("fail after: %d %q", rw.Code, rw.Body)
	}
	rw = postStream("uiStreamTest.emit", `[]`, nil)
	if rw.Body.String() != "[\"fail\"]\n" || !strings.Contains(log.String(), "cx.Emit and cx.Refresh are not supported in a stream") {
		t.Errorf("emit: %q, log %s", rw.Body, log)
	}
}

// A writer without a write deadline (the recorder has none) is said once
// per stream, at debug level: the server's WriteTimeout stays in force.
func TestStreamUnsupportedWriterLogged(t *testing.T) {
	buf := captureShardLog(t)
	postStream("uiStreamTest.rows", `["3"]`, nil)
	if n := strings.Count(buf.String(), "level=DEBUG"); n != 1 || !strings.Contains(buf.String(), "write deadline") || !strings.Contains(buf.String(), "uiStreamTest.rows") {
		t.Errorf("%d records: %s", n, buf.String())
	}
}

// Requirement "Stream limits": values and bytes.
func TestStreamLimits(t *testing.T) {
	log := captureCallLog(t)
	streamSent.Store(0)
	rw := postStream("uiStreamTest.values", `[]`, nil)
	if got := frames(rw); len(got) != 3 || got[2] != `["fail"]` || streamSent.Load() != 2 || sendErr() == nil {
		t.Errorf("values: %q, sent %d", rw.Body, streamSent.Load())
	}
	streamSendErr.Store(nil)
	rw = postStream("uiStreamTest.big", `[]`, nil)
	if got := frames(rw); len(got) != 2 || got[0] != `["value","t","short"]` || got[1] != `["fail"]` || sendErr() == nil {
		t.Errorf("big: %q", rw.Body)
	}
	for _, want := range []string{"more than 2 values", "over the limit of 64"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log lacks %q: %s", want, log)
		}
	}
}

// Scenario "Duration over", in a bubble with a synthetic clock: a stream
// that keeps sending, and one that waits for its context.
func TestStreamDuration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		captureCallLog(t)
		streamSent.Store(0)
		streamSendErr.Store(nil)
		start := time.Now()
		rw := postStream("uiStreamTest.slow", `[]`, nil)
		got := frames(rw)
		if got[len(got)-1] != `["fail"]` || streamSent.Load() != 4 || !errors.Is(sendErr(), context.DeadlineExceeded) {
			t.Errorf("slow: %q, sent %d, err %v", rw.Body, streamSent.Load(), sendErr())
		}
		if elapsed := time.Since(start); elapsed < time.Second || elapsed > 1300*time.Millisecond {
			t.Errorf("ran %s", elapsed)
		}
		if rw := postStream("uiStreamTest.quiet", `[]`, nil); rw.Body.String() != "[\"fail\"]\n" {
			t.Errorf("quiet: %q", rw.Body)
		}
	})
}

// A function that ignores its context and blocks cannot hold the request:
// past its duration and a short grace the answer ends with ["fail"], the
// handler returns, and the function's goroutine alone goes on until it
// returns. Its later sends fail.
func TestStreamOutlivingItsLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := captureCallLog(t)
		streamHold = make(chan struct{})
		start := time.Now()
		rw := postStream("uiStreamTest.stuck", `[]`, nil)
		if elapsed := time.Since(start); elapsed != time.Second+streamGrace {
			t.Errorf("answered after %s", elapsed)
		}
		if got := frames(rw); len(got) != 2 || got[1] != `["fail"]` || !strings.Contains(log.String(), "outlived") {
			t.Errorf("%q, log %s", rw.Body, log)
		}
		close(streamHold)
		synctest.Wait()
		if got := frames(rw); len(got) != 2 {
			t.Errorf("written after the handler returned: %q", rw.Body)
		}
	})
}

// Scenario "Aborted request": the client goes away after the first value;
// the next send returns an error, nothing more is written and nothing is
// logged.
func TestStreamClientGone(t *testing.T) {
	log := captureCallLog(t)
	streamSendErr.Store(nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan *httptest.ResponseRecorder)
	go func() {
		done <- postStream("uiStreamTest.gone", `[]`, func(r *http.Request) { *r = *r.WithContext(ctx) })
	}()
	<-streamWaiting
	cancel()
	streamRelease <- struct{}{}
	rw := <-done
	if got := frames(rw); len(got) != 1 || !errors.Is(sendErr(), errStreamGone) || log.Len() != 0 {
		t.Errorf("%q, err %v, log %s", rw.Body, sendErr(), log)
	}
}

// Requirement "The stream endpoint checks requests as a call", and the
// 404s across the two endpoints.
func TestStreamRequestsChecked(t *testing.T) {
	for _, c := range []struct {
		name, body string
		edit       func(r *http.Request)
		want       int
	}{
		{"uiStreamTest.rows", `["1"]`, func(r *http.Request) { r.Header.Del("X-Templstack-Request") }, http.StatusForbidden},
		{"uiStreamTest.rows", `["1"]`, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"uiStreamTest.rows", `["1"]`, func(r *http.Request) { r.Method = http.MethodGet }, http.StatusMethodNotAllowed},
		{"uiStreamTest.rows", `["1"]`, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		{"uiStreamTest.rows", `["x"]`, nil, http.StatusBadRequest},
		{"uiStreamTest.rows", `["` + strings.Repeat("1", maxBody) + `"]`, nil, http.StatusRequestEntityTooLarge},
		{"uiStreamTest.proc", `[]`, nil, http.StatusNotFound},
		{"uiStreamTest.missing", `[]`, nil, http.StatusNotFound},
	} {
		if rw := postStream(c.name, c.body, c.edit); rw.Code != c.want || rw.Header().Get("Content-Type") == "application/x-ndjson" {
			t.Errorf("%s %.20s: %d, want %d", c.name, c.body, rw.Code, c.want)
		}
	}
	if rw := postCall("uiStreamTest.rows", `["1"]`, nil); rw.Code != http.StatusNotFound {
		t.Errorf("call endpoint with a stream: %d", rw.Code)
	}
	r := httptest.NewRequest(http.MethodPost, streamPath+"uiStreamTest.none", strings.NewReader(`[]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	rw := httptest.NewRecorder()
	Assets().ServeHTTP(rw, r)
	if rw.Body.String() != "[\"end\"]\n" {
		t.Errorf("through Assets: %d %q", rw.Code, rw.Body)
	}
}

// Requirement "Declaring a stream": the options, and a name of a procedure.
func TestStreamDeclarationRefused(t *testing.T) {
	fn := func(cx *Cx, send func(int) error) error { return nil }
	for _, c := range []struct {
		name string
		opts []StreamOption
		want string
	}{
		{"uiStreamTest.proc", nil, "created twice"},
		{"uiStreamTest.twoLimits", []StreamOption{StreamLimits{Values: 1}, StreamLimits{Values: 2}}, "2 StreamLimits"},
		{"uiStreamTest.twoPolicies", []StreamOption{Drop, Queue}, "2 policies"},
		{"uiStreamTest.bigFrame", []StreamOption{StreamLimits{ValueBytes: maxFrameBytes + 1}}, "out of range"},
		{"uiStreamTest.negative", []StreamOption{StreamLimits{Duration: -2}}, "out of range"},
	} {
		message := func() (message string) {
			defer func() { message, _ = recover().(string) }()
			NewStream0(c.name, fn, c.opts...)
			return ""
		}()
		if !strings.Contains(message, c.name) || !strings.Contains(message, c.want) {
			t.Errorf("%s: panic %q", c.name, message)
		}
	}
	if message := func() (message string) {
		defer func() { message, _ = recover().(string) }()
		NewStream0("uiStreamTest.mapValue", func(cx *Cx, send func(map[string]int) error) error { return nil })
		return ""
	}(); !strings.Contains(message, "map[string]int") {
		t.Errorf("map value: %q", message)
	}
	for typ, create := range map[string]func(){
		"int64": func() {
			NewStream0("uiStreamTest.int64Value", func(cx *Cx, send func(int64) error) error { return nil })
		},
		"uint64": func() {
			NewStream0("uiStreamTest.uint64Value", func(cx *Cx, send func(uint64) error) error { return nil })
		},
	} {
		message := func() (message string) {
			defer func() { message, _ = recover().(string) }()
			create()
			return ""
		}()
		if !strings.Contains(message, typ) || !strings.Contains(message, "use int and convert at the boundary, as int(id)") {
			t.Errorf("%s value: %q", typ, message)
		}
	}
}

// A stream is a capture as a procedure is, with its policy; Each panics
// on the server.
func TestStreamCapture(t *testing.T) {
	got, err := render.Payload([]any{Stream1[string, string]{name: "uiStreamTest.latest"}})
	if err != nil || got != `[["uiStreamTest.latest","latest"]]` {
		t.Errorf("%s %v", got, err)
	}
	// Scenario "Default policy of a stream": latest, and overlap only when
	// declared, written as the name alone.
	for _, c := range []struct{ name, want string }{
		{"uiStreamTest.none", `[["uiStreamTest.none","latest"]]`},
		{"uiStreamTest.overlap", `["uiStreamTest.overlap"]`},
	} {
		if got, err := render.Payload([]any{Stream0[int]{name: c.name}}); err != nil || got != c.want {
			t.Errorf("%s: %s %v", c.name, got, err)
		}
	}
	message := func() (message string) {
		defer func() { message, _ = recover().(string) }()
		Stream1[string, string]{name: "uiStreamTest.latest"}.Each("q", func(string) {})
		return ""
	}()
	if !strings.Contains(message, "uiStreamTest.latest") {
		t.Errorf("Each on the server: %q", message)
	}
	var table proceduresTable
	readShared(t, "procedures.json", &table)
	if table.StreamLimits.FrameBytes != maxFrameBytes {
		t.Errorf("frameBytes: the table %d, the server %d", table.StreamLimits.FrameBytes, maxFrameBytes)
	}
}

// A stream without Restart of another visitor's page is refused, as a call.
func TestStreamVisitor(t *testing.T) {
	testActVisitor(t, `["1"]`, `[`, countRuns, func(body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		return postRuntime(Assets(), streamPath+"uiVisitorTest.stream", body, edit)
	})
}
