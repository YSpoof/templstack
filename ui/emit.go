package ui

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/yspoof/templstack/internal/render"
)

// emitHeader carries the events a call or a submission emitted: a JSON
// array of [name, detail] pairs in printable ASCII (render.EmitHeader).
const emitHeader = "X-Templstack-Emit"

// emits are the events a procedure or a form's function emitted, and the
// first problem that makes its call or submission fail.
type emits struct {
	events  []render.AppEvent
	problem string
}

// Emit asks the browser to dispatch the application event name on the
// window when the call's answer arrives, with detail, at most one text, as
// its detail (the empty string without one). Any page shows it with a
// handler bound to the window:
//
//	cx.Emit("app:toast", "saved")
//	<div { on.Window(on.Event("app:toast", func(e Event) { msg.Set(e.Detail()) }))... }>
//
// The events are dispatched in the order of the calls, before the handler
// that made the call resumes; with cx.Redirect, after the destination is
// shown. A failed call emits none. name holds - : or . and is at most 64
// bytes (render.AppEventRule), so it is never a standard event; a call
// emits at most 8 events of at most 256 bytes of detail each. A refused
// name, a second detail or a broken limit makes the call fail with a 500,
// logged without the detail.
func (cx *Cx) Emit(name string, detail ...string) {
	cx.writes("cx.Emit")
	switch {
	case len(detail) > 1:
		cx.emits.fail(fmt.Sprintf("event %q emitted with %d details; give at most one", name, len(detail)))
	case len(cx.emits.events) == render.MaxAppEvents:
		// Kept bounded: a loop that emits cannot grow the call's memory.
		cx.emits.fail(fmt.Sprintf("more than %d events, the limit of one answer", render.MaxAppEvents))
	case len(detail) == 1:
		cx.emits.events = append(cx.emits.events, render.AppEvent{Name: name, Detail: detail[0]})
	default:
		cx.emits.events = append(cx.emits.events, render.AppEvent{Name: name})
	}
}

// fail records problem when it is the first.
func (e *emits) fail(problem string) {
	if e.problem == "" {
		e.problem = problem
	}
}

// writeEmits sets the emit header for the events the call emitted and
// reports whether the answer may go on. A problem answers 500 and is logged
// with the endpoint's name, never with a detail.
func writeEmits(rw http.ResponseWriter, r *http.Request, e emits, ep endpoint, name string) bool {
	if e.problem == "" && len(e.events) == 0 {
		return true
	}
	value, err := render.EmitHeader(e.events)
	if e.problem != "" {
		err = errors.New(e.problem)
	}
	if err != nil {
		logFailure(r, Failure{Kind: ep.key, Name: name, Status: http.StatusInternalServerError, Err: err}, "ui: emitted events refused", ep.key, name, "reason", err.Error())
		answerError(rw, r, "500 internal server error", http.StatusInternalServerError)
		return false
	}
	rw.Header().Set(emitHeader, value)
	return true
}
