package ui

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// streamPath is where stream requests arrive: streamPath followed by the
// stream's name.
const streamPath = AssetsPath + "stream/"

var streamEndpoint = endpoint{refused: "ui: stream request refused", key: "stream"}

// streamWriteTimeout is the write deadline of each frame, set through
// http.ResponseController around its write only, and of the answer's end
// after the handler returns, in nanoseconds. Atomic for tests, which change
// it while a handler of an earlier request may still be returning.
var streamWriteTimeout = func() *atomic.Int64 {
	d := new(atomic.Int64)
	d.Store(int64(10 * time.Second))
	return d
}()

// writeTimeout returns streamWriteTimeout.
func writeTimeout() time.Duration { return time.Duration(streamWriteTimeout.Load()) }

// endDeadline, deferred by the handler of a held answer, sets the write
// deadline of what net/http writes after the handler returns (HTTP/1.1's
// last chunk, HTTP/2's end of stream): each frame clears its own.
func endDeadline(rc *http.ResponseController) {
	_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout()))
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

// serveStream serves a stream request: the checks, the name and the
// arguments of a procedure call (serveChecked), then the frames, in its own answer or, for
// a request with X-Templstack-Attach, on the page's live connection
// (streamattach.go).
func serveStream(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	rw.Header().Set("Cache-Control", "no-store")
	name, _ := strings.CutPrefix(r.URL.Path, streamPath)
	if !checkPost(rw, r, protection, streamEndpoint, name) {
		return
	}
	p := lookupEntry(name)
	if p == nil || p.stream == nil || !servedHere(r.Context(), streamEndpoint.key, name) {
		answerNotFound(rw, r)
		return
	}
	serveChecked(rw, r, streamEndpoint, p, name, func(body io.Reader) (http.HandlerFunc, error) {
		args, _, _, err := decodeCall(body, p.params, declared{})
		return func(rw http.ResponseWriter, r *http.Request) {
			if _, attach := r.Header[attachHeader]; attach {
				serveAttached(rw, r, p, name, args)
				return
			}
			runStream(rw, r, p, name, args)
		}, err
	})
}

// streamSink is where a stream's frames go: its own answer (directSink) or
// the page's live connection (attachedSink, streamattach.go). The caller
// holds the stream's lock.
type streamSink interface {
	// begin writes what precedes the first frame: the answer's header, or
	// the attach frame, which also answers the held attach request. It
	// reports whether the client still reads.
	begin() bool
	// frame returns the frame of kind: a value, typed its [TYPE, VALUE], a
	// last frame (end, fail, shutdown) or a ping; nil for a frame the sink
	// does not write.
	frame(kind string, typed []any) ([]byte, error)
	// write writes one frame, flushed under its own write deadline, and
	// reports whether the client still reads.
	write(frame []byte) bool
	// gone answers the request of a stream whose request's context ended
	// before its first frame: its client went away, and no one may read the
	// answer, or a middleware ended it.
	gone()
}

// streamWriter writes the frames of one stream. Nothing is written before
// the first frame, so until then the stream can still answer as a call.
type streamWriter struct {
	rw     http.ResponseWriter // the stream request's: its answer as a call
	r      *http.Request
	name   string
	sink   streamSink
	client context.Context // done when the client went away
	ctx    context.Context // the function's: client's, with the duration
	cancel context.CancelFunc
	cx     *Cx
	limits StreamLimits
	idle   *time.Timer // pings after streamPing without a frame

	mu      sync.Mutex
	started bool   // the sink began
	values  int    // value frames written
	closed  bool   // the function returned: send fails
	gone    bool   // a write failed: the client went away
	closing bool   // the server shuts down: send fails
	problem string // the first limit broken, for the log
}

// newStreamWriter returns the writer of the stream p, called name, for r,
// whose frames go to sink: the function's context is client's with the
// stream's duration, and the idle timer runs.
func newStreamWriter(rw http.ResponseWriter, r *http.Request, p *proc, name string, client context.Context, sink streamSink) *streamWriter {
	w := &streamWriter{rw: rw, r: r, name: name, sink: sink, client: client, limits: p.stream.limits}
	if d := p.stream.limits.Duration; d == NoLimit {
		w.ctx, w.cancel = context.WithCancel(client)
	} else {
		w.ctx, w.cancel = context.WithTimeout(client, d)
	}
	w.cx = &Cx{ctx: w.ctx, request: r}
	// Under the lock, which ping takes: its write reads w.idle.
	w.mu.Lock()
	w.idle = time.AfterFunc(streamPing, w.ping)
	w.mu.Unlock()
	return w
}

// stop releases the function's context and the idle timer.
func (w *streamWriter) stop() {
	w.idle.Stop()
	w.cancel()
}

// runStream runs the stream p, called name, with args and writes its
// answer.
func runStream(rw http.ResponseWriter, r *http.Request, p *proc, name string, args []reflect.Value) {
	sink := &directSink{rw: rw, rc: http.NewResponseController(rw), r: r, name: name}
	// The server's WriteTimeout would cut a stream that lasts longer: on
	// HTTP/2 it is a timer armed when the stream opens. Each frame has a
	// deadline of its own instead.
	sink.setDeadline(time.Time{})
	w := newStreamWriter(rw, r, p, name, r.Context(), sink)
	defer w.stop()
	defer endDeadline(sink.rc) // nothing writes after it: the stream is closed then
	// http.Server.Shutdown waits for open connections: a stream ends when
	// shutdown starts, not when its duration does, if it has one.
	if down := shutdownOf(r); down != nil {
		go func() {
			select {
			case <-down:
				w.shutDown()
			case <-w.ctx.Done():
			}
		}()
	}
	refuseFlash(r, "a stream")
	if out, ok, _ := w.wait(w.run(p, args), nil); ok {
		if abort := w.end(out); abort != nil {
			panic(abort)
		}
	}
}

// run runs the stream's function with args in a goroutine and returns the
// channel of its outcome. The function runs in a goroutine, so the handler
// can end the answer when the function outlives its limit, ignoring its
// context.
func (w *streamWriter) run(p *proc, args []reflect.Value) <-chan streamOutcome {
	send := reflect.MakeFunc(p.stream.send, func(in []reflect.Value) []reflect.Value {
		err := w.send(in[0])
		return []reflect.Value{reflect.ValueOf(&err).Elem()}
	})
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
		out.result, out.err = runProc(w.cx, p, append(args, send))
	}()
	return done
}

// wait waits for the function's outcome from done, or for begun, closed
// when an attached stream began (nil for none), and reports whether it has
// the outcome or the stream began. A function that outlives its context's
// end by streamGrace is ended by outlived, and wait reports neither.
func (w *streamWriter) wait(done <-chan streamOutcome, begun <-chan struct{}) (out streamOutcome, ok, began bool) {
	select {
	case out = <-done:
		return out, true, false
	case <-begun:
		return out, false, true
	case <-w.ctx.Done():
		select {
		case out = <-done:
			return out, true, false
		case <-time.After(streamGrace):
			w.outlived()
			return out, false, false
		}
	}
}

// end ends the stream by the function's outcome: its last frame, or,
// before the first frame, its answer as a call. It returns the panic value
// net/http uses on purpose (http.ErrAbortHandler) of a function that
// raised it, for the handler to raise again, having written nothing.
func (w *streamWriter) end(out streamOutcome) (abort any) {
	if out.abort != nil {
		w.cancel()
		return out.abort
	}
	result, err := out.result, out.err
	cx, r, name := w.cx, w.r, w.name
	w.mu.Lock()
	defer w.mu.Unlock()
	switch {
	case w.client.Err() != nil:
		w.gone = true
	case w.problem == "" && errors.Is(w.ctx.Err(), context.DeadlineExceeded):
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
	case w.gone && !w.started:
		if direct, ok := w.sink.(*directSink); ok {
			direct.failed = w.ownFailure(result)
		}
		w.sink.gone()
	case w.gone:
		// Nobody reads the answer.
	case w.closing:
		// The operator's act, not a defect: no failure is reported. A
		// restarting stream starts again against the next server.
		slog.DebugContext(r.Context(), "ui: stream ended by the server's shutdown", "stream", name)
		w.finish(frameShutdown, false)
	case cx.redirected && !w.started:
		answerEndpointRedirect(w.rw, r, cx.redirect, streamEndpoint, name)
	case cx.redirected:
		log(http.StatusOK, fmt.Errorf("ui: stream redirect to %q refused after its first value", cx.redirect), "ui: stream redirect refused after its first value", "destination", cx.redirect)
		w.finish(frameFail, false)
	case cx.failure != nil && !w.started:
		// As a call: the status the application chose, or a 500 for a
		// status cx.Fail does not take.
		if status, ok := errors.AsType[failStatus](cx.failure); ok {
			answerFailure(w.rw, r, int(status))
			return nil
		}
		log(http.StatusInternalServerError, cx.failure, "ui: stream failed", "error", cx.failure)
		answerError(w.rw, w.r, "500 internal server error", http.StatusInternalServerError)
	case cx.failure != nil:
		log(http.StatusOK, cx.failure, "ui: stream failure status refused after its first value", "error", cx.failure)
		w.finish(frameFail, false)
	case len(cx.emits.events) > 0 || cx.emits.problem != "" || len(cx.refresh) > 0 || len(cx.refreshResources) > 0 || cx.refreshPage:
		// Its answer carries values: it cannot refresh anything.
		message := "cx.Emit and cx.Refresh are not supported in a stream"
		if cx.refreshPage {
			message = "cx.RefreshPage is not supported in a stream"
		}
		log(http.StatusOK, errors.New(message), "ui: stream failed", "error", message)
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
	return nil
}

// ownFailure returns the failure of a function that returned result once
// its request's context had ended: the status cx.Fail does not take, or its
// error; nil for a redirect, a chosen status and an error that says the
// stream ended (the context's, or the one send returned for it).
func (w *streamWriter) ownFailure(result reflect.Value) error {
	if w.cx.redirected {
		return nil
	}
	if err := w.cx.failure; err != nil {
		if _, chosen := errors.AsType[failStatus](err); chosen {
			return nil
		}
		return err
	}
	err, _ := result.Interface().(error)
	for _, end := range []error{w.ctx.Err(), w.client.Err(), errStreamGone, errStreamShutdown} {
		if errors.Is(err, end) {
			return nil
		}
	}
	return err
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
		if !w.started {
			w.sink.gone()
		}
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
	frame, err := w.sink.frame(frameValue, typed)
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
// while it is still served. An attached stream writes none, as its
// connection pings, but begins: its held request is answered.
func (w *streamWriter) ping() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.gone || w.closing || w.problem != "" || w.client.Err() != nil {
		return
	}
	if frame, _ := w.sink.frame(framePing, nil); frame != nil || !w.started {
		w.write(frame)
	}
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

// write writes frame, nil for none, beginning the stream first, and
// reports whether the client still reads. The caller holds the lock.
func (w *streamWriter) write(frame []byte) bool {
	if !w.started {
		w.started = true
		if !w.sink.begin() {
			w.gone = true
			w.cancel()
			return false
		}
	}
	if frame != nil && !w.sink.write(frame) {
		w.gone = true
		w.cancel()
		return false
	}
	w.idle.Reset(streamPing)
	return true
}

// finish writes the last frame, kind end, fail or shutdown. A panic before
// the first frame (panicked) answers 500 as a call does. The caller holds the lock.
func (w *streamWriter) finish(kind string, panicked bool) {
	if panicked && !w.started {
		answerError(w.rw, w.r, "500 internal server error", http.StatusInternalServerError)
		return
	}
	frame, _ := w.sink.frame(kind, nil)
	w.write(frame)
}

// directSink writes a stream's frames in its own answer: the header with
// the first frame, then a line per frame, ["value", TYPE, VALUE] for a
// value.
type directSink struct {
	rw   http.ResponseWriter
	rc   *http.ResponseController
	r    *http.Request
	name string
	// failed is the function's own failure before a first frame, nil for
	// none, of a request whose context ended (gone).
	failed error
	// unsupported is set once a writer without Flush or a write deadline
	// was logged: once per stream.
	unsupported bool
}

func (s *directSink) begin() bool {
	h := s.rw.Header()
	h.Set("Content-Type", "application/x-ndjson")
	h.Set("X-Content-Type-Options", "nosniff")
	// nginx and other proxies would deliver the stream at its end.
	h.Set("X-Accel-Buffering", "no")
	s.rw.WriteHeader(http.StatusOK)
	return true
}

func (s *directSink) frame(kind string, typed []any) ([]byte, error) {
	if kind == frameValue {
		return json.Marshal([]any{frameValue, typed[0], typed[1]})
	}
	return json.Marshal([]string{kind})
}

func (s *directSink) write(frame []byte) bool {
	// Cleared after the write: on HTTP/2 a deadline is a timer that resets
	// the stream when it fires, a write under way or not, so a stream quiet
	// for longer would be cut.
	s.setDeadline(time.Now().Add(writeTimeout()))
	defer s.setDeadline(time.Time{})
	if _, err := s.rw.Write(append(frame, '\n')); err != nil {
		return false
	}
	switch err := s.rc.Flush(); {
	case errors.Is(err, http.ErrNotSupported):
		s.notSupported("Flush; the frames arrive at the end")
	case err != nil:
		return false
	}
	return true
}

// gone answers 503 to a client still there and has the error hook told of
// the function's own failure with it. A client that left is answered
// nothing, and nothing is told: any client can leave.
func (s *directSink) gone() {
	gone := clientGone(s.r)
	if s.failed != nil && !gone {
		logFailure(s.r, Failure{Kind: "stream", Name: s.name, Status: endedStatus(gone), Err: s.failed}, "ui: stream failed", "stream", s.name, "error", s.failed)
	}
	answerContextDone(s.rw, s.r, gone)
}

// setDeadline sets the write deadline of the answer, or clears it for a
// zero t. Not every writer supports a deadline: then the server's
// WriteTimeout stays in force.
func (s *directSink) setDeadline(t time.Time) {
	if err := s.rc.SetWriteDeadline(t); err != nil {
		s.notSupported("a write deadline; the server's WriteTimeout stays in force")
	}
}

// notSupported says once per stream, at debug level, what the response
// writer lacks: a wrapper without Unwrap, or a server without deadlines.
func (s *directSink) notSupported(what string) {
	if s.unsupported {
		return
	}
	s.unsupported = true
	slog.DebugContext(s.r.Context(), "ui: the stream's response writer has no "+what, "stream", s.name)
}
