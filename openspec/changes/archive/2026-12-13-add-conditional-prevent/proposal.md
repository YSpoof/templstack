## Why

A handler can only prevent an event's default action all or nothing, with
`on.Prevent`. A picker needs Enter to choose the highlighted option while its
list is open and to submit the form while it is closed: the handler has to
decide, at the moment the event fires.

## What Changes

- `rx.Event` gains `PreventDefault()`; on the server it does nothing.
- The translator turns `e.PreventDefault()` into a call on the live event,
  and accepts it only in the handler's own body (also in its `if` and `for`
  blocks), before the first procedure `Call` or stream `Each`, not in a loop
  that holds one, and not in a nested function literal; each other place is
  rejected, saying it would run after the event was handled.
- The generator writes such a handler as `ActiveHandlerRef`, whose marker
  carries the internal option `active`: the runtime registers the listener
  not passive and gives the handler's event view `preventDefault`. A
  template never writes `active`.
- The generator refuses `on.Prevent`, `on.Passive`, `on.Outside`,
  `on.Debounce` and `on.Throttle` beside a call of `e.PreventDefault()`; the
  server and the runtime refuse `active` with the same options in a marker.
- Handlers that never call it generate byte-identical output.

## Capabilities

### New Capabilities

### Modified Capabilities
- `expression-translation`: translating `e.PreventDefault()` and where it may stand.
- `client-reactivity`: a handler prevents the default action when it decides to.
- `browser-runtime`: handlers with the option `active`: a listener that is not passive and the live event's `preventDefault`.
- `templ-integration`: the generated form of a handler that prevents, and the options refused beside it.

## Impact

- `rx/event.go`, `internal/transpile` (`prevent.go`, `call.go`,
  `transpile.go`), `internal/templgen` (`handlers.go`, `options.go`),
  `internal/render/options.go`, `rx/ref/forms.go`, `browser/options.js`,
  `browser/handlers.js`, `browser/testdata/markers.json`.
- Tests: transpile cases, templgen golden `preventdefault` and errors
  `preventdefault`, `rx/ref` markers, `browser/handlers.prevent.test.mjs`,
  `browser/prevent_e2e_test.go`, coherence case `eventPreventOnEnter`.
- Docs: `docs/reactivity.md`, `docs/expressions.md`, `docs/reference.md`;
  example `examples/handleroptions`.
