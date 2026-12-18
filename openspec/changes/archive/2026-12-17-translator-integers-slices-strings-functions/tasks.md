# Tasks

- [x] 1.1 Conversions and arithmetic of every integer type at its width's edges, in Go and in Node: `internal/transpile` `TestIntsRun` (programs `Narrow`, `Widen`, `Arith8`, `ArithU8`, `Arith16`, `ArithU16`, `Arith32`, `ArithU32`, `Arith64`, `ArithU64`)
- [x] 1.2 Comparisons, `float64(i)`, assignment operators, a range over a sized integer, `uint64` constants, sized struct fields: `TestIntsRun` (`Compare`, `FloatOf`, `Update`, `RangeSized`, `SizedConstants`, `SizedFields`); the helpers alone: `browser/test/exprValues.test.mjs` ("intN and uintN wrap ...")
- [x] 1.3 `int(f)`, `uintptr` and `float32` refused: `TestRejected` (`testdata/rejected` `ints.go`, `rejected.go`)
- [x] 2.1 A sized integer never travels, with the rewrite: `TestRejected` (`ints.go`, `rejected.go`, `composite.go`); `TestStatementsRejected` (`testdata/stmts` cases `RangeInt64`, `RangeUint8`, `HeaderInt64`, `HeaderUint8`)
- [x] 2.2 The values of a form and the result of a resource must travel: `TestRejected` (`testdata/rejected/formvalues.go`)
- [x] 3.1 A refused struct or slice names its field: `TestRejected` (`values.go`, `composite.go`, `receivers.go`, `ints.go`)
- [x] 3.2 Struct literals of the module's types: `TestLiteralsRun` (`Literals`, `LiteralArgs`, `LiteralDecl`, `LiteralOrder`)
- [x] 4.1 The accepted forms of `append`, `make` and `nil`: `TestAppendsRun` (`Paginate`, `Grow`, `Made`, `MadeCap`, `TemplateAppend`); `exprValues.test.mjs` ("make gives zero values and Go's panics")
- [x] 4.2 Each refusal of `append`, `make`, slicing, `copy`, `clear`, `cap`, `nil`: `TestRejected` (`appends.go`, `composite.go`)
- [x] 4.3 Several values in one assignment, `min` and `max`: `TestAppendsRun` (`Swap`, `MinMax`, `MinText`); `TestRejected` (`rejected.go`); `exprValues.test.mjs` ("min and max follow Go ...")
- [x] 5.1 A range over a string's runes, `string(r)`: `internal/transpile` `TestStringsRun` (`Runes`, `FromRune`, `RuneType`); `exprValues.test.mjs` ("runes gives byte offsets ...")
- [x] 5.2 A template's own range over a string refused; indexing and slicing a string refused: `TestStatementsRejected` (`RangeString`); `TestRejected` (`rejected.go`)
- [x] 6.1 Function values run as in Go, and as the generator gives them: `TestFuncValuesRun` (`FuncValues`, `FuncValuePanics`), `TestFuncValue`
- [x] 6.2 A template's function parameter under `BrowserLocals` and without: `TestFuncParamCall`
- [x] 6.3 Each refusal of a function value: `TestFuncValuesRejected` (`testdata/funcvalues`); no panic on any expression: `TestFuncValueNoPanic`
- [x] 7.1 `docs/values.md`, `docs/expressions.md`, `docs/functions.md`; `openspec validate translator-integers-slices-strings-functions`
