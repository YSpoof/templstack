## ADDED Requirements

### Requirement: A guarded page answers as a path that names no page
Under a directory whose middleware answers a visitor with
`ui.ErrorPage(w, r, 404)`, a page's address SHALL answer that visitor as an
address below the directory that names no page: the same status, body and
headers but `Date`, for every kind of request, well formed or not. Checks
that read no application code SHALL run before any middleware at both;
answers of the route handler come behind the middleware of such a path.

#### Scenario: Every kind of request, every flaw
- **WHEN** an anonymous visitor sends a document load, `HEAD`, a navigation in place, a page data request, a view navigation, a form post, an upload hook, or `POST`, `PUT`, `DELETE`, `PATCH`, `OPTIONS` without a marker, well formed or with a wrong body type, an empty or oversized body, a foreign `Origin`, `Sec-Fetch-Site: cross-site`, no `X-Templstack-Request` or another build, to `/admin/posts/new` and to `/admin/nothing`, to `/admin/posts/123` and to `/admin/posts/123/x`, to the other form or another spelling of each
- **THEN** both answers are the same, with `ui.ServerNavigation` on and off, in a tree with and without the final slash (`ui/uitest` `TestGuardedPageAnswersAsNoPage`)

#### Scenario: A visitor the guard admits
- **WHEN** a signed-in visitor asks the same addresses
- **THEN** the page answers 200, another method 405 with `Allow`, the other form 308 (as written to a submission of the runtime), another spelling 307, a form post with a wrong body type 415, and a well-formed form post to a path that names no page the error page with 404 (`ui/uitest` `TestGuardedPageForAVisitor`)

## RENAMED Requirements

- FROM: `### Requirement: One redirect for spelling and form`
- TO: `### Requirement: The spelling's redirect before the form's`

## MODIFIED Requirements

### Requirement: The other form of a page address
The handler SHALL answer the other form of a page's address, for every
method, with a 308 redirect to the tree's form, keeping the query: in a
default tree a path ending in `/` (not the root) whose form without the slash
is a page; in a slash tree a path without the final `/` that is a page that
is not file-like. The root `/` and unknown paths SHALL NOT be redirected.
The redirect SHALL come behind the middleware of a path that names no page.

#### Scenario: Slash tree, page without the slash
- **WHEN** a slash tree has the page `/about` and `GET /about?x=1` is requested
- **THEN** the response is a 308 redirect to `/about/?x=1`

#### Scenario: Every method
- **WHEN** `HEAD /about`, `POST /about?_form=signup` or `PUT /about` is sent to a slash tree
- **THEN** each answer is a 308 redirect to `/about/` with the query kept

#### Scenario: Unknown path
- **WHEN** `GET /nothing/` or `GET /nothing` is requested in either form of tree
- **THEN** the error page answers 404 without a redirect

#### Scenario: Root
- **WHEN** `GET /` is requested of a slash tree
- **THEN** the root page renders without a redirect

#### Scenario: Under a guard
- **WHEN** the guard of `admin` answers a visitor with `ui.ErrorPage(w, r, 404)` and that visitor asks `/admin` of a slash tree whose page is `/admin/`
- **THEN** the answer is the one of `/admin/nothing`, not the 308; a visitor the guard admits gets the 308 (`ui/uitest` `TestErrorPageSlashRedirectBehindTheGuard`)

### Requirement: The spelling's redirect before the form's
The handler SHALL redirect another spelling of any path to its canonical
spelling with 307 before any middleware, whatever the path names, and apply
the form step to the canonical spelling only: a path in another spelling and
the other form takes a 307, then a 308. A path holding an encoded slash or an
encoded dot segment SHALL never be redirected by the form step. A `GET` or
`HEAD` of the runtime's navigation in place SHALL get the framework's
redirect answer to the same address.

#### Scenario: Wrong spelling and wrong form
- **WHEN** `GET /%61bout` is sent to a slash tree with the page `/about`
- **THEN** the response is a 307 redirect to `/about`, whose answer is the 308 to `/about/` (`internal/routes/handlertest` `TestSlashForm`)

#### Scenario: Navigation in place
- **WHEN** the runtime fetches `/about` for navigation in place from a slash tree
- **THEN** the answer is 204 with `X-Templstack-Redirect: /about/`

#### Scenario: Encoded slash
- **WHEN** `GET /tags/a%2Fb` is sent to a slash tree whose page `/tags/{tag}` takes a typed value
- **THEN** the page renders without a redirect

### Requirement: A middleware answers with the error page
A directory's middleware SHALL be able to answer with `ui.ErrorPage(w, r,
status)`, a status from 400 to 599, instead of handing the request on: the
answer of a page of its directory failing with the status, the error page of
that directory or the nearest above it inside the layouts above it, never a
layout or error page of a directory whose middleware has not run. The status
SHALL be neither logged nor told to the error hook. The call SHALL be the
middleware's whole answer, made once before anything is written: a second
call for the same request SHALL write nothing and SHALL log one warning at
WARN (`ui.ErrorPage: called again for a request it already answered`, with
the request's path), so the first one's status and page stay, and what the
middleware wrote before SHALL stay, the error page following it under the
status already written.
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
- **THEN** the answer is the one to a view navigation to the page `/admin/`: 404 with the guard's error page in place, not viewed (`ui/uitest` `TestErrorPageViewNavigationToNoPageInASlashTree`)

#### Scenario: The slash redirect behind the guard
- **WHEN** admin's guard answers with `ui.ErrorPage` and the address `/admin` is asked without the slash
- **THEN** the answer is the guard's, the one of `/admin/nothing`, on a document load and a navigation in place (`ui/uitest` `TestErrorPageSlashRedirectBehindTheGuard`)

#### Scenario: The slash redirect comes first
- **WHEN** admin's guard hands the request on and the address `/admin` is asked without the slash
- **THEN** the answer is the redirect to `/admin/` (308 for a document load; 204 with the redirect to `/admin/` for a navigation in place), before any page renders (`ui/uitest` `TestErrorPageSlashRedirectBehindTheGuard`)

#### Scenario: A request built by hand
- **WHEN** `ui.ErrorPage` is called with a request the framework does not serve, as `httptest.NewRequest` builds it
- **THEN** the answer is the plain status, as `http.Error` writes it, with `Cache-Control: no-store`, and nothing panics (`ui` `TestErrorPageBehindNoChain`)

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
- **THEN** the status is 404 with the error page of its directory, shown once and not doubled, on a document load, a navigation in place and a view navigation, nothing panics, and one warning at WARN `ui.ErrorPage: called again for a request it already answered` is logged for each request (`ui` `TestErrorPageCalledTwice`)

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

#### Scenario: Two middleware of one chain
- **WHEN** the inner middleware of a chain answers with `ui.ErrorPage(w, r, 404)` and the outer one calls `ui.ErrorPage(w, r, 503)` after `next` returned
- **THEN** on a document load, a navigation in place and a view navigation the answer is 404 with the inner one's page shown once and no `503`, one `<html`, and one warning at WARN for the request, again for a second request of each kind, and for 24 requests at once, each answered and warned of alone (`ui` `TestErrorPageCalledByTwoMiddleware`)
