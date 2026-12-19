## MODIFIED Requirements

### Requirement: Cross-origin protection of endpoints
A handler that can be reached with a method other than `GET`, `HEAD` or
`OPTIONS` SHALL get the same cross-origin protection as procedures: the
protection wraps handlers that answer such a method. A cross-site browser
request SHALL be refused with 403, requests from clients that are not
browsers SHALL pass, and `ui.TrustOrigin` SHALL apply to endpoints. The
check SHALL run before any middleware at every address of a route tree, a
page and a path that names no page included, with one answer, so a
cross-site request with an unsafe method reaches application code only at
an endpoint that admits it, for a method it lists: an open one, or a
protected one for a trusted origin.

#### Scenario: Cross-site form post
- **WHEN** a browser submits a form from `https://other.example` to a handler that accepts `POST`
- **THEN** the response has status 403 and the handler is not called

#### Scenario: Endpoint marked open
- **WHEN** the same handler is marked `//templstack:handler POST open`
- **THEN** the cross-site post is accepted, through the handler's middleware (`ui/uitest` `TestOpenEndpointTakesOtherSites`)

#### Scenario: No application code for a cross-site request
- **WHEN** a browser sends `POST`, `PUT`, `DELETE` or `PATCH` from another site, or with a foreign `Origin` and no `Sec-Fetch-Site`, to a page, a path that names no page, an endpoint or a form post address, behind a root middleware that refreshes a session token, under a guard or not
- **THEN** each answers the same 403, the middleware does not run and no `Set-Cookie` is sent; a same-origin request reaches the middleware (`ui/uitest` `TestCrossSiteReachesNoChain`, `TestSameOriginReachesTheChain`)

#### Scenario: A trusted origin
- **WHEN** a browser marks a `POST` from an origin `ui.TrustOrigin` names cross-site, to a protected endpoint, an open one, a page, a path that names no page, a form post address or a procedure
- **THEN** both endpoints serve it through their middleware; every other address answers 403 before any middleware, a guarded page as a path that names none; without `Sec-Fetch-Site` its `Origin` passes everywhere, as behind a proxy that rewrites `Host` (`ui/uitest` `TestTrustedOriginReachesOnlyEndpoints`)

#### Scenario: An endpoint's cache headers
- **WHEN** a form post or page data request reaches an endpoint whose middleware or function sets `Cache-Control`, or neither does
- **THEN** the answer carries exactly that, or none; a guard's refusal there carries the `no-store` of a path that names no page (`ui/uitest` `TestEndpointKeepsTheCacheItsChainSets`, `TestGuardedPageAnswersAsNoPage`)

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
