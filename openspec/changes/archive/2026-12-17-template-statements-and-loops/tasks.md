# Tasks

- [x] 1 `transpile.Statements`: the accepted lists, `Out`, the captures, the calls of package functions (`TestStatements`, `TestStatementsCalls`, `TestStatementsNoPanic`)
- [x] 2 Initializers scoped to their node; the post statement of a three-clause loop in its header (`TestStatements` cases `IfInit`, `Switch`, `ThreeClause`; `TestStatementsRun` programs `IfInit`, `SwitchInit`, `SwitchTag`, `Handlers`)
- [x] 3 Loops: three-clause, `for cond`, `for range n`, `for i := range n`, a slice, the bound once, wrapping at 64 bits (`TestStatements` cases `ThreeClause`, `ForCond`, `RangeInt`, `RangeSlice`; `TestStatementsRun` programs `Sum`, `Overflow`, `CountDown`, `RangeBound`, `ConditionEachTime`, `RangeCopy`, `ThreeClauseChange`, `RangeHandlers`, `Handlers`, `DivLoop`, `BreakContinue`, `Floats`, `Names`)
- [x] 4 `transpile.Range`, the operand of a range node (`TestRange`)
- [x] 5 Refusals of two values, several values, a call for its effect (`TestStatementsRejected` cases `TwoValues`, `MapIndex`, `TwoValuesVar`, `Parallel`, `Effect`, `SetState`)
- [x] 6 Refusals of writes: field, element, package variable, parameter, outside the template, state (`TestStatementsRejected` cases `Field`, `FieldIncrement`, `Element`, `PackageVar`, `Parameter`, `Captured`, `ReplaceState`)
- [x] 7 Refusals of `return`, labels, `defer`, `go`, a break of the template's own loop, a function literal among statements; `BreakInside` accepted (`TestStatementsRejected` cases `Return`, `Label`, `Defer`, `Go`, `BreakOutside`, `FuncLit`; `TestStatements` case `BreakInside`)
- [x] 8 Refusals of ranges over a map, string, channel, function iterator, sized integer; `range n` accepted in function literals (`TestStatementsRejected` cases `RangeMap`, `RangeString`, `RangeChannel`, `RangeFunc`, `HeaderMap`, `HeaderAssign`; `TestRejected` cases of `testdata/rejected` `composite.go` and `rejected.go` with `id64`)
- [x] 9 Go and JavaScript results are equal for the run table (`TestStatementsRun`, in the split and whole forms)
