## MODIFIED Requirements

### Requirement: Planned ends restart quietly
An attached attempt that the connection's planned end cut (its reconnect,
the page hidden, a changed session, live names that could not change in
place) SHALL start again when the page is visible, with no `Failed()` and
no `templstack:error`: at once after an attempt that stayed open 30 s, else
after the growing wait. An open restarting stream SHALL therefore stop
while its page is hidden. An attempt SHALL be flagged, so that its answer sends no
news of a session change (capability `live-shards`, "Requests whose answers
are no news"), only when the answer to the attempt before it said that the
session changed, a reconnect of the live connection ended that attempt, and
the page stayed shown until the new request leaves, also while the connection
opens: the stream's own loop. A reconnect alone, the server's at the
connection's maximum age too, a loss, a shutdown or a hidden page SHALL leave
it unflagged, as is the first attempt.

#### Scenario: Hidden while open
- **WHEN** an attached restarting stream's page is hidden and shown again
- **THEN** the stream ends while hidden, attaches again when shown, and `Failed()` stays empty without `templstack:error`

#### Scenario: A start that ends its own connection
- **WHEN** each attach of a stream makes the connection's planned end at once
- **THEN** the attempts come after 1, 2, 4 seconds and so on, never in a loop

#### Scenario: Names changed in place
- **WHEN** the page's live names change while a restarting stream is attached
- **THEN** the stream keeps its run and its attach

#### Scenario: Which attaches are flagged
- **WHEN** a restarting stream's attach is answered and its connection ends six ways: a `["reconnect"]` after an answer without `X-Templstack-Live`; after one with it, a `["reconnect"]`, then the same with the page hidden during the wait, or while the new connection opens; the page hidden at the end; a lost connection
- **THEN** only the second case's next attach is flagged (`browser/test/stream.attach.test.mjs`: `an attach is marked as caused by news only after one that told of a session change`)

#### Scenario: The flag is of one attach
- **WHEN** the flagged attach is answered without `X-Templstack-Live` and a `["reconnect"]` ends it
- **THEN** the attach after it is not flagged (`stream.attach.test.mjs`: `an attach is marked as caused by news only after one that told of a session change`)

#### Scenario: An attach that cuts itself off
- **WHEN** each attach's answer says the session changed, in two tabs
- **THEN** each tab's first attach sends news and none that follows does, the streams attaching again while the live parts rest (`browser/test/sessionNews.causes.test.mjs`: `a restarting stream that its own attach cuts off sends no news for attaching again`)
