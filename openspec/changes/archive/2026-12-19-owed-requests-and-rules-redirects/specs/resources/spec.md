## MODIFIED Requirements

### Requirement: Resource reads asked again after a network failure
A resource request, one set or a batch, whose fetch failed without an answer
SHALL be sent again as one request with the same body, as a shard request is
(Shard requests asked again after a network failure): after 100, 200, 400,
800 and 1600 ms, five retries, while a set of it is still the latest of its
entry and something still reads it: a binding the page shows, a waiting
handler's read, a forced read until it settles (a handler stopped at a
derived value that waits for it) or a refresh. A set that nothing reads when a retry is due
SHALL leave the cache and be dropped from the retry; when no set is left,
nothing is sent. Such a set SHALL report no failure over the content shown
and SHALL be read anew when it is shown again. A change of the argument or a
refresh SHALL send its own read at once (after the delay for a debounced
resource), as for a shard; one that comes while a try is in flight keeps
that try, which is not aborted, and its answer SHALL be ignored. Meanwhile `Pending()` SHALL stay true and nothing
be reported; after the last retry each set SHALL fail as before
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

#### Scenario: A page changes while a retry waits
- **WHEN** a read of page 2 fails without an answer and the page changes to 3 while the retry waits
- **THEN** page 3 is read at once, page 2 is not retried and leaves the cache, no failure is reported, and page 2 is read anew when shown again (`browser` `retryTurn.reads.test.mjs`: `G A1: a page change while a read's retry waits reads the new page; the retry is dropped`)

#### Scenario: A page no longer shown keeps failing
- **WHEN** a read of a page the visitor left would keep failing
- **THEN** it is read once, the content shown stays, and no failure, `templstack:error` or console line results (`browser` `retryTurn.reads.test.mjs`: `G A1: a read of a page no longer shown that keeps failing reports no failure`)

#### Scenario: A debounced page change
- **WHEN** a debounced read fails and the page changes while the retry waits
- **THEN** the retry is not sent for a page nothing shows, and the new page is read after the delay (`browser` `retryTurn.reads.test.mjs`: `G A2: a debounced page change while a read's retry waits reads the new page after the debounce`)

#### Scenario: A page changed and back
- **WHEN** the page changes and changes back while a retry waits
- **THEN** the retry answers it (`browser` `retryTurn.reads.test.mjs`: `G A3: a page changed and back while a read's retry waits: the retry answers it`)

#### Scenario: A Refresh while a retry waits, as the page shows
- **WHEN** `Refresh()` runs on the set while a retry waits
- **THEN** the read is sent at once and the retry is dropped (`browser` `retryTurn.reads.test.mjs`: `G A4: a Refresh() while a read's retry waits reads at once; the retry is dropped`)

#### Scenario: A page back after the retries
- **WHEN** a read and its five retries fail, and the page changes away and back
- **THEN** the failure was reported once, and each page change sends its read, the answer of the page shown replacing the failure (`browser` `retryTurn.reads.test.mjs`: `G B: a read whose retries are used up is read again when its page comes back`)

#### Scenario: A Refresh while a try is under way
- **WHEN** `Refresh()` runs on the set while a retry of its read is in flight, and the retry's answer arrives after the refresh's
- **THEN** the refresh's read is sent at once, the retry is not aborted, its answer is ignored, the refresh's answer shows and no failure is reported (`browser` `retryTurn.reads.test.mjs`: `G A4: a Refresh() while a read's retry is under way reads at once; the retry's answer is ignored`)

#### Scenario: A handler's read that nothing shows
- **WHEN** a handler's read of a set no binding shows fails without an answer
- **THEN** it is sent again after 100 ms, the handler gets the value and no failure is reported (`browser` `retryTurn.reads.test.mjs`: `G: a handler's read that nothing shows keeps its retry`)

#### Scenario: A forced read that nothing shows
- **WHEN** a forced read of a set no binding shows fails without an answer
- **THEN** it is sent again after 100 ms, the handler's next run finds its value, and no failure is reported (`browser` `retryTurn.reads.test.mjs`: `G: a forced read that nothing shows keeps its retry`)
