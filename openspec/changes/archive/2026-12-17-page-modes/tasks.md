# Tasks

- [x] 1 The words of `//templstack:page` and their refusals, the layout's refusal (`internal/routes` `TestErrors` over `testdata/errors/modes`: `app.go`, `b.go`, `c.go`, `d.go`, `e.go`)
- [x] 2 `TreeSpec.Modes` and the `CheckModes` call in the handler (`internal/routes` `TestGolden` case `modes`)
- [x] 3 `csr=false`: no runtime, a navigation that is a document load, the error page keeps the runtime (`ui` `TestCSRFalseWritesNoRuntime`, `TestCSRFalseNavigationIsADocument`, `TestCSRFalseErrorPageKeepsTheRuntime`, `internal/routes/handlertest` `TestDocument`)
- [x] 4 `csr=false` has no view: mode of a route, `pages.js`, page data request (`ui` `TestRouteModeOfATree`, `TestCSRFalseIsNotInPagesViews`, `TestPageDataOfACSRFalseRoute`)
- [x] 5 `ssr=false` document load, HEAD, navigation, no view, guarded view (`ui` `TestSSRFalseDocumentLoad`, `TestSSRFalseNavigationIsADefaultPage`, `TestSSRFalseWithoutAViewRendersWhole`, `TestSSRFalsePreloadsWhatTheChainMayFetch`)
- [x] 6 A form's failed submission under either mode (`ui` `TestFormFailureOfAMarkedRoute`)
- [x] 7 `pages.js` `csr`, the served views, the unchanged tree (`ui` `TestPagesListsCSR`, `TestPagesWithoutCSRUnchanged`, `TestBrowserRenders`)
- [x] 8 The page data request and view navigation of a marked route (`ui` `TestPageDataOfAMarkedRoute`, `TestPageDataOfAMarkedRouteChecks`, `TestViewNavigationOfAMarkedRoute`)
- [x] 9 `CheckModes` and the registration panics (`ui` `TestCheckModes`)
- [x] 10 The boot in the browser: render, fallback, loop guard, fragment (`browser/test/bootView.test.mjs`; `browser/test/runtime.bootView.test.mjs`)
- [x] 11 Documentation: `docs/pageviews.md` "SSR and CSR"
