# Tasks

- [x] 1.1 `pages.js` names a slash tree's views and exports `slash`; the default and a narrow `int` keep the list alone: `ui` `TestViewPagesList`, `examples/slash` `TestViewsNamed`
- [x] 1.2 The view navigation and the page data request at the slash form answered, the other form redirected: `examples/slash` `TestViewNavigationAtTheSlashForm`, `ui` `TestViewNavigationOfATree`
- [x] 1.3 `ssr=false` in a slash tree: `ui` `TestSSRFalseInASlashTree`, `TestCheckModes`
- [x] 1.4 `-explain` for a slash tree's views: `cmd/templstack` `TestExamplesPageViews` (`testdata/examples_views.golden`), `TestExamplesExplainAll` (`testdata/examples_explainall.golden`)
- [x] 2.1 A link with the final slash, one without it, back and forward, the fallbacks: `browser/test/navigate.viewSlash.test.mjs`
- [x] 2.2 A link's final slash dropped outside a slash tree: `browser/test/navigate.viewSlash.test.mjs` ("outside a slash tree ...")
- [x] 2.3 The same in Chrome, the pages looking alike after either navigation: `examples/slash` `TestSlashPagesInTheBrowser`, `TestDifferSlash` (build tag `e2e`)
- [x] 3.1 The shared table of slash paths, the address and the parameters read in Node and in Go: `browser/test/navigateView.slashPaths.test.mjs`, `examples/slash` `TestSlashPaths`
- [x] 4.1 `docs/pageviews.md`, `docs/reference.md`; `openspec validate views-in-slash-trees`
