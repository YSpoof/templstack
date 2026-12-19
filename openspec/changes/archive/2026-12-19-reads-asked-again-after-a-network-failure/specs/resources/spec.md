## ADDED Requirements

### Requirement: Resource reads asked again after a network failure
A resource request, one set or a batch, whose fetch failed without an answer
SHALL be sent again as one request with the same body, as a shard request is
(Shard requests asked again after a network failure): after 100, 200, 400,
800 and 1600 ms, five retries, while a set of it is still the latest of its
entry and its page is shown. Meanwhile `Pending()` SHALL stay true and
nothing be reported; after the last retry each set SHALL fail as before
(`network`). An answer of any status SHALL NOT be sent again.

#### Scenario: A read heals
- **WHEN** a resource read fails without an answer and its second send answers
- **THEN** the second send goes out after 100 ms with the same body, the value shows, `Pending()` was true meanwhile, and no failure is reported (`browser` `networkChange.reads.test.mjs`)

#### Scenario: A batch
- **WHEN** a request of three sets fails without an answer
- **THEN** one request of the same three sets is sent again, and each set shows its value (`browser` `networkChange.reads.test.mjs`)

#### Scenario: Retries used up
- **WHEN** a read and each of its five retries fail without an answer
- **THEN** six requests were sent, `Failed()` is `network` and one `templstack:error` of kind `resource` is dispatched (`browser` `networkChange.reads.test.mjs`)

#### Scenario: Refresh while a retry waits
- **WHEN** a set is refreshed while a retry waits
- **THEN** the retry is dropped and the newer answer shows (`browser` `networkChange.reads.test.mjs`)
