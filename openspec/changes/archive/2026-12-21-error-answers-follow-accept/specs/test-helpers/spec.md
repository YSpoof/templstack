## MODIFIED Requirements

### Requirement: What each request carries
Every request SHALL carry the client's `Header` under the helper's own
headers, and the jar's cookies. `Get` SHALL send `Sec-Fetch-Site: none` and
no `Accept`, so that it gets the error page of a missing page. Every other
helper SHALL send `Sec-Fetch-Site: same-origin`, and each POST
`Origin: https://localhost`. `Call`, `Refresh`, `Stream` and an `InPlace`
submission SHALL send `X-Templstack-Request: 1`; `Navigate` and `NavigateFrom`
SHALL send `X-Templstack-Navigate: 1` and `Accept: text/html`, as the
runtime's navigation in place does.

#### Scenario: Header of the client
- **WHEN** a test sets `c.Header.Set("Accept-Language", "pt-BR")` and gets a page
- **THEN** the handler receives `Accept-Language: pt-BR`

#### Scenario: Call headers
- **WHEN** a test calls a procedure
- **THEN** the request is a POST with `Sec-Fetch-Site: same-origin`, `Origin: https://localhost` and `X-Templstack-Request: 1`

#### Scenario: Get and Navigate
- **WHEN** a test gets a page and navigates to it
- **THEN** the first request carries `Sec-Fetch-Site: none` and no `Accept`, the second `X-Templstack-Navigate: 1`, `Sec-Fetch-Site: same-origin` and `Accept: text/html` (`ui/uitest` `TestRequestHeaders`)

#### Scenario: Each kind of request
- **WHEN** the headers of a document load, a navigation, a call, a shard, a stream and the two submissions are built
- **THEN** a navigation alone carries `Accept: text/html`, and no kind carries a header beyond those of its row (`ui` `TestRequestHeaders`)
