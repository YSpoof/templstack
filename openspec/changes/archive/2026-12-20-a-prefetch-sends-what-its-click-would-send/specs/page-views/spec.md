## MODIFIED Requirements

### Requirement: The view navigation
A page data request with `X-Templstack-Navigate: 1` and a frame digest to a
page whose view `pages.js` names SHALL be answered, after its reads, with
the frame document (`X-Templstack-View: 1`) when the frame and visitor are
the page's, else with the page's `GET` navigation answer. A request that also
carries `X-Templstack-Prefetch: 1`, the runtime's fetch ahead of what its click
sends, SHALL be answered as the click's request would be, but for the decline
of a flash waiting ("A page with a flash waiting is not fetched ahead"); the
page's chain sees it as a prefetch (`ui.IsPrefetch`).

#### Scenario: The frame document
- **WHEN** the frame and visitor are those the page renders
- **THEN** the answer holds the layouts around an empty region, the reads' results in its table; the page function and each read run once

#### Scenario: Fallbacks
- **WHEN** the frame or visitor differ, a read fails, a flash waits, the parameter names no page, or the page has no region
- **THEN** the answer is the page's `GET` navigation answer

#### Scenario: No frame
- **WHEN** the frame digest sent is empty
- **THEN** the page's `GET` navigation answer is sent and no read runs

#### Scenario: A chain's redirect
- **WHEN** a middleware of the page's chain redirects
- **THEN** the answer is the redirect answer with the build, as for the `GET` navigation

#### Scenario: Not a named view
- **WHEN** the page's view has null reads or would not be named
- **THEN** the request is answered as the page data request

#### Scenario: Fetched ahead
- **WHEN** the request carries `X-Templstack-Prefetch: 1` and no flash waits
- **THEN** the answer is the frame document, as for the click's request, and the page's chain sees `IsDataRequest`, `IsViewNavigation` and `IsPrefetch` (`ui` `TestIsPrefetch`, `TestFlashPrefetchDeclinedDataRequest`)

### Requirement: The first-load check renders with the page's query
The development check of a first load SHALL render the view with the page's
query as the address carries it, so that URL state (`Query`, `QueryFlag`) and
what is bound to it start from the same values as the server's render did:
a bound control's value or checked, a condition on the state, a text and an
island's argument, whether the query is present, absent, empty or hostile. The
address SHALL be the one the page was shown at when the check started, not the
one the window holds once the view's module has loaded: a page left in place
meanwhile (`history.pushState`, a navigation) SHALL be checked at its own
address, its form actions and URL state included, and report no difference
that the next page's address made. A page that agrees with its server render
SHALL report nothing.

#### Scenario: A search page
- **WHEN** the check renders a view that binds `Query(ctx, "q", "")` to a search input, shows it in a text, a `hidden` attribute and an island's argument, for `?q=test`, no query, `?q=` and `?q=%22%3C%26%C3%A9+a%20b`
- **THEN** it reports neither a difference nor a failure of the view (`browser` `blockPage.test.mjs`: `URL state starts from the page's query: a bound input, a condition and an island's argument agree`)

#### Scenario: A page left while its view loads
- **WHEN** the page was shown at `/search?q=test` and the window's address is `/` once the view's module has loaded
- **THEN** the check renders at `/search?q=test` and reports nothing (`browser` `blockPage.test.mjs`: `a page left while its view loads is checked at its own address`)
