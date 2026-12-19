## MODIFIED Requirements

### Requirement: Cross-origin protection of endpoints
A handler that can be reached with a method other than `GET`, `HEAD` or
`OPTIONS` SHALL get the same cross-origin protection as procedures: the
protection wraps handlers that answer such a method. A cross-site browser
request SHALL be refused with 403, requests from clients that are not
browsers SHALL pass, and `ui.TrustOrigin` SHALL apply. The check SHALL run
before any middleware at every address of a route tree, a page and a path
that names no page included, with one answer, so a cross-site request with
an unsafe method reaches no application code, but at an endpoint marked
open for a method it lists.

#### Scenario: Cross-site form post
- **WHEN** a browser submits a form from `https://other.example` to a handler that accepts `POST`
- **THEN** the response has status 403 and the handler is not called

#### Scenario: Endpoint marked open
- **WHEN** the same handler is marked `//templstack:handler POST open`
- **THEN** the cross-site post is accepted, through the handler's middleware (`ui/uitest` `TestOpenEndpointTakesOtherSites`)

#### Scenario: No application code for a cross-site request
- **WHEN** a browser sends `POST`, `PUT`, `DELETE` or `PATCH` from another site, or with a foreign `Origin` and no `Sec-Fetch-Site`, to a page, a path that names no page, an endpoint or a form post address, behind a root middleware that refreshes a session token, under a guard or not
- **THEN** each answers the same 403, the middleware does not run and no `Set-Cookie` is sent; a same-origin request and a trusted origin's reach the middleware (`ui/uitest` `TestCrossSiteReachesNoChain`, `TestSameOriginReachesTheChain`, `TestTrustedOriginReachesTheChain`)

#### Scenario: Handler generated before the rule
- **WHEN** a program upgrades `ui` without generating its handler again
- **THEN** `Behind` knows a protected endpoint by the `RouteProtect` wrapper around it or outside it, so every address is protected and an open endpoint keeps taking other sites' requests

#### Scenario: Safe method from another site
- **WHEN** a cross-site browser sends `GET` to a handler without a method list
- **THEN** the handler runs, since the protection lets `GET`, `HEAD` and `OPTIONS` through; a handler that changes state for a safe method is the author's mistake

#### Scenario: Preflight
- **WHEN** a cross-site `OPTIONS` preflight reaches a handler and the browser then sends a `POST`
- **THEN** the `POST` is refused with 403; a preflight never unlocks the real request

#### Scenario: Request from curl
- **WHEN** `curl -X POST` sends a request with no `Sec-Fetch-Site` and no `Origin`
- **THEN** the handler is called

### Requirement: Middleware of endpoints
An endpoint below a directory with middleware SHALL be served behind it. For
an endpoint with cross-origin protection, the protection SHALL run before
the middleware, so a refused request reaches neither the middleware nor the
function; only an open endpoint takes another site's request to its chain. Every
address of a route tree, an endpoint's with or without middleware, open or
not, SHALL reserve the query words `_form` and `_upload` and the header
`X-Templstack-Data`: a request that carries one SHALL be checked as a form
post, upload hook or page data request before any middleware.

#### Scenario: Endpoint behind middleware
- **WHEN** `admin/export.go` holds `//templstack:handler POST` and a signed-out visitor posts to `/admin/export`
- **THEN** the middleware of `admin` answers and `Export` is not called

#### Scenario: Cross-site request
- **WHEN** a browser posts to `/admin/export` from another site
- **THEN** the answer is 403 before the middleware, signed in or not, and `Export` is not called (`internal/routes/handlertest` `TestMiddlewareHandler`, `ui/uitest` `TestGuardedPageForAVisitor`)

#### Scenario: The reserved words at an endpoint
- **WHEN** a cross-site `POST` with `?_form=` reaches an open endpoint and a protected one, each with and without middleware, a page and a path that names no page
- **THEN** each answers the form post's 403 before any middleware and no function runs; without `_form` another site's request reaches the open endpoints; a well-formed one reaches an endpoint whose answer carries no `Cache-Control` the endpoint did not set (`ui/uitest` `TestTreeReservesTheFrameworkWords`)

#### Scenario: A wrong method at an endpoint without middleware
- **WHEN** `GET`, `HEAD`, `PUT` or `get` reaches a `POST` endpoint behind no middleware, open or not
- **THEN** the answer is 405 with `Allow: POST` and its function does not run (`ui/uitest` `TestWrongMethodAtAnEndpointWithoutAChain`)

### Requirement: A guarded page answers as a path that names no page
Under a directory whose middleware answers a visitor with
`ui.ErrorPage(w, r, 404)`, a redirect or another status it writes itself, a
page's or an endpoint's address SHALL answer that
visitor as an address below it that names no page: the same status, body and headers
but `Date`, for every kind of request, well formed or not. Checks that read no
application code SHALL run before any middleware; answers of the route
handler SHALL come behind the route's own chain.

#### Scenario: Every kind of request, every flaw
- **WHEN** an anonymous visitor sends a document load, `HEAD`, a navigation in place, a page data request, a view navigation, a form post, an upload hook, or `POST`, `PUT`, `DELETE`, `PATCH`, `OPTIONS` without a marker, well formed or with a wrong body type, an empty or oversized body, a foreign `Origin`, `Sec-Fetch-Site: cross-site`, no `X-Templstack-Request` or another build, to `/admin/posts/new` and to `/admin/nothing`, to `/admin/posts/123` and to `/admin/posts/123/x`, to the other form or another spelling of each
- **THEN** both answers are the same, with `ui.ServerNavigation` on and off, in a tree with and without the final slash (`ui/uitest` `TestGuardedPageAnswersAsNoPage`)

#### Scenario: A guard that redirects or answers 401
- **WHEN** the guard answers `http.Redirect(w, r, "/login", 303)` or `http.Error` with 401 to the same requests, a view navigation included
- **THEN** each pair but a group's page beside unguarded paths answers alike; a view navigation gets the redirect answer with `X-Templstack-Page` at both, which the runtime follows in place (`ui/uitest` `TestGuardedPageAnswersAsNoPage`, `TestRedirectingGuardAnswersAViewNavigation`)

#### Scenario: A group, nested guards, a parameter directory, an endpoint
- **WHEN** the same requests reach a page of a guarded group and a path beside it, a page under an outer middleware that passes and an inner guard and a path below it, a page of a guarded parameter directory and a path below it, and an endpoint of a guarded directory and a path beside it
- **THEN** each pair answers alike (`ui/uitest` `TestGuardedPageAnswersAsNoPage`)

#### Scenario: A visitor the guard admits
- **WHEN** a signed-in visitor asks the same addresses
- **THEN** the page answers 200, another method 405 with `Allow`, the other form 308 (as written to a submission of the runtime), another spelling 307, a form post with a wrong body type 415, a well-formed form post to a path that names no page the plain 404, and the middleware of the page's own directory saw the request's method, the page's pattern and its path values for the 405 and the 308 (`ui/uitest` `TestGuardedPageForAVisitor`)

#### Scenario: A body read by the chain
- **WHEN** a middleware reads the whole body of any request to a page's address or to a path that names no page
- **THEN** its read ends at 1 MiB; an endpoint's body is its own (`ui` `TestPageBodyBoundedBeforeTheChain`)
