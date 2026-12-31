## MODIFIED Requirements

### Requirement: The resource endpoint's answer
The answer SHALL be 200 `application/json` with `Cache-Control: no-store`
and one item per set, in order: `[TYPE, VALUE]` for a result, `[STATUS]`
for a chosen status, `[500]` for a returned error, a panic, a refused write
or a result that holds text that is not valid UTF-8 (logged with kind
`resource` and the name). Each set SHALL run with a
Cx of its own. A redirect SHALL end the request: the sets after it SHALL
NOT run, and the answer SHALL be the redirect answer of a call. A context of
the request found done after a set ran SHALL end the request too, before
that set's outcome is written: 503 through the framework's writer while the
client is there (a middleware's deadline or its own cancel), with the
cookies a 5xx answer carries and `Cache-Control: no-store`, and nothing for a client that went away
("A wrapper around the handler reaches every read" says which is which). A
page data request and a view navigation SHALL end alike. A failure of the
function's own in the set after whose run the context is found done (a
panic, an error that is not the context's, a status outside 400 to 599 given
to `cx.Fail`) SHALL be told to the error hook with kind `resource`, the name
and the status 503 while the client is there, and 500 when it went away; a
chosen status SHALL NOT be told.

#### Scenario: A deadline mid-batch
- **WHEN** a middleware's deadline passes while the second of three sets runs, the client still there
- **THEN** the answer is 503 and the third set does not run

#### Scenario: Results
- **WHEN** the body is `[["1"],["2"]]` for a resource that returns its argument as text
- **THEN** the answer is `[["t","1"],["t","2"]]`

#### Scenario: One set fails
- **WHEN** the second of three sets calls `cx.Fail(404)`
- **THEN** the answer is 200 with the first and third results and `[404]` between them

#### Scenario: A result that is not UTF-8
- **WHEN** the second of two sets returns text that is not valid UTF-8, at the endpoint, and a riding set of a procedure's answer does
- **THEN** that set's item is `[500]`, the other sets and the procedure's result stand, and the hook is told with kind `resource`, the name, status 500 and no text of the result (`ui` `TestInvalidTextFailsTheEndpoint`)

#### Scenario: A chain that ends the context it hands on
- **WHEN** a middleware of the chain sets a cookie inside `ui.OncePerRequest` and hands the request on with a context it cancelled, or one whose deadline passed, the client still reading, and the resource is read at the endpoint, in a page data request and in a view navigation
- **THEN** each answer is 503 `503 service unavailable`, carries the cookie and `Cache-Control: no-store` although the chain set `public, max-age=60`, and a cancel is warned once per answer with the path, a deadline not (`ui` `TestChainEndsItsContextAnswered`: `cancelled/` and `deadline/` with `endpoint`, `page_data_request`, `view_navigation`)

#### Scenario: Behind such a chain, a client that went away
- **WHEN** the client's context is cancelled and the chain cancels its own too, on the same three paths
- **THEN** nothing is written, no cookie either, and no cancel is warned (`ui` `TestChainEndsItsContextClientGone`)

#### Scenario: A set that fails by itself on an ended context
- **WHEN** a resource panics, or returns an error of its own, behind a chain that cancelled the context it handed on or whose deadline passed, once with the client still there and once with the client gone
- **THEN** the hook is told once with kind `resource`, the name, the function's panic or error, and status 503 with the 503 answered, or status 500 with nothing written (`ui` `TestFailureOfAnEndedRequestToldAsAnswered`: `resource,_panic`, `resource,_error`)

#### Scenario: A panic after the deadline
- **WHEN** a set panics after the chain's deadline passed, between two other sets
- **THEN** the answer is 503 without the panic's text, and the failure is told once with status 503 (`ui` `TestResourceEndpointDeadline`)

#### Scenario: A page data request and a view navigation on an ended context
- **WHEN** the read's chain cancels the context it hands on and the read returns an error, in a page data request and in a view navigation
- **THEN** each answers 503 and the hook is told once with kind `resource` and status 503 (`ui` `TestEndedRequestToldOnEveryPath`: `page_data_request`, `view_navigation,_the_read's_chain`)

#### Scenario: A chosen and a refused status on an ended context
- **WHEN** a set of an endpoint request on such a chain calls `cx.Fail(403)`, and another's `cx.Fail(302)`
- **THEN** both are answered 503; the 403 is not told, the 302 is told with kind `resource`, status 503 and an error naming the status (`ui` `TestEndedRequestToldOnEveryPath`: `resource,_chosen`, `resource,_outside`)
