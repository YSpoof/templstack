# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Build after `add-shard-defer` (the word rule, the shared
table, `ctx.loadFetch`).

## 1. Server (owner: `ui/shardoptions.go`, `ui/shard.go`, `internal/templgen/shards.go`)

- [x] 1.1 Add `ShardOption`, `Debounce`, `Every` with the limits of `browser/testdata/shards.json`; `NewShard0` to `NewShard3` take options, `registerShard` records them and refuses a kind twice; verify with unit tests for each scenario of "Shard options at registration" and "Option limits", and `ui/exported_test.go`
- [x] 1.2 Write the option words in every start comment of a shard with options (page render, render again, `Defer`, `Lazy`) and add `Lazy` to `Shard0` to `Shard3`; verify with the shared table's rows and unit tests, including that a shard without options writes today's form
- [x] 1.3 Find the shard's component as the second argument of `ui.NewShard*`; verify with a golden case of a shard registered with options (`internal/templgen/testdata/golden/shards`)

## 2. Browser runtime (owner: `browser/shardMarker.js`, `browser/shardTiming.js`, `browser/runtime.js`, `browser/fakeDom.mjs`)

- [x] 2.1 Read `lazy`, `debounce=MS` and `every=MS` within the limits of the shared table; verify with the table's rows in node
- [x] 2.2 Add `browser/shardTiming.js` (debounce, polling with visibility and backoff, lazy observation) and hand `bindShard`'s changes, refreshes, binding and request ends to it; add a fake `IntersectionObserver` and visibility to the fake DOM; verify with `browser/runtime.timing.test.mjs` using `mock.timers`: each scenario of "Debounced requests", "Polling", "Lazy placement" and "Bounded timers per shard instance"

## 3. End-to-end and documentation

- [x] 3.1 Headless Chrome (`browser/shards_e2e_test.go`): a debounced search sends one request for a burst of keystrokes; a polled shard pauses while the document is hidden; verify `scripts/e2e.sh`
- [x] 3.2 Document the options and `Lazy` in `docs/shards.md`, the names in `docs/reference.md` and the polling limits in `docs/security.md`; verify the text against the specs

As built: `browser/runtime.timing.test.mjs` covers every scenario in node. In
headless Chrome (`--dump-dom`) the page renders no frames, so an
`IntersectionObserver` never reports: the Chrome tests check that a lazy
shard waits below the fold (`browser/shards_e2e_test.go`, `/lazy`, and the
example's `/parts`), and the load when near is covered in node. The example
page `/parts` (`examples/hello/parts.templ`) has a deferred, a debounced, a
polled and a lazy part. The real-browser check of the lazy load runs
with the real-time harness (`realTimeResult`): `TestLazyShardInRealTime` in
`browser/shards_e2e_test.go` scrolls the part into view and sees it load.

## 4. Integration

- [x] 4.1 Walk every scenario and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-shard-options --strict` passes
