## MODIFIED Requirements

### Requirement: Emitted events are dispatched on the window
The runtime SHALL dispatch each event of a call's `X-Templstack-Emit` header
on the page's window, in order, as a custom event that does not bubble, with
the detail text. For a 200 answer it SHALL do so after the result decoded,
after the call's pending state and policy turn ended, and before the call
resolves; for a redirect answer after the destination is shown in place. It
SHALL dispatch none for another status, none for a redirect whose own page
was not shown because another navigation took its place ("A redirect whose
place another navigation takes", capability `procedures`), and none for a
call that was dropped, replaced or whose page part was released.

#### Scenario: Before the handler resumes
- **WHEN** a handler runs `n.Set(save.Call(1))` and the answer emits `app:toast`
- **THEN** the window listeners of `app:toast` have run when `n` is set

#### Scenario: After the bookkeeping
- **WHEN** a window listener of an event emitted by a `drop` procedure's answer reads its pending state and calls it again
- **THEN** it reads not pending and the new call is sent

#### Scenario: After a redirect
- **WHEN** a call is answered with a redirect and an emitted `app:toast`
- **THEN** the event is dispatched after the destination is shown

#### Scenario: Failed call
- **WHEN** an answer with status 500 carries the header
- **THEN** no event is dispatched

#### Scenario: Another navigation's page
- **WHEN** a call is answered with a redirect and an event, and another navigation's page is shown in place of the redirect's
- **THEN** no event is dispatched (`browser/test/redirectSuperseded.test.mjs`: `<driver>, procedure: the page of the navigation that took its place gets none of its events`, `history, procedure: a page shown while the redirect's waits in its view transition gets none of its events`)

### Requirement: Stream redirects and pending state
A stream answered with a redirect SHALL be followed as a call's redirect, but
for one that another tab's news led to: a restarting stream whose live
connection the news ended, also by a names update that its content caused and
the server refused, with no loss, shutdown or hidden page since (an attempt
for the news that the server answered below 500 is no loss), or a
stream an `Effect` starts while such an answer is put in place. Its redirect SHALL NOT be followed and the handler stops
("What only another tab's news makes a tab ask never navigates it", capability `live-shards`).
`Pending()` SHALL be `true` while a stream runs and, after a followed
redirect, as long as after a call's ("Redirected calls in the browser",
capability `procedures`).

#### Scenario: Redirect
- **WHEN** a stream answers 204 with `X-Templstack-Redirect: /login`
- **THEN** the runtime follows `/login` and the handler stops without a report

#### Scenario: A stream news cut
- **WHEN** news ended the live connection of a restarting stream and its next request is answered 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates and the handler stops without a report (`browser/test/stream.attach.test.mjs`: `a stream whose redirect was not followed starts anew by the visitor, and follows then`)

#### Scenario: An attempt the server answered is no loss
- **WHEN** news ended the live connection of a restarting stream, the next attempt is answered with a redirect, and the stream's next request is answered 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates (`browser/test/stream.attach.test.mjs`: `a stream that news cut is followed once the connection was lost meanwhile`)
