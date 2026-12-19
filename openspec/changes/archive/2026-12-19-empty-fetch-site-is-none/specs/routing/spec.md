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
protected one for a trusted origin. Every refusal SHALL be one answer, at
every address of a route tree and at the framework's own endpoints:
`403`, `403 forbidden: cross-site request`, `Content-Type: text/plain;
charset=utf-8`, `X-Content-Type-Options: nosniff`, `Cache-Control:
no-store`. A present but empty `Sec-Fetch-Site` SHALL count as none at every
address.

#### Scenario: Cross-site form post
- **WHEN** a browser submits a form from `https://other.example` to a handler that accepts `POST`
- **THEN** the response has status 403 and the handler is not called

#### Scenario: Endpoint marked open
- **WHEN** the same handler is marked `//templstack:handler POST open`
- **THEN** the cross-site post is accepted, through the handler's middleware (`ui/uitest` `TestOpenEndpointTakesOtherSites`)

#### Scenario: No application code for a cross-site request
- **WHEN** a browser sends `POST`, `PUT`, `DELETE` or `PATCH` from another site, or with a foreign `Origin` and no `Sec-Fetch-Site`, to a page, a path that names no page, an endpoint or a form post address, behind a root middleware that refreshes a session token, under a guard or not
- **THEN** each answers the same 403, the middleware does not run and no `Set-Cookie` is sent; a same-origin request reaches the middleware (`ui/uitest` `TestCrossSiteReachesNoChain`, `TestSameOriginReachesTheChain`)

#### Scenario: One refusal everywhere
- **WHEN** a browser sends `POST`, `PUT`, `DELETE` or `PATCH` marked cross-site or same-site, with a foreign or `null` `Origin` and no `Sec-Fetch-Site`, or from a trusted origin marked cross-site, to a page, a parameter page, the other slash form, a path that names nothing, a form post, an upload hook, a page data request, a protected endpoint, an open endpoint for a method it does not list, with a chain above or none, or to a procedure, shard, resource, stream or the live connection, with `X-Templstack-Request` or without
- **THEN** every refused request gets the same status, headers but `Date` and body (`ui/uitest` `TestCrossSiteRefusalIsOneAnswer`)

#### Scenario: An empty Sec-Fetch-Site
- **WHEN** an unsafe request carries `Sec-Fetch-Site` with an empty value, with an `Origin` equal to the Host, none, or a foreign one, to a page, a path that names nothing, a protected or open endpoint, a form post, an upload hook or a procedure
- **THEN** it gets exactly the answer of the same request without the header: served without a foreign `Origin`, the one 403 with one but at the open endpoint (`ui/uitest` `TestEmptyFetchSiteIsNone`)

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
