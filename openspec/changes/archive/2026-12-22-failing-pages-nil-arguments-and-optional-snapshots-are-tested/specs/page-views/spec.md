## MODIFIED Requirements

### Requirement: The page data request
A POST to a page's URL with `X-Templstack-Data: 1` SHALL answer the results
of the reads its body names, `[[NAME, ARGS],...]`, only for a route-tree page
with a view, each read passing what its resource endpoint requires of the
visitor and running with the endpoint's request; no page function, layout or
render SHALL run.

#### Scenario: Reads of a page
- **WHEN** a page with a view gets a data request with two reads
- **THEN** the items equal the endpoint's for the same sets, the page's chain runs once and the page function never

#### Scenario: Never more than the endpoint
- **WHEN** a read's endpoint would refuse the visitor, such as a chain that checks a path value or exempts the page's path
- **THEN** the whole data request is refused as the endpoint answers

#### Scenario: The endpoint's request
- **WHEN** a resource runs for a data request
- **THEN** it sees `POST /_templstack/resource/NAME` without path values, and its chain runs once per resource named

#### Scenario: State a page's middleware stored does not reach the resource
- **WHEN** the page's middleware stores a context value, marks the request, or adds a header in place
- **THEN** the resource's chain and function see the request as it arrived, and answer as the endpoint does

#### Scenario: Only pages with a view
- **WHEN** the data request goes to a hand-mounted page or to a tree page without a view
- **THEN** the answer is 404 `no-store`

#### Scenario: Request checks
- **WHEN** a data request lacks `X-Templstack-Request`, is cross-site or cross-origin, of another build, not JSON or over 1 MiB
- **THEN** it is answered 403, 412, 415 or 413 before the page's middleware

#### Scenario: Body checks
- **WHEN** the body is empty, holds more than 32 reads, a read twice, bad arguments, or an unknown or refused name
- **THEN** it is answered 400 with nothing run, one text for unknown and refused names

#### Scenario: Ends early
- **WHEN** a resource redirects, the deadline passes, or a flash waits in its cookie
- **THEN** the answer is 204 with later reads skipped, 503, or 204 without a body

#### Scenario: Other requests unchanged
- **WHEN** a GET or HEAD carries the header, or a POST without it arrives
- **THEN** the answer is the page, the form submission's or 405, as before

#### Scenario: A page that ends in Fail
- **WHEN** a data request, with no navigation header, with `X-Templstack-Navigate: 1` alone and with a frame digest alone, and with no `Accept`, with `*/*` and with `text/html`, goes to `/hidden/fail` and `/hidden/forbid`, pages whose functions end in `Fail(404)` and `Fail(403)`
- **THEN** each answers 200 as `application/json` with `Cache-Control: no-store` and no error page in its body: the page function is not run, so the failure is not met; only a view navigation (both headers) runs the page (`ui` `TestBareDataRequestToFailAnswersItems`)
