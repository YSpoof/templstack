## MODIFIED Requirements

### Requirement: A middleware tells a request sent ahead of a navigation
`ui.IsPrefetch(r)` SHALL be true for the request the runtime sent ahead of a
navigation no visitor has asked to follow yet, with `X-Templstack-Prefetch:
1`: a `GET` or `HEAD` of a page, with `X-Templstack-Navigate: 1` (then also
`IsNavigation`, as the runtime sends it) or without, and a page data request
(`IsDataRequest`), which the runtime sends for a page the browser renders from
its view (a view navigation fetched ahead: `IsViewNavigation` too, not
`IsNavigation`); and for the browser's own prefetch or prerender of a link, a
`GET` or `HEAD` with `Sec-Purpose: prefetch`, possibly followed by
`;prerender`, which is a document load. It SHALL be false for a view
navigation the click sent, for a `POST` that is no page data request, whatever
headers it carries, for a request that is not a `GET`, a `HEAD` or such a
`POST`, for any other `Sec-Purpose`, `prerender` alone included, for
`X-Templstack-Prefetch` of another value than `1`, for `Sec-Purpose` on a
`POST`, and for the older `Purpose` header. The framework's own decline of a
prefetch while a flash waits SHALL read the runtime's header as `IsPrefetch`
does, and only it, not `Sec-Purpose`, and SHALL cover the page data request.
It reads the method and headers, which any client sends, so it SHALL NOT
decide access. The runtime SHALL send `X-Templstack-Prefetch: 1` with the
request its click would send (the page's `GET`, or the page data request of a
page the browser renders), and its answer SHALL be what the click shows,
without a second request, within 30 seconds, so a middleware or page that
skips something for a prefetch does not do it at the navigation either, for
the data request as for the `GET`.

#### Scenario: Each kind of request
- **WHEN** a middleware of a page's chain records `IsDataRequest`, `IsViewNavigation`, `IsNavigation` and `IsPrefetch` for a document load, a `GET` navigation, the runtime's prefetch as a `GET` and as a `HEAD`, a prefetch header of `0`, a prefetch header alone, `Sec-Purpose: prefetch` as a `GET` and as a `HEAD`, `Sec-Purpose: prefetch;prerender`, a navigation that also carries `Sec-Purpose: prefetch`, `Sec-Purpose: preview` and `Purpose: prefetch`
- **THEN** the four answers are, in that order, none; `IsNavigation` alone; `IsNavigation` and `IsPrefetch`, twice; `IsNavigation` alone; `IsPrefetch` alone, four times; `IsNavigation` and `IsPrefetch`; none, twice (`ui` `TestIsPrefetch`)

#### Scenario: A view navigation
- **WHEN** a view navigation is sent as the runtime sends it for a click, and again with `X-Templstack-Prefetch: 0` or with `Sec-Purpose: prefetch`
- **THEN** the page's chain sees `IsDataRequest` and `IsViewNavigation` and neither `IsNavigation` nor `IsPrefetch` (`ui` `TestIsPrefetch`)

#### Scenario: A view navigation fetched ahead
- **WHEN** a view navigation is sent as the runtime sends it for a prefetch, with `X-Templstack-Prefetch: 1`, and a page data request alone carries that header
- **THEN** the page's chain sees `IsDataRequest` and `IsPrefetch`, and `IsViewNavigation` for the first only, never `IsNavigation` (`ui` `TestIsPrefetch`)

#### Scenario: A POST of the application's
- **WHEN** a `POST` that is no page data request, without `X-Templstack-Data`, carries `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1`
- **THEN** the page's chain sees none of the four (`ui` `TestIsPrefetch`)

#### Scenario: The runtime fetches ahead and the click uses it
- **WHEN** a press on a link to a page the server renders fetches its page, and the link is then clicked
- **THEN** the one request carries `X-Templstack-Prefetch: 1`, the click sends none, and the navigation shows that answer (`browser/test/navigate.press.test.mjs`); a hover under `data-templstack-preload` is used by the click alike (`browser/test/navigate.prefetch.test.mjs`); for a page the browser renders the request is its page data request, which the click takes and the browser renders (`browser/test/prefetch.view.test.mjs`)

#### Scenario: Too old
- **WHEN** the click comes more than 30 seconds after the page was fetched ahead
- **THEN** the page is fetched again (`browser/test/navigate.prefetch.test.mjs`); a page's data request is sent again (`browser/test/prefetch.view.test.mjs`: `an answer older than 30 seconds is dropped: the click asks again`)

#### Scenario: The runtime's own headers
- **WHEN** a `GET` carries `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1`, the names the runtime sends (also for the development check of a view navigation)
- **THEN** `IsPrefetch` and `IsNavigation` are true and `IsViewNavigation` and `IsDataRequest` false (`ui` `TestIsPrefetchRuntimeHeaders`)

#### Scenario: Shapes of the headers
- **WHEN** `Sec-Purpose` is `prefetch`, `prefetch;prerender`, ` prefetch ; prerender`, or the first of two headers `prefetch`; or it is `prerender` alone or first, a comma list, another case, empty, a prefix or longer word of `prefetch`, or the second of two headers; or the method is `POST` or `PUT`; or `X-Templstack-Prefetch` is `true` or `1 `; or `X-Templstack-Prefetch: 1` comes with `X-Templstack-Navigate: 0`, or beside `Sec-Purpose: prerender` alone
- **THEN** `IsPrefetch` is true for the first four, false for the next ones and true for the last two; with the runtime's two headers it stays true beside `Sec-Purpose: preview` (`ui` `TestIsPrefetchHeaderShapes`)

#### Scenario: A flash declines the runtime's prefetch alone
- **WHEN** a flash waits in its cookie and a `GET` carries `X-Templstack-Prefetch: 1` with `X-Templstack-Navigate: 1` or without, or `Sec-Purpose: prefetch` alone
- **THEN** the first two get 204 without a render, the browser's prefetch is rendered (`ui` `TestDeclinePrefetchReadsTheRuntimeHeader`)

#### Scenario: A flash declines a prefetched data request
- **WHEN** a flash waits in its cookie and a page data request carries `X-Templstack-Prefetch: 1`, and then the click's request does not
- **THEN** the first gets 204 without a render or a read and leaves the cookie, the second shows the page with the flash (`ui` `TestFlashPrefetchDeclinedDataRequest`)
