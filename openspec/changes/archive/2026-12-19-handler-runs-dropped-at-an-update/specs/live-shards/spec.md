## MODIFIED Requirements

### Requirement: A server that does not come back
When the first attempt after a `lost` or `shutdown` end fails, the browser
SHALL render every live instance again once, so each shard's `Failed()` and
`templstack:error` show the failure. When a connection opens, every live
instance whose shard's `Failed()` is set to a failure that asking again may
change (`network`, or a status that is not final) SHALL render again once,
also when no frame names it; one refused with a final status SHALL NOT.

#### Scenario: Tool stopped
- **WHEN** the server process ended and a visible page's first reconnection fails
- **THEN** each live shard sends one request, its `Failed()` reads `network`, and a `templstack:error` is dispatched

#### Scenario: Network back, nothing moved
- **WHEN** a page lost its connection to a server that kept running, its first attempt failed so each live shard's `Failed()` reads `network`, and a later connection opens with no refresh frame
- **THEN** each live shard sends one request and its `Failed()` reads empty after the answer

#### Scenario: Reopened with a member refused for good
- **WHEN** one live shard's request got no answer through its retries, another's was answered 403, and the connection drops and opens again
- **THEN** only the first shard asks again (`browser` `live.askAgain.test.mjs`)

## ADDED Requirements

### Requirement: A connection remade for another session asks every failed member
The first open of a connection remade because the session changed (an
answer with `X-Templstack-Live: reconnect`: a sign-in or sign-out) SHALL
render again every live instance whose `Failed()` is set, a final status
too: the visitor is someone else now. Later opens, and `online`, follow the
rule of a connection that drops and comes back again.

#### Scenario: Remade for another session
- **WHEN** one live shard's request got no answer through its retries, another's was answered 403, and an answer carries `X-Templstack-Live: reconnect`
- **THEN** both shards ask again when the new connection opens (`browser` `live.askAgain.test.mjs`)

#### Scenario: A later reopen
- **WHEN** the remade connection opened, the shard is answered 403 again, and the connection drops and opens again
- **THEN** that shard does not ask again (`browser` `live.askAgain.test.mjs`)
