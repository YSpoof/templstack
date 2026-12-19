## MODIFIED Requirements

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
be sent again. A release SHALL drop a waiting retry. A poll sent again SHALL
NOT change the poll's schedule.

A request waiting between two tries is not a request under way: a change of
an argument, `Refresh()`, a frame of a live shard and a call that carries the
instance each SHALL send their own request at once, after the delay for a
change of a debounced shard, and drop the waiting retry; one of them that
starts while a try is under way SHALL abort it and its late answer SHALL be
ignored (a frame follows it once instead, as it follows any request under
way). A retry's waits SHALL be its own, never the shard's debounce. An
argument that changes and changes back while the request is retried SHALL be
covered by the retry: nothing more is sent, one request beyond the failures;
when the retries are used up the values sent are forgotten, and a change
away and back SHALL send again. A retry already set to send the old values
SHALL still go during a debounce, as a request already in flight would. A
poll SHALL be neither doubled nor stopped by a retry, and its wait after its
last request SHALL be as for any poll (Polling pauses and backs off).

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

#### Scenario: A change while a retry waits
- **WHEN** a shard's request fails without an answer and its argument changes 50 ms later
- **THEN** the new values are sent at once, the retry with the old values is never sent, and the answer shows with no failure and nothing reported (`browser` `retryTurn.shard.test.mjs`: `A1: a change while a retry waits sends the new values; the retry is dropped`)

#### Scenario: A change while a retry is under way
- **WHEN** an argument changes while a retry is in flight
- **THEN** the retry is aborted, the new values are sent at once, and the answer shows with no failure (`browser` `retryTurn.shard.test.mjs`: `A1: a change while a retry is under way aborts it and sends the new values`)

#### Scenario: A Refresh while a retry waits
- **WHEN** a handler runs `Refresh()` on the shard while a retry waits
- **THEN** a request is sent at once, the retry is dropped, and the answer shows with no failure (`browser` `retryTurn.shard.test.mjs`: `A4: a Refresh() while a retry waits sends at once; the retry is dropped`)

#### Scenario: A debounced change while a retry waits
- **WHEN** a debounced shard's request fails and its argument changes while the first retry waits
- **THEN** the retry goes with the old values, and one request with the new values follows the delay, none beyond it (`browser` `retryTurn.shard.test.mjs`: `A2: a debounced change while a retry waits sends the new values once, after the debounce`)

#### Scenario: A debounce outlasts the retries
- **WHEN** a debounced shard's request and its retries fail while a changed value waits out a delay longer than the retries
- **THEN** the failure is reported once while the shard stays pending, and the new values are sent when the delay ends (`browser` `retryTurn.shard.test.mjs`: `A2: a debounced change outlasting the retries: the failure is reported, then the new values go`)

#### Scenario: A change undone while a retry waits
- **WHEN** a debounced shard's argument changes and changes back while a retry waits
- **THEN** nothing is sent beyond the retry, which answers (`browser` `retryTurn.shard.test.mjs`: `A3: a debounced change undone while a retry waits sends nothing more; the retry answers`)

#### Scenario: A change and its undoing, not debounced
- **WHEN** an argument of a shard without a debounce changes and changes back while a retry waits
- **THEN** each change sends its own request at once and the retry is dropped (`browser` `retryTurn.shard.test.mjs`: `A3: a change and its undoing while a retry waits, not debounced: each sends`)

#### Scenario: A change away and back after the retries
- **WHEN** a debounced shard's request and its five retries fail, and the argument changes away and back
- **THEN** one request is sent when the delay ends, and its answer shows (`browser` `retryTurn.shard.test.mjs`: `B: retries used up clear the values sent; changing away and back asks again`)

#### Scenario: The retry's waits are not the debounce
- **WHEN** a debounced shard's request fails without an answer
- **THEN** the retry goes after 100 ms, not after the delay, and `Pending()` is true with no failure meanwhile (`browser` `retryTurn.shard.test.mjs`: `C: a debounced request's retry waits the retry's waits, pending without a failure`)

#### Scenario: A change while a poll's retry waits
- **WHEN** a polled shard's poll fails and its argument changes while the retry waits
- **THEN** the new values are sent at once, no poll is doubled, and the next poll comes at the interval after that request (`browser` `retryTurn.shard.test.mjs`: `D: a change while a poll's retry waits sends the new values; the polls go on from its end`)

#### Scenario: A poll whose retries are used up
- **WHEN** a polled shard's poll and its five retries fail
- **THEN** the failure is reported once, the next poll comes after twice the interval, and the one after it at the interval (`browser` `retryTurn.shard.test.mjs`: `D: a poll whose retries are used up polls again, its wait doubled once`)
