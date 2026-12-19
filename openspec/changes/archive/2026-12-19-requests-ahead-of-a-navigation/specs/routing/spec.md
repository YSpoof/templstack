## MODIFIED Requirements

### Requirement: A middleware tells a navigation in place
`ui.IsNavigation(r)` SHALL be true for the runtime's navigation in place, a
`GET` or `HEAD` with `X-Templstack-Navigate: 1`, its prefetch included, and
false for a document load, a page data request, a view navigation, a form
submission and a procedure call. It reads the method and a header, which any
client sends, so it SHALL NOT decide access.

#### Scenario: Each kind of page request
- **WHEN** a middleware of the page's chain records it for a document load, a `GET` and a `HEAD` navigation, a page data request and a view navigation
- **THEN** it is true for the two navigations alone (`ui` `TestIsDataRequestAndViewNavigation`)

#### Scenario: A prefetch of a navigation
- **WHEN** a middleware records it for the runtime's prefetch, a `GET` or `HEAD` with `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1`, and for a `GET` with `X-Templstack-Prefetch: 1` alone
- **THEN** it is true for the first two and false for the last (`ui` `TestIsPrefetch`)

## ADDED Requirements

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
