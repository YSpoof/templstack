# Proposal

## Why

A handler that calls a procedure shows nothing until the answer arrives. A
handler can `Set` the expected value before the call, but it cannot put it
back when the call fails: the handler stops at the failed call, and a
translated handler has no way to catch the failure. So a like button, a todo
checkbox or a rename shows either a delay or a value that stays wrong after
a failure. When the call also refreshes a shard, a value set from the result
shows before the shard's new content, which can disagree with it for a
moment.

## What Changes

- `x.SetOptimistic(v)` on a signal, in an event handler, a trigger or an
  `Effect` function: the page shows `v` for `x` at once, as a layer over the
  signal's value, which it does not change.
- The layer belongs to that run of the handler. It ends when the run has
  ended (finished, or stopped at a failed, redirected, dropped or replaced
  call; a stream read ends at the stream's end) and the shard requests
  pending at that moment have ended. Then the page shows the signal's value:
  the result the handler wrote with `Set`, the value a shard render brought,
  or, after a failure, the value it had before.
- Two runs that overlap each keep their own layer; the newest live layer
  shows, and a run that ends removes only its own.
- Everything that reads the signal in the browser (text, attributes, derived
  values, effects, handlers, the leave guard) sees the layer. Shard requests
  never do: a layer sends no shard request and never travels to the server.
- New content of a shard that arrives during a layer shows the layer where it
  binds the signal; a layer does not ask for a follow-up request.
- The visitor typing into a field bound to the signal ends its layers.
- On the server `SetOptimistic` panics, as `rx.Dispatch` does.

Not in this change: optimistic lists merged row by row, optimistic shard
content, a layer that outlives a page, a layer set outside a handler, a
JavaScript API.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `reactive-expressions`: `SetOptimistic` where it is allowed, and on the
  server.
- `expression-translation`: its translation and the run a handler receives.
- `browser-runtime`: layers, runs, what reads them, their lifetime,
  overlapping runs, bound fields, pages left.
- `shards`: layers stay in the browser; new content during a layer.

## Impact

- Code: `rx/signal.go` (`SetOptimistic`), `internal/transpile` (new
  `optimistic.go`; `call.go` for the run parameter), `browser/reactive.js`
  (layers on signals), new `browser/optimistic.js` (runs, the shard request
  snapshot), `browser/handlers.js` and `browser/triggers.js` (runs),
  `browser/model.js` (bound fields end layers), hooks of a line in
  `browser/runtime.js` (`bindEffect`, `bindShard`) and `browser/wire.js`
  (`decodeSignal`, `readsKept`), a new table
  `browser/testdata/optimistic.json`, an isolated example.
- Docs: `docs/reactivity.md`, `docs/shards.md`, `docs/reference.md`.
- Compatibility: additive.
