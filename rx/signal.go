// Package rx is the vocabulary of templ files: signals (State, LiveState,
// Query, QueryFlag, Snapshot, LocalStorage, SessionStorage, Memory,
// Broadcast, Leader), the handles of those a package declares once for
// several templates (QueryHandle, SnapshotHandle, StoredHandle), derived
// values, the markers for reactive text and attributes (Text, Attr, Attrs, Class, Style), the
// two-way bindings (Bind, BindAt, BindField, BindGroup, and OptionValue for
// the options of a bound select), Effect, element references (Ref,
// ElementByID), Keep, ConfirmLeave and Join, the helpers a reactive
// expression calls (If, Format, Append, With, Without, ParseInt,
// ParseDecimal, Dispatch, DetailOf) and the Event a handler receives. It is
// made to be imported with a dot, so that templates read without a prefix:
//
//	import (
//		"github.com/yspoof/templstack/on"
//		. "github.com/yspoof/templstack/rx"
//	)
//
//	templ Counter(start int) {
//		{{ count := State(ctx, start) }}
//		<p>@Text(count.Get())</p>
//		<button { on.Click(func() { count.Set(count.Get() + 1) })... }>+1</button>
//	}
//
// Every exported name can meet a name of the package that imports it, so the
// set is kept small: event handlers are in package on, imported by its
// name, and the forms generated code writes are in package rx/ref. What
// application code uses outside templates is in package ui.
package rx

import (
	"context"
	"fmt"
	"reflect"

	"github.com/yspoof/templstack/internal/render"
)

func init() {
	render.SignalOf = func(c any) (render.ID, any, bool) {
		s, ok := c.(signalCapture)
		if !ok {
			return render.ID{}, nil, false
		}
		id, value := s.capture()
		return id, value, true
	}
	render.RefOf = func(c any) (render.ID, bool) {
		r, ok := c.(ElementRef)
		if !ok || r.state == nil {
			return render.ID{}, false
		}
		return r.state.id, true
	}
	render.NewEvent = func(value string, checked bool, key string) any {
		return Event{value: value, checked: checked, key: key}
	}
}

// Signal is state that the browser can read and change. It is a small handle:
// copies of a Signal share one value.
type Signal[T any] struct {
	state *signalState[T]
}

type signalState[T any] struct {
	// id tells the signals of one render apart, in the page and in the
	// browser. It is unique only within rc, the render that created the
	// signal, so a marker refuses a signal of another render.
	id    render.ID
	rc    *render.Context
	value T
	// binding is the binding member of the signal's entries, nil but for
	// URL state (query.go), snapshots (snapshot.go) and storage signals
	// (storage.go).
	binding []any
}

// State returns a new signal of the render that ctx belongs to, holding
// initial. In a templ component, pass the component's implicit ctx:
// {{ count := State(ctx, 0) }}. It panics when ctx carries no render
// context: render through ui.Page, or use a context from ui.NewContext.
//
// Inside a shard that the server renders again, the signal starts from the
// value the browser sent for it instead, when it has the same type. A signal
// made inside a shard reaches the browser whether or not a marker reads it,
// and every shard request sends it back.
func State[T any](ctx context.Context, initial T) Signal[T] {
	rc, id := render.NextState(ctx, reflect.TypeFor[T]())
	rc.RecordState(id) // for the block around it, if any
	if sent, ok := rc.Restored(id, reflect.TypeFor[T]()); ok {
		initial = sent.Interface().(T)
	}
	s := Signal[T]{state: &signalState[T]{id: id, rc: rc, value: initial}}
	rc.HoldState(id, s, reflect.TypeFor[T]())
	return s
}

// LiveState is State for state that something on the page keeps current
// in the browser: a restarting stream, a server event, a timer. In a
// layout that stays on screen the browser's value is newer than a new
// render's, so the value does not decide whether the layout stays: the
// frame digest (docs/layouts.md) leaves it out where the browser follows
// it, in a reactive text, attribute, Class, Style, Bind or block. Where it
// is rendered otherwise (a component's argument, plain Go, a shard's
// argument) it counts, and `templstack generate` warns. In a page, and
// inside any shard (a layout's too, whose content is the server's), it is
// State.
func LiveState[T any](ctx context.Context, initial T) Signal[T] {
	s := State(ctx, initial)
	s.state.rc.MarkLive(s.state.id)
	return s
}

// Get returns the current value.
func (s Signal[T]) Get() T {
	return s.state.value
}

// Peek returns the current value, as Get does, but says that the read is not
// to be followed: in the browser it subscribes nothing, and for
// `templstack generate` it is no use that makes a key of URL state a render
// key (docs/urlstate.md). It seeds state from the address once, and an
// Effect follows the key:
//
//	{{ shown := State(ctx, rename.Peek()) }}
//	@Effect(rename.Get(), func(v string) { shown.Set(v) })
//
// Nothing shows a later change of a peeked value unless you write it, as
// that Effect does. Peek stands in a {{ }} statement outside every block
// and in a function literal (a handler, an Effect's function); the
// generator refuses it in markup and inside a block, which the browser
// renders again from what they read.
func (s Signal[T]) Peek() T {
	return s.state.value
}

// Set replaces the current value. A storage signal (LocalStorage,
// SessionStorage, Memory, Broadcast) refuses it on the server, which cannot
// write the browser's storage, and so does URL state (Query, QueryFlag),
// whose address a render cannot write: set either in an event handler or an
// Effect, and render another value of URL state from a local. A Leader's
// signal refuses it everywhere: the browser alone sets it. A shard, while it
// renders, is refused a Set of a signal it received as an argument, whatever
// its kind: a request for the shard alone cannot change the page's signal.
func (s Signal[T]) Set(value T) {
	s.refuseSet("Set")
	if b := s.state.binding; len(b) == 2 {
		const instead = "set it in an event handler or an Effect function, which run in the browser"
		switch b[0] {
		case "l", "t", "m":
			panic(fmt.Sprintf("rx.Signal.Set: storage signal %q: the server cannot write the browser's storage; %s", b[1], instead))
		case "b":
			panic(fmt.Sprintf("rx.Signal.Set: broadcast signal %q: the server cannot set a signal the browser's tabs share; %s", b[1], instead))
		}
	}
	s.state.value = value
	s.state.rc.NoteSet(s.state.id) // the frame digest counts what shows it from now on
}

// SetOptimistic shows value in place of the signal's value while the event
// handler or Effect function it is written in runs, and until the shard
// requests pending when it ends have landed; then the signal's value shows
// again: the result the handler wrote with Set, or the old value after a
// failed call. It never changes the value, and shard requests carry the
// value, not the guess:
//
//	done.SetOptimistic(!done.Get())
//	done.Set(toggle.Call(id))
//
// Get returns the guess in the browser, so passing done.Get() to a call
// after SetOptimistic sends the guess; pass the value you computed.
//
// SetOptimistic works only in the browser, as a statement of the handler's
// own function literal; on the server it panics.
func (s Signal[T]) SetOptimistic(value T) {
	s.refuseSet("SetOptimistic")
	panic("rx.Signal.SetOptimistic: optimistic values are set in the browser only, from an event handler or an Effect function")
}

// refuseSet panics for the method (Set, SetOptimistic) of a signal that no
// render may set: URL state, a leader signal, which no code may, and an
// argument of a shard that is rendering. Handlers, which may set the others,
// run in the browser.
func (s Signal[T]) refuseSet(method string) {
	kind := reflect.TypeFor[T]().Kind()
	local := render.SetLocal(reflect.Int <= kind && kind <= reflect.Float64)
	if b := s.state.binding; len(b) > 1 && b[0] == "q" {
		panic(fmt.Sprintf("rx.Signal.%s: URL state %q: a render cannot write the address, and a navigation in place to it would show another page than a load of it; %s, %s", method, b[1], local, render.SetRedirect))
	}
	if b := s.state.binding; len(b) > 1 && b[0] == "e" {
		panic(fmt.Sprintf("rx.Signal.%s: the leader signal %q is the browser's alone: no code sets it", method, b[1]))
	}
	if shard, ok := s.state.rc.ArgumentOf(s.state.id); ok {
		panic(fmt.Sprintf("rx.Signal.%s: an argument of the shard %q, set while the shard renders: a request for the shard alone cannot change the page's signal, and the two would show different values; %s, or set the signal in an event handler, or in the page before it places the shard", method, shard, local))
	}
}

// signalCapture is implemented by every Signal[T], so that a capture can be
// recognized as a signal whatever its value type.
type signalCapture interface {
	capture() (id render.ID, value any)
}

// owned is implemented by Signal, Computed and ElementRef: owner is the
// render that created it (render.OwnerOf), nil for an ElementByID.
type owned interface {
	owner() *render.Context
}

func (s Signal[T]) owner() *render.Context { return s.state.rc }

// capture returns what the page carries for the signal: its identity and
// current value.
func (s Signal[T]) capture() (id render.ID, value any) {
	return s.state.id, s.state.value
}
