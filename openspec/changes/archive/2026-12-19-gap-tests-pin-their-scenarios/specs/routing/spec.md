## MODIFIED Requirements

### Requirement: A middleware tells a request sent ahead of a navigation
`ui.IsPrefetch(r)` SHALL be true for a `GET` or `HEAD` the runtime sent ahead
of a navigation no visitor has asked to follow yet, with `X-Templstack-Navigate:
1` and `X-Templstack-Prefetch: 1`, which is also `IsNavigation`, and for the
browser's own prefetch or prerender of a link, a `GET` or `HEAD` with
`Sec-Purpose: prefetch`, possibly followed by `;prerender`, which is a
document load. It SHALL be false for a view navigation, for a request that is
not a `GET` or `HEAD`, for any other `Sec-Purpose`, for `X-Templstack-Prefetch`
without `X-Templstack-Navigate`, for `X-Templstack-Prefetch` of another value
than `1`, and for the older `Purpose` header. It reads the method and headers,
which any client sends, so it SHALL NOT decide access. The runtime SHALL send
`X-Templstack-Prefetch: 1` with a page it fetches ahead, and its answer SHALL
be the page the click shows, without a second request, within 30 seconds, so a
middleware or page that skips something for a prefetch does not do it at the
navigation either.

#### Scenario: Each kind of request
- **WHEN** a middleware of a page's chain records `IsDataRequest`, `IsViewNavigation`, `IsNavigation` and `IsPrefetch` for a document load, a `GET` navigation, the runtime's prefetch as a `GET` and as a `HEAD`, a prefetch header of `0`, a prefetch header alone, `Sec-Purpose: prefetch` as a `GET` and as a `HEAD`, `Sec-Purpose: prefetch;prerender`, a navigation that also carries `Sec-Purpose: prefetch`, `Sec-Purpose: preview` and `Purpose: prefetch`
- **THEN** the four answers are, in that order, none; `IsNavigation` alone; `IsNavigation` and `IsPrefetch`, twice; `IsNavigation` alone; none; `IsPrefetch` alone, three times; `IsNavigation` and `IsPrefetch`; none, twice (`ui` `TestIsPrefetch`)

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
- **WHEN** `Sec-Purpose` is `prefetch`, `prefetch;prerender`, ` prefetch ; prerender`, or the first of two headers `prefetch`; or it is `prerender` alone or first, a comma list, another case, empty, a prefix or longer word of `prefetch`, or the second of two headers; or the method is `POST` or `PUT`; or `X-Templstack-Prefetch` is `true` or `1 ` or `X-Templstack-Navigate` is `0`
- **THEN** `IsPrefetch` is true for the first four and false for the others; with the runtime's two headers it stays true beside `Sec-Purpose: preview` (`ui` `TestIsPrefetchHeaderShapes`)
