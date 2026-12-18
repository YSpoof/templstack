## MODIFIED Requirements

### Requirement: A middleware answers with the error page
A directory's middleware SHALL be able to answer with `ui.ErrorPage(w, r,
status)`, a status from 400 to 599, instead of handing the request on: the
answer of a page of its directory failing with the status, the error page of
that directory or the nearest above it inside the layouts above it, never a
layout or error page of a directory whose middleware has not run. The status
SHALL be neither logged nor told to the error hook. The call SHALL be the
middleware's whole answer, made once before anything is written: a second
call SHALL leave the first one's status, and what the middleware wrote before
SHALL stay, the error page following it under the status already written.
Called by the stand-in of a test client past the guards (`test-helpers`),
which replaces the directory's chain, it SHALL answer with the error page of
the innermost directory with middleware at or above the page's directory, and
a real guard's call SHALL NOT be reached there.

#### Scenario: A guard above the page's directory refuses
- **WHEN** the root's middleware calls `ui.ErrorPage(w, r, 404)` for a page of `admin`, whose directory has its own middleware, layout and error page
- **THEN** the answer is 404 with the root's error page in the root's layout, without the admin layout or error page, on a document load, a navigation in place and a view navigation (`ui` `TestErrorPageFromMiddleware`, `internal/routes/handlertest` `TestErrorPageOfTheGuard`)

#### Scenario: The page's own guard refuses
- **WHEN** admin's middleware calls `ui.ErrorPage(w, r, 404)` for a page of `admin/reports`, which has a layout and an error page and no middleware
- **THEN** the answer is admin's error page inside the root's and admin's layouts, without that of reports, the same as a page of admin failing with 404

#### Scenario: A view navigation
- **WHEN** a view navigation's page chain answers with `ui.ErrorPage`
- **THEN** no read of the page runs, and the runtime shows the error page in place with no further request and keeps the route's view (`browser` `navigate.viewErrorPage.test.mjs`)

#### Scenario: A request that reads no page
- **WHEN** the middleware calls it for a page data request without navigation, a form submission or a request of an endpoint's chain
- **THEN** the answer is the plain status, as `http.Error` writes it (`ui` `TestErrorPageWhereNoPageIsRead`)

#### Scenario: A cookie the guard set
- **WHEN** the middleware sets a cookie, then calls `ui.ErrorPage`
- **THEN** the answer carries the cookie (`ui` `TestErrorPageFromMiddleware`)

#### Scenario: A handler generated before
- **WHEN** a chain carries no error pages
- **THEN** the answer is the plain status and the process logs once, at WARN, that the tree is to be generated again (`ui` `TestErrorPageOldChain`)

#### Scenario: A tree whose addresses end in a slash
- **WHEN** the root's guard, and admin's, answer with `ui.ErrorPage(w, r, 404)` in a tree whose addresses end in a slash, for `/`, `/admin/` and the path `/admin/nothing/` that names no page
- **THEN** the answer is 404 with the page marker and the error page of the guard's own directory inside the layouts at and above it (root's error page without the admin layout for the root's guard; admin's error page in both layouts, without root's error page, for admin's), on a document load, a navigation in place and a view navigation, and the page's view is not shown (`ui/uitest` `TestErrorPageInASlashTree`)

#### Scenario: A view navigation to no page in a slash tree
- **WHEN** either guard of that tree answers a view navigation to `/admin/nothing/`, which names no page and so has no view
- **THEN** the answer is the mux's plain 404 `Not Found`, not viewed (`ui/uitest` `TestErrorPageViewNavigationToNoPageInASlashTree`)

#### Scenario: The slash redirect comes first
- **WHEN** admin's guard answers with `ui.ErrorPage` and the address `/admin` is asked without the slash
- **THEN** the answer is the redirect to `/admin/` (308 for a document load; 204 with the redirect to `/admin/` for a navigation in place), as for an unguarded page, and no error page shows for it (`ui/uitest` `TestErrorPageSlashRedirectComesFirst`)

#### Scenario: A HEAD request
- **WHEN** admin's middleware answers a `HEAD` request of a page of its directory with `ui.ErrorPage(w, r, 404)`
- **THEN** the answer has the status, the headers and the body of the answer to the `GET`, whose page header is the current build's (`ui` `TestErrorPageHead`)

#### Scenario: A 503
- **WHEN** a middleware answers with `ui.ErrorPage(w, r, 503)` on a document load, a navigation in place and a view navigation
- **THEN** the answer is 503 with the error page, no `Retry-After`, and the page's `Cache-Control` (`private, no-cache`; `no-store` for a view navigation), and the error hook is told nothing (`ui` `TestErrorPage503Headers`)

#### Scenario: After an outer AnswerWithPage
- **WHEN** an outer middleware of the same chain called `ui.AnswerWithPage` and an inner one answers a view navigation with `ui.ErrorPage(w, r, 404)`
- **THEN** the answer is the one it is without the outer call, 404 with the error page of the inner middleware's directory, and no read runs (`ui` `TestErrorPageAfterAnswerWithPage`)

#### Scenario: Called twice
- **WHEN** a middleware calls `ui.ErrorPage` with 404 and then with 503
- **THEN** the status is 404 with the error page of its directory, on a document load, a navigation in place and a view navigation, and nothing panics (`ui` `TestErrorPageCalledTwice`)

#### Scenario: Called after the middleware wrote
- **WHEN** a middleware wrote the header with status 418, or wrote the body `early`, and then calls `ui.ErrorPage(w, r, 404)`
- **THEN** the answer is the error page under 418 in the first case, and `early` followed by the error page under 200 in the second, on each kind of page request, and nothing panics (`ui` `TestErrorPageAfterTheMiddlewareWrote`)

#### Scenario: A stand-in past the guards
- **WHEN** a test client's stand-in, written to answer every request with `ui.ErrorPage(w, r, 404)`, serves a document load and a navigation in place of `/`, `/admin`, `/admin/reports`, `/admin/stats`, and of a path that names no page
- **THEN** each is 404 with the error page of the innermost directory with middleware at or above the page's directory: the root's for `/` and the unknown path under it, admin's for `/admin`, `/admin/reports` and `/admin/nothing`, and that of the directory `tools` for `/admin/stats` (`ui/uitest` `TestPastGuardsStandInErrorPageOfItsDirectory`, `TestPastGuardsStandInErrorPage`)

#### Scenario: A stand-in behind an endpoint's chain
- **WHEN** the same stand-in answers a procedure call and a resource's endpoint
- **THEN** each is the plain `404` `Not Found` with `Content-Type: text/plain; charset=utf-8`, no HTML (`ui/uitest` `TestPastGuardsStandInErrorPage`)

#### Scenario: A real guard past the guards
- **WHEN** a real guard of the root, of admin or of the directory `tools` (`/admin/stats`) refuses with `ui.ErrorPage`, and the page is asked by a plain client and by a client past the guards
- **THEN** the plain client gets 404 with the guard's error page, and the client past the guards gets 200 with the page itself, the guard's call never reached (`ui/uitest` `TestPastGuardsSkipsTheGuardsErrorPage`)

### Requirement: A middleware names the request it serves
`ui.IsDataRequest(r)` SHALL be true for a page data request, a `POST` to a
page's URL with `X-Templstack-Data: 1`, and `ui.IsViewNavigation(r)` for such a
request that is a view navigation, with `X-Templstack-Navigate: 1` and the
frame digest of the page on screen, to a page whose view the browser renders.
Both SHALL be false for a document load, a `GET` navigation, a form submission
and a procedure call, and `IsViewNavigation` false for a page data request
that carries no frame digest. In the chain of a resource run for one of its
reads both SHALL be false: that request is the endpoint's. They read headers,
which any client can send, so they SHALL NOT decide access.

#### Scenario: Each kind of request
- **WHEN** a middleware of the page's chain and one of a resource's record what the two functions say for a document load, a `GET` navigation, a page data request, a view navigation and a page data request with `X-Templstack-Navigate` and no frame
- **THEN** the page's chain sees neither, neither, the first only, both, and the first only; the resource's chain sees neither in each (`ui` `TestIsDataRequestAndViewNavigation`)

#### Scenario: A form submission and a procedure call
- **WHEN** a form submission with `X-Templstack-Navigate: 1` and a procedure call are asked
- **THEN** neither is a data request or a view navigation (`ui` `TestIsDataRequestAndViewNavigation`)

#### Scenario: Wrapped around the handler, views by the server off
- **WHEN** a middleware wrapped around a tree's `Handler()` records what the two functions say before the framework routes the request, with `ui.ServerNavigation(false)` set, for a `GET` of a page, a `GET` navigation, a page data request, a view navigation, a form submission and a page data request from another site
- **THEN** it sees neither for the `GET`s and the form submission, `IsDataRequest` alone for each of the three POSTs with the data header, and `IsViewNavigation` never: the route's view is not known there (`ui/uitest` `TestPredicatesWrappedAroundTheHandler`)

#### Scenario: Wrapped around the handler, the default
- **WHEN** the same middleware records the same requests with the default setting
- **THEN** it sees neither for any request (`ui/uitest` `TestPredicatesWrappedAroundTheHandler`)

#### Scenario: A cross-site request carrying the headers
- **WHEN** a page data request with the data header comes from another site
- **THEN** the framework refuses it with 403 where it serves a page data request (`ui.ServerNavigation(false)`), and with 405 for the POST without a form where it does not (the default), whatever the predicate said to the wrapper (`ui/uitest` `TestPredicatesWrappedAroundTheHandler`)

#### Scenario: In the chains of a batch
- **WHEN** a stand-in of a test client records, for a page data request and a view navigation of a page and for a resource's endpoint, which chain ran and what the two functions say
- **THEN** a `GET` of the page and a `GET` navigation show the page's chain with neither; the page data request the page's chain with `IsDataRequest` alone and then the resource's chain with neither; the view navigation the page's chain with both and then the resource's chain with neither; the resource's endpoint the resource's chain with neither (`ui/uitest` `TestPredicatesInTheChainsOfABatch`)
