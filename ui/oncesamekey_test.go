package ui

import (
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// A call of OncePerRequest from inside its own fn for the SAME key: the
// package comment says fn must not; it should panic with a message, not
// wait for itself.
func TestOncePerRequestSameKeyInsideFnPanics(t *testing.T) {
	type outcome struct {
		panicked any
	}
	done := make(chan outcome, 1)
	go func() {
		var got outcome
		defer func() { got.panicked = recover(); done <- got }()
		serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			OncePerRequest(ctx, onceNested{}, func() int { return OncePerRequest(ctx, onceNested{}, func() int { return 1 }) })
		})
	}()
	select {
	case got := <-done:
		if got.panicked == nil {
			t.Error("no panic and no deadlock: the call returned")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the call for its own key from inside fn waits for itself: a deadlock; it should panic with a message")
	}
}

// A's fn calls B, B's fn calls A: the call for A panics naming A; nothing
// is kept for either, and a later call for A calls fn again, which may call
// B.
func TestOncePerRequestOwnKeyThroughAnother(t *testing.T) {
	serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var a func() int
		b := func() int { return OncePerRequest(ctx, onceNested{}, a) + 1 }
		a = func() int { return OncePerRequest(ctx, onceInside{}, b) + 1 }
		mustPanic(t, "A through B", func() { OncePerRequest(ctx, onceNested{}, a) },
			"ui.OncePerRequest: fn called OncePerRequest for its own key ui.onceNested: it would wait for itself")
		got := OncePerRequest(ctx, onceNested{}, func() int { return OncePerRequest(ctx, onceInside{}, func() int { return 1 }) + 1 })
		if got != 2 || OncePerRequest(ctx, onceInside{}, func() int { return 9 }) != 1 {
			t.Errorf("after the panic: A %d", got)
		}
	})
}

// Two goroutines of one request call one key while fn runs: the second
// waits, and both get the value of one call of fn.
func TestOncePerRequestTwoGoroutinesWait(t *testing.T) {
	serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		started, release := make(chan struct{}), make(chan struct{})
		var calls atomic.Int64
		fn := func() string { calls.Add(1); close(started); <-release; return "v" }
		got := make(chan string, 2)
		go func() { got <- OncePerRequest(ctx, onceNested{}, fn) }()
		<-started
		go func() { got <- OncePerRequest(ctx, onceNested{}, fn) }()
		time.Sleep(20 * time.Millisecond) // the second call finds fn running
		close(release)
		if first, second := <-got, <-got; first != "v" || second != "v" || calls.Load() != 1 {
			t.Errorf("values %q %q, fn called %d times", first, second, calls.Load())
		}
	})
}
