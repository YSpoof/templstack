package on

import (
	"time"

	"github.com/a-h/templ"
)

// The triggers run a handler for something that is not an event of the
// element: it comes into view, it changes size, time passes. They are
// spread like handlers, and each lives as long as the element's part of
// the page.

// Visible runs handler each time the element enters the viewport, by any
// pixel; an element in view when the page binds it counts as entering.
// With Once it runs the first time only:
//
//	<div { on.Visible(func() { more.Call() }, on.Once)... }></div>
func Visible(handler func(), options ...Option) templ.Attributer { return unrewritten("on.Visible") }

// SizeChange runs handler with the element's width and height, its border
// box in whole CSS pixels, when the page binds it and whenever they change.
// Debounce and Throttle apply. (Resize binds the resize event.)
func SizeChange(handler func(width, height int), options ...Option) templ.Attributer {
	return unrewritten("on.SizeChange")
}

// Interval runs handler every d while the element is in the page, counted
// from the end of the previous run, so runs never overlap; none happens
// while the page is hidden, and one that came due meanwhile happens when it
// shows again. d is a constant whole number of milliseconds from 100ms to
// an hour.
func Interval(d time.Duration, handler func()) templ.Attributer { return unrewritten("on.Interval") }

// Leave runs handler when the page that holds the element is about to be
// left by a navigation in place (a link, a GET form, ui.Go, a redirect,
// back and forward), while the page's signals and elements still exist:
//
//	<form { on.Leave(func() { saveDraft.Call(draft.Get()) })... }>
//
// The destination is fetched at once and the swap waits for the page's
// leave handlers, at most 2 seconds; a procedure call they make is not
// aborted when the page goes, and a redirect answer to it is not followed.
// It does not run when the document itself goes away (a reload, closing the
// window): that is the browser's pagehide. It takes one option,
// BeforeFetch: the destination is then fetched only once the handler
// finished (within the same 2 seconds), for a destination whose render
// reads what the handler saves:
//
//	<form { on.Leave(func() { saveDraft.Call(draft.Get()) }, on.BeforeFetch)... }>
//
// A procedure it calls takes the default policy and is called once: under
// ui.Drop a call made while another of the procedure is under way is
// dropped silently, and under ui.Queue one queued behind a call that
// follows a redirect waits out the limit and is dropped.
func Leave(handler func(), options ...Option) templ.Attributer { return unrewritten("on.Leave") }

// Mount runs handler once for its element, shortly after the binding pass
// that first binds it in the document (in a microtask, so the element
// references of that pass exist and focus can move):
//
//	<h2 { heading.Attr()... } { on.Mount(func() { heading.Focus() })... }>
//
// It does not run again when the element is kept and bound anew: a shard
// rendered again, whose morph keeps the element, does not run it; a new
// element (replaced content, a new page) does. It follows the node, not the
// item: a row a render adds runs it only when rows have a unique
// data-templstack-key; without keys rows match by position. An element
// released or removed before the run does not run it. It takes no options.
func Mount(handler func(), options ...Option) templ.Attributer { return unrewritten("on.Mount") }

// Flash runs handler with each flash the runtime announces while the
// element's part of the page lives: the flash (ui.Flash) of an answer that
// does not navigate, a procedure's result or a form's stay or 422. It runs
// after the request's bookkeeping (Pending() ended) and after the
// document's listeners of templstack:flash, with a copy of its own:
//
//	<ol { on.Flash(func(f on.FlashMessage) { last.Set(f.Kind + ":" + f.Text) })... }>
//
// A flash after a redirect is not announced: the destination renders it
// with ui.Flashed. The handler never listens to the DOM event, so through
// it a page script can neither forge, replay, change nor stop what the
// handler receives. It takes a function literal. A flash caused by
// a call that a flash or failure handler made runs no such handler. It
// takes no options.
func Flash(handler func(FlashMessage), options ...Option) templ.Attributer {
	return unrewritten("on.Flash")
}

// Failure runs handler with each failed request the runtime announces
// while the element's part of the page lives: a procedure call, a shard
// request, a stream read or a form submission (not a 422 with field
// errors). It runs after Failed() is set, Pending() and the policy turn
// ended, and after the document's listeners of templstack:error, with a
// copy of its own. As for Flash, the DOM event cannot reach it, and a
// failure of a call that a flash or failure handler made runs no such
// handler: a retry from it is sent once. It takes a function literal and no
// options.
func Failure(handler func(RequestFailure), options ...Option) templ.Attributer {
	return unrewritten("on.Failure")
}

// FlashMessage is the flash an on.Flash handler gets: the kind and text
// given to ui.Flash.
type FlashMessage struct {
	Kind, Text string
}

// RequestFailure is the failure an on.Failure handler gets: Kind is
// procedure, shard, stream or form, Name the procedure's, shard's or form's
// name, Status the answer's HTTP status (0 without an answer) and Reason
// the text Failed() shows.
type RequestFailure struct {
	Kind, Name string
	Status     int
	Reason     string
}
