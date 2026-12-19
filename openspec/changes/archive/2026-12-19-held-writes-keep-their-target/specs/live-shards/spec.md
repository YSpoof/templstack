## MODIFIED Requirements

### Requirement: Failed live members ask again when online
When the browser reports `online` while the live connection is open, each
member of the connection whose last request failed SHALL ask again only if
asking may change the outcome: its request got no answer (`network`), or a
status that is not final. A member refused with a final status (a 4xx other
than 408 and 429: 403, a stale page's 412) SHALL NOT ask again, and neither
SHALL a member whose request did not fail. This is in addition to hurrying a
wait after a loss. A live refresh whose request fails without an answer SHALL
be sent again as any shard request is, with the live connection left
untouched.

#### Scenario: Healed by the retry
- **WHEN** a live shard's refresh request fails without an answer and its retry answers
- **THEN** the content shows, the connection is the same open connection, and the console is silent (`browser` `networkChange.live.test.mjs`)

#### Scenario: Online after the retries
- **WHEN** a live shard's request and its five retries failed without an answer, and the window fires `online`
- **THEN** the member asks again once and its answer shows; a second `online` asks nothing (`browser` `networkChange.live.test.mjs`)

#### Scenario: Online with a member refused for good
- **WHEN** one live shard's request got no answer through its retries, another's was answered 403, and the window fires `online`
- **THEN** only the first shard asks again (`browser` `networkChange.live.test.mjs`)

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
