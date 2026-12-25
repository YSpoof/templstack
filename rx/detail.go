package rx

// DetailOf returns the detail of the event e as a T, or fallback when it is
// not one: what a script of the page sent with a CustomEvent, or a handler
// with Dispatch.
//
//	<div { on.Window(on.Event("app:state", func(e Event) { state.Set(DetailOf(e, Pairing{State: "none"})) }))... }></div>
//
//	dispatchEvent(new CustomEvent("app:state", { detail: { State: "paired", Peer: "Ana", LAN: true } }))
//
// T is a type that travels to the browser: a bool, int, float64 or string, a
// pointer to one, a struct or a slice of these; `templstack generate` refuses
// any other. The match is exact: a struct's keys are its Go field names, each
// one present and none beside them, an int is a whole number a JavaScript
// number holds exactly (or its decimal text). A detail that differs anywhere,
// one missing or null, and one whose JSON text is over 65536 UTF-16 units
// give fallback, whole. The detail is read when the handler calls DetailOf:
// call it before the handler waits. On the server it returns fallback.
func DetailOf[T any](e Event, fallback T) T { return fallback }
