## ADDED Requirements

### Requirement: Ping frames
A `["ping"]` frame SHALL be skipped: it reaches no function, is no failure
and may come before, between and after value frames, but not after the last
frame.

#### Scenario: Ping between values
- **WHEN** a stream sends a value, `["ping"]`, a value and `["end"]`
- **THEN** the function gets the two values and the statements after `Each` run

### Requirement: Restarting a stream
For a stream whose payload entry carries `restart`, `Each` SHALL start the
stream again after it ended or failed, after a wait of 1 s doubled per
attempt up to 30 s, plus a random part of at most a tenth. An attempt whose
answer stayed open 30 s or more SHALL bring the wait back to 1 s. A wait that
ends while the document is hidden SHALL last until it is shown. `Each` of
such a stream SHALL resolve only when the redirect it is answered with is
followed.

#### Scenario: Server ends the stream
- **WHEN** a restarting stream sends `a` and `["end"]`, and its second attempt sends `b`
- **THEN** the function gets `a`, a second request goes out after 1 s, the function gets `b`, and the statements after `Each` do not run

#### Scenario: Failures in a row
- **WHEN** every attempt of a restarting stream fails with status 500
- **THEN** the attempts go out 1, 2, 4, 8, 16, 30 and 30 seconds apart

#### Scenario: Long attempt
- **WHEN** an attempt stayed open 40 seconds after earlier failures, and then fails
- **THEN** the next attempt goes out after 1 s

#### Scenario: Hidden document
- **WHEN** the wait before an attempt ends while the document is hidden
- **THEN** no request goes out until the document is shown, and then one does at once

### Requirement: A restarting stream stops for good
A restarting stream SHALL NOT start again once the handler's part of the
page was released, a newer `Each` replaced it by its policy, its answer was
a redirect, the function of `Each` threw, or the answer was a 4xx other than
408 and 429; the last stops the handler at `Each` as a failure, the others
as for a stream that does not restart.

#### Scenario: Released while waiting
- **WHEN** the page part of a restarting stream is released during the wait
- **THEN** no request goes out and the handler stops without a report

#### Scenario: Replaced
- **WHEN** `Each` of a restarting stream with the policy `latest` runs again during the wait
- **THEN** only the new `Each` sends requests

#### Scenario: Refused
- **WHEN** an attempt of a restarting stream is answered 403
- **THEN** no attempt follows, `Failed()` is `status 403`, `Pending()` is false and the handler stops

#### Scenario: Page of another build
- **WHEN** an attempt is answered 412 naming another build
- **THEN** the page reloads once and no attempt follows; a page the visitor kept stops with `Failed()` `stale page`

### Requirement: State of a restarting stream
`Pending()` SHALL be true from the first attempt until the stream stops for
good. `Failed()` SHALL show the short text of the last failed attempt from
its failure until an answer of a later attempt opens as a stream, then the
empty string. `templstack:error` SHALL be dispatched once for each run of
failed attempts: for the first failure after the stream opened, or for the
first attempt, and not for the attempts that fail after it.

#### Scenario: State before the event
- **WHEN** `templstack:error` reaches a listener for an attempt that failed
- **THEN** `Failed()` already shows that attempt's failure

#### Scenario: Failing then open
- **WHEN** a restarting stream fails twice with status 503 and then opens
- **THEN** `Failed()` is `status 503` during both waits, `Pending()` is true throughout, one `templstack:error` was dispatched, and `Failed()` is empty once the third answer opens

### Requirement: A restarting stream at the server's end
A `["shutdown"]` frame SHALL end a stream that does not restart as a failure
(`stream failed`). A restarting stream SHALL start again without
`templstack:error` and with `Failed()` unchanged, after a wait spread
uniformly over 0 to 5 seconds, its later waits counted from 1 second; a
failure of an attempt after it SHALL follow the rule of runs of failures.

#### Scenario: Server restarted
- **WHEN** an open restarting stream gets `["shutdown"]`
- **THEN** no `templstack:error` is dispatched, `Failed()` stays empty, and the next attempt goes out within 5 seconds

#### Scenario: Stream without restart
- **WHEN** a stream that does not restart gets `["shutdown"]`
- **THEN** `Failed()` is `stream failed` and the handler stops at `Each`

### Requirement: Busy mark of a restarting stream
A restarting stream SHALL count toward the page's busy mark only while an
attempt connects, from its request until its answer opens as a stream or
fails; not while the answer stays open, and not during a wait.

#### Scenario: Open restarting stream
- **WHEN** a restarting stream's answer opens and stays open for a minute
- **THEN** the `html` element does not carry `data-templstack-busy` during that minute

#### Scenario: Attempt not answered yet
- **WHEN** an attempt's request has had no answer for 15 seconds, its function waiting before its first value
- **THEN** the `html` element carries `data-templstack-busy` and `Failed()` shows the last failure until the answer arrives

#### Scenario: Waiting restarting stream
- **WHEN** a restarting stream waits 30 s before its next attempt
- **THEN** the `html` element does not carry `data-templstack-busy` during the wait
