## ADDED Requirements

### Requirement: An endpoint that upgrades a GET checks its origin
`ui.SameOrigin(r)` SHALL report whether `r` passes the cross-origin check a
protected endpoint applies to a request with an unsafe method, by the same
check, for any method of `r`: true for `Sec-Fetch-Site` `same-origin` or
`none`; for another value, true only when `ui.TrustOrigin` admitted the
`Origin`; without `Sec-Fetch-Site`, or with it empty, true when the `Origin`'s
host is the request's `Host` (the scheme is not compared) or a trusted origin,
false for any other `Origin`, `null` included; true for a request with neither
header, a client that is no browser, whose authentication is the
application's. It SHALL only report: it answers and logs nothing, and leaves
`r` as it was. The framework SHALL still refuse only unsafe methods; an
endpoint that upgrades a `GET` asks it before upgrading.

#### Scenario: Each kind of origin
- **WHEN** a `GET` with `Upgrade: websocket` and `Connection: Upgrade` carries no header, the same origin (with `Sec-Fetch-Site: same-origin` and from an old browser), the same host under another scheme, `Sec-Fetch-Site: none`, `cross-site`, `same-site`, a foreign `Origin`, `Origin: null`, an empty `Sec-Fetch-Site` with a foreign or the same `Origin`, or a trusted origin (cross-site and from an old browser)
- **THEN** `SameOrigin` is true for no header, the same origin, the same host, `none`, the empty one with the same `Origin` and the trusted origin, false for the others; a `POST` with the same headers gets the same answers, which are those of the cross-origin check of an endpoint, and the request's method is unchanged (`ui` `TestSameOrigin`)

#### Scenario: The refusal of unsafe methods is unchanged
- **WHEN** a request with an unsafe method comes from another site at any address
- **THEN** it gets the one refusal as before (`ui/uitest` `TestCrossSiteRefusalIsOneAnswer`, `ui` `TestEveryEndpointRefusesAlike`)

## MODIFIED Requirements

### Requirement: A middleware tells a request sent ahead of a navigation
`ui.IsPrefetch(r)` SHALL be true for a `GET` or `HEAD` the runtime sent ahead
of a navigation no visitor has asked to follow yet, with `X-Templstack-Prefetch:
1`, with `X-Templstack-Navigate: 1` (then also `IsNavigation`, as the runtime
sends it) or without; for the page data request the runtime sent ahead with
`X-Templstack-Prefetch: 1`, a view navigation's included (then also
`IsDataRequest`), for a page the browser renders; in the chain of each
resource such a data request reads, where `IsDataRequest` is false; and for
the browser's own prefetch or prerender of a link, a `GET` or `HEAD` with
`Sec-Purpose: prefetch`, possibly followed by `;prerender`, which is a
document load. It SHALL be false for a view navigation a click sends, for a
`POST` that is no page data request (a request to a resource's endpoint
included), for any other method, for `Sec-Purpose` on a `POST`, for any other
`Sec-Purpose`, `prerender` alone included, for `X-Templstack-Prefetch` of
another value than `1`, and for the older `Purpose` header. In middleware
wrapped around a tree's `Handler()`, which does not know the route, a page
data request SHALL count only as `IsDataRequest` counts it there, while
`ServerNavigation(false)` is set: outside the tree a `POST` with the
framework's headers may be a form submission of a tree that ignores them. The
framework's own decline of a prefetch while a flash waits SHALL read the
runtime's header as `IsPrefetch` does, and only it, not `Sec-Purpose`; it
SHALL come after the page's chain, whose cookies go out with its `204`. It
reads the method and headers, which any client sends, so it SHALL NOT decide
access. The runtime SHALL send `X-Templstack-Prefetch: 1` with a page or a
data request it fetches ahead, and its answer SHALL be what the click shows,
without a second request, within 30 seconds, so a middleware or page that
skips something for a prefetch, a resource's middleware included, does not do
it at the navigation either.

#### Scenario: Each kind of request
- **WHEN** a middleware of a page's chain records `IsDataRequest`, `IsViewNavigation`, `IsNavigation` and `IsPrefetch` for a document load, a `GET` navigation, the runtime's prefetch as a `GET` and as a `HEAD`, a prefetch header of `0`, a prefetch header alone, `Sec-Purpose: prefetch` as a `GET` and as a `HEAD`, `Sec-Purpose: prefetch;prerender`, a navigation that also carries `Sec-Purpose: prefetch`, `Sec-Purpose: preview` and `Purpose: prefetch`
- **THEN** the four answers are, in that order, none; `IsNavigation` alone; `IsNavigation` and `IsPrefetch`, twice; `IsNavigation` alone; `IsPrefetch` alone, four times; `IsNavigation` and `IsPrefetch`; none, twice (`ui` `TestIsPrefetch`)

#### Scenario: A view navigation
- **WHEN** a view navigation is sent as a click sends it, with `X-Templstack-Prefetch: 1`, with it `0`, and with `Sec-Purpose: prefetch`; a page data request with `X-Templstack-Prefetch: 1`; and a `POST` of the application with the navigate and prefetch headers but no data header
- **THEN** the page's chain sees `IsDataRequest` and `IsViewNavigation`, with `IsPrefetch` only for the one with `X-Templstack-Prefetch: 1`; the data request `IsDataRequest` and `IsPrefetch`; the application's `POST` none (`ui` `TestIsPrefetch`)

#### Scenario: A resource's middleware
- **WHEN** a resource's middleware records `IsPrefetch` for a read of a page data request and of a view navigation, each fetched ahead and sent by a click, and for a request to the resource's endpoint with `X-Templstack-Prefetch: 1`
- **THEN** it is true in the page's chain and the resource's for the two fetched ahead, false in both for the clicks, and false at the endpoint (`ui` `TestIsPrefetchInResourceChain`)

#### Scenario: Around Handler()
- **WHEN** a wrapper around a tree's `Handler()` records `IsPrefetch` for the runtime's `GET` prefetch and for data requests fetched ahead of a page not marked and of an `ssr=false` page, with the default `ServerNavigation(true)` and with `ServerNavigation(false)`
- **THEN** it is true for the `GET`, false for both data requests under the default, the `ssr=false` page's being answered as one inside the tree, and true for both with `ServerNavigation(false)` (`ui/uitest` `TestIsPrefetchAroundHandler`)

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
- **THEN** the first two get 204 without a render, the browser's prefetch is rendered (`ui` `TestDeclinePrefetchReadsTheRuntimeHeader`); a middleware of the page's chain that read the flash ran before the 204 (`ui` `TestFlashPrefetchDeclinedAfterAMiddlewareRead`)
