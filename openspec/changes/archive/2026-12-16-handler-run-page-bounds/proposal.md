# Proposal

## Why

A handler's run belongs to its page (handler-runs-to-its-end), but only a
procedure call stopped it once the page was left: a run waiting for
`ui.CopyText` still navigated, dispatched and acted on refs for a page that
was gone, and a ref could reach an element the next page kept. A handler's
`ui.After` timers outlive renders while their holder was per binding, so two
renders' bindings of one button each kept a timer.

## What Changes

- `ui.CopyText` passes the run; its wait stops the run once its page was
  left (an `Effect`'s once its part was released), as a procedure call does.
  The translation becomes `(await $.copyText(run$, text))`.
- A ref of a page that was left acts on nothing.
- A second `ui.After` from the same call site on an element a render kept
  replaces the first, as within one render.

## Capabilities

### New Capabilities

### Modified Capabilities
- `browser-runtime`: a run's waits end with its page; refs of a page left;
  timer replacement across renders.
- `expression-translation`: `ui.CopyText` passes the run.

## Impact

`browser/device.js`, `browser/bind.js`, `browser/handlers.js`,
`browser/triggers.js`, `browser/refs.js`, `internal/transpile/device.go`;
generated code that calls `ui.CopyText`.
