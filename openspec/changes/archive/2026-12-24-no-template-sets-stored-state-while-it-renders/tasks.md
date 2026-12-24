## 1. The generator

- [x] 1.1 A `Set` of each kind of stored state while rendering is refused, naming the key or that it is not known, also in a Go function, through setters, a struct's field and a shard, whatever its condition (`internal/templgen` `TestErrors` case `storedset`)
- [x] 1.2 Stored state given to a setter of another package, directly or passed on, is refused at the call (`cmd/templstack` `TestSetStoredStateAbroad`)
- [x] 1.3 Stored state in a Go function that returns no component is refused (`cmd/templstack` `TestSetInAGoFunction`)
- [x] 1.4 A `SetOptimistic` of any signal is refused where it is written; URL state and a shard's argument keep their errors (`TestErrors` cases `storedset`, `urlstateset`; `TestSetStoredStateAbroad`, case `an optimistic value`)
- [x] 1.5 Handlers, an `Effect`, literals no render calls, a `State` and a `Snapshot` are not refused (`TestErrors` case `storedset`: `Allowed`, `later`; `TestSetStoredStateAbroad`)

## 2. The warning

- [x] 2.1 Its text names stored state (`internal/templgen` `TestRenderSetWarnings`)
- [x] 2.2 Stored state given where nothing is judged keeps the warning (`cmd/templstack` `TestSetURLStateNotJudged`)
- [x] 2.3 A `State`, a `Snapshot` and a struct's field still count as checked (`cmd/templstack` `TestSetJudgedCalls`)

## 3. Docs

- [x] 3.1 `docs/storedstate.md` ("Writing") and `docs/expressions.md` ("Statements in templates"): no test, read against the code
