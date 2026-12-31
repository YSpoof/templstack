## ADDED Requirements

### Requirement: Every failure answer is no-store
Every answer with a status from 400 to 599 that the framework writes SHALL
carry exactly one `Cache-Control` line, `no-store`, whatever a middleware of
the chain or a handler around the framework's set, with a cookie or without,
and SHALL carry no cache field a CDN obeys in place of `Cache-Control`:
`Surrogate-Control`, `Edge-Control`, and `CDN-Cache-Control` and every other
name ending `-Cache-Control`, whatever the case of the name. These are the
framework's failures: the plain answer of a status; an error page; the page of
`ui.NotFound`; the 422 of field errors, the page and the JSON; a refused
request, body or destination; the 405 of a method an address does not take; the
503 of an ended context; what `net/http`'s `ServeContent` refuses of a file, a
runtime module, a `ui.Files` file or the service worker (a 412, a 416 or a
500), gzip-compressed or not; `ui.ErrorPage`, for a request the framework does not
serve too; and what is refused before any chain runs, by `ui.Hosts` and a
redirect rule of `ui.Rules` too. A failure whose request read the session or
that carries a flash SHALL be `no-store`, not `private, no-store`. A page's
`private, no-cache` default is for a success: a failure does not carry it.

The `Cache-Control` of a success (2xx), a redirect or other 3xx, a 304, and of
a failure a middleware or an application's handler answers itself in a request
the framework answered no failure, SHALL stay as set. A failure a middleware
writes in place of one the framework wrote for the same request, under any
status from 400 to 599, SHALL be `no-store` too; a success it writes in its
place keeps what was set. `Expires`, `Vary` and every other header SHALL stay
as set, and a header rule of `ui.Rules`, which can set no cache field, SHALL
add its headers to a failure as to any answer.

The rule SHALL hold as the header leaves the framework's writer of the request,
not only when the framework writes the failure: a middleware's own writer may
set a `Cache-Control` as the header leaves, or hold a header of its own and
copy it over the chain's after the framework wrote, as `http.TimeoutHandler`
does, and undoes nothing. A request the framework does not serve has no such
writer: its header is set as the failure is written. A writer a middleware
puts between may therefore still read the chain's headers on a failure.

Two limits. A wrapper outside the framework's handler that replaces a failure
of the framework with an answer of its own gets the header map the framework
already changed, and sets its cache headers itself. The bare 400 that
`net/http`'s `ServeMux`, in a generated handler, gives the request target `*`
is not the framework's answer: it keeps what was set.

#### Scenario: A failing page behind a public chain
- **WHEN** a chain sets `Cache-Control: public, max-age=60`, `CDN-Cache-Control` and `Expires`, with no cookie, `ui.SetCookie`, a kept `ui.SetCookie`, `http.SetCookie` or `ui.EndSession`, and the page answers 500, `ui.Fail(403)` or is not found, with and without an error page, or a guard calls `ui.ErrorPage(w, r, 403)`, under `Accept: text/html` and `application/json`
- **THEN** every answer carries `Cache-Control: no-store` alone, no `CDN-Cache-Control`, and `Expires` (`ui` `TestFailureNeverStored`)

#### Scenario: A status a function chose
- **WHEN** a procedure, a shard, a stream and a form's function behind such a chain call `cx.Fail(409)` or render `ui.Fail(409)`
- **THEN** each 409 is `no-store` without the CDN field (`ui` `TestEndpointFailureNeverStored`)

#### Scenario: A refused request of an endpoint
- **WHEN** a procedure, shard, resource or stream request behind a public chain fails with a panic, a refused body, a body too large, a refused destination, refused events, a status outside the range or a refused attach
- **THEN** each answer is `no-store`, with a cookie and without (`ui` `TestRefusedCallNeverStored`)

#### Scenario: A refused form
- **WHEN** a submission or an upload hook behind a public chain is answered 422 (the page and the JSON), 500, 414, 415, 400, 413 or 404
- **THEN** each answer is `no-store`, with a cookie and without (`ui` `TestRefusedFormNeverStored`)

#### Scenario: A refused GET and a lost request context
- **WHEN** a page behind a public chain redirects to a destination too long or refused, a middleware hands the request on twice, or one hands it on with a context not derived from its own
- **THEN** the 414 and each 500 are `no-store` (`ui` `TestRefusedGetNeverStored`)

#### Scenario: Refused before any chain
- **WHEN** a handler around the framework's sets `Cache-Control: public, max-age=60` and `CDN-Cache-Control` and the framework refuses an unknown name, another site, a request that is not the runtime's, another build, a body that is no JSON, a `GET` of an endpoint, a name of no file, a form of no name or of another content type, a host `ui.Hosts` does not admit, or a redirect rule's destination that is too long
- **THEN** each answer is `no-store` without the CDN field (`ui` `TestRefusalBeforeTheChainNeverStored`)

#### Scenario: The generated handler's own refusals
- **WHEN** a handler around a tree sets `Cache-Control: private, max-age=5` before the 405 of a listed endpoint, of a page and of an endpoint of every method, and before the plain 404 of a path that names nothing, of a bad value and of a guard's refusal
- **THEN** each carries `no-store` alone, and each 405 its `Allow` (`internal/routes/handlertest` `TestErrorAnswersAreNeverStored`)

#### Scenario: Every line and every CDN field
- **WHEN** a chain sets no `Cache-Control`, a public one, `private, max-age=60`, `Private, No-Store`, two lines with `No-Store` among them or `must-understand, no-store, max-age=60`, beside `CDN-Cache-Control`, also in lower case, `Cloudflare-CDN-Cache-Control`, `Surrogate-Control`, `Edge-Control` and `Expires`, before a 404 error page
- **THEN** the answer carries the one line `no-store`, none of the CDN fields, `Expires`, and `Vary` naming `Accept` (`ui` `TestFailureForEveryCache`)

#### Scenario: The header as it leaves
- **WHEN** a middleware's writer sets `Cache-Control: public, max-age=60` as the header of a `ui.Fail(403)` leaves, or writes it under 410, or the chain is `http.TimeoutHandler` behind a public chain, or a middleware answers its own 403 in place of the failure
- **THEN** each answer is `no-store` (`ui` `TestFailureNeverStoredAsTheHeaderLeaves`)

#### Scenario: A success written in place of a failure
- **WHEN** a middleware's writer sends the failure under 200 setting `public, max-age=60`, or the middleware records the failure and answers 200 itself
- **THEN** the answer keeps `public, max-age=60` (`ui` `TestFailureNeverStoredAsTheHeaderLeaves`, `TestOwnAnswerKeepsItsCache`)

#### Scenario: What keeps its own
- **WHEN** a public chain, with and without a cookie, stands before a page that renders and before a middleware that answers 403 itself
- **THEN** both keep `public, max-age=60`, while the page of `ui.NotFound` behind the same chain is `no-store` (`ui` `TestOwnAnswerKeepsItsCache`)

#### Scenario: Redirects of a route handler
- **WHEN** a chain sets `Cache-Control: public, max-age=60` and the route handler then answers the mux's 405, the mux's 307, the 308 to the other form of an address, or the 405 of a page's `POST`
- **THEN** the two 405 are `no-store` without the CDN field, and the 307 and the 308 keep both (`ui` `TestRouteAnswerCache`)

#### Scenario: A request the framework does not serve
- **WHEN** a middleware around the handler sets `public, max-age=60` and calls `ui.ErrorPage(w, r, 403)`, with and without a cookie of its own
- **THEN** the 403 is `no-store` (`ui` `TestUnservedErrorPageNeverStored`)

#### Scenario: A file's refused precondition or range
- **WHEN** a handler around a runtime module, a `ui.Files` file held in memory, a streamed one and the service worker sets `Cache-Control: public, max-age=60` and `CDN-Cache-Control`, and each is asked with `If-Match` of another ETag and a range past its end, with and without `Accept-Encoding: gzip`
- **THEN** each 412 and 416 carries `Cache-Control: no-store` alone and no `CDN-Cache-Control` (`ui` `TestFileFailureNeverStored`)

#### Scenario: A file sent keeps its headers
- **WHEN** the same files are asked whole, with `Range: bytes=0-3` and with their ETag in `If-None-Match`
- **THEN** each 200, 206 and 304 keeps the file's `Cache-Control` and the handler's `CDN-Cache-Control` (`ui` `TestFileFailureNeverStored`)

#### Scenario: A guarded module's refused precondition
- **WHEN** a view's chain hands the request on with a writer that sets `Cache-Control: public, max-age=60` as the header leaves, and the module is asked with `If-Match` of another ETag
- **THEN** the 412 carries `Cache-Control: no-store` alone (`ui` `TestGuardedFileFailureNeverStored`)

#### Scenario: A header rule on a failing path
- **WHEN** a header rule sets `X-Robots-Tag` on a path whose page fails behind a public chain
- **THEN** the 500 is `no-store` and carries `X-Robots-Tag` (`ui` `TestFailureBehindAPathRuleNeverStored`)

## MODIFIED Requirements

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
status already written. The answer is a failure of the framework,
`no-store` whatever was set ("Every failure answer is no-store").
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
- **THEN** the answer is 503 with the error page, no `Retry-After`, and `Cache-Control: no-store` on each, and the error hook is told nothing (`ui` `TestErrorPage503Headers`)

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

### Requirement: Endpoint methods
An endpoint SHALL answer every method unless its directive lists methods, as
`//templstack:handler GET POST`; another method SHALL get 405 with an `Allow`
header naming the listed ones, and also `HEAD` when `GET` is listed, as the
standard mux answers, and `Cache-Control: no-store`, whatever the route's
chain set. A handler that lists methods SHALL answer another
method with that 405 whatever the path value, a value that does not decode
included, where a path that names nothing answers 404: its pattern is shown,
a documented difference. With a listed method such a value answers as a path
that names nothing.

#### Scenario: Listed methods
- **WHEN** an endpoint is marked `//templstack:handler GET POST` and receives `DELETE`
- **THEN** the response has status 405 and `Allow: GET, HEAD, POST`

#### Scenario: No list
- **WHEN** an endpoint without a method list receives `PUT`
- **THEN** the endpoint is called

#### Scenario: The 405 is not stored
- **WHEN** `POST` and `PUT` ask a handler that lists `GET`, and `PUT` and `DELETE` ask a page, with no `Accept`
- **THEN** each answer is 405 with an `Allow` and `Cache-Control: no-store` (`internal/routes/handlertest` `TestMethodNotAllowedIsNotStored`)

#### Scenario: A listed handler shows its pattern
- **WHEN** `PUT /open/items/x1` and `PUT /open/items/1/nothing` ask a handler that lists `GET`, and `GET /open/items/x1` asks it with `Accept: */*`
- **THEN** the first answers 405 with `Allow: GET, HEAD` and `no-store`, the second 404, and the third equals `GET /open/items/1/nothing` with `Accept: */*` in status, body and every header but `Date` (`internal/routes/handlertest` `TestListedMethodsShowThePattern`)

#### Scenario: The 405 behind a public chain
- **WHEN** a chain sets `Cache-Control: public, max-age=60` and `CDN-Cache-Control`, with and without a cookie, and the route handler then answers the mux's 405
- **THEN** it is `no-store` without the CDN field (`ui` `TestRouteAnswerCache`)

### Requirement: Other methods on a page URL
A page URL requested with a method other than `GET` or `HEAD` SHALL answer
405, even when a parameter would not parse, but for a `POST` whose `_form`
names a registered form, which "Generated handler" serves. The 405 SHALL keep
its `Allow` and carry `Cache-Control: no-store`, whatever the route's chain
set.

#### Scenario: POST with a bad parameter
- **WHEN** `POST /posts/abc` is requested for a page with an `int` parameter
- **THEN** the response is 405

#### Scenario: The 405 of a page is not stored
- **WHEN** `PUT /` and `DELETE /` are requested
- **THEN** each answer is 405 with an `Allow` and `Cache-Control: no-store` (`internal/routes/handlertest` `TestMethodNotAllowedIsNotStored`)

#### Scenario: A page's 405 behind a public chain
- **WHEN** a chain sets `Cache-Control: public, max-age=60` and `CDN-Cache-Control`, with and without a cookie, before a `POST` to a page
- **THEN** the 405 is `no-store` without the CDN field (`ui` `TestRouteAnswerCache`)

### Requirement: A refused name answers as an unknown name
A plain 404 the framework answers SHALL be `http.NotFound`'s, status, body
(`404 page not found`) and headers, with `Cache-Control: no-store` beside them: for a name nothing declares, a name a
guard refuses with `ui.ErrorPage(w, r, 404)` where no page is read, a
procedure, shard, stream or form that fails with `cx.Fail(404)` or
`@ui.Fail(404)` at its endpoint, and a page data request or form post refused
on a path that names no page. A resource is excepted. A code module and a
page's view module (`runtime-HASH/code-ID.js`, `view-X.js`) are such names
too: the 404 of a name this build lacks and the refusal of an existing module
by its guard's `ui.ErrorPage(w, r, 404)` or bare `http.NotFound` SHALL have
the same status, body and headers, for every method and with or without a
revalidation or gzip request (no `ETag`, `Vary` or `Content-Encoding` on
either). A code module's name is a hash of its directory's import path,
computable by anyone, so a difference would reveal that a guarded directory
exists. For that reason the framework's 404 carries no `X-Templstack-Page`
build, but for the runtime's reserved probe name (page-rendering, "Missing
hashed names are never cached").

#### Scenario: A guard hides a directory's names
- **WHEN** the guard of a directory answers `ui.ErrorPage(w, r, 404)` to a procedure call, resource, shard or stream request, form post or upload hook of a declaration of that directory
- **THEN** the answer has the status, body and every header of the same request to a name nothing declares (`ui` `TestRefusedNameAnswersAsUnknown`)

#### Scenario: A function fails with 404
- **WHEN** a procedure fails with `cx.Fail(404)` or a shard renders `@ui.Fail(404)`
- **THEN** the answer is byte for byte the unknown name's, `http.NotFound`'s status, body and headers with `Cache-Control: no-store` (`ui` `TestRefusedNameAnswersAsUnknown`, `TestAnswerFailureNotFound`)

#### Scenario: A resource fails with 404
- **WHEN** a resource's function fails with `cx.Fail(404)` for one set
- **THEN** the request answers 200 with `[404]` for that set, which only a visitor its guard let through sees (`docs/security.md`)

#### Scenario: A guard hides a module
- **WHEN** a code module, a view module, and a view module in development mode are refused by their guard with `ui.ErrorPage(w, r, 404)`, and a name no module has is requested, with `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `OPTIONS` and `PATCH`
- **THEN** the two answers have the same 404 status, body and headers for each method, none carries `X-Templstack-Page`, `ETag`, `Vary` or `Content-Encoding`, and for a method other than `GET` and `HEAD` so does the module its guard would hand on (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)

#### Scenario: A guard that answers a bare 404
- **WHEN** a guard refuses a code module with `http.NotFound`
- **THEN** its answer has the unknown name's status, body and headers, `Cache-Control: no-store` included, for `GET` and `HEAD`, and so it is for a view module (`ui` `TestModuleRefusedWithHTTPNotFoundAnswersAsUnknown`)

### Requirement: An error answer follows Accept
The failure of a `GET` or `HEAD` that is no page data request SHALL be
answered with the error page only when one of the media ranges of its
`Accept` lines is `text/html` or `application/xhtml+xml` with a quality above
0. The lines SHALL be split on
commas, all of them, each range compared without case and exactly (not as a
substring) after its parameters are cut off; its quality is its first `q`
parameter, 1 without one, and a `q` that is no qvalue (`0` or `1` with at
most three decimals, `1` only as `1.000`) names nothing. A comma inside a
quoted parameter value ends the range, which the framework does not
understand: `text/html;foo="a,b";q=0` names `text/html`. Any other request
(none, as Go's `http.Client` and other programs send it, `*/*`, `text/*`,
`application/json`, an empty header present, `q=0`) SHALL get the plain answer
of the status. Both forms SHALL carry `Cache-Control: no-store` and
`Vary: Accept`, the latter added once, after a `Vary` the chain set, name by name
without case, to every such request, also where there is no error page. One
function SHALL decide it for every error answer, so a name a guard hides and a
name nothing declares answer alike under every `Accept`: a guard's
`ui.ErrorPage`, a path that names nothing, `NoPage`, `ui.Fail`, a page's 500
and the 503 of a done context. A view navigation SHALL get the page as before,
whatever its `Accept`. Only a `GET` or `HEAD` whose `Accept` names HTML and a
request shaped as a view navigation (a `POST` with the request, data,
navigation and frame headers) SHALL get the page; every other request (a
`POST` that is not shaped as a view navigation, `PUT`, `DELETE`, `PATCH`,
`OPTIONS`, any other method), at a path that names no page too, SHALL get the
plain answer of the status, `no-store` too, whatever its
`Accept` names, the same answer as without the header. A page that renders
SHALL answer whatever `Accept` says, and carry no `Vary: Accept`.

#### Scenario: Accept absent or naming HTML
- **WHEN** `GET`, `HEAD` and the runtime's navigation in place ask `/admin/nothing`, a page its guard refuses with `ui.ErrorPage(404)`, a handler its guard refuses and a page whose render fails with `Fail(404)`, with `text/html`, `TEXT/HTML`, ` text/html `, `application/xhtml+xml`, `text/html, */*;q=0.8`, `text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`, `text/html;level=1;q=0.5`, `text/html;q=0.001`, `text/html;q=1.000`, `text/html;q=1.`, the two lines `application/json` and `text/html`, `text/html;q=0, application/xhtml+xml`, or `text/html;foo="a,b";q=0`
- **THEN** each answer is 404 with `admin`'s error page as `text/html; charset=utf-8` and `Vary` holding `Accept`, and the four answers of one request are equal in status, body and every header but `Date` (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)

#### Scenario: Accept naming no HTML
- **WHEN** the same four addresses are asked with no `Accept` header, `text/html;q=0`, `text/html ; Q=0.000`, `text/html;q=abc`, `text/html;q=2`, `text/html;q=1.001`, `text/html;q=0.0001`, `text/html;q=-1`, `text/htmlx`, `text/html/x`, `*/*`, `text/*`, `application/json`, `image/avif,image/webp,*/*`, an empty `Accept`, `,;,=,`, or the two lines `application/json` and `*/*`
- **THEN** each answer is the plain 404 with `Cache-Control: no-store` and `Vary` holding `Accept`, and the four answers of one request are equal in status, body and every header but `Date` (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)

#### Scenario: An empty Accept line
- **WHEN** a request whose head reads `Accept:` with nothing after it, which `net/http` reads as the one line `""`, asks `/admin/nothing`
- **THEN** the answer is the plain 404 `404 page not found` with `Cache-Control: no-store` and the `Vary` of the request without the header (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: A page that fails with 500
- **WHEN** a page whose render fails with 500 is asked with each `Accept` of the two scenarios above
- **THEN** the answer is 500 with the error page for the first and the plain 500 with `Cache-Control: no-store` for the second, `Vary` holding `Accept` for both (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: A page that renders
- **WHEN** a page that renders is asked with `Accept: application/json`
- **THEN** the answer is 200 with the page and `Vary` does not hold `Accept` (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: The comma split and a long header
- **WHEN** an `Accept` holds 10000 ranges `application/json;a=b;c=d` and then `text/html`
- **THEN** it names HTML (`ui` `TestAcceptsHTML`)

#### Scenario: A code module a guard refuses
- **WHEN** a code module its guard refuses with `ui.ErrorPage(w, r, 404)` and a code name no module has are asked with `GET` and `HEAD`, under each `Accept` above
- **THEN** both answers are the 404 of the same status, body and headers but `Date` (`ui` `TestCodeModuleAnswersAlikeUnderAccept`)

#### Scenario: Vary is appended
- **WHEN** a middleware set `Vary: Cookie` and a path that names no page, a guard's refusal and a page's 500 are asked with `GET` and `HEAD`, with `text/html` and `*/*`
- **THEN** the lines of `Vary` are `Cookie` and `Accept`, `Accept` once; with no error page in the tree a path that names no page has `Vary: Accept` alone (`ui` `TestVaryAcceptAppended`)

#### Scenario: Vary names Accept once
- **WHEN** the `Vary` of an answer already names `Accept` in any case, among other names or in another line (`Accept, Cookie`, `accept`, `Cookie` and ` ACCEPT `)
- **THEN** it is left as it is (`ui` `TestVaryAcceptNamedOnce`)

#### Scenario: A view navigation
- **WHEN** a view navigation with no `Accept`, and with `Accept: */*`, is made to a path that names no page, to a page its guard refuses with `ui.ErrorPage(404)` and to a page that ends in `NoPage`
- **THEN** each answer is 404 with the error page in place, the three equal in status, body and every header but `Date` (`ui` `TestViewNavigationToNoPageAnswersAlike`)

#### Scenario: A view navigation a guard refuses
- **WHEN** a request shaped as a view navigation asks a page its guard refuses with `ui.ErrorPage(404)`, a path under that guard that names nothing, and a path that names nothing anywhere, in a tree with an error page and in one without
- **THEN** the answers are equal byte for byte in each tree; a guard that refuses with `http.NotFound` writes its own plain text instead, as documented (`ui` `TestViewNavigationRefusedAnswersAsUnknown`)

#### Scenario: A view navigation to a page that ends itself
- **WHEN** a view navigation asks a page whose reads ran and that ends in `ui.NoPage` or `ui.Fail(404)`, and a path that names nothing
- **THEN** with an error page the answers are equal; without one they differ by `X-Templstack-Page` alone, which the page's answer carries: it says the path matches a page with a view, which the list of pages tells every visitor past the directory's guards (`ui` `TestViewNavigationNoPageAnswers`)

#### Scenario: A read's chain refuses
- **WHEN** the chain of a read refuses with `ui.ErrorPage` and with `http.NotFound`, in a page data request and in a view navigation, in both trees
- **THEN** the two answer alike, the build header included (`ui` `TestReadRefusalCarriesTheBuild`)

#### Scenario: HEAD with an empty Accept line
- **WHEN** a HEAD whose head reads `Accept:` with nothing after it asks a path that names nothing, through a real server
- **THEN** the answer has no body, `Vary: Accept`, `Cache-Control: no-store`, and the headers of a HEAD without `Accept` (`ui/uitest` `TestHeadEmptyAccept`)

#### Scenario: A render that ends past its deadline
- **WHEN** a path that names no page and a page that ends in `NoPage` are asked with a context whose deadline passed
- **THEN** each answer is 503 with `Vary: Accept` (`ui` `TestContextDoneVariesByAccept`)

#### Scenario: A view navigation to a page that ends in Fail
- **WHEN** a view navigation (a `POST` with the request, data, navigation and frame headers) with no `Accept`, with `*/*` and with `text/html` is made to `/hidden/fail` and `/hidden/forbid`, pages whose functions end in `Fail(404)` and `Fail(403)`, behind a directory whose error page writes `hidden error STATUS`, and the runtime's navigation in place (`GET`, `Accept: text/html`, `X-Templstack-Navigate: 1`) asks the same two pages
- **THEN** each view answer has the status of the failure (404, 403), the body of the navigation in place, which is the error page (`hidden error 404`, `hidden error 403`), `X-Templstack-Page` and no `X-Templstack-View`, and every header but `Vary` and `X-Templstack-Page` equal to the navigation's, `Cache-Control: no-store` among them; the document `GET` with `Accept: */*` answers the status as plain text with `Cache-Control: no-store` and no error page (`ui` `TestViewNavigationToFailAnswersAsNavigation`)

#### Scenario: Fail(404) answers as a path that names no page
- **WHEN** a view navigation with `Accept: */*` is made to `/hidden/fail` and to `/hidden/nothing`, a path below it that names no page
- **THEN** the two answers have the same status and body (`ui` `TestViewNavigationToFailAnswersAsNavigation`)

#### Scenario: Another method gets the plain answer
- **WHEN** `POST`, `PUT`, `DELETE`, `PATCH`, `OPTIONS` and `PROPFIND`, none shaped as a view navigation, ask `/admin/nothing` with `Accept: text/html`, and again without `Accept`
- **THEN** each answer is the plain 404 `404 page not found` with `Cache-Control: no-store`, and the two answers of a method are equal in status, body and every header but `Date` (`ui` `TestOtherMethodsGetThePlainAnswer`)

#### Scenario: A view navigation POST gets the page at a path that names no page
- **WHEN** a `POST` with `Content-Type: application/json` and the request, data, navigation and frame headers, with no `Accept` and with `Accept: */*`, asks `/admin/nothing`
- **THEN** each answer is 404 with `admin`'s error page, whatever its `Accept` (`ui` `TestOtherMethodsGetThePlainAnswer`)

#### Scenario: A GET with the headers of a view navigation
- **WHEN** a `GET` of `/admin/nothing` carries the headers of a view navigation, with `Accept: text/html` and without `Accept`
- **THEN** it is answered as a navigation in place: the first is 404 with `admin`'s error page, `Cache-Control: no-store` and `Vary` of `Accept` and `X-Templstack-Navigate`, the second the plain 404 with `Cache-Control: no-store` and `Vary: Accept` (`ui` `TestGetWithViewNavigationHeadersFollowsAccept`)
