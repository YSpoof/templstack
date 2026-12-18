# Tasks

- [x] 1.1 Variadic functions and methods of the module run as in Go: no, one and many values, a slice with `...`, nil, passing on, indexes out of range, a method, a method expression, a function of structs (`internal/transpile` `TestVariadicsRun`, programs `testdata/run/variadics.go`)
- [x] 1.2 A variadic parameter that appends to itself, and one of a type that does not travel, are refused (`internal/transpile` `TestRejected`, `testdata/rejected/funcs.go`: `grown`, `pointers`)
- [x] 1.3 A variadic function literal and a variadic shared function are refused (`TestRejected`, `testdata/rejected/rejected.go`; `TestSharedRejected`, `testdata/rejected/shared.go`)
- [x] 2.1 `panic` of a string gives the same message in both, in order with the other effects of an expression (`internal/transpile` `TestPanicsRun`: `Panics`, `PanicFirst`; `browser/test/exprLinks.test.mjs`)
- [x] 2.2 `panic` of another type is refused (`TestRejected`, `testdata/rejected/funcs.go`: `withPanic`)
- [x] 3.1 `strings.ContainsAny` and `strings.TrimPrefix` give Go's result (`TestPanicsRun`: `Segments`, `AnyOf`, `Trimmed`; `browser/test/exprLinks.test.mjs`)
- [x] 4.1 The generated link functions translate and give the same URL or the same panic for string, int and rest parameters, beside a more specific route and at the root (`internal/transpile` `TestLinksRun`, programs `testdata/run/links.go`)
- [x] 4.2 The programs' copies of the link functions equal the route generator's goldens (`internal/transpile` `TestLinkCopiesCurrent`)
- [x] 4.3 A link with a parameter of a type of the application, generic, named or optional, is refused with what to write (`internal/transpile` `TestRejected`, `testdata/rejected/links_templstack.go`)
- [x] 4.4 An optional link parameter is refused (`cmd/templstack` `TestExamplesExplainAll`: `links.Docs`)
- [x] 5.1 The panics of the links show the value escaped (`internal/routes/handlertest` `TestLinkPanics`, `TestLinkOKs`)
- [x] 6.1 Documentation: `docs/functions.md`, `docs/expressions.md`, `docs/routing.md`
