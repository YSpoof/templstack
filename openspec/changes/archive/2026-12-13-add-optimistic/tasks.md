# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Groups 1 and 2 touch disjoint files. The hooks in
`browser/runtime.js` and `browser/wire.js` (3.3) come last, after the shard
options branch (`browser/shardTiming.js`) is merged.

## 1. Go: method and translation (`rx`, `internal/transpile`)

- [x] 1.1 Add `func (s Signal[T]) SetOptimistic(v T)` that panics on the server naming the method, the signal unchanged (`rx/signal.go`); verify with `rx/signal_test.go` for "Optimistic values on the server"
- [x] 1.2 Translate `x.SetOptimistic(v)` to `x.optimistic(v, run$)`: allowed as a statement in a root literal without a result, refused in nested literals, root literals with a result and elsewhere with "setting an optimistic value outside a handler"; `run$` an extra parameter after the literal's own and after the event slot of a handler without parameters, only in literals that use it (new `internal/transpile/optimistic.go`; `call.go`); verify with sources in `internal/transpile/testdata/api` and cases in `testdata/rejected` for each scenario of "Optimistic values in handlers" and "Optimistic value translation", the method name read from `browser/testdata/optimistic.json`, and the existing golden sources unchanged

## 2. Browser: layers (`browser/reactive.js`)

- [x] 2.1 Add layers to signals: an ordered list of `(run, value)` and a second node, so `get()` reads the shown value and `value()` the value; `optimistic(v, run)` replaces the run's entry and moves it last; `createRun`, `endRun(run)`, `clearLayers(signal)`, `readsLayered()`, `whenFlushed(fn)`; verify with `node --test` in `browser/reactive.optimistic.test.mjs` driven by the new table `browser/testdata/optimistic.json` (steps: set, layer, end run, clear; expected shown value and value after each), covering "Optimistic values are a layer" and "Overlapping optimistic values"

## 3. Browser: runs and shards

- [x] 3.1 Add `browser/optimistic.js`: `withRun` gives one handler or effect execution a run and ends it when the execution has ended, after the flush, once the document's shard requests pending then have ended (`requestLife(owner)`: `queued()`, `sent(promise)`, released with the owner); `pageshow` with `persisted` clears every live run's layers; verify with `node --test` in `browser/optimistic.test.mjs` for "How long an optimistic value shows" and "Optimistic values end with their page"
- [x] 3.2 Start each handler and trigger execution through `withRun` and pass the run (`browser/handlers.js`, `browser/triggers.js`); the visitor's writes of a bound field end its signal's layers, with `Lazy` and `Debounce` when the waiting write is made (`browser/model.js`); verify with `node --test` for "Runs" and "Bound fields end optimistic values", dropped and replaced calls and streams
- [x] 3.3 Hooks: `bindEffect` runs its function through `withRun`; `bindShard` registers its instance, reports `queued()` and `sent(...)`, subscribes to and sends `value()` of its arguments and scope signals (`browser/runtime.js`); `decodeSignal` compares `value()`, `readsKept` is true also when `readsLayered()` (`browser/wire.js`); verify with `node --test` in `browser/runtime.optimistic.test.mjs` (fake `fetch`) for the refresh case, "Optimistic values stay in the browser", "New content shows live layers", an effect's run, debounced and lazy shards

## 4. Example, docs and end-to-end

- [x] 4.1 An isolated example under `examples/optimistic/`, after the pattern of `examples/README.md` (indexed there): a todo list whose buttons use `SetOptimistic`, a procedure that fails for a marked item and refreshes a summary shard; verify with its server test (the page, the call with its refresh header, the failing item's 500). The examples' pattern allows no browser test with input: the browser side is covered by `browser/handlers.optimistic.test.mjs` and `browser/runtime.optimistic.test.mjs`
- [x] 4.2 Document in `docs/reactivity.md` (the layer, who sees it, runs, its end, policies and streams, overlapping clicks, bound fields, effects that save see the guess), `docs/shards.md` (layers never travel; structure shows the value, bindings the layer), `docs/reference.md`

## 5. Integration

- [x] 5.1 Walk each scenario of the four delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-optimistic --strict` passes
