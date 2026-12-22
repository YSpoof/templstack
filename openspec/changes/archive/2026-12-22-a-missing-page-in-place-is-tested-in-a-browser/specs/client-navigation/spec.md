## MODIFIED Requirements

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

#### Scenario: A missing path followed in place
- **WHEN** a visitor on `/` follows a link to `/absent/path`, a path the page list covers by a rest pattern and no page serves, under the server's navigation and under the views' (`ui.ServerNavigation`)
- **THEN** the server saw one `GET` of `/absent/path` with `Accept: text/html` and `X-Templstack-Navigate: 1`, answered 404 with `Vary` naming `Accept` and `Cache-Control: private, no-cache`; the error page is shown in place, the document is not reloaded (a marker on `window` and the layout's own mark are kept), `templstack:navigate` reports the URL and the status 404, and nothing is logged as an error (`browser/e2e` `TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`)

#### Scenario: The page's own fetch of a missing path
- **WHEN** the page, after that, fetches `/absent/other` with the browser's default `Accept` (`*/*`) and then with `Accept: text/html`
- **THEN** the first answers 404 as `text/plain; charset=utf-8` with `Cache-Control: no-store`, `Vary: Accept` and the body `404 page not found`, the server saw no `X-Templstack-Navigate`; the second answers 404 with the error page as `text/html`, `Vary` naming `Accept` and `Cache-Control: private, no-cache`; neither changes what is on screen (`TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`)

#### Scenario: Back to the page
- **WHEN** the visitor goes back from the missing path
- **THEN** the home page is shown in place, with the marker and the layout's mark kept (`TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`)

#### Scenario: A document load of a missing path
- **WHEN** a tab loads `/absent/doc` as its first document, as a typed address does
- **THEN** the server saw a `GET` whose `Sec-Fetch-Dest` is `document` and whose `Accept` names `text/html`, with no `X-Templstack-Navigate`, answered 404 with `Vary` naming `Accept` and `Cache-Control: private, no-cache`; the error page is shown, no marker nor layout mark is there (a fresh document), and nothing is logged as an error (`TestMissingPageInPlaceByAccept`: `server/document`, `views/document`)
