## MODIFIED Requirements

### Requirement: Stream redirects and pending state
A stream answered with a redirect SHALL be followed as a call's redirect, but
for one that another tab's news led to: a restarting stream whose live
connection the news ended, also by a names update that its content caused and
the server refused, with no loss, shutdown or hidden page since (an attempt
for the news that the server answered below 500 is no loss), or a
stream an `Effect` starts while such an answer is put in place. Its redirect SHALL NOT be followed and the handler stops
("What only another tab's news makes a tab ask never navigates it", capability `live-shards`).
`Pending()` SHALL be `true` while a stream runs.

#### Scenario: Redirect
- **WHEN** a stream answers 204 with `X-Templstack-Redirect: /login`
- **THEN** the runtime follows `/login` and the handler stops without a report

#### Scenario: A stream news cut
- **WHEN** news ended the live connection of a restarting stream and its next request is answered 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates and the handler stops without a report (`browser/test/stream.attach.test.mjs`: `a stream whose redirect was not followed starts anew by the visitor, and follows then`)

#### Scenario: An attempt the server answered is no loss
- **WHEN** news ended the live connection of a restarting stream, the next attempt is answered with a redirect, and the stream's next request is answered 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates (`browser/test/stream.attach.test.mjs`: `a stream that news cut is followed once the connection was lost meanwhile`)
