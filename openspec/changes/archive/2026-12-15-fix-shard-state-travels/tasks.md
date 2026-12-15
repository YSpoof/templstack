# Tasks

## 1. Server: uncaptured shard state in the table

- [x] 1.1 Tests first (failing): `internal/render` table tests for a held shard-scope signal written at the table's end with its last value, none for page scope or while paused, no duplicate of a captured one; `rx` test of `State` in a shard scope; `ui/uitest` fixture shard whose `State` only Go reads and advances, kept across two `Refresh`es, nested instance included; limits and their texts unchanged (`scripts/test.sh`)
- [x] 1.2 `render.Context.HoldState` and the write at `SignalTable`; `rx.State` calls it; tests of 1.1 pass
- [x] 1.3 Update goldens of shard answers that gain an entry, through the update commands; a page without shards unchanged; list them

## 2. Browser: hold the entries no marker refers to

- [x] 2.1 Tests first (failing): node tests for an unreferenced shard entry held and sent, another scope's or a page-scope entry not created, server value taken for a held signal, the table validator accepting it, the table released after the pass
- [x] 2.2 `holdScoped` in `browser/wire.js`, called in `browser/runtime.js` before each `releaseTable`; adjust the kept-element test to a page-scope entry; tests pass
- [x] 2.3 Chrome end-to-end case beside the shard tests: uncaptured counter advanced by the render, shown through Go, kept over three refreshes (`scripts/e2e.sh`)

## 3. Docs

- [x] 3.1 `docs/shards.md`, `docs/reactivity.md`, `docs/security.md`, `docs/testing.md`, comments of `ui/uitest/shard.go` and the fixture; `wc -l` of every touched file under 800
- [x] 3.2 `openspec validate --all --strict`, `scripts/test.sh -count=1`, `scripts/e2e.sh -count=1` pass

## 4. Audit fixes

- [x] 4.1 A shard `State` of a type that cannot travel fails the first render, captured or not (`internal/render/scope_test.go` `TestNextStateLimits` first, then `NextState`); full suites show no example, fixture or golden holds one
- [x] 4.2 The digest and the browser's "same as shown" leave out held entries (`ui/sharddigest_test.go` `TestDigestLeavesOutHeldState`, `browser/test/runtime.transition.test.mjs`, `internal/render/table_test.go` first, then `Context.ShownTable`, `answerShard`, `shownContent`)
- [x] 4.3 Docs and simplifications of the audit (`docs/shards.md`, `docs/security.md`, design, specs; `payload.go` reverted, `holdScoped` condition, duplicate tests dropped); `scripts/test.sh -count=1`, `scripts/e2e.sh -count=1`, `openspec validate --all --strict` pass
