## MODIFIED Requirements

### Requirement: A guarded page answers as a path that names no page
Under a directory whose middleware answers a visitor with
`ui.ErrorPage(w, r, 404)`, a page's or an endpoint's address SHALL answer that
visitor as an address that names no page: the same status, body and headers
but `Date`, for every kind of request, well formed or not. Checks that read no
application code SHALL run before any middleware; answers of the route
handler SHALL come behind the route's own chain.

#### Scenario: Every kind of request, every flaw
- **WHEN** an anonymous visitor sends a document load, `HEAD`, a navigation in place, a page data request, a view navigation, a form post, an upload hook, or `POST`, `PUT`, `DELETE`, `PATCH`, `OPTIONS` without a marker, well formed or with a wrong body type, an empty or oversized body, a foreign `Origin`, `Sec-Fetch-Site: cross-site`, no `X-Templstack-Request` or another build, to `/admin/posts/new` and to `/admin/nothing`, to `/admin/posts/123` and to `/admin/posts/123/x`, to the other form or another spelling of each
- **THEN** both answers are the same, with `ui.ServerNavigation` on and off, in a tree with and without the final slash (`ui/uitest` `TestGuardedPageAnswersAsNoPage`)

#### Scenario: A group, nested guards, a parameter directory, an endpoint
- **WHEN** the same requests reach a page of a guarded group and a path beside it, a page under an outer middleware that passes and an inner guard and a path below it, a page of a guarded parameter directory and a path below it, and an endpoint of a guarded directory and a path beside it
- **THEN** each pair answers alike (`ui/uitest` `TestGuardedPageAnswersAsNoPage`)

#### Scenario: A visitor the guard admits
- **WHEN** a signed-in visitor asks the same addresses
- **THEN** the page answers 200, another method 405 with `Allow`, the other form 308 (as written to a submission of the runtime), another spelling 307, a form post with a wrong body type 415, a well-formed form post to a path that names no page the plain 404, and the middleware of the page's own directory saw the request's method, the page's pattern and its path values for the 405 and the 308 (`ui/uitest` `TestGuardedPageForAVisitor`)

#### Scenario: A body read by the chain
- **WHEN** a middleware reads the whole body of any request to a page's address or to a path that names no page
- **THEN** its read ends at 1 MiB; an endpoint's body is its own (`ui` `TestPageBodyBoundedBeforeTheChain`)

### Requirement: The other form of a page address
The handler SHALL answer the other form of a page's address, for every
method, with a 308 redirect to the tree's form, keeping the query: in a
default tree a path ending in `/` (not the root) whose form without the slash
is a page; in a slash tree a path without the final `/` that is a page that
is not file-like. The root `/` and unknown paths SHALL NOT be redirected.
The redirect SHALL come behind the page's own middleware.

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

#### Scenario: A group's page
- **WHEN** `GET /dashboard/` is sent to a default tree whose page `/dashboard` is in group `staff`, beside a parameter directory `/{team}` with middleware
- **THEN** the middleware of `staff` runs, not that of `{team}` (`internal/routes/handlertest` `TestMiddlewareHandler`)

### Requirement: Middleware of endpoints
An endpoint below a directory with middleware SHALL be served behind it. For
an endpoint with cross-origin protection, the protection SHALL run behind the
middleware and before the endpoint's function, so a guard answers a
cross-site request first and a refused one never reaches the function.

#### Scenario: Endpoint behind middleware
- **WHEN** `admin/export.go` holds `//templstack:handler POST` and a signed-out visitor posts to `/admin/export`
- **THEN** the middleware of `admin` answers and `Export` is not called

#### Scenario: Cross-site request
- **WHEN** a browser posts to `/admin/export` from another site
- **THEN** the middleware runs, a signed-out visitor gets its answer, a signed-in one 403, and `Export` is not called (`internal/routes/handlertest` `TestMiddlewareHandler`, `ui/uitest` `TestGuardedPageForAVisitor`)
