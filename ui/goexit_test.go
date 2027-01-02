package ui

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// Functions of the application that end their goroutine with
// runtime.Goexit, as t.FailNow does: neither a return nor a panic.

// goexitGo releases the value of uiGoexit.told once its attach request is
// answered.
var goexitGo = make(chan struct{})

var (
	_ = NewStream0("uiGoexit.before", func(cx *Cx, send func(int) error) error {
		runtime.Goexit()
		return nil
	}, Restart)
	_ = NewStream0("uiGoexit.after", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		runtime.Goexit()
		return nil
	}, Restart)
	_ = NewStream0("uiGoexit.deferred", func(cx *Cx, send func(int) error) error {
		defer func() { panic("broke in the defer") }()
		_ = send(1)
		runtime.Goexit()
		return nil
	}, Restart)
	_ = NewStream0("uiGoexit.told", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		<-goexitGo
		panic("told to the hook")
	}, Restart)
	_ = NewProc0("uiGoexit.proc", func(cx *Cx) int { runtime.Goexit(); return 1 })
	_ = NewEvent("uiGoexit:audience", Audience(func(context.Context) string { runtime.Goexit(); return "" }))
)

// goexitChild is set in the process that runs a test's body.
const goexitChild = "TEMPLSTACK_TEST_GOEXIT_CHILD"

// inChild runs body in a process of its own, the test binary running this
// test alone, and fails t with its output when it fails: a panic on a
// goroutine nobody recovers ends that process, not this one. env is added to
// its environment. In this process, inChild returns what the child wrote.
func inChild(t *testing.T, body func(t *testing.T), env ...string) (out string, parent bool) {
	t.Helper()
	if os.Getenv(goexitChild) != "" {
		body(t)
		return "", false
	}
	ctx, cancel := context.WithTimeout(t.Context(), testscale.Limit(time.Minute))
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	child.Env = append(append(os.Environ(), goexitChild+"=1"), env...)
	written, err := child.CombinedOutput()
	if err != nil || !strings.Contains(string(written), "--- PASS: "+t.Name()) {
		t.Fatalf("the child: %v\n%s", err, written)
	}
	return string(written), true
}

// wantGoexitLog checks that log has one line of the failure of the stream
// name, which says how it ended.
func wantGoexitLog(t *testing.T, name, log string) {
	t.Helper()
	if strings.Count(log, "ui: stream failed") != 1 || !strings.Contains(log, "stream="+name) || !strings.Contains(log, "runtime.Goexit") {
		t.Errorf("%s: log %s", name, log)
	}
}

// An attached stream whose function ends its goroutine after a value fails
// on the connection, and the program serves on.
func TestGoexitAttached(t *testing.T) {
	inChild(t, func(t *testing.T) {
		server := liveServer(t)
		c, id := openRaw(t, server, `{"shards":{}}`, nil)
		wantAttach(t, "attach", attachTo(t, server, "uiGoexit.after", `[]`, id+".3", nil), http.StatusOK, attachAttached)
		for _, want := range []string{`["attach",3,"i"]`, `["value",3,"1"]`, `["fail",3]`} {
			if line := c.next(t, 5*time.Second); line != want {
				t.Errorf("%s, want %s", line, want)
			}
		}
		wantAttach(t, "the next", attachTo(t, server, "uiAttachTest.ticks", `["1"]`, id+".4", nil), http.StatusOK, attachAttached)
	})
}

// Before its first value, an attached stream and a direct one answer 500,
// as after a panic.
func TestGoexitStreamBeforeValue(t *testing.T) {
	server := liveServer(t)
	_, id := openRaw(t, server, `{"shards":{}}`, nil)
	for what, at := range map[string]string{"direct": "", "attached": id + ".5"} {
		t.Run(what, func(t *testing.T) {
			if res := attachTo(t, server, "uiGoexit.before", `[]`, at, nil); res.StatusCode != http.StatusInternalServerError {
				t.Errorf("%d", res.StatusCode)
			}
		})
	}
}

// A direct stream's failure: its last frame, one line of the log, and the
// error hook told once, of no panic.
func TestGoexitStreamTold(t *testing.T) {
	log := captureCallLog(t)
	got := recordFailures(t)
	// Through a server, which outlives a panic of the handler.
	res := attachTo(t, liveServer(t), "uiGoexit.after", `[]`, "", nil)
	if body, err := io.ReadAll(res.Body); err != nil || res.StatusCode != http.StatusOK || !strings.HasSuffix(string(body), "[\"fail\"]\n") {
		t.Errorf("%d %q, %v", res.StatusCode, body, err)
	}
	wantGoexitLog(t, "uiGoexit.after", log.String())
	wantFailures(t, "after a value", got(), Failure{Kind: "stream", Name: "uiGoexit.after", Status: http.StatusOK})
	if fs := got(); len(fs) == 1 && (fs[0].Panic != nil || fs[0].Err == nil) {
		t.Errorf("told %+v", fs[0])
	}
}

// A panic in the function's own defer, run by runtime.Goexit, is the failure
// told: its value is in the log's line, whose stack names runtime.Goexit.
func TestGoexitThenPanic(t *testing.T) {
	log := captureCallLog(t)
	got := recordFailures(t)
	res := attachTo(t, liveServer(t), "uiGoexit.deferred", `[]`, "", nil)
	if body, err := io.ReadAll(res.Body); err != nil || !strings.HasSuffix(string(body), "[\"fail\"]\n") {
		t.Errorf("%q, %v", body, err)
	}
	wantGoexitLog(t, "uiGoexit.deferred", log.String())
	if !strings.Contains(log.String(), "panic: broke in the defer") {
		t.Errorf("the log lacks the panic: %s", log)
	}
	if fs := got(); len(fs) != 1 || fs[0].Panic != "broke in the defer" {
		t.Errorf("told %+v", fs)
	}
}

// An error hook that ends the goroutine it is called on, an attached
// stream's own, does not leave the page waiting for the stream's end.
func TestGoexitHookOfAttached(t *testing.T) {
	captureCallLog(t)
	hookTo(t, func(*http.Request, Failure) { runtime.Goexit() })
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiGoexit.told", `[]`, id+".3", nil), http.StatusOK, attachAttached)
	goexitGo <- struct{}{}
	for _, want := range []string{`["attach",3,"i"]`, `["value",3,"1"]`, `["fail",3]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s, want %s", line, want)
		}
	}
}

// On a request's own goroutine net/http closes the connection: the client
// is not left waiting, the live connection's place is given back and the
// server serves on.
func TestGoexitOnTheRequest(t *testing.T) {
	server := liveServer(t)
	hub.mu.Lock()
	before := hub.conns
	hub.mu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	call := func() *http.Request {
		r := liveRequest(ctx, server.URL, `[]`, nil)
		r.URL.Path = callPath + "uiGoexit.proc"
		return r
	}
	for what, r := range map[string]*http.Request{
		"procedure": call(),
		"audience":  liveRequest(ctx, server.URL, `{"shards":{},"events":["uiGoexit:audience"]}`, nil),
	} {
		res, err := server.Client().Do(r)
		if err == nil {
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			t.Errorf("%s: answered %d %q", what, res.StatusCode, body)
		} else if ctx.Err() != nil {
			t.Fatalf("%s: the client waited: %v", what, err)
		}
	}
	hub.mu.Lock()
	after := hub.conns
	hub.mu.Unlock()
	if after != before {
		t.Errorf("%d live connections held, %d before", after, before)
	}
}

// A caller that waits for a value of OncePerRequest whose function ended
// its goroutine computes the value itself.
func TestGoexitOncePerRequest(t *testing.T) {
	type key struct{}
	done := make(chan int, 1)
	serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		entered := make(chan struct{})
		go OncePerRequest(ctx, key{}, func() int {
			close(entered)
			time.Sleep(50 * time.Millisecond)
			runtime.Goexit()
			return 1
		})
		<-entered
		go func() { done <- OncePerRequest(ctx, key{}, func() int { return 2 }) }()
		select {
		case v := <-done:
			if v != 2 {
				t.Errorf("value %d", v)
			}
		case <-time.After(5 * time.Second):
			t.Error("the second caller waits")
		}
	})
}
