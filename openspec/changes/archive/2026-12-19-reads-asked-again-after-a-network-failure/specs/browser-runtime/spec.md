## MODIFIED Requirements

### Requirement: Calls of leave handlers survive the release
A procedure call made by a leave handler SHALL NOT be aborted when its page
is released. It SHALL be sent with `keepalive` when its request body fits
64 KiB less the bytes of the page's own `keepalive` calls under way, and as
an ordinary call otherwise; this SHALL be decided before it is sent, and a
call SHALL never be sent a second time because of it: a `keepalive` request
that fails may have reached the server. Once the page is released, the
call's answer SHALL be ignored (no events, no `templstack:error`) and the
handler SHALL stop there without a report; a call not sent yet SHALL NOT be
sent.

#### Scenario: Call answered after the swap
- **WHEN** a leave handler's call answers 5 seconds after the click and the destination was shown after 2
- **THEN** the request is not aborted, the server completes it, and nothing of the old page reacts to the answer

#### Scenario: Keepalive budget used up
- **WHEN** two leave handlers of a page each call with a body of 40 KiB
- **THEN** the first is sent with `keepalive` and the second without, each once (`browser` `navigate.leaveKeepalive.test.mjs`)

#### Scenario: Body over the budget
- **WHEN** a leave handler's call has a body of 70 KiB
- **THEN** it is sent once, without `keepalive` (`browser` `navigate.leaveKeepalive.test.mjs`, `navigate.leave.more.test.mjs`)

#### Scenario: A keepalive call without an answer
- **WHEN** a leave call sent with `keepalive` fails without an answer
- **THEN** it is not sent again and its failure is reported `network` (`browser` `navigate.leaveKeepalive.test.mjs`)

#### Scenario: An ordinary call without an answer
- **WHEN** a click handler's call (not a lasting one) fails without an answer
- **THEN** it is sent once, without `keepalive`, and fails `network` (`browser` `navigate.leaveKeepalive.test.mjs`)
