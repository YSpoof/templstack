## MODIFIED Requirements

### Requirement: Dropping calls
With the policy `drop` a call made while a call of the procedure is under way
on the page SHALL NOT be sent. The policy SHALL be kept per procedure, not
per arguments: the second of two calls with different arguments, made in a
row, SHALL be dropped.

#### Scenario: Dropped double click
- **WHEN** a button calls `pay`, declared with `ui.Drop`, and is clicked twice before the first answer arrives
- **THEN** one request is sent and the first click's handler gets the result

#### Scenario: Two different arguments
- **WHEN** one button calls a `ui.Drop` procedure with `2` and another with `3`, and both are clicked in a row before the first answer
- **THEN** only the call with `2` is sent, and the page ends on `2` once it answers (`browser/test/runtime.policy.test.mjs` `drop sends the first of two calls with different arguments, latest the last`)

### Requirement: Latest call wins
With the policy `latest` a new call SHALL be sent at once and the request of
the call under way SHALL be aborted; that call's answer, result or redirect,
SHALL be ignored. A new call with other arguments SHALL replace the one under
way as one with the same arguments does.

#### Scenario: Replaced search
- **WHEN** an input handler calls `search`, declared with `ui.Latest`, for `a` and then for `ab` before the first answer arrives
- **THEN** the request for `a` is aborted, and only the result for `ab` reaches a handler

#### Scenario: Two different arguments
- **WHEN** one button calls a `ui.Latest` procedure with `2` and another with `3`, and both are clicked in a row
- **THEN** both are sent, and once the call with `3` answers the page ends on `3` (`browser/test/runtime.policy.test.mjs` `drop sends the first of two calls with different arguments, latest the last`)
