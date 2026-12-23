## 1. The limit in a real browser

- [x] 1.1 A held fetch keeps the page left, marked pending; past 30 s `/b` loads as a document after one fetch, cancelled, and one document request, with the one console warning; Back returns to the page left from the back-forward cache, under both drivers (`browser/e2e` `TestNavigationLimitLoadsDocumentInTheBrowser`: `api`, `history`)

## 2. Docs

- [x] 2.1 `docs/timelimits.md` (a navigation's real 30 s is checked in a browser): no test, read against the code
