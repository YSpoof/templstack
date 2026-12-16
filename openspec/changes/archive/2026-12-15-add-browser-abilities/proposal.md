# Proposal

## Why

Applications still write small scripts for common browser abilities: reacting
to a popover or `<details>` closing, a carousel that follows its scroll
position, a copy button whose check reverts after a moment, a short vibration,
a message to the page's own service worker. Each is a few lines that a handler
written in Go could say directly, so an application can drop its last scripts.

## What Changes

- `e.Open()` on an `Event`: true when the element of an `on.Toggle` handler is
  now open (`newState`, or the element's `open` without `ToggleEvent`).
- Scroll geometry on an `Event`: `e.ScrollLeft()`, `e.ScrollTop()`,
  `e.ScrollWidth()`, `e.ScrollHeight()`, `e.ClientWidth()`, `e.ClientHeight()`,
  each a rounded `int` of the element the handler is on.
- `ScrollToChild(i)` on an `ElementRef` and on `ElementByID`: scrolls only that
  element so that its child element `i` starts where the container starts; the
  first ref method that takes an argument.
- `ui.CopyText(text) bool`: copies text to the clipboard, awaited like a
  procedure call; false when the clipboard is missing or refuses.
- `ui.After(d, fn)`: runs a function literal once after a constant delay,
  owned by the part of the page whose handler or `Effect` started it; a second
  call from the same call site replaces the pending one.
- `ui.Vibrate(pattern...)`: vibrates with constant durations, nothing where the
  browser cannot.
- `ui.PostToWorker(message)`: posts a string to the page's service worker once
  it is ready.
- Window and document handlers refuse the new element-reading event methods as
  they refuse `Value` and `Checked`.
- A new example, `examples/carousel`, and `examples/copy`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `expression-translation`: the new event methods, the ref method with an
  argument, and the four `ui` calls with their refusals.
- `client-reactivity`: what the new event methods and `ScrollToChild` do in
  the page, and the window and document refusal extended to them.
- `browser-runtime`: the owner and replacement of `ui.After` timers, the
  clipboard, vibration and worker calls in the browser.
- `service-worker`: messages from the page to the application's own worker.

## Impact

- Go: `rx/event.go`, `rx/elementref.go`, a new `ui/device.go`,
  `internal/transpile` (refs, events, a new `device.go`),
  `internal/templgen/handlers.go`.
- Browser: `browser/handlers.js`, `browser/refs.js`, `browser/expr.js`, a new
  `browser/device.js`, the runs of handlers, triggers and effects
  (`browser/triggers.js`, `browser/effectMarker.js`), `browser/embed.go`.
- Docs: `docs/expressions.md`, `docs/refs.md`, `docs/triggers.md`,
  `docs/serviceworker.md`; lines for the hot files are handed to the
  integrator.
- No new dependency; no change for existing applications.
