# Tasks

## 1. The server's short answer

- [x] 1.1 A navigation to a `csr=false` page naming a head digest is answered 204 with no body, no cookie, the build and `no-store`, the page having run once, as a `GET` and as a `HEAD`; the document load that follows shows the flash and deletes its cookie (`ui` `TestFlashSurvivesNavigationToCSRFalse`)
- [x] 1.2 The same for a page of another head, without the render's cookie `seen` and without the flash's deletion; the same head, and no head named, are answered with the page as before (`ui` `TestFlashSurvivesNavigationToAnotherHead`)
- [x] 1.3 A prefetch is answered with the page and consumes no flash (`ui` `TestFlashSurvivesNavigationToCSRFalse`, `TestFlashSurvivesNavigationToAnotherHead`)
- [x] 1.4 A view navigation's data request with a flash waiting and another head is answered with the short answer (`ui` `TestFlashSurvivesViewNavigationToAnotherHead`)
- [x] 1.5 An error page is answered as without the header (`ui` `TestCSRFalseErrorPageKeepsTheRuntime`); a `csr=false` page its guard refuses and a path that names no page answer alike, with and without the head named (`ui` `TestRefusedCSRFalseNavigationAnswersAsUnknown`)
- [x] 1.6 A navigation to a `csr=false` page naming the head on screen is the short answer, the page rendered once (`ui` `TestCSRFalseNavigationIsADocument`)
- [x] 1.7 A sign-out by a procedure to a `csr=false` login page shows the flash once, on the document load (`examples/gate` `TestSignOutFlashInPlace`)

## 2. The runtime

- [x] 2.1 The headers of a view navigation's data request and of a prefetch carry the head on screen (`browser/test/navigate.view.test.mjs`, `browser/test/prefetch.test.mjs`)
- [x] 2.2 A link's fetch names the head on screen, and a 204 with this build and no redirect loads the address as a document, under both drivers (`browser/test/navigate.documentAnswer.test.mjs`)
- [x] 2.3 A 204 without the build, or of another build, loads the address as a document after one request (`browser/test/navigate.documentAnswer.test.mjs`)
- [x] 2.4 A redirect's destination that loads as a document is loaded, not the address that redirected; a procedure's redirect to one loads it (`browser/test/navigate.documentAnswer.test.mjs`)
- [x] 2.5 A view navigation answered short loads the destination as a document, under both drivers; a view prefetch given it is dropped and the click sends its own request (`browser/test/navigate.viewDocument.test.mjs`)

## 3. Docs

- [x] 3.1 `docs/sessions.md`, `docs/navigation.md`, `docs/redirects.md`, `docs/pageviews.md` and the `X-Templstack-Head` row of `docs/reference.md` say the same: no test, read against the code
