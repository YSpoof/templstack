## 1. The generator

- [x] 1.1 Callers of other packages that give a `State`, also passed on, are not reported, in any order of the packages (`cmd/templstack` `TestSetCallersGiveState`, `testdata/setcallers`)
- [x] 1.2 URL state given to a component or a Go function of another package is refused at the call, naming the `Set`, also two packages away and in any order (`TestSetCallersRefused`)
- [x] 1.3 A shard's argument given to such a component, and a `NewShard` of one, are refused (`TestSetCallersRefused`: `Results`, `shards.go`)
- [x] 1.4 What a function sets is found once across a chain of packages (`TestSetCallersReadOnce`)
- [x] 1.5 A component that is a method of a type of another package is followed (`TestSetMethodComponent`)
- [x] 1.6 A function that gives its parameter to a setter sets it, whatever it returns (`TestSetThroughAFunction`)
- [x] 1.7 A package of the module that the run was not given is followed and warns of nothing (`TestSetCallersPartialRun`)
- [x] 1.8 URL state given to a setter in a Go function that returns no component is refused at the call (`TestSetInAGoFunction`)
- [x] 1.9 A shard of an instance of a generic component is refused (`TestSetShardOfAnInstance`)

## 2. The warning

- [x] 2.1 A package generated alone and a component no other package calls still warn, also at a call that leads to a `Set` (`TestSetCallersUnknown`)
- [x] 2.2 A run with a failed package prints no such warning (`TestSetCallersFailedRun`)
- [x] 2.3 The warning's text says when it is not given (`internal/templgen` `TestRenderSetWarnings`)
- [x] 2.4 The warning is left out only where each call gives a signal that was followed (`TestSetJudgedCalls`)
- [x] 2.5 Across modules a call read before its callee's package keeps the warning, in the order the run reads them (`TestSetCallersTwoModules`)
- [x] 2.6 URL state given where nothing is judged, a setter held as a value and a field of a struct given another value keep the warning (`TestSetURLStateNotJudged`, `TestSetHeldAsAValue`, `TestSetFieldOfAReassignedStruct`)
- [x] 2.7 Calls in a package the run was not given do not count (`TestSetCallersAsideDoNotCount`)
- [x] 2.8 An exported component that passes its parameter on keeps its own warning while a call of it is not checked (`TestSetExportedPasserKeepsItsWarning`)
- [x] 2.9 One `Set` reached through several exported components warns once (`TestSetThroughSeveralComponents`)

## 3. Docs

- [x] 3.1 `docs/expressions.md` ("Statements in templates", "Telling a later component while rendering") and `docs/reactivity.md`, and `docs/urlstate.md` (a render cannot set URL state: the stale bullet is gone): no test, read against the code
