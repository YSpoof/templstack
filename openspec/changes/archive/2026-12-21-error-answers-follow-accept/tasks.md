# Tasks

## 1. A handler's value that does not decode names nothing

- [x] 1.1 `%2E`, `a%2Fb`, `a%00`, `a/%2F` under a catch-all and an `int` that does not parse answer as a path that names nothing under the same directory, behind the middleware, for GET, HEAD, POST, a navigation in place and a page data request, under no `Accept`, `text/html` and `*/*`, with and without a refusing guard, where an error page serves and where none does; the values that decode reach the handlers (`internal/routes/handlertest` `TestBadHandlerValueAnswersAsUnknown`)
- [x] 1.2 A segment exactly `%2F` under a catch-all names nothing (`internal/routes/handlertest` `TestEscapedSlashSegmentNamesNothing`)
- [x] 1.3 The generated handler answers with `RouteNotFound(templstackNotFound)` (`internal/routes` `TestGolden`, `golden/realhandler`)

## 2. The error answer follows Accept

- [x] 2.1 `acceptsHTML` reads absent, HTML, quality, case, the comma split, the empty header and a long header as the rows of the table say (`ui` `TestAcceptsHTML`)
- [x] 2.2 A path that names no page, a page and a handler its guard refuses, a page that fails with 404 and one with 500, for GET, HEAD and the runtime's navigation in place, under each row: the page or the plain no-store answer, `Vary: Accept`, alike (`ui` `TestErrorAnswerFollowsAccept`); a page that renders carries no `Vary: Accept` (same test)
- [x] 2.3 A code module its guard refuses and an unknown code name answer alike under each `Accept` (`ui` `TestCodeModuleAnswersAlikeUnderAccept`)
- [x] 2.4 `Vary: Accept` is appended after the chain's `Vary`, once, also with no error page (`ui` `TestVaryAcceptAppended`, `TestVaryAcceptNamedOnce`)
- [x] 2.5 A view navigation to a path that names no page, a guarded page and `NoPage` gets the error page under no `Accept` and `*/*` (`ui` `TestViewNavigationToNoPageAnswersAlike`)
- [x] 2.6 A render past its deadline answers 503 with `Vary: Accept` (`ui` `TestContextDoneVariesByAccept`)
- [x] 2.7 The 405 of a route keeps `Allow` and is `no-store`; a listed handler shows its pattern whatever the value (`internal/routes/handlertest` `TestMethodNotAllowedIsNotStored`, `TestListedMethodsShowThePattern`)

## 3. A failure answered to a form post is plain

- [x] 3.1 A form post, a document's and the runtime's, to a path that names no page, a guarded page, a page ending in `NoPage` and one ending in `Fail(404)` answers the plain 404, alike (`ui` `TestFormPostToNoPageAnswersAsUnknown`)

## 4. The runtime and the test client ask for HTML

- [x] 4.1 The navigation in place, the refresh, the prefetch and the click, and the development check send `Accept: text/html` (`browser/test/navigate.api.test.mjs`, `navigate.refresh.test.mjs`, `prefetch.test.mjs`, `navigate.viewCheck.test.mjs`)
- [x] 4.2 `Navigate` sends `Accept: text/html`, `Get` sends none (`ui/uitest` `TestRequestHeaders`; `ui` `TestRequestHeaders`)

## 5. Not run

- [x] 5.1 No Chrome case covers an in-place navigation to a missing page showing the error page; no scenario cites one. The regeneration of the whole tree and the full suites happen at integration.

## 6. Archive

- [x] 6.1 The change is archived and every spec validates (`openspec validate --all`)
