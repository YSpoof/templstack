## MODIFIED Requirements

### Requirement: What each request carries
Every request SHALL carry the client's `Header` under the helper's own
headers, and the jar's cookies. `Get` SHALL send `Sec-Fetch-Site: none` and
`Accept: text/html`, as a browser names it for a document, so that it gets the
error page of a missing page; when the test set an `Accept` in the client's
`Header`, `Get` SHALL send that one instead. Every other helper SHALL send
`Sec-Fetch-Site: same-origin`, and each POST `Origin: https://localhost`.
`Call`, `Refresh`, `Stream` and an `InPlace` submission SHALL send
`X-Templstack-Request: 1`; `Navigate` and `NavigateFrom` SHALL send
`X-Templstack-Navigate: 1` and `Accept: text/html`, as the runtime's
navigation in place does. `Do` SHALL add no `Accept`, so a request of it
without one gets the plain error answer, as a program's does; every other
helper SHALL send none (`Call`, `Stream`, `Refresh`, `Submit`, and the
helpers of a page data request).

#### Scenario: Header of the client
- **WHEN** a test sets `c.Header.Set("Accept-Language", "pt-BR")` and gets a page
- **THEN** the handler receives `Accept-Language: pt-BR` (`ui/uitest` `TestRequestHeaders`)

#### Scenario: Call headers
- **WHEN** a test calls a procedure
- **THEN** the request is a POST with `Sec-Fetch-Site: same-origin`, `Origin: https://localhost` and `X-Templstack-Request: 1`

#### Scenario: Get and Navigate
- **WHEN** a test gets a page and navigates to it
- **THEN** the first request carries `Sec-Fetch-Site: none` and `Accept: text/html`, the second `X-Templstack-Navigate: 1`, `Sec-Fetch-Site: same-origin` and `Accept: text/html` (`ui/uitest` `TestRequestHeaders`, `TestHTTPSHeadersUnchanged`)

#### Scenario: Get with the test's own Accept
- **WHEN** a test sets `Accept: application/json` in the client's `Header` and gets a page
- **THEN** the request carries that one `Accept` alone (`ui/uitest` `TestRequestHeaders`)

#### Scenario: What the Accept of each helper gets
- **WHEN** `Get` asks a path that names nothing, with and without `Accept: */*` in the client's `Header`, `Navigate` and `NavigateFrom` are sent by a client whose `Header` has an `Accept`, and `PageData`, `ViewNavigate` and `PrefetchView` are sent
- **THEN** `Get` gets the error page, and the plain 404 with the test's `*/*`; `Navigate` and `NavigateFrom` send `text/html` over the client's `Accept`; the page data requests send no `Accept` (`ui/uitest` `TestHelpersAccept`)

#### Scenario: Do adds no Accept
- **WHEN** a test sends a request built with `httptest.NewRequest` and no `Accept` through `Do`
- **THEN** the handler receives no `Accept` (`ui/uitest` `TestRequestHeaders`)

#### Scenario: NavigateFrom
- **WHEN** a test gets a page and then navigates from it with `NavigateFrom`
- **THEN** `Get` carries the one `Accept: text/html`, and `NavigateFrom` `Accept: text/html`, `X-Templstack-Navigate: 1` and `Sec-Fetch-Site: same-origin` (`ui/uitest` `TestNavigateFromSendsAcceptHTML`)

#### Scenario: Each kind of request
- **WHEN** the headers of a document load, a navigation, a call, a shard, a stream and the two submissions are built
- **THEN** a document load and a navigation alone carry `Accept: text/html`, and no kind carries a header beyond those of its row (`ui` `TestRequestHeaders`)
