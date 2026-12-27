## 1. A navigation the runtime cancels is not counted

Node cases are in `browser/test` `stoppedEventsMore.test.mjs` unless named.

- [x] 1.1 A link refused during a pending back loads the page the address shows, with and without precommit handlers (`api: a pending back that a link the leave guard refused aborted loads the page the address shows`, `api: without precommit: ...`)
- [x] 1.2 So do a replacing link the runtime starts again and a forward that loads a document (`api: a pending back that a replacing link whose click was stopped the leave guard refused aborted ...`, `... that a forward that loads a document the leave guard refused aborted ...`, `api: without precommit: ...`)
- [x] 1.3 A pending redirect aborted for a refused link is left where its address did not move and loaded where it did (`api: a pending redirect that a link the leave guard refused aborted leaves the page and its address`, `api: without precommit: ... loads the page the address shows`)
- [x] 1.4 The navigation the runtime starts in place of the browser's counts (`api: a link started again during a pending back takes its place; stopped, the page the address shows loads`)
- [x] 1.5 A navigation left to the browser counts (`browser/test/navigate.api.test.mjs`: `a back or forward a newer navigation supersedes while its page is fetched loads nothing`)

## 2. A navigation that ends during a pending back or forward

- [x] 2.1 With precommit handlers a link stopped, redirected to a refused destination or refused by a layout's guard loads the page of the back it aborted, and alone loads nothing (`api: a pending back aborted by a link that ... before it commits loads the page the address shows`, `api: a link alone that ... before it commits loads nothing`, three rows each)
- [x] 2.2 Limit without precommit handlers, a replacing link (`api: without precommit: limit: a pending back aborted by a replacing link that ... is not loaded: the address is its, the page the one left`, two rows)
- [x] 2.3 The History driver, its limits (`browser/test/navigate.regionBounds.test.mjs`: `history: a link followed during a pending back that ...`, three rows)

## 3. Docs

- [x] 3.1 `docs/runtimeevents.md`, the late cancel of a page's `navigate` listener: no test, read against the code
- [x] 3.2 `docs/leaving.md`, what Cancel leaves of a back or forward still loading: the cases of 1 and 2
