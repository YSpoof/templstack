# Proposal

## Why

Parts of a page that do not share state cannot tell each other that
something happened. A row saved in one component cannot ask a toast area in
the layout to show "saved" without a signal both are rendered with, and a
procedure cannot say anything to the page beyond its one result. Custom
events are the browser's way to do this, and `on.Event` already listens to
them (`add-window-events` adds `on.Window`), but nothing in templstack sends
one, and a handler cannot read what an event carries.

## What Changes

- `Dispatch(name)` and `Dispatch(name, detail)` in package `rx`, written in
  an event handler, dispatch a bubbling custom event from the handler's
  element (from the window or the document for a handler bound there). The
  name is a constant that follows the application event name rule; the
  detail is one text.
- `cx.Emit(name)` and `cx.Emit(name, detail)` in a procedure ask the browser
  to dispatch the event on the window when the call's answer arrives: any
  page shows a toast with `on.Window(on.Event("app:toast", fn))` without
  shared state.
- `e.Detail()` on `rx.Event` reads the detail: the text of an application
  event, the empty string for an event without one and for a detail that is
  not a text (another script's event may carry anything; no object is ever
  passed through).
- Emitted events travel in the answer header `X-Templstack-Emit`, a JSON
  array in printable ASCII, at most 8 events of at most 256 bytes of detail
  and 4096 bytes in all. They are dispatched before the handler resumes; with
  a redirect, after the destination is shown.
- The application event name rule: a valid event name of at most 64 bytes
  that holds `-`, `:` or `.` and does not start with `templstack:`. No event
  of a browser specification has those characters and the framework's own
  events have that prefix, so neither a server answer nor a handler can forge
  a `click` or a `templstack:navigate`, in any case. A
  new key of `browser/testdata/procedures.json` pins the rule and the limits.

Not in this change: details of other types than text, events from shard
requests, events pushed by the server without a call.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `procedures`: `cx.Emit`, the header, its limits and refusals.
- `client-reactivity`: `Dispatch` and `e.Detail()` in handlers.
- `expression-translation`: the translation of `Dispatch` and `Detail`, and
  where `Dispatch` is refused.
- `browser-runtime`: dispatching emitted events, their order against the
  result and a redirect, the checks of the header, the detail a handler
  reads.

## Impact

- New: `rx/dispatch.go`, `ui/emit.go`, `internal/render/appevent.go`,
  `internal/transpile/dispatch.go`, `browser/appEvents.js`, tests.
- Changed: `rx/event.go` (`Detail`), `ui/cx.go` (one field), `ui/call.go`
  (`serveCall`: one call before the answer), `browser/bind.js` (`eventView`:
  two lines), `browser/expr.js` (re-export of `dispatch`), `browser/wire.js`
  (`request`, `sharedProcedure`), `browser/runtime.js` (`start`: the page's
  window on the context), `internal/transpile/call.go` (two hooks),
  `browser/testdata/procedures.json`, `browser/testdata/protocol.json`
  (the header), docs.
