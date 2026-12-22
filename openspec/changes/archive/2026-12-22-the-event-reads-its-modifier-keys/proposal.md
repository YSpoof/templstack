## Why

A handler could not tell a plain click from one made with a modifier key held.
A dialog that closes when a link inside it is clicked closed too for a
ctrl-, shift- or meta-click, which opens the link elsewhere and leaves the
page as it is. The event exposed its key, buttons and positions, but no
modifier key.

## What Changes

- `rx.Event` gains `CtrlKey()`, `ShiftKey()`, `AltKey()` and `MetaKey()`,
  named as the DOM names them: the modifier keys held while the event fired,
  false for an event without them and on the server.
- The translator knows the four methods, and the runtime's event view reads
  the four members once per run, at the first call of any of them.
- Code, tests and docs carry the change already (`rx/event.go`,
  `internal/transpile/call.go`, `browser/handlers.js`,
  `docs/expressions.md`, `docs/packages.md`).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: ADDED "Modifier keys of the event".
- `expression-translation`: ADDED "Translating the modifier keys".

## Impact

No wire, generated code or existing behaviour changes: a handler that calls
none of the four methods runs as before.
