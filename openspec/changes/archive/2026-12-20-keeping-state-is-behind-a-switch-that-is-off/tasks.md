# Tasks

## 1. The switch is off

- [x] 1.1 With `render.KeepState` off a page with a render key writes no member `k` and no `data-templstack-keepstate` mark, and its bytes with the switch on differ by those two alone (`internal/coherence/pages` `TestKeepStateOff`)
- [x] 1.2 Without the server's mark a render-key navigation keeps nothing: every `State` at its seed, no dialog, popover or focus given back, a shard asks nothing, under both drivers, also with member `k` in the table, and on a page its view rendered (`browser/test/navigate.keepState.off.test.mjs`: all three tests)
- [x] 1.3 In a browser the list page's counter and panel are at their seeds after a pager link, as a fresh load shows them (`browser/e2e/freshload` `TestFreshLoadKeepStateOff`)
- [x] 1.4 The requirements "Render keys" and "A navigation that changes a render key shows the page" say that the page's `State` starts again and that the `data-local` exception is the switch on (no test: the scenario of 1.3 and `TestFreshLoad`'s `data-local` comparison with the switch on)

## 2. With the switch on: the rules as built

- [x] 2.1 Keeping stops at the first position that differs: a note under a condition before a search gives nothing to it; before the first difference each keepable `State` is judged by its keys; a shorter and a longer list (scenarios "Each position is judged alone", "A list of another length"); development says once which `State` was the first to differ (`browser/test/navigate.keepState.entries.test.mjs`: all four tests)
- [x] 2.2 Two instances of one component after a condition shift together and nothing after the first difference is kept, under both drivers and in a view (`browser/test/navigate.keepState.prefix.test.mjs`)
- [x] 2.3 The `State` that moved start again from the first that differs, said once, and the same ones are kept again after (`browser/test/navigate.keepState.test.mjs`: `History: when the region's States moved every State from the first that differs starts again, said once in development`, `Navigation API: ...`; `browser/test/navigate.keepState.view.test.mjs`: `a view's region whose States moved starts every State from the first that differs again, said once in development`)
- [x] 2.4 What a component value renders is unknown: the `State` of the value chosen by code starts again and the counter before it is kept (`browser/test/navigate.keepState.places.test.mjs`: `History: a component value chosen by code declares its State at another site: that State starts again, the counter is kept, said once in development`, `Navigation API: ...`, `a view: ...`; `internal/templgen` `TestVaryingStructures`: `Valued`)
- [x] 2.5 A component call given data is wrapped in `VaryIn` and `VaryOut`; one given constants, a package-level function of them or a signal whole is not; the children of a call are judged where they are written (`internal/templgen` `TestVaryingCalls`; `TestVaryingStructures`: `Rows`, `Seeds`)
- [x] 2.6 A `State` after a `return` written in a statement of its template is unknown (`internal/templgen` `TestStateAfterReturn`)
- [x] 2.7 The keepable `State` of `KeepSites` are as written, the component value's unknown and the component given data's unknown (`internal/coherence/pages` `TestKeepSitesEntries`)
- [x] 2.8 In a clicked-through detail page keeping stops at a pinned panel, `Details` stays open between two unpinned documents and the editor given the document starts its draft again (`browser/e2e/freshload` `TestFreshLoad`: page `detail`)
- [x] 2.9 The scenarios of the earlier changes are prefixed "with the switch on" and name their tests as before (`browser/test/navigate.keepState*.test.mjs`; `browser/e2e/freshload` `TestFreshLoad`, which turns the switch on)

## 3. Docs

- [x] 3.1 `docs/urlstate.md` ("Render keys") says that a navigation that changes a render key starts the page's `State` again (no test: documentation)
