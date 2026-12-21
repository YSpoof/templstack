# Tasks

## 1. Links and forms to the address on screen

- [x] 1.1 A link with `href=""` is taken over, fetched, and replaces the entry, both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an empty href (the address on screen) replaces the entry`, `api: ...`)
- [x] 1.2 On an address with a fragment a link with `href=""` is left to the browser: not taken over, nothing fetched, one entry, both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: at an address with a fragment, a link with an empty href is the browser's`, `api: ...`)
- [x] 1.3 A link with `href="?"` adds an entry, nothing fetched, address `/a?`, both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an href of ? (an empty query, another text) adds an entry`, `api: ...`)
- [x] 1.4 A GET form whose action makes the address on screen replaces the entry, both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a GET form whose action makes the address on screen replaces the entry`, `api: ...`)
- [x] 1.5 `ui.Go` to the address on screen adds an entry, both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: ui.Go to the address on screen adds an entry`, `api: ...`)

## 2. The known difference

- [x] 2.1 While the application's own `pushState` entry is current, a link to exactly its address adds an entry under the History driver (3 entries) and replaces under the Navigation API (2 entries) (`browser/test/navigate.sameEntry.test.mjs`: `history: known difference: a link to the address of the application's own current entry gives 3 entries`, `api: known difference: ... gives 2 entries`)
