package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// hookTo registers hook as the error hook for the rest of the test.
func hookTo(t *testing.T, hook func(*http.Request, Failure)) {
	t.Helper()
	if !errorHook.CompareAndSwap(nil, &hook) {
		t.Fatal("an error hook is registered already")
	}
	t.Cleanup(func() { errorHook.Store(nil) })
}

// recordFailures registers an error hook that records what it is told
// and returns the function that reads the record.
func recordFailures(t *testing.T) func() []Failure {
	t.Helper()
	var mu sync.Mutex
	var got []Failure
	hookTo(t, func(_ *http.Request, f Failure) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, f)
	})
	return func() []Failure {
		mu.Lock()
		defer mu.Unlock()
		return got
	}
}

// wantFailures checks the kind, name and status of each failure told.
func wantFailures(t *testing.T, what string, got []Failure, want ...Failure) {
	t.Helper()
	ok := len(got) == len(want)
	for i := 0; ok && i < len(want); i++ {
		ok = got[i].Kind == want[i].Kind && got[i].Name == want[i].Name && got[i].Status == want[i].Status
	}
	if !ok {
		t.Errorf("%s: told %+v, want %+v", what, got, want)
	}
}

// Scenarios "Second registration" and "Nil hook".
func TestOnErrorRegistration(t *testing.T) {
	t.Cleanup(func() { errorHook.Store(nil) })
	OnError(func(*http.Request, Failure) {})
	if msg := mustPanicText(t, func() { OnError(func(*http.Request, Failure) {}) }); !strings.Contains(msg, "ui.OnError") {
		t.Errorf("second registration: %q", msg)
	}
	errorHook.Store(nil)
	if msg := mustPanicText(t, func() { OnError(nil) }); !strings.Contains(msg, "ui.OnError") {
		t.Errorf("nil hook: %q", msg)
	}
	if errorHook.Load() != nil {
		t.Error("a nil hook was registered")
	}
}

func mustPanicText(t *testing.T, f func()) (msg string) {
	t.Helper()
	defer func() { msg = fmt.Sprint(recover()) }()
	f()
	t.Fatal("no panic")
	return ""
}

func panicked(v any) (err error) {
	defer recoverPanic(&err)
	panic(v)
}

// The log text of a panic is "panic: VALUE" and the stack, function and
// file:line, as before; the failure keeps the parts, and its error
// unwraps to an error value, which the framework's checks do not see.
func TestPanicError(t *testing.T) {
	err := panicked(context.DeadlineExceeded)
	frame := regexp.MustCompile(`(?m)^github\.com/yspoof/templstack/ui\.panicked\n\t\S+/ui/failure_test\.go:\d+$`)
	if !strings.HasPrefix(err.Error(), "panic: context deadline exceeded\n") || !frame.MatchString(err.Error()) {
		t.Errorf("text %q", err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Error("the framework's error unwraps to the panic value")
	}
	got := recordFailures(t)
	logFailure(httptest.NewRequest(http.MethodGet, "/", nil), Failure{Kind: "page", Status: 500, Err: err}, "ui: page render failed")
	f := got()[0]
	if !errors.Is(f.Err, context.DeadlineExceeded) || f.Panic != context.DeadlineExceeded || f.Err.Error() != err.Error() ||
		!strings.HasPrefix(err.Error(), "panic: context deadline exceeded\n"+f.Stack) || !frame.MatchString(f.Stack) {
		t.Errorf("failure %+v", f)
	}
	// A value that is no error: nothing to unwrap to.
	logFailure(httptest.NewRequest(http.MethodGet, "/", nil), Failure{Err: panicked("boom")}, "m")
	if f := got()[1]; f.Panic != "boom" || errors.Unwrap(f.Err) != nil {
		t.Errorf("failure %+v", f)
	}
}

// Scenario "Error, not a panic", and a failure without an error, which
// gets the log's message.
func TestFailureWithoutPanic(t *testing.T) {
	got := recordFailures(t)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	logFailure(r, Failure{Err: errors.New("bad")}, "m")
	logFailure(r, Failure{}, "ui: a middleware handed the request on twice")
	if f := got()[0]; f.Err.Error() != "bad" || f.Panic != nil || f.Stack != "" {
		t.Errorf("error: %+v", f)
	}
	if f := got()[1]; f.Err.Error() != "ui: a middleware handed the request on twice" {
		t.Errorf("no error: %+v", f)
	}
}

// The kind and name of a request by its path.
func TestRequestFailure(t *testing.T) {
	for path, want := range map[string]Failure{
		"/a/b":                     {Kind: "page", Status: 500},
		callPath + "hello.sign":    {Kind: "procedure", Name: "hello.sign", Status: 500},
		shardPath + "hello.list":   {Kind: "shard", Name: "hello.list", Status: 500},
		streamPath + "hello.ticks": {Kind: "stream", Name: "hello.ticks", Status: 500},
	} {
		if got := requestFailure(httptest.NewRequest(http.MethodPost, path, nil), nil); got != want {
			t.Errorf("%s: %+v", path, got)
		}
	}
}

// Failures are told after the entry's handler, in the order of the log,
// each with the request of its place; an entry inside another leaves the
// report to the outer one; a failure after the report, or without a list,
// is told at once.
func TestCollectFailures(t *testing.T) {
	var told []string
	hookTo(t, func(r *http.Request, f Failure) { told = append(told, r.URL.Path+" "+f.Err.Error()) })
	r, report := collectFailures(httptest.NewRequest(http.MethodGet, "/outer", nil))
	inner, innerReport := collectFailures(r)
	logFailure(r, Failure{}, "first")
	logFailure(inner.WithContext(context.WithValue(inner.Context(), struct{}{}, 1)), Failure{}, "second")
	innerReport()
	if len(told) != 0 {
		t.Fatalf("told before the outer report: %q", told)
	}
	report()
	logFailure(r, Failure{}, "late")
	logFailure(httptest.NewRequest(http.MethodGet, "/none", nil), Failure{}, "alone")
	if want := []string{"/outer first", "/outer second", "/outer late", "/none alone"}; strings.Join(told, ",") != strings.Join(want, ",") {
		t.Errorf("told %q, want %q", told, want)
	}
}

// Requirement "A failing error hook": the panic is logged once with its
// value and stack, the next failure is told all the same; without a hook
// nothing is told and the log is the same.
func TestFailingHook(t *testing.T) {
	log := captureCallLog(t)
	r, report := collectFailures(httptest.NewRequest(http.MethodGet, "/", nil))
	logFailure(r, Failure{}, "first failure")
	logFailure(r, Failure{}, "second failure")
	calls := 0
	hookTo(t, func(*http.Request, Failure) {
		calls++
		if calls == 1 {
			panic("hook broke")
		}
	})
	report()
	if calls != 2 || strings.Count(log.String(), "ui: error hook panicked") != 1 || !strings.Contains(log.String(), "hook broke") ||
		!strings.Contains(log.String(), "ui.TestFailingHook") {
		t.Errorf("calls %d, log %s", calls, log)
	}
}
