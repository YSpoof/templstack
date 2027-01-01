package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// The streams of the bound tests (server-events-bounds).
var (
	// boundsRequestDone receives whether cx.Request().Context() of the
	// request stream was done while it ran, then when it ended.
	boundsRequestDone = make(chan [2]bool, 4)
	_                 = NewStream0("uiBoundsTest.request", func(cx *Cx, send func(int) error) error {
		if err := send(1); err != nil {
			return err
		}
		time.Sleep(100 * time.Millisecond) // the attach answered: its handler returned
		running := cx.Request().Context().Err() != nil
		<-cx.Done()
		boundsRequestDone <- [2]bool{running, cx.Request().Context().Err() != nil}
		return nil
	}, StreamLimits{Duration: NoLimit, Values: NoLimit}, Restart)
	_ = NewStream0("uiBoundsTest.abort", func(cx *Cx, send func(int) error) error {
		if err := send(1); err != nil {
			return err
		}
		panic(http.ErrAbortHandler)
	}, StreamLimits{Duration: abortLimit}, Restart)
	_ = NewStream0("uiBoundsTest.silent", func(cx *Cx, send func(int) error) error {
		time.Sleep(400 * time.Millisecond) // past the server's WriteTimeout
		return send(1)
	}, Restart)
)

// Point 1: a connection that keeps no name and holds no attached stream
// ends with ["reconnect"] at the next ping tick, its slot freed; one with
// an attached stream stays.
func TestLiveIdleConnectionEnds(t *testing.T) {
	withLiveTimes(t, 100*time.Millisecond, time.Hour)
	server := liveServer(t)
	before := liveConns()
	idle, _ := openRaw(t, server, `{"shards":{}}`, nil)
	if line := idle.next(t, 2*time.Second); line != `["reconnect"]` {
		t.Errorf("idle: %s", line)
	}
	if line := idle.next(t, 2*time.Second); line != "" {
		t.Errorf("after the reconnect frame: %s", line)
	}
	within := time.Now().Add(2 * time.Second)
	for liveConns() != before && time.Now().Before(within) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := liveConns(); n != before {
		t.Errorf("%d connections counted, want %d", n, before)
	}
	// A tick long enough that a loaded machine attaches the stream before the
	// first one: at 100 ms the connection ended as idle first, now and then.
	withLiveTimes(t, time.Second, time.Hour)
	busy, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiAttachTest.hold", `["busy"]`, id+".1", nil), http.StatusOK, attachAttached)
	for range 2 {
		if line := busy.next(t, 2*time.Second); line == `["reconnect"]` || line == "" {
			t.Fatalf("a connection with an attached stream ended: %q", line)
		}
	}
	busy.cancel()
	waitDone(t, "busy")
}

// Point 2: the held attach request clears the server's WriteTimeout, as a
// direct stream does: a stream silent past it still answers 200 attached.
func TestAttachOutlastsWriteTimeout(t *testing.T) {
	server := httptest.NewUnstartedServer(Assets())
	server.Config.WriteTimeout = 200 * time.Millisecond
	server.Start()
	t.Cleanup(server.Close)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiBoundsTest.silent", `[]`, id+".1", nil), http.StatusOK, attachAttached)
	for _, want := range []string{`["attach",1,"i"]`, `["value",1,"1"]`, `["end",1]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s, want %s", line, want)
		}
	}
}

// Point 4: an attached stream's cx.Request() has the stream's context: not
// done while it runs after the attach answered, done once detached.
func TestAttachRequestContext(t *testing.T) {
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiBoundsTest.request", `[]`, id+".1", nil), http.StatusOK, attachAttached)
	c.next(t, 5*time.Second)
	time.Sleep(200 * time.Millisecond)
	hub.detach(id, []uint32{1})
	select {
	case got := <-boundsRequestDone:
		if got != [2]bool{false, true} {
			t.Errorf("done while running %v, once detached %v", got[0], got[1])
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the stream did not end")
	}
}

// Point 5: a function that panics with http.ErrAbortHandler after the start
// ends its attached stream with ["fail", ID], not silently.
func TestAttachAbortAfterStart(t *testing.T) {
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiBoundsTest.abort", `[]`, id+".2", nil), http.StatusOK, attachAttached)
	for _, want := range []string{`["attach",2,"i"]`, `["value",2,"1"]`, `["fail",2]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s, want %s", line, want)
		}
	}
}

// abortLimit is the duration of uiBoundsTest.abort: long enough that a
// loaded machine sends the value of the test in real time before it, and
// below the 15 s of the stream's ping.
const abortLimit = 10 * time.Second

// slowAnswer is the writer of an attach request whose 200 is under way
// until the stream's limit is over and its handler waits for nothing but
// the function's outcome.
type slowAnswer struct{ *httptest.ResponseRecorder }

func (a slowAnswer) WriteHeader(status int) {
	a.ResponseRecorder.WriteHeader(status)
	time.Sleep(abortLimit)
	synctest.Wait()
}

// Point 5, in the order that once cut the attach request: its handler has
// the function's outcome before it saw that the stream began. The panic is
// told on the connection all the same, and not raised again on a request
// that was answered 200 attached.
func TestAttachAbortSeenBeforeStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, frames := hubConn(""), httptest.NewRecorder()
		defer hub.release(c)
		c.w.rw, c.w.rc = frames, http.NewResponseController(frames)
		r := httptest.NewRequest(http.MethodPost, streamPath+"uiBoundsTest.abort", strings.NewReader("[]"))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set(attachHeader, c.id+".2")
		answer := httptest.NewRecorder()
		func() {
			defer func() {
				if v := recover(); v != nil {
					t.Errorf("the attach request's handler panicked: %v", v)
				}
			}()
			newStreamHandler().ServeHTTP(slowAnswer{answer}, r)
		}()
		synctest.Wait()
		wantAttach(t, "attach", answer.Result(), http.StatusOK, attachAttached)
		if got, want := frames.Body.String(), `["attach",2,"i"]`+"\n"+`["value",2,"1"]`+"\n"+`["fail",2]`+"\n"; got != want {
			t.Errorf("frames %q, want %q", got, want)
		}
		if n := streamsOf(c.id); n != 0 {
			t.Errorf("the connection holds %d streams", n)
		}
	})
}
