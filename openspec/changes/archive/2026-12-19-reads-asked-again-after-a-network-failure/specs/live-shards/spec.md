## ADDED Requirements

### Requirement: Failed live members ask again when online
When the browser reports `online` while the live connection is open, each
member of the connection whose last request failed SHALL ask again, in
addition to hurrying a wait after a loss. A member whose request did not
fail SHALL NOT ask. A live refresh whose request fails without an answer
SHALL be sent again as any shard request is, with the live connection left
untouched.

#### Scenario: Healed by the retry
- **WHEN** a live shard's refresh request fails without an answer and its retry answers
- **THEN** the content shows, the connection is the same open connection, and the console is silent (`browser` `networkChange.live.test.mjs`)

#### Scenario: Online after the retries
- **WHEN** a live shard's request and its five retries failed without an answer, and the window fires `online`
- **THEN** the member asks again once and its answer shows; a second `online` asks nothing (`browser` `networkChange.live.test.mjs`)
