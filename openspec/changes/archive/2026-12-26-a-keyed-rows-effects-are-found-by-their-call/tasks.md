## 1. An effect has a call path

- [x] 1.1 A block and a component with an `Effect` name their scopes and say so, one with neither names none (`internal/templgen/blockeffectscopes_test.go` `TestEffectScopes`)
- [x] 1.2 An `Effect` of another package's component makes its caller name scopes; loops scoped for it alone key a row only by the element it starts with (`TestForeignEffectScopes`)
- [x] 1.3 Rows named by index say so only where an `Effect` may run (`TestIndexRowsMarked`, `internal/templgen/rowindex_test.go` `TestRowStateByIndex`)
- [x] 1.4 An `Effect` of a component given to `ui.NotFound` has scopes of its own (`TestNotFoundEffectScopes`); a page's view says no scopes (`TestPageViewSources`)
- [x] 1.5 A render records the path: two branches differ, one call site keeps it, rows and flat rows hold it, index rows are marked, `State` slots unchanged, empty outside scopes, unknown in a page's view and older code, not in the marker's text (`browser/test/runtime.effectPath.test.mjs`)
- [x] 1.6 A scope for an `Effect` alone changes no `State` slot, and component values a component is given have paths of their own (`internal/templgen/blockslots_test.go` `TestStateSlotsAsBeforeEffects`)
- [x] 1.7 A shard's block with `State` stays refused (`TestShardEffectScopes`); a plain helper of a stale package fails nothing (`internal/templgen/foreign_test.go` `TestForeignStaleHelper`)

## 2. A keyed row's effects are found by their call

Every Node test named is in `browser/test/runtime.rowEffectPath.test.mjs` and,
but for the last, runs for a row the server rendered and one the block
rendered.

- [x] 2.1 Texts and elements before an effect, changes of order and element change nothing (the cases `A1`, `A3`, `A8`, `two elements come before two calls`, `an Effect moves into another element`, `B nothing comes or goes`, `B calls in keyed elements change order`)
- [x] 2.2 Branches and calls of one component are kept apart (the cases `A4` to `A7`, "a branch gives way to one with the same markup and captures: its Effect stops, the other's starts anew", "a render of the whole block tells the calls by their scopes too")
- [x] 2.3 A stream holds back its own effect alone ("two calls of a component, one reading a stream: ...")
- [x] 2.4 Shared paths go by the kept comments, never another call's ("Effects that share their scopes and references are told apart by the kept comments", "an Effect that shares its scopes takes nothing from another call, whose comment it has now")
- [x] 2.5 Nothing is handed to a binding later than the next (the cases `B an Effect ...`, "an Effect that left goes on for none once the row's key repeats")
- [x] 2.6 Limits (the cases `C ...`; "C a server's row that no render was paired with: the kept comment tells, once")
- [x] 2.7 A block without paths behaves as before with two branches (`browser/test/runtime.rowEffectAwait.test.mjs`, "in one keyed row, of calls the scopes do not tell apart, one goes on for the one that replaces it")
- [x] 2.8 Rows named by index go by the kept comment ("keyed elements in a loop whose rows are named by their index: ...", "a branch in a row named by its index gives way to another: none goes on")
- [x] 2.9 Known and unknown effects in one row, one hand-over each ("an Effect with a path and one without never go on from one", "an Effect without a path leaves those beside it theirs")
- [x] 2.10 A flip outside rows stops the old effect and hands the change over once ("outside rows a branch gives way to one with the same markup and captures: it stops, and a change is handed over once")

## 3. Docs

- [x] 3.1 `docs/effects.md`: no test, read against the code
