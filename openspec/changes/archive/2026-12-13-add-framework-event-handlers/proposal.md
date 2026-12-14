## Why

An application shows the flash of an answer in place, and one message for a
failed request, with a hand-written script that listens for
`templstack:flash` and `templstack:error` (`examples/forms/flash.js`,
`examples/runtimeevents/events.js`). The framework's aim is that authors write
no JavaScript. Today a handler cannot take that place: `on.Event` binds the
name, but the detail is an object, which never reaches a handler
(`e.Detail()` is `""`).

## What Changes

- Two triggers in package `on`, spread on any element like `on.Leave`:
  `on.Flash(func(f on.FlashMessage) { ... })` runs for each flash the runtime
  announces, and `on.Failure(func(f on.RequestFailure) { ... })` for each
  failed request it announces, while the element's part of the page lives.
- `on.FlashMessage` (`Kind`, `Text string`) and `on.RequestFailure` (`Kind`,
  `Name string`, `Status int`, `Reason string`): value structs read by their
  fields. They live in package `on`, imported by name, so the dot-imported
  `rx` gets no new name.
- The runtime calls these handlers directly, never through the document's
  events: after the document event's listeners, each handler with its own
  copy. A script cannot forge, replay, change or stop what a handler gets.
- A flash or failure caused by a call that a flash or failure handler made
  runs no such handler again; scripts still get the event.
- These handlers may do what any handler does, `Reset` and `Cancel` of a
  form included. `Dispatch` is refused with a message of its own.
- **Order change for scripts:** a procedure's `templstack:flash` and its
  application events are dispatched after the call's pending state and
  policy turn ended, as `templstack:error` already is, still before the
  awaiting code resumes.
- The generator refuses every option on both triggers and both inside
  `on.Window` and `on.Document`. `on.Event` with a `templstack:` name gets
  warnings (never fires outside `on.Document`; use `on.Flash` or
  `on.Failure`; no such event). Output stays as before.
- `examples/toasts`: a toast stack as a reactive component, with no script.
  `examples/forms` drops `flash.js` for `on.Flash`; `examples/runtimeevents`
  keeps its script as the example of the events for scripts.
- Not added: handlers for `templstack:navigate`, `templstack:leave` and
  `templstack:shard`. The name rule of application events is unchanged.

## Follow-up

- Client-side list rendering: a list that grows and shrinks in the browser.
  The toast example renders fixed slots and counts seconds down; on removal
  the text of the later slots shifts up, which `aria-live` reads again.

## Capabilities

### New Capabilities

### Modified Capabilities
- `client-reactivity`: the flash and failure handlers: when they run, what they get and may do, what cannot reach them, and the rule against loops.
- `browser-runtime`: the `flash` and `failure` trigger markers, the announcement to handlers, and emitted events after the call's bookkeeping.
- `flash-messages`: a procedure's flash event after the call's bookkeeping.
- `templ-integration`: `on.Flash` and `on.Failure` among the triggers, with no options; warnings for framework names through `on.Event`.
- `expression-translation`: the function of a framework value: its fields, `Reset` and `Cancel` allowed, `Dispatch` refused.

## Impact

- `on/on.go` (package comment), `on/triggers.go` (two functions, two types),
  `rx/ref/forms.go` (`TriggerRef` comment), `internal/templgen/triggers.go`,
  `internal/templgen/handlers.go`, `internal/templgen/events.go`,
  `internal/templgen/value.go`, `internal/transpile` (`dispatch.go`,
  `form.go`, the entry point), `internal/render/options.go`,
  `browser/options.js`, `browser/triggers.js`, `browser/appEvents.js`,
  `browser/bind.js`, `browser/procedure.js`,
  `browser/testdata/markers.json`.
- Tests: templgen golden and errors `frameworkevents`; coherence cases;
  `browser/test/frameworkEvents.test.mjs`; end-to-end
  `examples/toasts/toasts_e2e_test.go`; `examples/forms` tests.
- Docs: `docs/reactivity.md`, `docs/reference.md`, `docs/sessions.md`,
  `docs/expressions.md`, `docs/server.md`.
- No new dependencies. Every existing template generates byte-identical
  output.
