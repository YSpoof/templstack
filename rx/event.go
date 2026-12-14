package rx

// Event is what a handler written as `func(e Event) { ... }` receives in
// the browser. On the server it exists so that templates type-check;
// handlers never run there.
type Event struct {
	value   string
	checked bool
	key     string
}

// Value returns the value of the element the handler is on, when the event
// fired, or the empty string when it has none. It is that element's, not the
// one the event started at: a handler on a form reads the form, not the
// input inside it.
func (e Event) Value() string { return e.value }

// Checked reports whether the element the handler is on was checked when
// the event fired.
func (e Event) Checked() bool { return e.checked }

// Key returns the key of a keyboard event, such as "Enter", or the empty
// string for other events.
func (e Event) Key() string { return e.key }

// Detail returns the detail of the event when it is a text: the one that
// Dispatch or a procedure's cx.Emit sent. For an event without a detail, and
// for one whose detail is anything else (another script's event may carry
// an object), it returns the empty string. The text is data: shown through
// a binding, it is escaped like any text. On the server it is empty.
func (e Event) Detail() string { return "" }

// PreventDefault prevents the default action of the event, as on.Prevent
// does, but only when the handler calls it: Enter that chooses an option of
// an open list and submits the form otherwise. The handler calls it in its
// own body, before its first procedure call or stream read, because the
// event is handled once the handler first waits; `templstack generate`
// refuses any other place, and on.Prevent, on.Passive, on.Outside,
// on.Debounce and on.Throttle beside it. On the server it does nothing.
func (e Event) PreventDefault() {}
