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

// Open reports, in an on.Toggle handler, whether the element is open now:
// a popover shown, a <details> opened, a <dialog> shown; in an
// on.BeforeToggle handler, whether it is going to be, which a handler can
// act on in time, as toggle arrives later (docs/refs.md, "A popover beside
// its opener"). It reads the event's new state, or the element's open property in a browser whose
// toggle event has none, read when the handler first asks: a handler that
// waits reads it first. It is false for other events. A handler of
// on.Window or on.Document has no element: the generator refuses it there.
func (e Event) Open() bool { return false }

// ScrollLeft, ScrollTop, ScrollWidth, ScrollHeight, ClientWidth and
// ClientHeight return the property of the same name of the element the
// handler is on, in whole CSS pixels, rounded: how far it is scrolled, how
// big its content is and how big its visible area is. They are read once
// per run, the first time the handler calls one of them, so a handler that
// waits for a procedure call reads them first. A carousel's dot follows its
// track:
//
//	<div { on.ScrollEnd(func(e Event) { at.Set(slideAt(e.ScrollLeft(), e.ClientWidth())) })... }>
//
// A handler of on.Window or on.Document has no element: the generator
// refuses them there. On the server they are 0.
func (e Event) ScrollLeft() int { return 0 }

// ScrollTop: see ScrollLeft.
func (e Event) ScrollTop() int { return 0 }

// ScrollWidth: see ScrollLeft.
func (e Event) ScrollWidth() int { return 0 }

// ScrollHeight: see ScrollLeft.
func (e Event) ScrollHeight() int { return 0 }

// ClientWidth: see ScrollLeft.
func (e Event) ClientWidth() int { return 0 }

// ClientHeight: see ScrollLeft.
func (e Event) ClientHeight() int { return 0 }

// ClientX and ClientY return where the pointer was when the event fired, in
// whole CSS pixels from the top left corner of the window's visible area,
// rounded: the clientX and clientY of a mouse or pointer event. PageX and
// PageY count from the top left corner of the whole page instead. A menu
// opens where the visitor right-clicked:
//
//	<div { on.ContextMenu(func(e Event) { x.Set(e.ClientX()); y.Set(e.ClientY()); open.Set(true) }, on.Prevent)... }>
//
// They read the event, not an element, so a handler of on.Window or
// on.Document may call them. For an event without a position (a key) they
// are 0. They are read once per run, the first time the handler calls one
// of them. On the server they are 0.
func (e Event) ClientX() int { return 0 }

// ClientY: see ClientX.
func (e Event) ClientY() int { return 0 }

// PageX: see ClientX.
func (e Event) PageX() int { return 0 }

// PageY: see ClientX.
func (e Event) PageY() int { return 0 }

// PointerType returns the kind of pointer of a pointer event: "mouse",
// "touch" or "pen", or what else the browser says; the empty string for an
// event that is not a pointer event. A drawing area takes the pen only:
//
//	<canvas { on.PointerDown(func(e Event) { if e.PointerType() == "pen" { drawing.Set(true) } })... }>
//
// It reads the event, so a handler of on.Window or on.Document may call it.
// On the server it is empty.
func (e Event) PointerType() string { return "" }

// Button and Buttons return the button and buttons of a mouse or pointer
// event, as the DOM numbers them: Button which button changed (0 the main
// one, 2 the secondary one), Buttons a bit for each button held down (1
// the main one, 2 the secondary one, 4 the middle one; a pen's tip counts
// as the main button). They follow the position reads: read once per run,
// on the event, also in a handler of on.Window or on.Document, and 0 for an
// event without them (a key). On the server they are 0.
func (e Event) Button() int { return 0 }

// Buttons: see Button.
func (e Event) Buttons() int { return 0 }

// CtrlKey, ShiftKey, AltKey and MetaKey report whether that modifier key was
// held down when the event fired: the ctrlKey, shiftKey, altKey and metaKey
// of a key, mouse or pointer event. A dialog's links close it on a plain
// click, while a modified click opens the link elsewhere and the page stays:
//
//	<dialog { on.Click(func(e Event) { if e.TargetMatches("a") && !e.CtrlKey() && !e.MetaKey() && !e.ShiftKey() { open.Set(false) } })... }>
//
// They read the event, so a handler of on.Window or on.Document may call
// them, and they are read once per run, as the position reads. They are false
// for an event without them (a change, a custom event). On the server they
// are false.
func (e Event) CtrlKey() bool { return false }

// ShiftKey: see CtrlKey.
func (e Event) ShiftKey() bool { return false }

// AltKey: see CtrlKey.
func (e Event) AltKey() bool { return false }

// MetaKey: see CtrlKey.
func (e Event) MetaKey() bool { return false }

// TargetMatches reports whether the event started on an element that
// matches selector, or inside one, within the element the handler is on: a
// list's click handler tells a click on one of its buttons or links from a
// click on empty space:
//
//	<ul { on.Click(func(e Event) { if e.TargetMatches("button, a") { picked.Set(true) } })... }>
//
// The element the event started on is its target as the handler's element
// sees it: a click inside a custom element's shadow root counts as a click
// on the custom element, whose shadow content is not matched. It and its
// ancestors are matched up to the handler's element, which does not count;
// in a handler of on.Window or on.Document every ancestor counts. selector
// is a constant string that is not empty; `templstack generate` checks it.
// The browser matches when the handler calls it: call it before the handler
// waits. A selector the browser cannot parse makes the handler fail there.
// On the server it is false.
func (e Event) TargetMatches(selector string) bool { return false }

// TargetData returns the attribute data-NAME of the element that
// TargetMatches(selector) matches, the nearest one, or the empty string when
// none matches or it has no such attribute: one handler on a list reads the
// row a click came from, wherever inside the row it landed:
//
//	<ul { on.Click(func(e Event) { picked.Set(e.TargetData("li", "key")) })... }>
//		<li data-key="7"><button>Play</button></li>
//
// The element is found as TargetMatches finds it. selector is a constant
// string that is not empty, and name a constant of lower-case letters,
// digits and hyphens, so only data-* attributes are read, and not one of
// the framework's (ts-..., templstack-...); `templstack generate` checks
// both. The browser reads it when the handler calls it: call
// it before the handler waits. On the server it is empty.
func (e Event) TargetData(selector, name string) string { return "" }

// Detail returns the detail of the event when it is a text: the one that
// Dispatch or a procedure's cx.Emit sent. For an event without a detail, and
// for one whose detail is anything else (another script's event may carry
// an object, which DetailOf reads), it returns the empty string. The text is
// data: shown through a binding, it is escaped like any text. On the server
// it is empty.
func (e Event) Detail() string { return "" }

// PreventDefault prevents the default action of the event, as on.Prevent
// does, but only when the handler calls it: Enter that chooses an option of
// an open list and submits the form otherwise. The handler calls it in its
// own body, before its first procedure call or stream read, because the
// event is handled once the handler first waits; `templstack generate`
// refuses any other place, and on.Prevent, on.Passive, on.Outside,
// on.Debounce and on.Throttle beside it. On the server it does nothing.
func (e Event) PreventDefault() {}
