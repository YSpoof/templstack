## ADDED Requirements

### Requirement: Shard requests asked again after a network failure
A shard request, of any kind (a signal change, `Refresh`, a deferred or lazy
first load, a poll), whose fetch failed without an answer SHALL be sent
again by the runtime after 100, 200, 400, 800 and 1600 ms (each wait with a
random part of up to a tenth), five retries, with the same body, while it
is the latest request of the instance and the instance is on the page.
Meanwhile `Pending()` SHALL stay true, `Failed()` keep its value, and nothing
be reported. When the last retry gets no answer either, the request SHALL
fail as before: `Failed()` `network`, one console line, one
`templstack:error`, and nothing more sent. An answer of any status, a
request the runtime aborted and a body that fails while it is read SHALL NOT
be sent again. A newer request or a release SHALL drop a waiting retry. A
poll sent again SHALL NOT change the poll's schedule.

#### Scenario: One retry heals
- **WHEN** a shard request fails without an answer and its second send is answered
- **THEN** the second send goes out 100 ms later with the first one's body, the new content shows, and `Pending()` was true throughout with no console line and no `templstack:error` (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Retries used up
- **WHEN** a shard request and each of its five retries fail without an answer
- **THEN** the retries go out after 100, 200, 400, 800 and 1600 ms, then `Failed()` is `network`, the console reports once, `templstack:error` fires once with status 0 and the old content stays; nothing more is sent (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Newer request while a retry waits
- **WHEN** the shard's signal changes while a retry waits
- **THEN** the new request is sent, the waiting retry is dropped, and the newer answer shows with no failure (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Released while a retry waits
- **WHEN** the shard's owner is released while a retry waits
- **THEN** nothing more is sent and nothing is reported (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Aborted requests
- **WHEN** a request is aborted by a newer one or by a release
- **THEN** it is not sent again (`browser` `networkChange.shard.test.mjs`)

#### Scenario: An answer is not retried
- **WHEN** a request is answered 500, 404 or 412 (stale page)
- **THEN** it is sent once and fails as before (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Deferred and lazy first load
- **WHEN** the first load of a `defer` or `lazy` shard fails without an answer
- **THEN** it is sent again after 100 ms and its answer replaces the fallback (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Poll
- **WHEN** a polled shard's request fails without an answer
- **THEN** it is sent again after 100 ms, only one poll is under way, and the next poll comes at the interval, not doubled (`browser` `networkChange.shard.test.mjs`)
