# Tasks

- [x] 1 A method call is a function of its receiver, in each call form, once per expression (`TestMethodSources`: `methodCall`, `methodExpr`, `methodField`, `methodIndex`, `methodChain`, `methodSignal`)
- [x] 2 Two types with a method of one name, and a method and a function of one name, are separate functions (`TestMethodSources`: `methodSameName`, `methodAndFunc`)
- [x] 3 A promoted method is called on its embedded field, captured as a field path (`TestMethodSources`: `methodPromoted`; `TestStatementsRun`: `MethodPromoted`)
- [x] 4 A method of a type of another package of the module (`TestCrossMethods`: `crossMethod`, `crossMethodExpr`, `crossMethodItem`)
- [x] 5 The receiver is a copy (`TestStatementsRun`: `MethodCopy`)
- [x] 6 Go and JavaScript agree for methods of a struct, a named int at the 64-bit edges, float, bool, string and slice types and methods calling methods (`TestStatementsRun`: `MethodStruct`, `MethodInt`, `MethodPanics`, `MethodScalars`, `MethodSlice`)
- [x] 7 Each refusal has its message (`TestRejected` over `testdata/rejected/methods.go`; `TestCrossRejected` for the pointer receiver of another package's method)
- [x] 8 Documentation: `docs/functions.md` "Methods"
