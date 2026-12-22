## ADDED Requirements

### Requirement: The runtime asks for a page document with Accept: text/html
The runtime's requests for a page document, its navigation in place, its
prefetch, its refresh and the development check of a navigation made by a
view, SHALL send `Accept: text/html` with `X-Templstack-Navigate: 1`, so that
a server answers a missing or failed page with its error page, as "An error
answer follows Accept" of `routing` says of a request that asks for HTML. A
data request of the runtime (a procedure call, a shard, a stream, a form
submission, a view navigation's page data request) SHALL send no `Accept`.

#### Scenario: A navigation in place
- **WHEN** a marked link is followed under the Navigation API
- **THEN** its request carries `X-Templstack-Navigate: 1` and `Accept: text/html` (`browser/test/navigate.api.test.mjs`: `a navigation from a marked link is shown in place`)

#### Scenario: A refresh
- **WHEN** the page is refreshed, under each driver
- **THEN** its request carries `X-Templstack-Navigate: 1` and `Accept: text/html` (`browser/test/navigate.refresh.test.mjs`: `a refresh adds no entry, asks no guard, fires no leave and says refresh`)

#### Scenario: A prefetch and the click that takes it
- **WHEN** a link is prefetched and then clicked
- **THEN** the prefetch's headers are `Accept: text/html`, `X-Templstack-Navigate: 1`, `X-Templstack-Prefetch: 1` and `X-Templstack-Head`, and the click's the same without the prefetch (`browser/test/prefetch.test.mjs`: `a prefetch carries X-Templstack-Prefetch besides X-Templstack-Navigate and the head on screen`)

#### Scenario: The development check
- **WHEN** the check of a page a view rendered fetches the page as a prefetch
- **THEN** its headers are exactly `Accept: text/html`, `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1` (`browser/test/navigate.viewCheck.test.mjs`: `after the first view navigation to a route: once idle, one GET of the URL as a prefetch, one report of the first difference`)
