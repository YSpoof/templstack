# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The questions of `design.md` are decided as recommended.

As built: the example (`examples/hello`) belongs to another unit, which gets
the change as snippets (4.1); `cx.Refresh` is documented in `docs/shards.md`
and `docs/reference.md` instead of `docs/server.md`; the end-to-end check is
`browser/shards_e2e_test.go` with `browser/shardsE2e.js`.
The example's todo list uses both forms: `addTask` calls `cx.Refresh(todoList)`
after a successful add, the checkbox handler calls `todoList.Refresh()` after
`toggleTask.Call`; `todoList` is assigned in `init`; `TestTodosAddRefreshesTheList`
checks the header and the browser test adds and toggles without a reload.

Build after `add-redirects`, `add-pending-state` (the shard capture `h`,
`render.ShardOf`, the decoder) and `add-shard-morph`; archive after
`add-shard-morph`, whose version of "Rendering again when a signal changes"
this change modifies again. Files shared with the other shard changes:
`browser/runtime.js` (`bindShard`, `start`), `browser/wire.js` (procedure
request, also edited by `add-redirects`), `ui/shard.go` (also edited by
`add-shard-defer`), `browser/testdata/protocol.json`, `docs/shards.md`,
`examples/hello`; `ui/cx.go` and `ui/call.go` with `add-redirects`,
`add-sessions` and `add-status-flow` (a call failed through `cx.Fail` carries
no refresh header); and with `add-pending-state` `ui/shard.go`, the `h` capture
decoder in `wire.js` and the translator's shard file.

Groups 1 and 2 run in parallel; 3 needs 1 (the payload) and 2 (the
translation); 4 needs 3.

## 1. Server (owner: `ui/shard.go`, `ui/cx.go`, `ui/call.go`)

- [x] 1.1 Add the sealed interface `ui.Shard` and `Refresh()` on `Shard0` to `Shard3` that panics naming `cx.Refresh` (`ui/shard.go`); verify with unit tests: the panic message, and that a shard captured only for `Refresh` writes its name as the payload through `add-pending-state`'s `render.ShardOf`
- [x] 1.2 Add `cx.Refresh(shards ...Shard)` and write `X-Templstack-Refresh` on a 200 answer only (names once each, in order of first naming, joined by `,`), never on a 500 or a redirect answer; add the header to `browser/testdata/protocol.json` (`ui/cx.go`, `ui/call.go`); verify with `httptest` tests for each scenario of "Procedures name stale shards" and `TestSharedProtocolNames`

## 2. Translator and generator (owner: `internal/transpile`, `internal/templgen` test data)

- [x] 2.1 On top of `add-pending-state`'s shard capture, translate `x.Refresh()` to `x.refresh()` in any function literal of a handler or effect function, reject it elsewhere with "refreshing a shard outside a handler", and count it as a call with effects in the order rules (the translator's shard file from `add-pending-state`, the call dispatch that reaches `procCall`); verify with pinned sources and rejected entries in `internal/transpile/testdata` (handler, effect function, nested literal, reactive text, derived value) and a coherence test in `internal/coherence` that the runtime object's `refresh` is called once
- [x] 2.2 Add generator golden cases for a template handler that calls `Refresh` on a shard of its package and of another package (`internal/templgen/testdata/golden/shards`); verify `templstack generate` output matches and the shard component recognition still finds a shard assigned in `init`

## 3. Browser runtime (owner: `browser/runtime.js`, `browser/wire.js`)

- [x] 3.1 Add the page registry `ctx.shards` (name to the set of live `queue` functions; join on bind, leave on owner disposal; fresh per `start`), `refresh()` on the object the `h` capture decoder gives, and the reading of `X-Templstack-Refresh` on a 200 procedure answer after the result decoded, ignoring unknown names (`browser/runtime.js`, `browser/wire.js`); verify with `browser/runtime.refresh.test.mjs` using a fake `fetch`: each scenario of "Rendering again on request", "Stale shards named by a procedure", "Live shard instances per page" and "Refresh on a shard capture"; and the existing shard, procedure and pending suites pass

## 4. Example, end-to-end, documentation

- [x] 4.1 Change the example's todo list to drop `version`: `todoList` assigned in `init`, `addTask` calling `cx.Refresh(todoList)`, the checkbox handler calling `todoList.Refresh()` after `toggleTask.Call` (`examples/hello/todos.templ`, the procedures' Go file); verify `examples/hello` tests and `scripts/e2e.sh` (add an item, toggle it, both shown without a reload)
- [x] 4.2 Document `Refresh`, `cx.Refresh`, the header and the `init` form for initialization cycles with the compiler's message (`docs/shards.md` "When it renders again", `docs/server.md`, `docs/reference.md`); verify the text against the specs scenario by scenario

## 5. Integration

- [x] 5.1 Walk every scenario of the five delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-shard-refresh --strict` passes
