## 1. No package testing

- [x] 1.1 None of `ui`, `ui/gen`, `rx`, `rx/ref`, `rx/debug`, `on` and `format` depends on `testing` or a package below it (`ui` `TestProductionLinksNoTesting`)
- [x] 1.2 A test binary is told by `go test`'s flags: `inTest()` is true in a test, and a misuse of `Invalidate` panics in a test binary (`ui` `TestProductionLinksNoTesting`, `TestLiveMisuseDevelopment`)
- [x] 1.3 The tests play a production build with `asProduction`, which replaces `inTest` (`ui` `TestLiveMisuseProduction`)

## 2. Docs

- [x] 2.1 `docs/testingfeatures.md` (the two paragraphs after `CapTimeLimitsForProcess`: package `uitest` imports `testing`, the console line of a capped call): no test, read against the code
