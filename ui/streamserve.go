package ui

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// streamPath is where stream requests arrive: streamPath followed by the
// stream's name.
const streamPath = AssetsPath + "stream/"

var streamEndpoint = endpoint{refused: "ui: stream request refused", key: "stream"}

// streamWriteTimeout is the write deadline of each frame, set through
// http.ResponseController around its write only, and of the answer's end
// after the handler returns. A variable for tests.
var streamWriteTimeout = 10 * time.Second

// endDeadline, deferred by the handler of a held answer, sets the write
// deadline of what net/http writes after the handler returns (HTTP/1.1's
// last chunk, HTTP/2's end of stream): each frame clears its own.
func endDeadline(rc *http.ResponseController) {
	_ = rc.SetWriteDeadline(time.Now().Add(streamWriteTimeout))
}

// streamGrace is how long the handler waits for the function once the
// stream's context ended (its duration, or the client gone). A function
// that ignores its context runs on in its goroutine after that, but the
// answer has ended.
const streamGrace = time.Second

// streamPing is how long a stream may stay without a frame before it is
// sent ["ping"]: below the idle timeouts of common proxies (60 seconds),
// and a write, so a client that stopped reading is noticed by the write
// deadline.
const streamPing = 15 * time.Second

// streamOutcome is what the function's goroutine hands the handler: its
// result and error, or abort, a panic net/http uses on purpose.
type streamOutcome struct {
	result reflect.Value
	err    error
	abort  any
}

// The frames of a stream, one JSON array per line.
const (
	frameValue    = "value"    // ["value", TYPE, VALUE]
	frameEnd      = "end"      // ["end"], the last frame of a stream that ended
	frameFail     = "fail"     // ["fail"], the last frame of one that failed
	frameShutdown = "shutdown" // ["shutdown"], the last of one the server's shutdown ended
	framePing     = "ping"     // ["ping"], after streamPing without a frame
)

var (
	errStreamClosed   = errors.New("the stream has ended")
	errStreamGone     = errors.New("the client went away")
	errStreamShutdown = errors.New("the server is shutting down")
)

func newStreamHandler() http.Handler { return newStreamHandlerWith(crossOrigin) }

// newStreamHandlerWith is newStreamHandler with its own cross-origin
// protection, for tests.
func newStreamHandlerWith(protection *http.CrossOriginProtection) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { serveStream(rw, r, protection) })
}

// serveStream serves a stream request: the checks and the arguments of a
// procedure call (serveChecked), then the frames.
func serveStream(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	rw.Header().Set("Cache-Control", "no-store")
	name, _ := strings.CutPrefix(r.URL.Path, streamPath)
	p := lookupEntry(name)
	if p == nil || p.stream == nil || !servedHere(r.Context(), streamEndpoint.key, name) {
		http.NotFound(rw, r)
		return
	}
	serveChecked(rw, r, protection, streamEndpoint, name, p.params, nil, func(rw http.ResponseWriter, r *http.Request, args []reflect.Value, _ []rider) {
		runStream(rw, r, p, name, args)
	})
}

// streamWriter writes the frames of one stream. Nothing is written before
// the first frame, so until then the stream can still answer as a call.
type streamWriter struct {
	rw     http.ResponseWriter
	rc     *http.ResponseController
	r      *http.Request
	name   string
	client context.Context // the request's: done when the client went away
	ctx    context.Context // the function's: client's, with the duration
	cancel context.CancelFunc
	limits StreamLimits
	idle   *time.Timer // sends ["ping"] after streamPing without a frame

	mu      sync.Mutex
	started bool   // the status and a frame were written
	values  int    // value frames written
	closed  bool   // the function returned: send fails
	gone    bool   // a write failed: the client went away
	closing bool   // the server shuts down: send fails
	problem string // the first limit broken, for the log
	// unsupported is set once a writer without Flush or a write deadline
	// was logged: once per stream.
	unsupported bool
}

// runStream runs the stream p, called name, with args and writes its
// answer.
func runStream(rw http.ResponseWriter, r *http.Request, p *proc, name string, args []reflect.Value) {
	var ctx context.Context
	var cancel context.CancelFunc
	if d := p.stream.limits.Duration; d == NoLimit {
		ctx, cancel = context.WithCancel(r.Context())
	} else {
		ctx, cancel = context.WithTimeout(r.Context(), d)
	}
	defer cancel()
	w := &streamWriter{rw: rw, rc: http.NewResponseController(rw), r: r, name: name, client: r.Context(), ctx: ctx, cancel: cancel, limits: p.stream.limits}
	// Under the lock, which ping takes: its write reads w.idle.
	w.mu.Lock()
	// The server's WriteTimeout would cut a stream that lasts longer: on
	// HTTP/2 it is a timer armed when the stream opens. Each frame has a
	// deadline of its own instead.
	w.setDeadline(time.Time{})
	w.idle = time.AfterFunc(streamPing, w.ping)
	w.mu.Unlock()
	defer w.idle.Stop()
	defer endDeadline(w.rc) // nothing writes after it: the stream is closed then
	// http.Server.Shutdown waits for open connections: a stream ends when
	// shutdown starts, not when its duration does, if it has one.
	if shutdown := shutdownOf(r); shutdown != nil {
		go func() {
			select {
			case <-shutdown:
				w.shutDown()
			case <-ctx.Done():
			}
		}()
	}
	refuseFlash(r, "a stream")
	cx := &Cx{ctx: ctx, request: r}
	send := reflect.MakeFunc(p.stream.send, func(in []reflect.Value) []reflect.Value {
		err := w.send(in[0])
		return []reflect.Value{reflect.ValueOf(&err).Elem()}
	})
	// The function runs in a goroutine, so the handler can end the answer
	// when the function outlives its limit, ignoring its context.
	done := make(chan streamOutcome, 1)
	go func() {
		var out streamOutcome
		defer func() {
			if v := recover(); v != nil {
				out = streamOutcome{abort: v} // runProc re-panics only http.ErrAbortHandler
			}
			// Closed as soon as the function returned: send fails, no ping
			// is written after the handler returned, and a shutdown that
			// starts now does not change how the stream ends.
			w.mu.Lock()
			w.closed = true
			w.mu.Unlock()
			done <- out
		}()
		out.result, out.err = runProc(cx, p, append(args, send))
	}()
	var out streamOutcome
	select {
	case out = <-done:
	case <-ctx.Done():
		select {
		case out = <-done:
		case <-time.After(streamGrace):
			w.outlived()
			return
		}
	}
	if out.abort != nil {
		panic(out.abort)
	}
	result, err := out.result, out.err
	w.mu.Lock()
	defer w.mu.Unlock()
	switch {
	case r.Context().Err() != nil:
		w.gone = true
	case w.problem == "" && errors.Is(ctx.Err(), context.DeadlineExceeded):
		// The function stopped at the deadline without sending again.
		w.problem = w.timeOver()
	}
	log := func(status int, err error, message string, attrs ...any) {
		logFailure(r, Failure{Kind: "stream", Name: name, Status: status, Err: err}, message, append([]any{"stream", name}, attrs...)...)
	}
	switch {
	case err != nil:
		// The panic's message may hold server details: it stays in the log.
		log(streamStatus(w.started), err, "ui: stream failed", "error", err)
		w.finish(frameFail, true)
	case w.gone:
		// Nobody reads the answer.
	case w.closing:
		// The operator's act, not a defect: no failure is reported. A
		// restarting stream starts again against the next server.
		slog.DebugContext(r.Context(), "ui: stream ended by the server's shutdown", "stream", name)
		w.finish(frameShutdown, false)
	case cx.redirected && !w.started:
		answerEndpointRedirect(rw, r, cx.redirect, streamEndpoint, name)
	case cx.redirected:
		log(http.StatusOK, fmt.Errorf("ui: stream redirect to %q refused after its first value", cx.redirect), "ui: stream redirect refused after its first value", "destination", cx.redirect)
		w.finish(frameFail, false)
	case cx.failure != nil && !w.started:
		// As a call: the status the application chose, or a 500 for a
		// status cx.Fail does not take.
		if status, ok := errors.AsType[failStatus](cx.failure); ok {
			answerFailure(rw, int(status))
			return
		}
		log(http.StatusInternalServerError, cx.failure, "ui: stream failed", "error", cx.failure)
		http.Error(rw, "500 internal server error", http.StatusInternalServerError)
	case cx.failure != nil:
		log(http.StatusOK, cx.failure, "ui: stream failure status refused after its first value", "error", cx.failure)
		w.finish(frameFail, false)
	case len(cx.emits.events) > 0 || cx.emits.problem != "" || len(cx.refresh) > 0:
		log(http.StatusOK, errors.New("cx.Emit and cx.Refresh are not supported in a stream"), "ui: stream failed", "error", "cx.Emit and cx.Refresh are not supported in a stream")
		w.finish(frameFail, false)
	case w.problem != "":
		log(http.StatusOK, errors.New(w.problem), "ui: stream failed", "error", w.problem)
		w.finish(frameFail, false)
	case !result.IsNil():
		log(http.StatusOK, result.Interface().(error), "ui: stream failed", "error", result.Interface())
		w.finish(frameFail, false)
	default:
		w.finish(frameEnd, false)
	}
}

// outlived ends the answer of a function still running past its context's
// end and the grace: closed, so its later sends fail and nothing is written
// after the handler returned; ["fail"] for a client still there. A client
// that left first ended the context: any client can, so that is not
// reported; the same function outliving its time limit is. A shutdown is
// the operator's act: logged at debug level, ended with ["shutdown"].
func (w *streamWriter) outlived() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
	const message = "ui: stream outlived its limit; its function ignores its context and runs on"
	switch {
	case w.client.Err() != nil || w.gone:
		slog.DebugContext(w.client, message, "stream", w.name)
		return
	case w.closing:
		slog.DebugContext(w.client, message+" past the server's shutdown", "stream", w.name)
		w.finish(frameShutdown, false)
		return
	}
	logFailure(w.r, Failure{Kind: "stream", Name: w.name, Status: http.StatusOK}, message, "stream", w.name)
	w.finish(frameFail, false)
}

// send writes one value frame, or returns why it cannot.
func (w *streamWriter) send(v reflect.Value) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	switch {
	case w.closed:
		return errStreamClosed
	case w.gone:
		return errStreamGone
	case w.problem != "":
		return errors.New(w.problem)
	case w.client.Err() != nil:
		w.gone = true
		return errStreamGone
	case w.closing:
		return errStreamShutdown
	case w.ctx.Err() != nil:
		w.breaks(w.timeOver())
		return w.ctx.Err()
	case w.limits.Values != NoLimit && w.values == w.limits.Values:
		w.breaks(fmt.Sprintf("more than %d values", w.limits.Values))
		return errors.New(w.problem)
	}
	typed, err := render.TypedValue(v)
	if err != nil {
		w.breaks("a value cannot be encoded: " + err.Error())
		return err
	}
	frame, err := json.Marshal([]any{frameValue, typed[0], typed[1]})
	if err != nil {
		w.breaks("a value cannot be encoded: " + err.Error())
		return err
	}
	if len(frame)+1 > w.limits.ValueBytes {
		w.breaks(fmt.Sprintf("a value of %d bytes, over the limit of %d", len(frame)+1, w.limits.ValueBytes))
		return errors.New(w.problem)
	}
	if !w.write(frame) {
		return errStreamGone
	}
	w.values++
	return nil
}

// timeOver says why the function's context ended at a deadline: its
// duration, or, for one without a limit, a deadline of the request (a
// middleware's) passing between the checks of the client and of the
// function's context.
func (w *streamWriter) timeOver() string {
	if w.limits.Duration == NoLimit {
		return "its request's deadline passed"
	}
	return fmt.Sprintf("its time of %s is over", w.limits.Duration)
}

// ping writes ["ping"] on a stream that stayed streamPing without a frame,
// while it is still served.
func (w *streamWriter) ping() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.gone || w.closing || w.problem != "" || w.client.Err() != nil {
		return
	}
	frame, _ := json.Marshal([]string{framePing})
	w.write(frame)
}

// shutDown ends the stream because its server shuts down: send fails and
// the function's context is cancelled. A function that returned already
// ends as it returned.
func (w *streamWriter) shutDown() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.closing = true
	w.cancel()
}

// breaks records the first broken limit and cancels the function's
// context. The caller holds the lock.
func (w *streamWriter) breaks(problem string) {
	if w.problem == "" {
		w.problem = problem
	}
	w.cancel()
}

// write writes one frame and flushes it, starting the answer with the
// first one, and reports whether the client still reads. The caller holds
// the lock.
func (w *streamWriter) write(frame []byte) bool {
	if !w.started {
		w.started = true
		h := w.rw.Header()
		h.Set("Content-Type", "application/x-ndjson")
		h.Set("X-Content-Type-Options", "nosniff")
		// nginx and other proxies would deliver the stream at its end.
		h.Set("X-Accel-Buffering", "no")
		w.rw.WriteHeader(http.StatusOK)
	}
	// Cleared after the write: on HTTP/2 a deadline is a timer that resets
	// the stream when it fires, a write under way or not, so a stream quiet
	// for longer would be cut.
	w.setDeadline(time.Now().Add(streamWriteTimeout))
	defer w.setDeadline(time.Time{})
	if _, err := w.rw.Write(append(frame, '\n')); err != nil {
		w.gone = true
		w.cancel()
		return false
	}
	switch err := w.rc.Flush(); {
	case errors.Is(err, http.ErrNotSupported):
		w.notSupported("Flush; the frames arrive at the end")
	case err != nil:
		w.gone = true
		w.cancel()
		return false
	}
	w.idle.Reset(streamPing)
	return true
}

// setDeadline sets the write deadline of the answer, or clears it for a
// zero t. Not every writer supports a deadline: then the server's
// WriteTimeout stays in force. The caller holds the lock.
func (w *streamWriter) setDeadline(t time.Time) {
	if err := w.rc.SetWriteDeadline(t); err != nil {
		w.notSupported("a write deadline; the server's WriteTimeout stays in force")
	}
}

// notSupported says once per stream, at debug level, what the response
// writer lacks: a wrapper without Unwrap, or a server without deadlines.
func (w *streamWriter) notSupported(what string) {
	if w.unsupported {
		return
	}
	w.unsupported = true
	slog.DebugContext(w.r.Context(), "ui: the stream's response writer has no "+what, "stream", w.name)
}

// finish writes the last frame, kind end, fail or shutdown. A panic before
// the first frame (panicked) answers 500 as a call does. The caller holds the lock.
func (w *streamWriter) finish(kind string, panicked bool) {
	if panicked && !w.started {
		http.Error(w.rw, "500 internal server error", http.StatusInternalServerError)
		return
	}
	frame, _ := json.Marshal([]string{kind})
	w.write(frame)
}
