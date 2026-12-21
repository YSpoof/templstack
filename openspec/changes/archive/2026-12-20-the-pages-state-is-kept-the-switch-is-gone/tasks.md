# Tasks

## 1. The switch is gone

- [x] 1.1 A navigation that changes a render key keeps the page's `State` in every application, under both drivers and in a view, with nothing turned on: a counter, a flag and a draft seeded from a key, a peeked key, a write then a link, and the view's render (`browser/test/navigate.keepState.test.mjs`; `browser/test/navigate.keepState.view.test.mjs`)
- [x] 1.2 The server writes member `k` for a render with a render key and none without one (`rx/ref` `TestSeedKeysMember`), and the browser reads it whole (`internal/render` `TestKeepMemberRead`; `browser/test/navigate.keepState.table.test.mjs`)
- [x] 1.3 Every scenario of the requirement loses "with the switch on" and names the test it named; the scenario "Nothing is kept with the switch off" is removed with its tests (`TestKeepStateOff`, `TestKeepStateOffHoldsNothing`, `browser/test/navigate.keepState.off.test.mjs`, `TestFreshLoadKeepStateOff` are gone from the tree: no test)
- [x] 1.4 A fresh load of each step compares the elements marked `data-local`, which show the page's kept `State`, with a load of the address (`browser/e2e/freshload` `TestFreshLoad`: `list`, `wizard`, `mixed`)

## 2. The generator's last rules

- [x] 2.1 What holds `ctx` renders: a call of a function value, of a method of a variable that may hold `ctx`, a call given a component or such a variable, and a template given whole a signal seeded with such a value, are wrapped; a method of a value that cannot hold a context, a function literal called where it is written, a call of `rx` and a handler's literal of an `on` call are not (`internal/templgen` `TestVaryingCalls`: `Carded`, the `literal` button; `internal/coherence/pages` `TestKeepServerEntries`: `card`)
- [x] 2.2 A stale package is no template: its call is wrapped alone, not when its package is written in the same run (`internal/templgen` `TestVaryingStaleCallee`, `testdata/keepstale`)
- [x] 2.3 A `State` and a render after a `return` written in a statement are unknown and wrapped, without the children taking the wrapping back (`internal/templgen` `TestStateAfterReturn`: `Early`, `SameBlock`; `Crumb`: `TestStateAfterReturn` and `internal/coherence/pages` `TestKeepServerEntries`)
- [x] 2.4 Exits are judged per function: a `return` in a component's children ends the children alone (`internal/templgen` `TestStateAfterReturn`: `Boxed`)
- [x] 2.5 A `goto`, a label, a `defer` or a `go` makes its function conditional as a whole, and the render says so from a `defer` or a `go` until the function returns (`internal/templgen` `TestStateAfterReturn`: `Looped`, `Deferred`, `Spawned`; `internal/coherence/pages` `TestKeepServerEntries`: `keepLoop`)

## 3. The other requirements

- [x] 3.1 "Render keys" and "A navigation that changes a render key shows the page" say that the page's `State` is kept by the rules of the first requirement and what starts again, and the scenario "A fresh load of each step" says that the `data-local` elements show the kept `State` (`browser/e2e/freshload` `TestFreshLoad`)

## 4. What the documentation promises

- [x] 4.1 The twelve rules, what is kept besides `State` (open dialogs and popovers and the focus with its selection by an `id` no other element has; not the scroll, the refs, an unbound field's text; no effect runs for a kept or a restarted value) and the carried dialogs and focus (`browser/test/navigate.keepState.carry.test.mjs`; `browser/test/navigate.keepState.test.mjs`)
- [x] 4.2 A seed that reads a key with `Get` or `Peek` is keyed; a local copy and a helper given `ctx` are not (`internal/templgen` `TestStateSeedKeys`: `draft`, `peeked`, `ahead`, `local`, `hint`)
- [x] 4.3 The default, its warning and the ways out, `docs/urlstate.md` "Starting again on purpose, and keeping on purpose", and `docs/reactivity.md` (no test: documentation; a component given no data keeps its constant-seeded `State`: `internal/coherence/pages` `TestKeepSitesEntries`)
