package ui

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/yspoof/templstack/internal/render"
)

// Server events (add-server-events): a named happening the server sends,
// over the live connection, to the pages that listen to it. The event is
// guarded as a shard is: its chain and its route tree are those of the
// package that declares it (attribute), checked at each connect.

// Event is a server event: a named happening the server sends to the pages
// that listen to it, from any goroutine, with no request from the page.
// Declare one per package-level variable with NewEvent; a template listens
// with on.Window(on.Event(ev, func(e Event) { ... e.Detail() ... })). The
// page receives it as a custom event on its window, as it does the events
// cx.Emit adds to an answer, so one handler hears both. A string converted
// by hand (ui.Event("x:y")) is no declared event: Emit and the render
// refuse it.
type Event string

// eventKey is the kind of a server event among the guarded items, and the
// key of its chain.
const eventKey = "event"

// eventPath is the path an event's chain sees at a connection's checks,
// followed by the event's name. Nothing is served there.
const eventPath = AssetsPath + "event/"

// eventSpec is a declared server event: its Reconnect bound in
// milliseconds, 0 for none, and the function of its Audience, nil for
// none.
type eventSpec struct {
	ms       int64
	audience func(ctx context.Context) string
}

// events holds the declared server events by name.
var events sync.Map // string -> *eventSpec

// lookupEvent returns the declared server event name, or nil.
func lookupEvent(name string) *eventSpec {
	ev, _ := events.Load(name)
	spec, _ := ev.(*eventSpec)
	return spec
}

// NewEvent declares the server event name, guarded by the middleware of the
// package whose code calls it, as a shard is, and served by that package's
// route tree. name follows the rule of cx.Emit: it holds - : or ., is at
// most 64 bytes and does not start with templstack:. options are at most
// one Audience, which names whom a page belongs to for EmitFor, and one
// Reconnect, as for Live. A name declared twice, a refused name or an
// option given twice panics when the program starts.
//
// A visible page that renders a handler for the event holds the live
// connection (docs/liveshards.md) while it is shown, also without a live
// shard: listening costs a lasting connection per visible page.
func NewEvent(name string, options ...LiveOption) Event {
	if !render.ValidAppEvent(name) {
		panic(fmt.Sprintf("ui.NewEvent(%q): %s", name, render.AppEventRule))
	}
	ms, audienceFn := liveOptions("ui.NewEvent", options)
	if _, declared := events.LoadOrStore(name, &eventSpec{ms: ms, audience: audienceFn}); declared {
		panic(fmt.Sprintf("ui.NewEvent: event %q is declared twice; declare it once, as a package-level variable", name))
	}
	attribute(eventKey, name)
	return Event(name)
}

// Emit sends ev with detail, a text of at most 256 bytes, to every
// connected page that listens to it, whatever its audience. It never waits
// for a connection and is safe from any goroutine; the events of one
// caller arrive in the order of its calls. Delivery is at most once: a
// page hidden, reconnecting or not yet connected misses the event, and
// nothing is replayed. Show state with a shard or a stream, and use an
// event for what may be missed: a toast, opening a dialog, a hint to
// refresh. A detail that is not valid UTF-8 has each invalid sequence
// replaced by U+FFFD.
//
// An Event not made by NewEvent, or a detail over the limit, is a mistake:
// it panics in development mode and in a test binary, naming the event;
// otherwise the event is dropped, an error is logged once per mistake and
// the error hook (OnError) is told once, with kind "live", the event's
// name, status 0 and a nil request.
func Emit(ev Event, detail string) { emit("ui.Emit", ev, "", detail) }

// EmitFor sends ev only to the connected pages whose audience is audience
// (Audience); other pages learn nothing. Same guarantees as Emit. An event
// declared without Audience, an empty audience or one over 256 bytes is a
// mistake, which fails as Emit of an undeclared event does.
func EmitFor(ev Event, audience, detail string) {
	name := string(ev)
	spec := lookupEvent(name)
	switch {
	case spec == nil:
		emit("ui.EmitFor", ev, audience, detail) // reports it
	case spec.audience == nil:
		misusedLive(eventKey, name, fmt.Sprintf("ui.EmitFor: event %q has no audience; declare it with ui.NewEvent(name, ui.Audience(...))", name))
	case audience == "":
		misusedLive(eventKey, name, fmt.Sprintf("ui.EmitFor: the audience for event %q is empty; ui.Emit reaches every page", name))
	case len(audience) > liveAudienceMax:
		misusedLive(eventKey, name, fmt.Sprintf("ui.EmitFor: the audience for event %q is longer than %d bytes", name, liveAudienceMax))
	default:
		emit("ui.EmitFor", ev, audience, detail)
	}
}

// emit checks ev and detail for caller and hands the event to the hub, for
// the pages of audience, "" for every page.
func emit(caller string, ev Event, audience, detail string) {
	name := string(ev)
	if lookupEvent(name) == nil {
		misusedLive(eventKey, name, fmt.Sprintf("%s: event %q was not declared with ui.NewEvent", caller, name))
		return
	}
	detail = strings.ToValidUTF8(detail, "�")
	if len(detail) > render.MaxDetailBytes {
		misusedLive(eventKey, name, fmt.Sprintf("%s: the detail of event %q is over %d bytes", caller, name, render.MaxDetailBytes))
		return
	}
	watchEmit(name, audience, detail)
	hub.emit(name, audience, detail)
}

func init() {
	render.EventServed = func(ctx context.Context, name string) error {
		if lookupEvent(name) == nil {
			return fmt.Errorf("ui: event %q was not declared with ui.NewEvent; a handler listens to a declared server event only", name)
		}
		return notServedHere(ctx, eventKey, name)
	}
}
