package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// onceKey and otherKey are keys of OncePerRequest in these tests.
type (
	onceKey  struct{}
	otherKey struct{}
)

// The first call for a key in a request calls fn, later ones return its
// result; another key calls its own; another HTTP request never shares a
// value. A nil of an interface type is kept too.
func TestOncePerRequestKeeps(t *testing.T) {
	var calls atomic.Int64
	count := func() int { return int(calls.Add(1)) }
	for request := 1; request <= 2; request++ {
		serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			first := OncePerRequest(ctx, onceKey{}, count)
			if again := OncePerRequest(context.WithValue(ctx, otherKey{}, 1), onceKey{}, count); again != first {
				t.Errorf("request %d: again %d, first %d", request, again, first)
			}
			if other := OncePerRequest(ctx, otherKey{}, count); other != first+1 {
				t.Errorf("request %d: other key %d, first %d", request, other, first)
			}
			if first != 2*request-1 {
				t.Errorf("request %d: first %d, a value of another request", request, first)
			}
			var nilError error
			if err := OncePerRequest(ctx, "error", func() error { return nilError }); err != nil {
				t.Errorf("request %d: %v", request, err)
			}
			if err := OncePerRequest(ctx, "error", func() error { t.Error("called again"); return nil }); err != nil {
				t.Errorf("request %d again: %v", request, err)
			}
		})
	}
	if n := calls.Load(); n != 4 {
		t.Errorf("fn called %d times, want 4", n)
	}
}

// Calls of one key from many goroutines call fn once and get its result.
func TestOncePerRequestConcurrent(t *testing.T) {
	var calls atomic.Int64
	serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
		var wg sync.WaitGroup
		for range 16 {
			wg.Go(func() {
				if v := OncePerRequest(r.Context(), onceKey{}, func() string { calls.Add(1); return "v" }); v != "v" {
					t.Errorf("value %q", v)
				}
			})
		}
		wg.Wait()
	})
	if n := calls.Load(); n != 1 {
		t.Errorf("fn called %d times", n)
	}
}

// fn may set cookies: they go out once with the answer. When fn panics
// nothing is kept, and the next call calls fn again.
func TestOncePerRequestPanicKeepsNothing(t *testing.T) {
	setDev(t, true)
	rw := serveRecorded(localRequest("GET", "/"), func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		mustPanic(t, "fn", func() { OncePerRequest(ctx, onceKey{}, func() int { panic("provider down") }) }, "provider down")
		got := OncePerRequest(ctx, onceKey{}, func() int { SetCookie(ctx, "access", "new", 0); return 2 })
		if got != 2 {
			t.Errorf("after a panic: %d", got)
		}
		OncePerRequest(ctx, onceKey{}, func() int { SetCookie(ctx, "access", "again", 0); return 3 })
		w.WriteHeader(http.StatusOK)
	})
	if got := setCookies(rw); len(got) != 1 || !strings.HasPrefix(got[0], "access=new;") {
		t.Errorf("Set-Cookie %q", got)
	}
}

// A context of no request the framework serves, a nil key, a key that is
// not comparable and another type for a key kept panic, naming the call.
func TestOncePerRequestPanics(t *testing.T) {
	one := func() int { return 1 }
	mustPanic(t, "no request", func() { OncePerRequest(context.Background(), onceKey{}, one) }, "ui.OncePerRequest: the context belongs to no request the framework serves")
	serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		for _, c := range []struct {
			name string
			key  any
			want string
		}{
			{"nil key", nil, "ui.OncePerRequest: the key <nil> is nil or not comparable"},
			{"slice key", []int{1}, "ui.OncePerRequest: the key []int is nil or not comparable"},
		} {
			mustPanic(t, c.name, func() { OncePerRequest(ctx, c.key, one) }, c.want)
		}
		OncePerRequest(ctx, onceKey{}, one)
		mustPanic(t, "another type", func() { OncePerRequest(ctx, onceKey{}, func() string { return "x" }) },
			"ui.OncePerRequest: the key ui.onceKey keeps a value of type int in this request, not string")
	})
}

// onceResourceRuns counts the calls of the fn of uiRunsTest.once.
var onceResourceRuns atomic.Int64

// uiRunsTest.once returns the value kept under onceKey, keeping "resource"
// when there is none: a resource's function may call OncePerRequest.
var _ = NewResource1("uiRunsTest.once", func(cx *Cx, n int) (string, error) {
	return OncePerRequest(cx, onceKey{}, func() string { onceResourceRuns.Add(1); return "resource" }), nil
})

// keeping is a root middleware that keeps "middleware" under onceKey.
func keeping(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		OncePerRequest(r.Context(), onceKey{}, func() string { return "middleware" })
		next.ServeHTTP(rw, r)
	})
}

// A resource's function may call OncePerRequest: in a page data request it
// gets what the middleware kept; alone, without middleware, its reads of
// one request share the first one's value.
func TestOncePerRequestInAResource(t *testing.T) {
	tree := newRunsTree(t, keeping)
	withLink(t, resourceEndpoint.key, "uiRunsTest.once", tree.root)
	rw := postData(dataHandler(t, tree.pages), "/posts/3", `[["uiRunsTest.once",["1"]],["uiRunsTest.once",["2"]]]`, nil)
	if rw.Code != http.StatusOK || rw.Body.String() != `[["t","middleware"],["t","middleware"]]` || onceResourceRuns.Load() != 0 {
		t.Errorf("%d %s, fn %d", rw.Code, rw.Body, onceResourceRuns.Load())
	}
	withLink(t, resourceEndpoint.key, "uiRunsTest.once", nil)
	r := httptest.NewRequest(http.MethodPost, resourcePath+"uiRunsTest.once", strings.NewReader(`[["1"],["2"]]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(requestHeader, "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	rw = httptest.NewRecorder()
	Assets().ServeHTTP(rw, r)
	if rw.Code != http.StatusOK || rw.Body.String() != `[["t","resource"],["t","resource"]]` || onceResourceRuns.Load() != 1 {
		t.Errorf("%d %s, fn %d", rw.Code, rw.Body, onceResourceRuns.Load())
	}
}
