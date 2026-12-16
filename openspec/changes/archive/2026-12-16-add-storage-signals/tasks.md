# Tasks

## 1. Server and generator

- [x] 1.1 Tests: key rule against `names.json` `storedKeys`, `storedBytes` in the limits tests, panics (type, size, key, disagreeing declarations), table entry `[ID, TYPE, INITIAL, [KIND, KEY]]`, not held and not restored in a shard scope, exported names
- [x] 1.2 `internal/render/storage.go` (`ValidStorageKey`, `StoredBytes`, `StorageSignature`, `DeclareStorage`) and the `storageKeys` map of `Context`
- [x] 1.3 `newState` in `rx/signal.go`, new `rx/storage.go`
- [x] 1.4 Generator tests and `internal/templgen/query.go`: constant key, storage key rule, allowed in shard components; collision names

## 2. Browser

- [x] 2.1 Tests: reading (legacy, malformed, over-length), writing (remove at initial, no echo, over-length, optimistic), aliasing, events, fallbacks, first-run writes, shards, the attribute, shared tables
- [x] 2.2 `browser/storageState.js`; routing in `wire.js`; `storedState` and `readsStored` in `reactive.js`; `readsKept`; `scopedSignals`; the attribute in `runtime.js`; `embed.go` and the imports table

## 3. Shard placement

- [x] 3.1 Tests and the check in `ui/shard.go` `placeShardAs`

## 4. Docs, example, browser tests

- [x] 4.1 `docs/storedstate.md`, links from `docs/urlstate.md`, `docs/shards.md`, `docs/reactivity.md`, the collision list of `docs/templates.md`; hot-file edits in `.templstack/hotfile-edits.md`
- [x] 4.2 `examples/stored` with its Go test and Chrome end-to-end test
- [x] 4.3 Whole repository tests, race tests, browser suite
