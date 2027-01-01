package ui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
)

// Failure is a failure the framework logged at level error, as the error
// hook (OnError) is told of it.
type Failure struct {
	// Kind says where the failure is: "page", "error page", "procedure",
	// "shard", "stream", "resource" (a request of a resource's endpoint;
	// a resource read in a render fails the page), "form" (a form's
	// submission), "event" (a server event whose middleware or audience
	// failed at a live connection's checks; a live shard's or resource's
	// is told with its own kind), "middleware" for a middleware that
	// handed a request on twice or with a context not derived from its
	// own, or "live" for a misuse of ui.Invalidate, ui.InvalidateFor,
	// ui.Emit or ui.EmitFor (a shard or resource that is not live, an
	// event not declared, a refused audience or detail), outside
	// development mode and tests, told with a nil request and status 0. A
	// refused redirect destination, also one a middleware or a path rule
	// answered with, takes the kind of the request: "procedure", "shard",
	// "stream" or "resource" under AssetsPath, "page" otherwise.
	Kind string
	// Name is the procedure's, shard's, stream's, resource's, form's or
	// event's name; "" otherwise.
	Name string
	// Status is the status of the answer: 500; 503 for a page's or
	// resource's function, or a stream's before its first frame, that
	// failed by itself once a deadline passed or
	// a middleware cancelled its own context, with the client still there
	// (500 when it went away: nothing is answered; and for a read that
	// rides in a mutation's answer, which is sent without it); for an
	// error page the status it was rendered for; 200 for a stream that ends with its fail frame;
	// 400 for a URL-encoded submission whose body reads empty because a
	// handler before the page parsed it, the application's mistake;
	// for a panic of the function given to ProblemText the status of the
	// answer that carries the default text (422, or 200 for an upload), 0
	// while a page renders the words of a direct form, which no answer
	// carries.
	// For a request a middleware handed on twice it is 500, though the
	// first run's answer stands.
	Status int
	// Err is the error, as the log writes it. For a panic it unwraps to the
	// panic's value when that is an error.
	Err error
	// Panic is the value the panic carried; nil when the failure was not a
	// panic. A panic in the value expression of an Effect is an exception:
	// the render fails with the error "rx: binding REF: the value panicked:
	// VALUE", without Panic or Stack.
	Panic any
	// Stack is a panic's stack as the log writes it: function and
	// file:line, without argument values; "" when the failure was not a
	// panic.
	Stack string
}

// errorHook is the hook OnError registered, nil for none.
var errorHook atomic.Pointer[func(*http.Request, Failure)]

// OnError makes hook the error hook of the program: it is told of every
// failure the framework logs at level error (a page, an error page, a
// procedure, a shard, a stream, a resource or a form that errs or panics,
// a refused redirect destination, a middleware that hands a request on
// twice, a misuse of the live functions: see Failure.Kind), once per log
// line, in the order of the log. It is not told of an answer the
// application chose (Redirect, Fail, NotFound), of a refused request or of
// a client that went away. For kind "live" there is no request: r is nil,
// and hook is called on the goroutine that called Invalidate, InvalidateFor,
// Emit or EmitFor.
//
// hook runs after the whole answer is written, in the request's goroutine,
// before the framework's handler returns: the client sees the end of the
// answer once hook returns, so keep it fast. It receives no writer and
// cannot change the answer; ui.SetCookie panics in it. r is the request at
// the place of the failure, with the values a middleware put in its
// context; that context may be done already, so work that outlives hook
// uses context.WithoutCancel(r.Context()). hook is called by several
// requests at the same time. A panic in hook is recovered and logged, and
// not reported to hook.
//
// hook returns: one that ends its goroutine (runtime.Goexit, which t.FailNow
// calls) ends the request's, so net/http closes the connection, what it still
// buffers of the answer unsent (a short one whole, such as the 500 of a stream
// that failed before its first frame), and the request's later failures are
// not told.
//
// Three exceptions: a failure behind a middleware that handed on a context
// not derived from its own is told before its 500 is written; a failure
// logged after the report ran (by a handler still running inside
// http.TimeoutHandler after its timeout) is told at once, on the goroutine
// that logged it; and when nothing of the answer
// was written, ui.SetCookie in hook does not panic and the cookie is
// dropped.
//
// OnError panics when a hook is registered already or hook is nil. It is
// safe for concurrent use; register the hook before serving.
func OnError(hook func(r *http.Request, f Failure)) {
	if hook == nil {
		panic("ui.OnError: the hook is nil")
	}
	if !errorHook.CompareAndSwap(nil, &hook) {
		panic("ui.OnError: an error hook is registered already; a program has one")
	}
}

// panicError is the error of a recovered panic. Its text, "panic: VALUE"
// and the stack, is what the log has. It does not unwrap, so the
// framework's checks of a render's or call's error never match a value the
// application panicked with; the copy a Failure holds does (unwrapping).
type panicError struct {
	value any
	stack string
}

func (e *panicError) Error() string { return fmt.Sprintf("panic: %v\n%s", e.value, e.stack) }

// unwrapping is the panicError of a Failure: it unwraps to the panic's
// value when that is an error.
type unwrapping struct{ *panicError }

func (e unwrapping) Unwrap() error {
	err, _ := e.value.(error)
	return err
}

// failuresKey is the key of the request context that holds the failures
// of the request, which the framework's outermost entry reports.
type failuresKey struct{}

// failures is the list of a request's failures, each with the request at
// its place. Once reported, a failure is reported at once.
type failures struct {
	mu       sync.Mutex
	list     []reported
	reported bool
}

type reported struct {
	r *http.Request
	f Failure
}

// collectFailures returns r carrying a list for its failures and the
// function that reports them, which the framework's entries defer, so the
// hook runs after the answer is written. For a request that carries a list
// already, the outer entry reports, and the function does nothing.
func collectFailures(r *http.Request) (*http.Request, func()) {
	if _, ok := r.Context().Value(failuresKey{}).(*failures); ok {
		return r, func() {}
	}
	fs := &failures{}
	return r.WithContext(context.WithValue(r.Context(), failuresKey{}, fs)), fs.report
}

// add keeps the failure f of r for the report and reports whether it was
// kept: not once the report has run.
func (fs *failures) add(r *http.Request, f Failure) bool {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if fs.reported {
		return false
	}
	fs.list = append(fs.list, reported{r, f})
	return true
}

func (fs *failures) report() {
	fs.mu.Lock()
	list := fs.list
	fs.list, fs.reported = nil, true
	fs.mu.Unlock()
	for _, it := range list {
		tell(it.r, it.f)
	}
}

// logFailure logs message at level error with attrs, and has the error
// hook told of f, the same failure, after the answer: the one way a
// failure is logged, so the hook hears what the log has. An f without an
// error gets message as its error; a panic's error gives f its value and
// stack. Without a list in r's context (a middleware handed on a context
// not derived from its own) the hook is told at once. The context's own
// error once r's context is done is a client that went away, or a deadline
// that passed or a cancel of a middleware of the chain, which a page, a
// resource and a stream answer 503 (answerContextDone): logged at debug
// level and not told.
func logFailure(r *http.Request, f Failure, message string, attrs ...any) {
	if ctxErr := r.Context().Err(); ctxErr != nil && errors.Is(f.Err, ctxErr) {
		slog.DebugContext(r.Context(), message, attrs...)
		return
	}
	slog.ErrorContext(r.Context(), message, attrs...)
	if f.Err == nil {
		f.Err = errors.New(message)
	}
	if p, ok := f.Err.(*panicError); ok {
		f.Err, f.Panic, f.Stack = unwrapping{p}, p.value, p.stack
	}
	fs, _ := r.Context().Value(failuresKey{}).(*failures)
	if fs == nil || !fs.add(r, f) {
		tell(r, f)
	}
}

// requestFailure is a failure of r with status 500 and err, of the kind
// and name r's path gives: a procedure, shard, stream or resource under
// its path, a page otherwise.
func requestFailure(r *http.Request, err error) Failure {
	f := Failure{Kind: "page", Status: http.StatusInternalServerError, Err: err}
	for _, e := range []struct{ path, kind string }{
		{callPath, procEndpoint.key}, {shardPath, shardEndpoint.key}, {streamPath, streamEndpoint.key}, {resourcePath, resourceEndpoint.key},
	} {
		if name, ok := strings.CutPrefix(r.URL.Path, e.path); ok {
			f.Kind, f.Name = e.kind, name
		}
	}
	return f
}

// tell calls the error hook, when there is one, with r, nil for a failure
// without a request, and f. A panic of the hook is logged and not reported.
func tell(r *http.Request, f Failure) {
	hook := errorHook.Load()
	if hook == nil {
		return
	}
	defer func() {
		if v := recover(); v != nil {
			ctx := context.Background()
			if r != nil {
				ctx = r.Context()
			}
			slog.ErrorContext(ctx, "ui: error hook panicked", "error", &panicError{value: v, stack: stack()})
		}
	}()
	(*hook)(r, f)
}

// streamStatus is the status of a stream that panicked: 200 once its first
// frame started the answer, 500 otherwise.
func streamStatus(started bool) int {
	if started {
		return http.StatusOK
	}
	return http.StatusInternalServerError
}
