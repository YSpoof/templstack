## Why

An application event could carry a text of at most 256 bytes and nothing else.
A page whose own script holds a state (a pairing, a device, a player) had no
way to hand it to a handler as a value, or to get one from a handler, without
an encoding of its own.

## What Changes

- `rx.DetailOf(e, fallback)` reads the detail of an event as a value of the
  fallback's type, matched exactly against its JSON text, else gives the
  fallback whole.
- `Dispatch` takes a detail of any type that travels to the browser and sends
  it as new plain data keyed by the Go field names.
- The detail of an event the page dispatches may be 65536 bytes of UTF-8, up
  from 256. An event a server sends keeps a text of at most 256 bytes.
- `templstack generate` refuses `DetailOf` and `Dispatch` of a type that does
  not travel.
- `e.Detail()` is unchanged.
- **BREAKING** The dot import of `rx` brings the name `DetailOf`: a package
  that declares it gets the generator's error for such a name.
- Stored state: reading now takes a bare number for a pointer to an `int` or a
  `float64` too, since one reader serves storage and details.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: MODIFIED "Dispatching an event from a handler",
  "Dispatched details are limited" and "Reading an event's detail"; ADDED
  "Reading a detail against a type", "A structured detail is dispatched as
  plain data" and "Detail types are checked at generation".
- `storage-signals`: MODIFIED "Numbers written by other scripts".

## Impact

`rx/detail.go`, `rx/dispatch.go`, `rx/event.go`,
`internal/transpile/dispatch.go`, `internal/transpile/call.go`,
`browser/appEvents.js`, `browser/handlers.js`, `browser/wireValues.js`,
`browser/storageState.js`, `browser/expr.js`, `docs/handlers.md`,
`docs/scripts.md`, `docs/reference.md`, `docs/securityanswers.md`,
`docs/storedstate.md`, `docs/expressions.md`, `docs/expressionhandlers.md`,
`docs/packages.md`, `docs/templates.md`.
