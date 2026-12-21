# Tasks

## 1. A link during a pending back or forward adds its entry

- [x] 1.1 The traversal's entry is current and the page left is on screen (`browser/test/navigate.apiPendingTraversal.test.mjs`: `the traversal is pending: the entry it reached is current, the page left is on screen`, and `without precommit: ...`)
- [x] 1.2 A link, or a GET form, to the address of the entry a pending back or forward reached adds an entry after it (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a link to the address of the entry a pending back reached adds an entry after it`, `forward: ...`, `back: a GET form to ...`, `forward: ...`, each also `without precommit: ...`)
- [x] 1.3 A link to another page, and a link to the address of the page on screen, add their entry after the entry reached (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a link to another page during a pending back adds its entry after the entry reached`, `back: a link to the address on screen during a pending back adds its entry after the entry reached`, each also `without precommit: ...`)
- [x] 1.4 The guard is asked once, by the back (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: the guard is asked once, by the back, when the link to the entry reached is taken over`, and `without precommit: ...`)
- [x] 1.5 `ui.Replace` and `data-templstack-replace` still replace (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: ui.Replace to the entry reached during a pending back replaces it`, `back: a link with data-templstack-replace to the entry reached during a pending back replaces it`, each also `without precommit: ...`)
- [x] 1.6 Once the traversal's page is shown a link to its address replaces (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: once the page of the entry reached is shown, a link to its address replaces it`, and `without precommit: ...`)
- [x] 1.7 The three columns agree, but for the committed push without precommit (`browser/test/navigate.apiPendingTraversal.test.mjs`: the rows `back to A, then a link to C still loading` (link and GET form), `a second back pending`, `the back done`, each for `history`, `api`, `apiNoPrecommit`)
- [x] 1.8 A push still loading, the same link or form again: one entry (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: a link to C still loading, then the same link again: [A, C]`, `...then a GET form to its address: [A, C]`, `api: ...`, `apiNoPrecommit: ...`)
- [x] 1.9 A change of URL state alone makes its entry the one on screen (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: a link that changes URL state alone, then the same link: ...`, `history: a back to an entry of URL state alone, then a link to its address: ...`, `api: ...`, `apiNoPrecommit: ...`)
- [x] 1.10 A push stopped before it committed, and a page that failed to bind (`browser/test/navigate.apiPendingTraversal.test.mjs`: `api: a push stopped in its precommit handler, then a link to the address on screen: [A]`, `api: after a back whose page failed to bind, a link to its address replaces the entry`)
- [x] 1.11 The History driver's own case stays (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the runtime's entry of another page during a pending back to it adds an entry`, `...the application's entry...`; `browser/test/navigate.install.test.mjs`: `a click to the shown page during a pending back pushes instead of replacing another entry`)
- [x] 1.12 The Chrome case is written, not run (`browser/e2e/pendingback_e2e_test.go` `TestLinkDuringPendingBackInTheBrowser`): no scenario cites it

## 2. Archive

- [x] 2.1 The change is archived and every spec validates (`openspec validate --all`)
