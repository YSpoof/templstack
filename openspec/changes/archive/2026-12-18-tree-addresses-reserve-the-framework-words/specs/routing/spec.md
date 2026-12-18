## MODIFIED Requirements

### Requirement: Middleware of endpoints
An endpoint below a directory with middleware SHALL be served behind it. For
an endpoint with cross-origin protection, the protection SHALL run behind the
middleware and before the endpoint's function, so a guard answers a
cross-site request first and a refused one never reaches the function. Every
address of a route tree, an endpoint's with or without middleware, open or
not, SHALL reserve the query words `_form` and `_upload` and the header
`X-Templstack-Data`: a request that carries one SHALL be checked as a form
post, upload hook or page data request before any middleware.

#### Scenario: Endpoint behind middleware
- **WHEN** `admin/export.go` holds `//templstack:handler POST` and a signed-out visitor posts to `/admin/export`
- **THEN** the middleware of `admin` answers and `Export` is not called

#### Scenario: Cross-site request
- **WHEN** a browser posts to `/admin/export` from another site
- **THEN** the middleware runs, a signed-out visitor gets its answer, a signed-in one 403, and `Export` is not called (`internal/routes/handlertest` `TestMiddlewareHandler`, `ui/uitest` `TestGuardedPageForAVisitor`)

#### Scenario: The reserved words at an endpoint
- **WHEN** a cross-site `POST` with `?_form=` reaches an open endpoint and a protected one, each with and without middleware, a page and a path that names no page
- **THEN** each answers the form post's 403 before any middleware and no function runs; without `_form` another site's request reaches the open endpoints; a well-formed one reaches an endpoint whose answer carries no `Cache-Control` the endpoint did not set (`ui/uitest` `TestTreeReservesTheFrameworkWords`)

#### Scenario: A wrong method at an endpoint without middleware
- **WHEN** `GET`, `HEAD`, `PUT` or `get` reaches a `POST` endpoint behind no middleware, open or not
- **THEN** the answer is 405 with `Allow: POST` and its function does not run (`ui/uitest` `TestWrongMethodAtAnEndpointWithoutAChain`)
