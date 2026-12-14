## ADDED Requirements

### Requirement: Requests that empty the cache of fetched pages
A procedure call and a shard's render again SHALL empty the cache of fetched
pages when sent and when answered, since they may change what the server
renders. A deferred shard's load SHALL NOT empty it.

#### Scenario: Prefetched page kept across a deferred load
- **WHEN** a link's destination was prefetched and the current page then loads a deferred shard
- **THEN** a click on the link within 30 seconds uses the prefetched page

#### Scenario: Procedure call
- **WHEN** a link's destination was prefetched and a procedure call is then sent
- **THEN** a click on the link fetches the destination again
