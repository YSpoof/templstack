// Package on binds event handlers to elements, spread into the element:
//
//	<button { on.Click(func() { count.Set(count.Get() + 1) })... }>+1</button>
//	<input { on.KeyDown(func(e Event) { ... })... }/>
//
// There is one function per standard event of elements, named after the
// event in Go's mixed caps (Click, DblClick, KeyDown, FocusIn,
// PointerDown, AnimationEnd); Event binds a custom event by its name. A
// handler takes nothing or one rx.Event, which the constraint Handler
// checks; a trigger's handler takes what the trigger gives (SizeChange the
// width and height, Flash a FlashMessage, Failure a RequestFailure). It runs in the browser each time the event fires, never on the
// server. Two handlers of one event on one element both run, in the order
// of the spreads.
//
// Import the package by its name, not with a dot: Click, Input and Change
// as bare names would meet the names of a template's package, and `templstack
// generate` refuses the dot import.
//
// Window and Document bind a handler to the window or the document instead
// of the element it is spread on; the listener lives as long as that
// element's part of the page:
//
//	<div { on.Window(on.KeyDown(func(e rx.Event) { ... }))... }></div>
//
// Events that fire only on the window or the document (PopState,
// HashChange, Storage, Online, VisibilityChange, ...) have functions too,
// which work only inside the wrapper of their target. beforeunload,
// DOMContentLoaded and readystatechange have none: a handler could not act
// on beforeunload, and the other two fire before handlers are bound.
//
// Every handler function takes options after its function (Option):
//
//	<form { on.Submit(func() { save.Call(text.Get()) }, on.Prevent)... }>
//
// Each call is rewritten by `templstack generate` into the binding of the
// event; one that reaches run time unrewritten fails the render.
package on

//go:generate go run github.com/yspoof/templstack/internal/templgen/eventgen

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
)

// Handler is the type of an event handler: a function that takes nothing,
// or one rx.Event. It is here, not in rx, because rx is imported with a dot
// and Handler is the name of the route handler that templstack generate writes.
type Handler interface {
	func() | func(rx.Event)
}

// Event binds a handler to the custom event name: a constant, which holds
// an upper-case letter or - : or . (my-event, app:refresh, myEvent), or a
// server event declared with ui.NewEvent, which arrives on the window:
// { on.Window(on.Event(jobs.Done, func(e rx.Event) { ... }))... }. `templstack
// generate` refuses a standard event name, which has its own function, and
// a server event bound to an element or the document.
func Event[H Handler, N ~string](name N, handler H, options ...Option) templ.Attributer {
	return unrewritten("on.Event")
}

// Window binds handler, a call of a handler function of this package written
// inside it, to the window: { on.Window(on.KeyDown(func(e rx.Event) { ... }))... }.
// `templstack generate` refuses an event that cannot reach the window, and
// e.Value() and e.Checked() in the handler, which has no element to read.
func Window(handler templ.Attributer) templ.Attributer { return unrewritten("on.Window") }

// Document binds handler, as Window does, to the document:
// { on.Document(on.VisibilityChange(func() { ... }))... }.
func Document(handler templ.Attributer) templ.Attributer { return unrewritten("on.Document") }

// unrewritten is the attribute list of a handler that was not rewritten. An
// Attributer cannot return an error, so it panics when templ renders it;
// ui.Page turns the panic into a failed render.
type unrewritten string

func (u unrewritten) Items() []templ.KeyValue[string, any] {
	panic(string(u) + render.StockTempl + "it has to stand in a template, because its handler needs an expression that `templstack generate` translates")
}
