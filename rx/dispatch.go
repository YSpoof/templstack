package rx

// Dispatch dispatches the custom event name from the element the event
// handler it is written in is on (from the window or the document for a
// handler bound with on.Window or on.Document): an event that bubbles, with
// detail, at most one value, as its detail (the empty string without one).
// A handler of an element around it reads a text with e.Detail():
//
//	<button { on.Click(func() { Dispatch("todo:saved", t.Title) })... }>Save</button>
//	<ul { on.Event("todo:saved", func(e Event) { last.Set(e.Detail()) })... }>
//
// and any other value with DetailOf. A detail is of a type that travels to
// the browser: a bool, int, float64 or string, a pointer to one, a struct or
// a slice of these. Listeners get plain data of their own: a struct is an
// object keyed by the Go field names, a slice an array, an int a number, a
// nil pointer null.
//
//	<button { on.Click(func() { Dispatch("app:state", Pairing{State: "paired"}) })... }>Pair</button>
//
// In the function of an Effect it dispatches from the element the Effect
// stands in, so a script of the page can follow a value as an event:
//
//	<main>@Effect(status.Get(), func(s string) { Dispatch("app:status", s) })</main>
//
// and in an on.SizeChange handler from that element. An element an update
// removed while the handler awaited dispatches from the nearest node of its
// path at the start still in the document. The listeners have
// run when the next statement runs. name is a constant that holds - : or .
// and is at most 64 bytes, so it is never a standard event; `templstack
// generate` checks it and the type of detail. The handler fails there for a
// detail over 64 KiB, the UTF-8 of the text or of the value's JSON, and for an
// int beyond 2^53-1 either way, which a JavaScript number cannot hold.
// Dispatch works only in the browser; on the server it panics.
func Dispatch(name string, detail ...any) {
	panic("rx.Dispatch: events are dispatched in the browser only, from an event handler or the function of an Effect")
}
