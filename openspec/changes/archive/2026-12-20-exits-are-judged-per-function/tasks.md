# Tasks

- [x] 1 Rule (9) is judged per function: a `return` in a component's children ends the children alone, a `goto`, a label, a `defer` or a `go` makes a template or a children block conditional as a whole, a `State` after a one-line `if … { return nil }` in the same block starts again (`internal/templgen` `TestStateAfterReturn`: `Boxed`, `Looped`, `Deferred`, `Spawned`, `SameBlock`)
- [x] 2 A `defer`'s renders run inside the wrapping; a goroutine started by `go` is covered only while its function runs (`internal/templgen` `TestStateAfterReturn`: `Deferred`, `Spawned`; no scenario for a goroutine that renders later: no test)
- [x] 3 A function that jumps wraps a `{ children... }` render too (`internal/templgen` `TestStateAfterReturn`: `Repeated`, to be added by `orch/keep5/build`; the integrator corrects the citation if the row's name differs)
