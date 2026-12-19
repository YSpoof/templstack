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
every address of a route tree, another spelling of a path included, before
its 307, at the framework's own endpoints and at the files it serves (the
runtime's modules, views, code modules, `pages.js`, `exprs.js`, the service
worker's files, a `ui.Files` set), for every unsafe method, before the
method or the name is read:
`403`, `403 forbidden: cross-site request`, `Content-Type: text/plain;
charset=utf-8`, `X-Content-Type-Options: nosniff`, `Cache-Control:
no-store`. A present but empty `Sec-Fetch-Site` SHALL count as none at every
address. A same-origin request SHALL keep its own answer there, and every
error answer of the framework, the 405 of a method an address does not
take included, SHALL carry `Cache-Control: no-store`.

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
- **WHEN** a browser sends `POST`, `PUT`, `DELETE`, `PATCH` or a custom method marked cross-site or same-site, with a foreign or `null` `Origin` and no `Sec-Fetch-Site`, or from a trusted origin marked cross-site, to a page, a parameter page, the other slash form, another spelling of a path, a path that names nothing, a form post, an upload hook, a page data request, a protected endpoint, an open endpoint for a method it does not list, with a chain above or none, to a procedure, shard, resource, stream, the live connection, live names or detach, with `X-Templstack-Request` or without, or to a runtime module, the recover script, `pages.js`, `exprs.js`, a view or code module, the stylesheet's name, the service worker or its build module, a file set's file or a name of no file
- **THEN** every refused request gets the same status, headers but `Date` and body (`ui/uitest` `TestCrossSiteRefusalIsOneAnswer`)

#### Scenario: Same origin keeps its answer
- **WHEN** the same methods reach the framework's endpoints and files from the same origin
- **THEN** an endpoint answers 405 with `Allow: POST` to another method than `POST`, a file 405 with `Allow: GET, HEAD`, a name of no file 404, an escaped name its 307, none of them the cross-site refusal, each error with `Cache-Control: no-store` (`ui/uitest` `TestSameOriginKeepsItsAnswer`)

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

### Requirement: A middleware tells a request sent ahead of a navigation
`ui.IsPrefetch(r)` SHALL be true for a `GET` or `HEAD` the runtime sent ahead
of a navigation no visitor has asked to follow yet, with `X-Templstack-Prefetch:
1`, with `X-Templstack-Navigate: 1` (then also `IsNavigation`, as the runtime
sends it) or without, and for the
browser's own prefetch or prerender of a link, a `GET` or `HEAD` with
`Sec-Purpose: prefetch`, possibly followed by `;prerender`, which is a
document load. It SHALL be false for a view navigation, for a request that is
not a `GET` or `HEAD`, for any other `Sec-Purpose`, `prerender` alone
included, for `X-Templstack-Prefetch` of another value than `1`, and for the
older `Purpose` header. The framework's own decline of a prefetch while a
flash waits SHALL read the runtime's header as `IsPrefetch` does, and only
it, not `Sec-Purpose`. It reads the method and headers,
which any client sends, so it SHALL NOT decide access. The runtime SHALL send
`X-Templstack-Prefetch: 1` with a page it fetches ahead, and its answer SHALL
be the page the click shows, without a second request, within 30 seconds, so a
middleware or page that skips something for a prefetch does not do it at the
navigation either.

#### Scenario: Each kind of request
- **WHEN** a middleware of a page's chain records `IsDataRequest`, `IsViewNavigation`, `IsNavigation` and `IsPrefetch` for a document load, a `GET` navigation, the runtime's prefetch as a `GET` and as a `HEAD`, a prefetch header of `0`, a prefetch header alone, `Sec-Purpose: prefetch` as a `GET` and as a `HEAD`, `Sec-Purpose: prefetch;prerender`, a navigation that also carries `Sec-Purpose: prefetch`, `Sec-Purpose: preview` and `Purpose: prefetch`
- **THEN** the four answers are, in that order, none; `IsNavigation` alone; `IsNavigation` and `IsPrefetch`, twice; `IsNavigation` alone; `IsPrefetch` alone, four times; `IsNavigation` and `IsPrefetch`; none, twice (`ui` `TestIsPrefetch`)

#### Scenario: A view navigation
- **WHEN** a view navigation is sent as the runtime sends it, and again with `X-Templstack-Prefetch: 1` and `Sec-Purpose: prefetch`
- **THEN** the page's chain sees `IsDataRequest` and `IsViewNavigation` and neither `IsNavigation` nor `IsPrefetch` (`ui` `TestIsPrefetch`)

#### Scenario: The runtime fetches ahead and the click uses it
- **WHEN** a press on a link fetches its page, and the link is then clicked
- **THEN** the one request carries `X-Templstack-Prefetch: 1`, the click sends none, and the navigation shows that answer (`browser/test/navigate.press.test.mjs`); a hover under `data-templstack-preload` is used by the click alike (`browser/test/navigate.prefetch.test.mjs`)

#### Scenario: Too old
- **WHEN** the click comes more than 30 seconds after the page was fetched ahead
- **THEN** the page is fetched again (`browser/test/navigate.prefetch.test.mjs`)

#### Scenario: The runtime's own headers
- **WHEN** a `GET` carries `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1`, the names the runtime sends (also for the development check of a view navigation)
- **THEN** `IsPrefetch` and `IsNavigation` are true and `IsViewNavigation` and `IsDataRequest` false (`ui` `TestIsPrefetchRuntimeHeaders`)

#### Scenario: Shapes of the headers
- **WHEN** `Sec-Purpose` is `prefetch`, `prefetch;prerender`, ` prefetch ; prerender`, or the first of two headers `prefetch`; or it is `prerender` alone or first, a comma list, another case, empty, a prefix or longer word of `prefetch`, or the second of two headers; or the method is `POST` or `PUT`; or `X-Templstack-Prefetch` is `true` or `1 `; or `X-Templstack-Prefetch: 1` comes with `X-Templstack-Navigate: 0`, or beside `Sec-Purpose: prerender` alone
- **THEN** `IsPrefetch` is true for the first four, false for the next ones and true for the last two; with the runtime's two headers it stays true beside `Sec-Purpose: preview` (`ui` `TestIsPrefetchHeaderShapes`)

#### Scenario: A flash declines the runtime's prefetch alone
- **WHEN** a flash waits in its cookie and a `GET` carries `X-Templstack-Prefetch: 1` with `X-Templstack-Navigate: 1` or without, or `Sec-Purpose: prefetch` alone
- **THEN** the first two get 204 without a render, the browser's prefetch is rendered (`ui` `TestDeclinePrefetchReadsTheRuntimeHeader`)
