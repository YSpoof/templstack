# Tasks

## 1. Runtime

- [x] 1.1 Add `announce` and `announceFailure` to `browser/appEvents.js`, made as `templstack:navigate` is (custom event on `document`, no bubbles, not cancelable); verified by `browser/runtime.announce.test.mjs` (bubbles and cancelable false)
- [x] 1.2 Dispatch `templstack:shard` after a shard's update and `templstack:error` on its three failure paths in `browser/runtime.js`; verified by the shard tests of `browser/runtime.announce.test.mjs` (refresh, deferred load, superseded, view transition, 500, 400, malformed, stale page, network, too large)
- [x] 1.3 Carry the answer's status on procedure and stream failures (`browser/procedure.js`, `browser/stream.js`) and dispatch `templstack:error` with kind `procedure` or `stream`; verified by the call and stream tests of `browser/runtime.announce.test.mjs`, including dropped, released, redirected, reloading and the stream function's own error
- [x] 1.4 Dispatch `templstack:error` for forms (`browser/form.js`), not for a 422 with errors; verified by the two new tests at the end of `browser/form.test.mjs`

## 2. End to end

- [x] 2.1 `browser/runtimeevents_e2e_test.go` with `browser/runtimeEventsE2e.js`: one `templstack:shard` after a refresh, one `templstack:error` for a 500; verified by `scripts/e2e.sh -run 'TestRuntimeEventsInTheBrowser'`

## 3. Documentation and example

- [x] 3.1 `docs/reference.md` (Events), `docs/shards.md` (Scripts and shards), `docs/server.md` (Failing with a status); verified by reading
- [x] 3.2 `examples/runtimeevents` with its row in `examples/README.md`; verified by `PKGS=./examples/runtimeevents/ scripts/test.sh -count=1`

## 4. Review fixes

- [x] 4.1 Dispatch both events after the bookkeeping (shard `finally`, procedure `finally`, form after the `sending` decrement); verified by the retry and `Pending()` tests in `browser/runtime.announce.test.mjs` and `browser/form.test.mjs`
- [x] 4.2 No form event after its page was released; `templstack:shard` also when a transition's update queued a follow-up; `null` or `undefined` thrown by a stream function; verified by the matching node tests
- [x] 4.3 End-to-end test passes under `-count=2`; verified by `scripts/e2e.sh -run 'TestRuntimeEventsInTheBrowser' -count=2`

## 5. Shard elements and busy mark

- [x] 5.1 `templstack:shard` carries `detail.elements`, the shard's top-level elements after the update; verified by the shard tests of `browser/runtime.announce.test.mjs` (text and comment left out, empty answer, after a transition) and the end-to-end test
- [x] 5.2 `browser/busy.js` with `countRequest`, started and ended by procedure, stream, shard and form requests; polls and first loads not counted; verified by `browser/busy.test.mjs` (under and over 200 ms, overlap, failure, page release, each kind)
- [x] 5.3 Navigation keeps `data-templstack-busy` on the `html` element (`copiesAttribute`); verified by `browser/navigate.*.test.mjs` passing
- [x] 5.4 Docs (`docs/reference.md`, `docs/shards.md`, `docs/server.md`) and the example's script and bar; verified by `PKGS=./examples/runtimeevents/... scripts/test.sh -count=1` and the slow call of the end-to-end test showing and removing the mark

## 6. Second review

- [x] 6.1 The busy mark counts time busy without a break (spec and `docs/reference.md` reworded); verified by the chain and gap test of `browser/busy.test.mjs`
- [x] 6.2 A redirect hands its count over to the navigation's mark (`handOver`, `navigationMarked`); verified by the redirect tests of `browser/busy.test.mjs` and `browser/navigate.pending.test.mjs`
- [x] 6.3 No `templstack:shard` when the shard's owner was released after its transition's swap; nested shards and moved kept elements in `detail.elements`; verified by `browser/runtime.announce.test.mjs`
- [x] 6.4 Busy mark with a lazy load, the `drop` and `queue` policies, a superseded shard request and a navigation's swap; verified by `browser/busy.test.mjs`

## 7. Whole suite

- [x] 7.1 `scripts/test.sh -count=1` passes; `openspec validate add-runtime-events --strict` passes
