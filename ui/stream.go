package ui

import (
	"fmt"
	"reflect"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// Stream0 is a stream without arguments: a function on the server that
// sends several values over one call, which an event handler reads with
// Each.
type Stream0[V Value] struct{ name string }

// Stream1 is a stream with one argument.
type Stream1[A, V Value] struct{ name string }

// Stream2 is a stream with two arguments.
type Stream2[A, B, V Value] struct{ name string }

// Stream3 is a stream with three arguments.
type Stream3[A, B, C, V Value] struct{ name string }

// StreamOption is an option of NewStream0 to NewStream3: a CallPolicy,
// StreamLimits or Restart, at most one of each.
type StreamOption interface{ streamOption() }

func (CallPolicy) streamOption() {}

// StreamLimits bounds a stream. A zero field keeps its default; NoLimit
// lifts the limit of Duration or Values.
type StreamLimits struct {
	// Duration is how long the stream may run, from the start of its
	// function; default 5 minutes. Past it, the request's context is
	// cancelled, send fails and the stream ends as failed.
	Duration time.Duration
	// Values is how many values it may send; default 10000.
	Values int
	// ValueBytes is the size of one encoded value's frame; default and
	// maximum 1 MiB, which the browser enforces too.
	ValueBytes int
}

func (StreamLimits) streamOption() {}

// NoLimit, as StreamLimits.Duration or StreamLimits.Values, lifts that
// limit: a stream meant to stay open. It still ends when its client goes
// away or stops reading (each frame has a write deadline), when the server
// shuts down, or when it breaks another limit. ValueBytes takes no NoLimit.
const NoLimit = -1

// restart is the type of Restart.
type restart bool

func (restart) streamOption() {}

// Restart, an option of NewStream0 to NewStream3, has the browser start
// the stream again after it ends or fails, after a wait that grows from 1
// to 30 seconds while attempts keep failing, and quietly, after up to 5
// seconds, after the server's shutdown. The restarts end, with the handler
// at Each, when the handler's part of the page is released, a newer Each
// replaces it, the answer is a redirect, the function given to Each
// panics, or the answer is a 4xx other than 408 and 429. The statements
// after Each of such a stream never run. Send a value at once: the
// answer's header leaves with the first frame, and until it arrives the
// page shows the stream as connecting (busy, and its last failure). It
// cannot be combined with Queue, whose later Each would wait for it
// forever. A page rendered for another visitor than the one signed in is
// served such a stream, and marked, where one without Restart is refused
// (412): its function only reads, and never writes by the ids of its
// arguments (docs/visitorcheck.md).
const Restart restart = true

// The defaults of StreamLimits. maxFrameBytes is the shared table's
// streamLimits.frameBytes (browser/testdata/procedures.json).
const (
	defaultStreamDuration = 5 * time.Minute
	defaultStreamValues   = 10000
	maxFrameBytes         = 1 << 20
)

// NewStream0 creates the stream name from fn. Names are unique among
// procedures, streams and resources; declare streams as package-level
// variables.
//
// fn sends each value with send, which returns an error when the client
// went away, a limit was reached, the stream's time is over or the server
// shuts down; fn stops
// then (the context of cx is cancelled as well). send is safe for
// concurrent use and fails once fn returned. fn's error ends the stream as
// failed; it is logged, never sent. Arguments arrive from the browser and
// are user input, as for a procedure.
//
// opts are at most one CallPolicy, one StreamLimits and one Restart. The default
// policy of a stream is Latest, unlike a procedure's: a new Each aborts the
// one under way, since each running stream holds one of the browser's six
// HTTP/1.1 connections to the origin, and the page's other requests wait
// behind them. Declare Overlap for streams that must run side by side.
func NewStream0[V Value](name string, fn func(cx *Cx, send func(V) error) error, opts ...StreamOption) Stream0[V] {
	registerStream(name, fn, opts)
	return Stream0[V]{name: name}
}

// NewStream1 creates the stream name from fn. See NewStream0.
func NewStream1[A, V Value](name string, fn func(cx *Cx, a A, send func(V) error) error, opts ...StreamOption) Stream1[A, V] {
	registerStream(name, fn, opts)
	return Stream1[A, V]{name: name}
}

// NewStream2 creates the stream name from fn. See NewStream0.
func NewStream2[A, B, V Value](name string, fn func(cx *Cx, a A, b B, send func(V) error) error, opts ...StreamOption) Stream2[A, B, V] {
	registerStream(name, fn, opts)
	return Stream2[A, B, V]{name: name}
}

// NewStream3 creates the stream name from fn. See NewStream0.
func NewStream3[A, B, C, V Value](name string, fn func(cx *Cx, a A, b B, c C, send func(V) error) error, opts ...StreamOption) Stream3[A, B, C, V] {
	registerStream(name, fn, opts)
	return Stream3[A, B, C, V]{name: name}
}

// Each runs the stream on the server and calls fn with each value it
// sends, in order; the statements after it run when the stream has ended.
// It exists for event handlers, which run in the browser; on the server it
// panics.
func (s Stream0[V]) Each(fn func(V)) { panic(streamNotInBrowser(s.name)) }

// Each reads the stream. See Stream0.Each.
func (s Stream1[A, V]) Each(a A, fn func(V)) { panic(streamNotInBrowser(s.name)) }

// Each reads the stream. See Stream0.Each.
func (s Stream2[A, B, V]) Each(a A, b B, fn func(V)) { panic(streamNotInBrowser(s.name)) }

// Each reads the stream. See Stream0.Each.
func (s Stream3[A, B, C, V]) Each(a A, b B, c C, fn func(V)) { panic(streamNotInBrowser(s.name)) }

func streamNotInBrowser(name string) string {
	return "templstack: stream " + name + " was read on the server; Each works only in an event handler in the browser"
}

// Pending reports whether the stream runs. The browser gives it its
// meaning; on the server it is always false.
func (s Stream0[V]) Pending() bool { return false }

// Failed returns the short message of the last failed run, or the empty
// string. On the server it is always empty.
func (s Stream0[V]) Failed() string { return "" }

// Pending reports whether the stream runs. See Stream0.Pending.
func (s Stream1[A, V]) Pending() bool { return false }

// Failed returns the message of the last failed run. See Stream0.Failed.
func (s Stream1[A, V]) Failed() string { return "" }

// Pending reports whether the stream runs. See Stream0.Pending.
func (s Stream2[A, B, V]) Pending() bool { return false }

// Failed returns the message of the last failed run. See Stream0.Failed.
func (s Stream2[A, B, V]) Failed() string { return "" }

// Pending reports whether the stream runs. See Stream0.Pending.
func (s Stream3[A, B, C, V]) Pending() bool { return false }

// Failed returns the message of the last failed run. See Stream0.Failed.
func (s Stream3[A, B, C, V]) Failed() string { return "" }

// A stream is a capture like a procedure: the payload writes its name, or
// [name, policy].
func (s Stream0[V]) procName() string          { return s.name }
func (s Stream1[A, V]) procName() string       { return s.name }
func (s Stream2[A, B, V]) procName() string    { return s.name }
func (s Stream3[A, B, C, V]) procName() string { return s.name }

func init() {
	render.StreamOf = func(c any) (string, bool) {
		s, ok := c.(streamCapture)
		if !ok {
			return "", false
		}
		return s.streamName(), true
	}
}

// streamCapture is implemented by every stream value, whatever its type
// parameters, and tells a stream from a procedure.
type streamCapture interface{ streamName() string }

func (s Stream0[V]) streamName() string          { return s.name }
func (s Stream1[A, V]) streamName() string       { return s.name }
func (s Stream2[A, B, V]) streamName() string    { return s.name }
func (s Stream3[A, B, C, V]) streamName() string { return s.name }

// streamSpec is what a stream adds to a procedure's record.
type streamSpec struct {
	send    reflect.Type // func(V) error
	limits  StreamLimits // defaults filled in; NoLimit stays
	restart bool         // declared with Restart
}

// registerStream records fn under name, with its options.
func registerStream(name string, fn any, opts []StreamOption) {
	v := namedFunc("stream", name, fn)
	t := v.Type()
	params := make([]reflect.Type, t.NumIn()-2)
	for i := range params {
		params[i] = t.In(i + 1)
		checkProcType("stream", name, fmt.Sprintf("argument %d", i+1), params[i])
	}
	send := t.In(t.NumIn() - 1)
	checkProcType("stream", name, "the value", send.In(0))
	policy, limits, again := streamOptions(name, opts)
	addProc(streamEndpoint.key, name, &proc{fn: v, params: params, policy: policy, refreshes: func() declared { return declared{} }, stream: &streamSpec{send: send, limits: limits, restart: again}})
}

// streamOptions returns the policy, the limits, defaults filled in, and
// whether stream name restarts, and panics on a second option of a kind, a
// limit out of range or Restart with Queue.
func streamOptions(name string, opts []StreamOption) (CallPolicy, StreamLimits, bool) {
	var policies []CallPolicy
	limits := StreamLimits{Duration: defaultStreamDuration, Values: defaultStreamValues, ValueBytes: maxFrameBytes}
	set, restarts := 0, 0
	for _, o := range opts {
		switch o := o.(type) {
		case CallPolicy:
			policies = append(policies, o)
		case StreamLimits:
			set++
			limits = withLimits(name, limits, o)
		case restart:
			restarts++
		}
	}
	if set > 1 || restarts > 1 {
		panic(fmt.Sprintf("ui: stream %q is declared with %d StreamLimits and %d Restart; give at most one of each", name, set, restarts))
	}
	// A stream per keystroke, each lasting minutes, would take the
	// browser's six HTTP/1.1 connections to the origin: Latest unless
	// declared.
	policy := Latest
	if len(policies) > 0 {
		policy = onePolicy(name, policies)
	}
	if restarts > 0 && policy == Queue {
		panic(fmt.Sprintf("ui: stream %q is declared with Restart and Queue: a restarting stream never ends, so the Each queued behind it would never run", name))
	}
	return policy, limits, restarts > 0
}

// withLimits returns limits with the fields o sets, and panics on a
// negative one other than NoLimit for Duration and Values, or a frame size
// over the maximum.
func withLimits(name string, limits, o StreamLimits) StreamLimits {
	if o.Duration < NoLimit || o.Values < NoLimit || o.ValueBytes < 0 || o.ValueBytes > maxFrameBytes {
		panic(fmt.Sprintf("ui: stream %q: StreamLimits%+v is out of range: no negative value but NoLimit for Duration and Values, ValueBytes from 0 to %d", name, o, maxFrameBytes))
	}
	if o.Duration != 0 {
		limits.Duration = o.Duration
	}
	if o.Values != 0 {
		limits.Values = o.Values
	}
	if o.ValueBytes > 0 {
		limits.ValueBytes = o.ValueBytes
	}
	return limits
}
