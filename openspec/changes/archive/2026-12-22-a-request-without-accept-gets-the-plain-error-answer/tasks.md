# Tasks

## 1. The rule

- [x] 1.1 `GET` and `HEAD` answer the error page for each `Accept` that names `text/html` or `application/xhtml+xml` with a quality above 0, for a path that names no page, a page or handler its guard refuses, a page that fails with 404, and the runtime's navigation in place (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)
- [x] 1.2 They answer the plain no-store 404 with `Vary: Accept` for a request without `Accept` and for each `Accept` that names no HTML, and the four answers of one request are alike (`TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)
- [x] 1.3 An empty `Accept` line read from the wire gets the plain 404 with the `Vary` of the request without the header (`TestErrorAnswerFollowsAccept`)
- [x] 1.4 A page that fails with 500 follows `Accept` too, and a page that renders answers whatever it says, with no `Vary: Accept` (`TestErrorAnswerFollowsAccept`)
- [x] 1.5 A code module its guard refuses and a code name no module has answer alike under every `Accept`, none included (`ui` `TestCodeModuleAnswersAlikeUnderAccept`)
- [x] 1.6 `Vary: Accept` is appended once to a `Vary` the chain set, and left alone where it already names `Accept` (`ui` `TestVaryAcceptAppended`, `TestVaryAcceptNamedOnce`)
- [x] 1.7 A view navigation gets the page in place without `Accept` and with `*/*`, alike for a path that names no page, a refused page and `NoPage` (`ui` `TestViewNavigationToNoPageAnswersAlike`)
- [x] 1.8 A render past its deadline answers 503 with `Vary: Accept` (`ui` `TestContextDoneVariesByAccept`)

## 2. Handlers

- [x] 2.1 A value of a handler that does not decode answers as a path that names nothing, under no `Accept`, `text/html` and `*/*` (`internal/routes/handlertest` `TestBadHandlerValueAnswersAsUnknown`)
- [x] 2.2 A segment exactly `%2F` answers 403 with admin's error page behind a refusing middleware, then 404 with it for `Accept: text/html`, and the plain 404 for `*/*` (`TestEscapedSlashSegmentNamesNothing`)
- [x] 2.3 Another method gets its 405 with no `Accept` as before (`TestMethodNotAllowedIsNotStored`, `TestListedMethodsShowThePattern`: unchanged)

## 3. The test client

- [x] 3.1 `Get` sends `Accept: text/html`, `Navigate` and `NavigateFrom` too, and each kind of request of `ui` builds the headers of its row (`ui/uitest` `TestRequestHeaders`, `TestHTTPSHeadersUnchanged`, `TestNavigateFromSendsAcceptHTML`; `ui` `TestRequestHeaders`)
- [x] 3.2 `Get` sends the `Accept` of the client's `Header` alone when the test set one, and `Do` adds none (`ui/uitest` `TestRequestHeaders`)
- [x] 3.3 What each helper's `Accept` gets from a missing path, and what `Navigate`, `NavigateFrom` and the page data requests send (`ui/uitest` `TestHelpersAccept`); a HEAD with an empty `Accept` line (`TestHeadEmptyAccept`)

## 4. View navigations

- [x] 4.1 A view navigation a guard refuses with `ui.ErrorPage(404)` equals one to a path that names nothing, in a tree with an error page and without (`ui` `TestViewNavigationRefusedAnswersAsUnknown`)
- [x] 4.2 A view navigation to a page that ends in `NoPage` or `Fail(404)` equals the unknown path's, but for the build header in a tree without an error page (`ui` `TestViewNavigationNoPageAnswers`)
- [x] 4.3 A read's chain that refuses with `ui.ErrorPage` answers as one that refuses with `http.NotFound`, the build header included (`ui` `TestReadRefusalCarriesTheBuild`)
