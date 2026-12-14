# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The questions of `design.md` are decided as recommended.

As built: the marker forms and the word rule are in
`browser/testdata/shards.json`, tested by `internal/render/shardcomments_test.go`
and `browser/runtime.defer.test.mjs`; the Go tests are `ui/sharddefer_test.go`;
the headless Chrome test is `browser/shards_e2e_test.go` (fallback first,
content after, a failing shard keeps its fallback). Navigation in place binds
with the same `start`, covered in node. The example (`examples/hello`) belongs
to another unit, which gets snippets (3.1); the cache rule is documented in
`docs/shards.md`, as `docs/navigation.md` is not this change's to edit.
The example's deferred part is on the page `/parts` (`examples/hello/parts.templ`,
a report that takes 400 ms), reached by navigation in place in
`e2eMore.js`, where it loads after the page is bound. The failing deferred
shard and its kept fallback are in the browser package's test (`/defer`);
`/searching` keeps `Component`, since its tests pin the pending state of a
placed shard.

Build last of the shard changes, after `add-redirects`, `add-shard-morph` (the
load's answer goes through the update in place) and `add-shard-refresh`
(retry through `Refresh()`; both edit `ui/shard.go` and `bindShard`). The
failure state of "A deferred load that fails" needs `add-pending-state`; if
it is not built yet, task 2.1 covers the console report and the retry rule
and leaves the state to that change. Files shared with the other shard
changes: `ui/shard.go`, `ui/shardserve.go` (also `add-redirects`),
`browser/runtime.js` (`bindShard`, `boot`), `docs/shards.md`,
`examples/hello`. A deferred load is an ordinary shard request, so the shard
rules of `add-middleware` (guarded shards) and `add-status-flow` (chosen
failure statuses) apply to it unchanged.

Groups 1 and 2 run in parallel once the shared table (1.1) exists; 3 needs
both.

## 1. Server (owner: `ui/shard.go`, `ui/shardserve.go`, `internal/render`)

- [x] 1.1 Add the shared table `browser/testdata/shards.json` with an ordinary and a deferred start comment (token, name, instance, payload) and the end comment, and make `render.ShardComments` write the deferred form; verify with a Go test that writes both forms from the table's inputs and compares them (`internal/render/token_test.go`)
- [x] 1.2 Add `Defer(args..., fallback)` to `Shard0` to `Shard3`: in a page render, number the instance as `Component` does, write the deferred start comment, render the fallback (nil: nothing) with the context outside the shard's scope, write the end comment, never call the component; set a flag on the render context in the shard endpoint's render, under which `Defer` renders like `Component` (`ui/shard.go`, `ui/shardserve.go`, `internal/render/context.go`); verify with unit tests for each scenario of "Deferred placement", "The fallback belongs to the enclosing scope" and "Defer inside a render again"

## 2. Browser runtime (owner: `browser/runtime.js`)

- [x] 2.1 Read the deferred word in `bindShard`, bind the fallback under the content owner and queue one request at once, through a `fetch` that does not empty the cache of fetched pages (`boot` passes the unwrapped `fetch` to `start` for loads); verify with `browser/runtime.defer.test.mjs` using a fake `fetch` and the marker forms of `browser/testdata/shards.json`: each scenario of "The first render sends nothing", "Deferred shards load when bound", "One request per deferred shard", "A deferred load that fails", "The deferred shard marker" and "Requests that empty the cache of fetched pages" (with `runtime.boot.test.mjs` for the cache), and the existing shard and boot suites pass

## 3. Example, end-to-end, documentation

- [x] 3.1 Add a page with a slow deferred shard and a failing one to `examples/hello` (a handler-controlled delay; a shard whose component panics) and extend `examples/hello/e2e.js` and `e2e_test.go`: fallback first, content after; reached by navigation in place it loads; the failing one keeps its fallback; with JavaScript disabled the fallback shows; verify `scripts/e2e.sh` passes
- [x] 3.2 Document `Defer` in `docs/shards.md` (placement, fallback scope, load, failures, no JavaScript, in a render again, crawlers), `docs/reference.md` and `docs/navigation.md` (the cache rule); verify the text against the specs scenario by scenario

## 4. Integration

- [x] 4.1 Walk every scenario of the three delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-shard-defer --strict` passes
