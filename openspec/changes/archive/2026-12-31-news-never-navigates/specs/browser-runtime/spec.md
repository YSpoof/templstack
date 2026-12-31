## MODIFIED Requirements

### Requirement: Stream redirects and pending state
A stream answered with a redirect SHALL be followed as a call's redirect, but
for one that another tab's news led to: a restarting stream whose live
connection the news ended, with no loss, shutdown or hidden page since, or a
stream an `Effect` starts while such an answer is put in place. Its redirect SHALL NOT be followed and the handler stops
("What only another tab's news makes a tab ask never navigates it", capability `live-shards`).
`Pending()` SHALL be `true` while a stream runs.

#### Scenario: Redirect
- **WHEN** a stream answers 204 with `X-Templstack-Redirect: /login`
- **THEN** the runtime follows `/login` and the handler stops without a report

#### Scenario: A stream news cut
- **WHEN** news ended the live connection of a restarting stream and its next request is answered 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates and the handler stops without a report (`browser/test/stream.attach.test.mjs`: `a stream whose redirect was not followed starts anew by the visitor, and follows then`)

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
- **THEN** only the second case's next attach is flagged (`browser/test/stream.attach.test.mjs`: `an attach is mute (its answer is no news of a session change) only after one that told of a change`)

#### Scenario: The flag is of one attach
- **WHEN** the flagged attach is answered without `X-Templstack-Live` and a `["reconnect"]` ends it
- **THEN** the attach after it is not flagged (`stream.attach.test.mjs`: `an attach is mute (its answer is no news of a session change) only after one that told of a change`)

#### Scenario: An attach that cuts itself off
- **WHEN** each attach's answer says the session changed, in two tabs
- **THEN** each tab's first attach sends news and none that follows does, the streams attaching again while the live parts rest (`browser/test/sessionNews.causes.test.mjs`: `a restarting stream that its own attach cuts off sends no news for attaching again`)

### Requirement: Falling back to a direct stream
An attempt SHALL read the stream directly, as before, when the live
connection is capped (429, 503) or refused, or the attach is answered
`full`; on `stale` it SHALL make the connection again and attach once more,
and on a second `stale` read directly. When another tab's news
ended the connection meanwhile, a `stale` or `full` answer SHALL end the
attempt as that connection's planned end instead: the news makes the
connection again, and the attempt that follows rides it.

#### Scenario: Full server
- **WHEN** the live connection is answered 503 and a restarting stream starts
- **THEN** the stream's request carries no attach header and its values arrive in its own answer

#### Scenario: Stale or full after news
- **WHEN** news ended the connection of an attach that is then answered `stale` or `full`
- **THEN** the stream makes no connection of its own and attaches again on the one the news made (`browser/test/stream.attach.test.mjs`: `an attach that news left without its connection is not followed, whatever its own answer`)
