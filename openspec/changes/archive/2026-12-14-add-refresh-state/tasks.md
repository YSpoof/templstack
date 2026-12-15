# Tasks

## 1. Tests first

- [x] 1.1 Fixture page `/steps`: shard `stepper` with a step from the query parameter `step` and a signal no marker captures; shard `pair` with a note, placing `stepper`
- [x] 1.2 `TestRefreshSendsOwnState` (`ui/uitest/shard_test.go`): the signals sent match the page's table, nested scopes included, no uncaptured signal, the step kept across `Refresh`, chained from a `Refresh` answer, both clients
- [x] 1.3 `TestShardStartsSignals` (`internal/render/markerparse_test.go`): scopes, derived and page-scope entries left out, none without a table

## 2. Code

- [x] 2.1 `scopedSignals` in `internal/render/tableread.go`; `ShardStart.Signals` set by `ShardStarts`
- [x] 2.2 `Placement` keeps the signals; `Refresh` passes them to `link.EncodeShard`, which `encodeShard` writes as `signals`

## 3. Docs

- [x] 3.1 `docs/testing.md`: what `Refresh` sends, the uncaptured signal, no direct state value; the "Known gaps" line
