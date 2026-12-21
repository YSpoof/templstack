# Tasks

## 1. A prefetch sends what its click would send

- [x] 1.1 Every trigger (pointer, focus, touch, viewport, press) of a link to a page of a view sends one marked data request, no `GET`, and the click takes it and the browser renders (`browser/test/prefetch.view.test.mjs`: the five `... on a link to a page of a view: one page data request ahead, no GET; the click takes it, rendered in the browser`)
- [x] 1.2 A press, a pen's press on an unrested `hover` link and a press on an unseen `visible` link send the data request; a `hover` or `visible` link is fetched once (`browser/test/navigate.press.test.mjs`, `browser/test/navigate.pressMore.test.mjs`, `browser/test/navigate.viewFallback.test.mjs`)
- [x] 1.3 A view whose module is not loaded is imported, then the request is sent (`browser/test/prefetch.view.test.mjs`: `a hover before the view's module loaded ...`; `browser/test/navigate.viewLoad.test.mjs`)
- [x] 1.4 A link to a page without a view is fetched by its `GET` as before (`browser/test/prefetch.view.test.mjs`: `a hover on a link to a page without a view fetches its page, as before; the click takes it`)
- [x] 1.5 An answer asked for another frame or visitor than the page on screen's is dropped and asked again, the route not marked failed (`browser/test/prefetch.view.test.mjs`: `an answer asked for another frame than the one on screen is dropped ...`, `an answer asked for another visitor ...`)
- [x] 1.6 A `204` decline is dropped and the click asks again (`browser/test/prefetch.view.test.mjs`: `a prefetch the server declines (204, a flash waits) is dropped ...`)
- [x] 1.7 One use, 30 seconds, emptied by a procedure call, emptied when the tab is shown again (`browser/test/prefetch.view.test.mjs`: `an answer is used once ...`, `an answer older than 30 seconds ...`, `a procedure call after the prefetch drops its answer ...`, `the tab shown again drops the answer ...`)
- [x] 1.8 The data request is asked for the address the server answers without a redirect, in a slash tree or not, a `204` redirect is followed (`browser/test/navigate.viewSlashPrefetch.test.mjs`: the press, hover, no-slash, outside-slash-tree and redirect tests)
- [x] 1.9 A press or a click before the view navigation exists sends the page's `GET` and loads the module; a module that fails to load is imported once (`browser/test/navigate.viewLoad.test.mjs`)
- [x] 1.10 In Chrome a pointer resting on a link marked `hover` sends one `POST` marked as a prefetch and no `GET`, the click sends nothing more, and the browser renders (`browser/e2e/freshload` `TestPrefetchSendsTheViewsRequest`)

## 2. What a middleware and the server see

- [x] 2.1 `ui.IsPrefetch` is true for a data request with the header, for the view navigation fetched ahead too, false for the click's, and for any other `POST` (`ui` `TestIsPrefetch`)
- [x] 2.2 A flash waiting declines the data request with a `204`, reading nothing, running no page, leaving the cookie; the click's request shows the flash; a prefetch without one gets the frame document (`ui` `TestFlashPrefetchDeclinedDataRequest`)
- [x] 2.3 The runtime's headers on a `GET`, the shapes of `Sec-Purpose` and the decline of a `GET` are unchanged (`ui` `TestIsPrefetchRuntimeHeaders`, `TestIsPrefetchHeaderShapes`, `TestDeclinePrefetchReadsTheRuntimeHeader`)

## 3. The check of a page's view

- [x] 3.1 A page left in place while its view's module loads is checked at the address it was shown at and reports nothing (`browser/test/blockPage.test.mjs`: `a page left while its view loads is checked at its own address`)
- [x] 3.2 The check's address is a name the navigation scan does not read as one (no test of its own: `browser/blockPage.js`, a rename; `browser/test/blockPage.test.mjs` runs it)

## 4. The differential test's harness

- [x] 4.1 The browser run waits for the target's own view module by name and fails when it does not load; settling counts a fetch's end as a change and, after the interaction, waits past the URL state write (no test of its own: `internal/differ/driver.go` and `run.go` are exercised by every tree's differential run, `examples/slash` `TestDifferSlash`, `examples/live` `TestDifferLive`)
- [x] 4.2 `TestDifferLive` runs its job's steps at once, so its interaction is not cut by the settling (`examples/live` `TestDifferLive`)

## 5. The kept State's generator rules (the switch is off)

- [x] 5.1 A call whose callee is no template the generator writes is wrapped whatever its arguments, its children not taking the wrapping back (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows; `internal/coherence/pages` `TestKeepServerEntries`)
- [x] 5.2 Every `if`, `for`, `switch` and type switch of a template is a structure, with or without a header (`internal/templgen` `TestVaryingStructures`, `Headless`; `internal/coherence/pages` `TestKeepFormsEntries`)
- [x] 5.3 A `Derived` value is data; only a writable `rx` signal, a package-level handle and a parameter of either are given whole (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows `Viewer(doc)`, `Toggle(open)`, `Follow(id)`, `Renamer(rename)`)
- [x] 5.4 Only literals, constants and what is made of them are render-invariant; a package-level variable and a function's result are data (`internal/templgen` `TestVaryingCalls`, `Calls` and `GoCalls` rows)
- [x] 5.5 A `{{ }}` statement that renders a component or gives a component to a Go function is wrapped, one that only makes a component or declares a `State` is not (`internal/templgen` `TestVaryingStatements`)
- [x] 5.6 A statement, text or `templ.Raw` argument that gives `ctx` to a Go function is wrapped; `ui.NotFound` of a component value is wrapped on the server and in the view (`internal/templgen` `TestVaryingHelpers`; `TestVaryingStructures`, `Helper`)
- [x] 5.7 A `ui` function that takes components is wrapped only when a component it is given varies (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows `ui.Wrap(...)`)
- [x] 5.8 Every form of control flow holds only unknown `State`, in the server's list and the view's (`internal/coherence/pages` `TestKeepFormsEntries`, `TestPagesCoherence`)

## 6. Docs

- [x] 6.1 `docs/navigation.md` (Prefetch), `docs/pageviews.md` and `docs/middlewareruns.md` describe the prefetch of a view's data request and `ui.IsPrefetch` (no test: documentation)
