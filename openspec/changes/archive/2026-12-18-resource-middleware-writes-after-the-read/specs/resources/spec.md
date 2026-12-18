## ADDED Requirements

### Requirement: A resource's middleware writes nothing after its read answered
A resource's middleware SHALL write through a writer that, once the resource's
read answered, drops a status, a body and a flush: at the endpoint once the
items went through the writer, and in a page data request, a view navigation
and for a read that rides in a mutation's answer once the chain returned,
since those items go out after every chain returned. The first dropped write
that would change the answer SHALL be logged once for the chain's run, at
`WARN`, as `ui: the middleware of DIR wrote after the resource NAME had
answered: dropped`, and SHALL NOT be told to the error hook. The answer's
header map SHALL stay the answer's: a header line the middleware adds goes out
with the items as far as the answer can still send it (before `next` on every
path, after `next` in a batch only). A middleware that answers without calling
`next` SHALL answer the whole request, a read that redirects SHALL keep its
redirect answer, and a middleware that buffers the endpoint's answer and sends
it after `next` (`http.TimeoutHandler`) SHALL still answer the items, with
nothing dropped or logged.

#### Scenario: A chain writes a status or a body after next at the endpoint
- **WHEN** a resource's middleware calls `WriteHeader(418)`, `Write("late")` or both after `next` on a request of the endpoint, for one set or several
- **THEN** the answer is 200 `application/json` with the items alone, and the drop is logged once and not told (`ui` `TestResourceChainWritesAfterNextEndpoint`: `status`, `body`, `both`, `several sets`)

#### Scenario: A chain writes after next in a batch
- **WHEN** the same middleware writes after `next` while a page data request or a view navigation reads the resource, whichever read comes first
- **THEN** the answer is 200 with the items alone, or the frame document alone with `X-Templstack-View: 1`, and the drop is logged once (`ui` `TestResourceChainWritesAfterNextPageData`: `status`, `body`, `both`, `the other read first`; `TestResourceChainWritesAfterNextViewNavigation`; `TestLateWriteDroppedInBatch`)

#### Scenario: A rider
- **WHEN** the middleware writes a status or a body after `next` for a read that rides in a procedure's answer
- **THEN** the read rides, the late write is dropped and logged once (`ui` `TestResourceChainWritesAfterNextRider`)

#### Scenario: Header lines
- **WHEN** the middleware adds a header line before `next`, or after `next`
- **THEN** the line before goes out once on every path, the line after goes out in a page data request and a view navigation and is lost at the endpoint, where the header was sent with the items; neither is logged (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`, `TestResourceChainWritesAfterNextViewNavigation`: `before`, `after`)

#### Scenario: A wrapper that sets a cookie
- **WHEN** the middleware wraps the writer with one whose `Write` adds a `Set-Cookie`
- **THEN** the cookie is sent at the endpoint, which writes the items through the wrapper, and not in a page data request or a view navigation, which write them after every chain returned (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`: `hook`)

#### Scenario: A refusal and a redirect
- **WHEN** the middleware answers 403 without `next`, and when it writes late after a read that redirected
- **THEN** the first answers the whole request 403 with nothing logged, and the second leaves the redirect answer as it is without the late write, which is logged once (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`, `TestResourceChainWritesAfterNextViewNavigation`: `unchanged`)

#### Scenario: A chain that buffers the endpoint's answer
- **WHEN** a resource's middleware is `http.TimeoutHandler` and the endpoint reads two sets
- **THEN** the answer is 200 with both items, and nothing is logged (`ui` `TestResourceEndpointBufferedChain`)
