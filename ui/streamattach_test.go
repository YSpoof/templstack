package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// attachPos is the value of the attach tests' counting stream.
type attachPos struct{ Pos int }

// attachDone receives the label of each hold stream whose context ended.
var attachDone = make(chan string, 256)

// The restarting streams of the attach tests.
var (
	attachTicks = NewStream1("uiAttachTest.ticks", func(cx *Cx, n int, send func(attachPos) error) error {
		for i := range n {
			if err := send(attachPos{i + 1}); err != nil {
				return err
			}
		}
		return nil
	}, Restart)
	attachHold = NewStream1("uiAttachTest.hold", func(cx *Cx, label string, send func(int) error) error {
		defer func() { attachDone <- label }()
		if !strings.HasPrefix(label, "quiet") {
			if err := send(1); err != nil {
				return err
			}
		}
		<-cx.Done()
		return nil
	}, StreamLimits{Duration: NoLimit, Values: NoLimit}, Restart)
	_ = NewStream1("uiAttachTest.before", func(cx *Cx, what string, send func(int) error) error {
		switch what {
		case "redirect":
			cx.Redirect("/login")
		case "fail":
			cx.Fail(http.StatusForbidden)
		case "panic":
			panic("broke before a value")
		case "cookie":
			SetCookie(cx, "seen", "1", time.Hour)
			return send(1)
		case "cookie after":
			if err := send(1); err != nil {
				return err
			}
			SetCookie(cx, "late", "1", time.Hour)
		}
		return nil
	}, Restart)
	_ = NewStream0("uiAttachTest.slow", func(cx *Cx, send func(int) error) error {
		for {
			if err := send(1); err != nil {
				return err
			}
			time.Sleep(50 * time.Millisecond)
		}
	}, StreamLimits{Duration: 200 * time.Millisecond}, Restart)
	_ = NewStream0("uiAttachTest.values", func(cx *Cx, send func(int) error) error {
		for range 3 {
			if err := send(1); err != nil {
				return err
			}
		}
		return nil
	}, StreamLimits{Values: 2}, Restart)
	_ = NewStream0("uiAttachTest.deaf", func(cx *Cx, send func(int) error) error {
		send(1)
		time.Sleep(200*time.Millisecond + streamGrace + 300*time.Millisecond) // ignores its context
		return nil
	}, StreamLimits{Duration: 200 * time.Millisecond}, Restart)
	_ = NewStream1("uiAttachTest.sized", func(cx *Cx, pos int, send func(attachPos) error) error {
		return send(attachPos{pos})
	}, StreamLimits{ValueBytes: len(`["value",1,{"Pos":"9"}]`) + 1}, Restart)
	_ = NewStream0("uiAttachTest.direct", func(cx *Cx, send func(int) error) error { return send(1) })
)

// attachTo sends an attach request of stream with the JSON args body, the
// header value at, and edit, to server.
func attachTo(t *testing.T, server *httptest.Server, stream, body, at string, edit func(r *http.Request)) *http.Response {
	t.Helper()
	r, _ := http.NewRequest(http.MethodPost, server.URL+streamPath+stream, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if at != "" {
		r.Header.Set(attachHeader, at)
	}
	if edit != nil {
		edit(r)
	}
	res, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

// wantAttach checks that res answers the attach request with status and
// the attach header attach, and an empty body for 200.
func wantAttach(t *testing.T, what string, res *http.Response, status int, attach string) {
	t.Helper()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != status || res.Header.Get(attachHeader) != attach || status == http.StatusOK && len(body) != 0 {
		t.Errorf("%s: %d %q %q, want %d %q", what, res.StatusCode, res.Header.Get(attachHeader), body, status, attach)
	}
}

// streamsOf returns how many streams the connection id holds.
func streamsOf(id string) int {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if c := hub.byID[id]; c != nil {
		return len(c.streams)
	}
	return -1
}

// waitDone waits for the context of the hold streams labels to end.
func waitDone(t *testing.T, labels ...string) {
	t.Helper()
	want := map[string]bool{}
	for _, l := range labels {
		want[l] = true
	}
	for len(want) > 0 {
		select {
		case l := <-attachDone:
			delete(want, l)
		case <-time.After(5 * time.Second):
			t.Fatalf("the context of %v did not end", want)
		}
	}
}

// Scenario "Values on the connection": the attach answer is 200 attached
// with an empty body; the connection receives the attach frame with the
// type once, then each value without it, then the end; the id is freed.
func TestAttachValues(t *testing.T) {
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiAttachTest.ticks", "[\"2\"]", id+".3", nil), http.StatusOK, attachAttached)
	for _, want := range []string{`["attach",3,"{Pos:i}"]`, `["value",3,{"Pos":"1"}]`, `["value",3,{"Pos":"2"}]`, `["end",3]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s, want %s", line, want)
		}
	}
	time.Sleep(50 * time.Millisecond)
	if n := streamsOf(id); n != 0 {
		t.Errorf("%d streams held after the end", n)
	}
}

// Scenario "Redirect before a value", and every other end before the first
// frame: answered as a call on the attach request, nothing on the
// connection, the id free again; a cookie set before the start comes with
// the attached answer.
func TestAttachBeforeStart(t *testing.T) {
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	for _, tc := range []struct {
		what   string
		status int
	}{{"redirect", http.StatusNoContent}, {"fail", http.StatusForbidden}, {"panic", http.StatusInternalServerError}} {
		res := attachTo(t, server, "uiAttachTest.before", `["`+tc.what+`"]`, id+".5", nil)
		if res.StatusCode != tc.status || res.Header.Get(attachHeader) != "" {
			t.Errorf("%s: %d %v", tc.what, res.StatusCode, res.Header)
		}
		if tc.what == "redirect" && res.Header.Get("X-Templstack-Redirect") != "/login" {
			t.Errorf("redirect: %v", res.Header)
		}
	}
	c.nothingWithin(t, 100*time.Millisecond)
	res := attachTo(t, server, "uiAttachTest.before", `["cookie"]`, id+".5", nil)
	if res.StatusCode != http.StatusOK || !strings.Contains(res.Header.Get("Set-Cookie"), "seen=") {
		t.Errorf("cookie: %d %v", res.StatusCode, res.Header)
	}
	for _, want := range []string{`["attach",5,"i"]`, `["value",5,"1"]`, `["end",5]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s, want %s", line, want)
		}
	}
}

// A cookie set after the start panics, as after a direct stream's first
// frame: the stream ends as failed.
func TestAttachCookieAfterStart(t *testing.T) {
	server := liveServer(t)
	logged := captureCallLog(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiAttachTest.before", `["cookie after"]`, id+".1", nil), http.StatusOK, attachAttached)
	for _, want := range []string{`["attach",1,"i"]`, `["value",1,"1"]`, `["fail",1]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s, want %s", line, want)
		}
	}
	if !strings.Contains(logged.String(), "header is already written") {
		t.Errorf("log: %s", logged)
	}
}

// Requirement "Attaching a stream to the live connection": stale for an
// unknown connection or another session, before the function runs; 400
// for another form of the header and for a stream without Restart.
func TestAttachRefused(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	_, id := openRaw(t, server, `{"shards":{}}`, withSession(plantedToken))
	runs := len(attachDone)
	for _, tc := range []struct {
		what, at string
		edit     func(r *http.Request)
		status   int
		attach   string
	}{
		{"unknown connection", "AAAAAAAAAAAAAAAAAAAAAA.1", withSession(plantedToken), http.StatusConflict, attachStale},
		{"another session", id + ".1", withSession(otherToken), http.StatusConflict, attachStale},
		{"no session", id + ".1", nil, http.StatusConflict, attachStale},
		{"no id", id, withSession(plantedToken), http.StatusBadRequest, ""},
		{"id 0", id + ".0", withSession(plantedToken), http.StatusBadRequest, ""},
		{"id over 2^31-1", id + ".2147483648", withSession(plantedToken), http.StatusBadRequest, ""},
		{"leading zero", id + ".01", withSession(plantedToken), http.StatusBadRequest, ""},
		{"short connection", id[1:] + ".1", withSession(plantedToken), http.StatusBadRequest, ""},
	} {
		wantAttach(t, tc.what, attachTo(t, server, "uiAttachTest.hold", `["x"]`, tc.at, tc.edit), tc.status, tc.attach)
	}
	wantAttach(t, "no Restart", attachTo(t, server, "uiAttachTest.direct", `[]`, id+".1", withSession(plantedToken)), http.StatusBadRequest, "")
	if len(attachDone) != runs || streamsOf(id) != 0 {
		t.Errorf("a refused attach ran or held a stream")
	}
}

// Scenario "Refused by the stream's chain": the chain's answer, nothing
// attached; the request checks come first.
func TestAttachChain(t *testing.T) {
	withItemChain(t, streamEndpoint.key, "uiAttachTest.hold", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-User") == "" {
				http.Error(rw, "sign in", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	_, id := openRaw(t, server, `{"shards":{}}`, nil)
	res := attachTo(t, server, "uiAttachTest.hold", `["chain"]`, id+".1", nil)
	if res.StatusCode != http.StatusUnauthorized || streamsOf(id) != 0 {
		t.Errorf("signed out: %d, %d streams", res.StatusCode, streamsOf(id))
	}
	res = attachTo(t, server, "uiAttachTest.hold", `["chain"]`, id+".1", func(r *http.Request) { r.Header.Del("X-Templstack-Request") })
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("missing header: %d", res.StatusCode)
	}
	wantAttach(t, "signed in", attachTo(t, server, "uiAttachTest.hold", `["chain"]`, id+".1", func(r *http.Request) { r.Header.Set("X-User", "ana") }), http.StatusOK, attachAttached)
}

// Scenario "Thirty-third stream": a connection holds 32; one more, or an
// id in use, is full. Detach, then the connection's end, ends their
// functions' contexts, and the connection stays open after a detach.
func TestAttachFullDetachEnd(t *testing.T) {
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	var labels []string
	for i := range liveMaxStreams {
		label := "full" + strconv.Itoa(i)
		labels = append(labels, label)
		wantAttach(t, label, attachTo(t, server, "uiAttachTest.hold", `["`+label+`"]`, fmt.Sprintf("%s.%d", id, i+1), nil), http.StatusOK, attachAttached)
	}
	wantAttach(t, "33rd", attachTo(t, server, "uiAttachTest.hold", `["x"]`, id+".99", nil), http.StatusConflict, attachFull)
	if streamsOf(id) != liveMaxStreams {
		t.Fatalf("%d streams", streamsOf(id))
	}
	detach := func(body string, edit func(r *http.Request)) int {
		r, _ := http.NewRequest(http.MethodPost, server.URL+detachPath, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		if edit != nil {
			edit(r)
		}
		res, err := server.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if status := detach(`{"conn":"`+id+`","streams":[1,2]}`, nil); status != http.StatusNoContent {
		t.Errorf("detach: %d", status)
	}
	waitDone(t, labels[0], labels[1])
	for _, tc := range []struct {
		body   string
		edit   func(r *http.Request)
		status int
	}{
		{`{"conn":"AAAAAAAAAAAAAAAAAAAAAA","streams":[3]}`, nil, http.StatusNoContent},
		{`{"conn":"` + id + `","streams":[0]}`, nil, http.StatusBadRequest},
		{`{"conn":"` + id + `","streams":[3],"x":1}`, nil, http.StatusBadRequest},
		{`{"conn":"` + id + `","streams":[` + strings.Repeat("3,", 32) + `3]}`, nil, http.StatusBadRequest},
		{`{"conn":"` + id + `","streams":[3]}`, func(r *http.Request) { r.Header.Del("X-Templstack-Request") }, http.StatusForbidden},
	} {
		if status := detach(tc.body, tc.edit); status != tc.status {
			t.Errorf("%.60s: %d, want %d", tc.body, status, tc.status)
		}
	}
	select {
	case l := <-attachDone:
		t.Errorf("%s ended by a refused or foreign detach", l)
	case <-time.After(100 * time.Millisecond):
	}
	c.cancel()
	waitDone(t, labels[2:]...)
}

// The limits of an attached stream: its duration and values end it with
// ["fail", ID]; a function that outlives its duration and the grace is
// logged and ended so.
func TestAttachLimits(t *testing.T) {
	server := liveServer(t)
	logged := captureCallLog(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	for n, stream := range []string{"uiAttachTest.slow", "uiAttachTest.values", "uiAttachTest.deaf"} {
		at := strconv.Itoa(n + 1)
		wantAttach(t, stream, attachTo(t, server, stream, `[]`, id+"."+at, nil), http.StatusOK, attachAttached)
		for line := c.next(t, 5*time.Second); line != `["fail",`+at+`]`; line = c.next(t, 5*time.Second) {
			if !strings.HasPrefix(line, `["attach",`+at+`,`) && !strings.HasPrefix(line, `["value",`+at+`,`) {
				t.Fatalf("%s: %s", stream, line)
			}
		}
	}
	if !strings.Contains(logged.String(), "outlived its limit") || !strings.Contains(logged.String(), "more than 2 values") {
		t.Errorf("log: %s", logged)
	}
}

// Scenario "Value over its limit" on the attached frame: the stream's
// ValueBytes fits the attached frame of a one-digit value, which a direct
// frame, with the type, does not; a longer value breaks it.
func TestAttachValueBytes(t *testing.T) {
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "fits", attachTo(t, server, "uiAttachTest.sized", `["9"]`, id+".1", nil), http.StatusOK, attachAttached)
	for _, want := range []string{`["attach",1,"{Pos:i}"]`, `["value",1,{"Pos":"9"}]`, `["end",1]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s, want %s", line, want)
		}
	}
	wantAttach(t, "over", attachTo(t, server, "uiAttachTest.sized", `["10"]`, id+".2", nil), http.StatusOK, attachAttached)
	for _, want := range []string{`["attach",2,"{Pos:i}"]`, `["fail",2]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s, want %s", line, want)
		}
	}
	if direct := postStream("uiAttachTest.sized", `["9"]`, nil); !strings.HasSuffix(direct.Body.String(), `["fail"]`+"\n") {
		t.Errorf("direct: %q", direct.Body)
	}
}

// Scenario "Shutdown": the connection receives one ["shutdown"] and the
// attached function's context ends.
func TestAttachShutdown(t *testing.T) {
	server := httptest.NewUnstartedServer(Assets())
	server.Start()
	t.Cleanup(server.Close)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiAttachTest.hold", `["down"]`, id+".1", nil), http.StatusOK, attachAttached)
	c.next(t, 5*time.Second)
	c.next(t, 5*time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go server.Config.Shutdown(ctx)
	if line := c.next(t, 5*time.Second); line != `["shutdown"]` {
		t.Errorf("%s", line)
	}
	if line := c.next(t, 5*time.Second); line != "" {
		t.Errorf("after the shutdown frame: %s", line)
	}
	waitDone(t, "down")
}

// A stream detached before its first frame: the held request answers 409
// stale, the function's context ends, and nothing reaches the connection.
func TestAttachDetachedBeforeStart(t *testing.T) {
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	answer := make(chan *http.Response, 1)
	go func() { answer <- attachTo(t, server, "uiAttachTest.hold", `["quiet"]`, id+".4", nil) }()
	for streamsOf(id) != 1 {
		time.Sleep(10 * time.Millisecond)
	}
	hub.detach(id, []uint32{4})
	wantAttach(t, "detached", <-answer, http.StatusConflict, attachStale)
	waitDone(t, "quiet")
	c.nothingWithin(t, 100*time.Millisecond)
}

// The measured application's value with its eight fields, and the same
// after its toasts moved to server events (design-live-connection.md,
// "Bytes"); the eight-field struct is rebuilt with names of the same
// length, so the descriptor has the measured 68 bytes.
type (
	measured8 struct {
		Pos, Dur     int
		Playing      bool
		Vol, Version int
		ToastID      int
		Toast        string
		JoinRoom     bool
	}
	measured5 struct {
		Pos, Dur     int
		Playing      bool
		Vol, Version int
	}
)

// Scenario "Eight fields": the line of a value, its newline counted, is 188
// bytes direct and 119 attached as id 3; with five fields 124 and 84; the
// attach frame once 55 bytes, an event of the measured toast 56.
func TestAttachFrameBytes(t *testing.T) {
	lineOf := func(sink streamSink, v any) int {
		t.Helper()
		typed, err := render.TypedValue(reflect.ValueOf(v))
		if err != nil {
			t.Fatal(err)
		}
		frame, err := sink.frame(frameValue, typed)
		if err != nil {
			t.Fatal(err)
		}
		return len(frame) + 1
	}
	attached := func(v any) streamSink {
		typ, _ := render.Descriptor(reflect.TypeOf(v))
		return &attachedSink{id: 3, typ: typ}
	}
	eight := measured8{Pos: 12, Dur: 2450, Playing: true, Vol: 8, Version: 1}
	five := measured5{Pos: 12345, Dur: 245000, Playing: true, Vol: 80, Version: 10}
	for _, tc := range []struct {
		what         string
		v            any
		direct, sent int
	}{{"eight fields", eight, 188, 119}, {"five fields", five, 124, 84}} {
		if d, a := lineOf(&directSink{}, tc.v), lineOf(attached(tc.v), tc.v); d != tc.direct || a != tc.sent {
			t.Errorf("%s: %d bytes direct, %d attached; want %d and %d", tc.what, d, a, tc.direct, tc.sent)
		}
	}
	typ, _ := render.Descriptor(reflect.TypeOf(five))
	if n := len(liveFrame(frameAttach, 3, typ)); n != 55 {
		t.Errorf("attach frame: %d bytes", n)
	}
	if n := len(liveFrame(liveFrameEvent, "player:toast", "Server toast #10 at 07:47:05")); n != 56 {
		t.Errorf("event frame: %d bytes", n)
	}
}

// An attached stream in a testing/synctest bubble: one that sends nothing
// begins after streamPing (the held request answers 200 attached and only
// the attach frame is written); the connection's end ends its function,
// and every goroutine of the stream ends with it, or the bubble would not.
func TestAttachInBubble(t *testing.T) {
	liveBubble(t, func(t *testing.T) {
		c := openInProcess()
		synctest.Wait()
		c.mu.Lock()
		raw := c.id
		c.mu.Unlock()
		if len(raw) != 22 {
			t.Fatalf("open frame %q", c.frames)
		}
		r := httptest.NewRequest(http.MethodPost, streamPath+"uiAttachTest.hold", strings.NewReader(`["quiet in a bubble"]`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set(attachHeader, raw+".1")
		rw := httptest.NewRecorder()
		answered := make(chan struct{})
		go func() {
			defer close(answered)
			Assets().ServeHTTP(rw, r)
		}()
		start := time.Now()
		<-answered
		if waited := time.Since(start); waited != streamPing || rw.Code != http.StatusOK || rw.Header().Get(attachHeader) != attachAttached {
			t.Errorf("answered after %v: %d %v", waited, rw.Code, rw.Header())
		}
		synctest.Wait()
		c.mu.Lock()
		if frames := slices.DeleteFunc(slices.Clone(c.frames), func(f string) bool { return f == `["ping"]` }); len(frames) != 2 || frames[1] != `["attach",1,"i"]` {
			t.Errorf("frames %q", c.frames)
		}
		c.mu.Unlock()
		c.close()
		if label := <-attachDone; label != "quiet in a bubble" {
			t.Errorf("ended %s", label)
		}
	})
}

// A restarting stream of another visitor's page is served and marked, in
// its own answer and attached to the page's live connection.
func TestRestartVisitor(t *testing.T) {
	server := liveServer(t)
	t.Run("direct", func(t *testing.T) {
		testReadVisitor(t, http.StatusOK, func(edit func(r *http.Request)) (int, http.Header) {
			rw := postRuntime(Assets(), streamPath+"uiVisitorTest.restart", `["1"]`, edit)
			return rw.Code, rw.Result().Header
		})
	})
	t.Run("attached", func(t *testing.T) {
		testReadVisitor(t, http.StatusOK, func(edit func(r *http.Request)) (int, http.Header) {
			_, id := openRaw(t, server, `{"shards":{}}`, withSession(plantedToken))
			res := attachTo(t, server, "uiVisitorTest.restart", `["1"]`, id+".1", edit)
			wantAttach(t, "attach", res, http.StatusOK, attachAttached)
			return res.StatusCode, res.Header
		})
	})
}
