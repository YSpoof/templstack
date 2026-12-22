# Tasks

## 1. A missing path in Chrome

- [x] 1.1 A link to a path that names nothing shows the error page in place under both navigation modes: one `GET` with `Accept: text/html` and `X-Templstack-Navigate: 1`, 404, `Vary` naming `Accept`, `private, no-cache`, the document and layout kept, `templstack:navigate` with status 404 (`browser/e2e` `TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`; driver `missingAcceptE2e.js`)
- [x] 1.2 The page's own `fetch` with `Accept: */*` gets the plain no-store 404 with `Vary: Accept`, one with `Accept: text/html` gets the error page, and the screen is unchanged (`TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`)
- [x] 1.3 Back returns to the home page in place (`TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`)
- [x] 1.4 A document load of the path shows the error page, a fresh document, with `Accept` naming `text/html` and `Sec-Fetch-Dest: document` (`TestMissingPageInPlaceByAccept`: `server/document`, `views/document`)
