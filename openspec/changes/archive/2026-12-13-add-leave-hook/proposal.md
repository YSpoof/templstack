## Why

An application keeps an unfinished creation without asking when the visitor
leaves its form. A hand-written script sends the form with
`navigator.sendBeacon` on `pagehide`, but a navigation in place unloads no
document: there is no `pagehide` when the visitor clicks another section,
and `templstack:navigate` fires after the swap, when the form is gone.
`ConfirmLeave` asks a question, which this use case forbids.

## What Changes

- The event `templstack:leave` on `document`, `detail: { url }` with the
  destination, dispatched once per leave in place, after the leave guards let
  the navigation go and before the swap: links, GET forms, `ui.Go`,
  `ui.Replace`, redirects of procedures, shards and forms, back and forward.
  Not for a prefetch, a move that keeps the page (a fragment, a URL-state
  change), a visitor who stayed at a guard's question, nor a document that
  goes away (that stays `pagehide`).
- The trigger `on.Leave(func() { ... })` in package `on`, spread on an
  element like the other triggers: it runs when its page is left in place,
  after the event's listeners, while the page's signals and elements exist.
  Its body may read and write signals and call procedures.
- The navigation fetches the destination at once and holds only the swap
  (or the document load it falls back to) until the page's leave handlers,
  started together, have finished or 2 seconds have passed, whatever their
  outcome. The pending marks cover the wait.
- A procedure call made by a leave handler survives the release of its page:
  it is not aborted with the page and is sent with `keepalive` when its body
  fits the browser's 64 KiB budget, so the server gets it also after the
  limit.
- The generator refuses every option on `on.Leave`; `on.Leave` inside
  `on.Window` or `on.Document` is refused as for every trigger; a handler
  with an event parameter (and so `e.PreventDefault()`) is a type error.

## Capabilities

### New Capabilities

### Modified Capabilities
- `client-navigation`: the leave event, the wait for leave handlers before the swap, and the navigations that have neither.
- `client-reactivity`: the leave handler: when it runs, what it may contain, and what happens to its calls.
- `browser-runtime`: the `leave` trigger marker and calls that survive the release of their page.
- `templ-integration`: `on.Leave` among the triggers, with no options.

## Impact

- `on/triggers.go`, `internal/templgen/triggers.go`,
  `internal/render/options.go`, `rx/ref/forms.go` (comment),
  `browser/options.js`, `browser/triggers.js`, `browser/leave.js` (new,
  embedded by `browser/embed.go`),
  `browser/bind.js`, `browser/procedure.js`, `browser/navigatePage.js`,
  `browser/navigateApi.js`, `browser/navigateHistory.js`,
  `browser/testdata/markers.json`.
- Tests: `browser/navigate.leave.test.mjs` beside the other navigation
  tests, `browser/leave_e2e_test.go` with its driver `browser/leaveE2e.js`,
  templgen golden `leavehook` and errors `leavehook` and `leavehookevent`,
  `rx/ref` and `browser/testdata/markers.json` rows.
- Docs: `docs/navigation.md`, `docs/reactivity.md`, `docs/reference.md`;
  example `examples/leave`.
