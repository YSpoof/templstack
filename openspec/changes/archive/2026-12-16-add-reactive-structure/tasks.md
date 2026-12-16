# Tasks

## 1. Protocol and server

- [x] 1.1 Tests: `BlockOpen`/`BlockClose` comments with and without tokens, payload escaped, `STATES` only when non-empty
- [x] 1.2 Tests: `State` records into the innermost open block, nothing outside
- [x] 1.3 Tests: `StripFramework` and uitest `Clean` remove `ts%` comments, also with `STATES`
- [x] 1.4 `internal/render/block.go`, `ts%` kind, `rx/ref/block.go`, `rx.State` records

## 2. Browser runtime

- [x] 2.1 Node tests with hand-written block functions: adopt without a DOM write, kept value applies, render again on a set, two sets render once, keyed rows kept, removed row disposed, `@N` only with `ctx.live`, row state, throwing function, shard replace unchanged
- [x] 2.2 `rerender.js` extracted from the shard's `replace`
- [x] 2.3 `block.js`, `blockRender.js`; live payloads in `wire.js`, `effectMarker.js`, `model.js`

## 3. Generator

- [x] 3.1 Goldens per shape; `TestWarnings` for each stop phrase, the opt-out with and without state
- [x] 3.2 Implicit pass records candidates and the opt-out
- [x] 3.3 Construct table and builder; Go edits; table entries
- [x] 3.4 Run the generator over examples and integration programs; list new blocks and warnings

## 4. Coherence

- [x] 4.1 `internal/coherence/blocks`: one case per allowed construct, hostile inputs, both renderers compared
- [x] 4.2 Every allowed row of the construct table names an existing case

## 5. End to end

- [x] 5.1 Chrome: filtered list keeps focus and keyed rows, stored list without request, row state and handlers, panel with timer, block inside a shard, dev check
- [x] 5.2 Stripped render equals the opted-out render
- [x] 5.3 1000-row measurement (skipped by default)

## 6. Docs and examples

- [x] 6.1 `examples/lists` with a real `for`; `examples/structure`
- [x] 6.2 `docs/templates.md`, `docs/reactivity.md`, `docs/shards.md`, `docs/storedstate.md`, `docs/structure.md`; hot-file edits in `.templstack/hotfile-edits.md`

## 7. Departures recorded

- [x] 7.1 Report every departure from the handover
