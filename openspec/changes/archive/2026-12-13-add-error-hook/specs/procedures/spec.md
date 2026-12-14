## ADDED Requirements

### Requirement: Procedure failures reach the error hook
The error hook SHALL be told, after the answer is written, of a procedure
that panics, whose result fails to encode, whose redirect destination is
refused, or that gives `cx.Fail` a status outside 400 to 599: kind
`procedure`, the procedure's name, status 500. It SHALL NOT be told of a
result, a redirect, a status chosen with `cx.Fail`, or a refused call (400,
403, 404, 405, 413, 415). Nothing of the failure SHALL reach the browser
beyond what the answer holds without a hook.

#### Scenario: Panicking procedure
- **WHEN** `hello.sign` panics with `boom`
- **THEN** the answer is 500 without `boom`, and the hook is told once with kind `procedure`, name `hello.sign`, status 500 and the panic value `boom`

#### Scenario: Chosen status
- **WHEN** a procedure calls `cx.Fail(409)`
- **THEN** the answer is 409 and the hook is not told

#### Scenario: Refused call
- **WHEN** a call arrives without `X-Templstack-Request: 1`, or with a body that does not decode
- **THEN** the answer is 403 or 400 and the hook is not told

#### Scenario: Refused destination
- **WHEN** a procedure calls `cx.Redirect("javascript:alert(1)")`
- **THEN** the answer is 500 and the hook is told once with kind `procedure` and an error that names the destination

#### Scenario: Arguments stay out of the report
- **WHEN** a procedure called with the text `secret` panics
- **THEN** neither the failure's error nor its stack contains `secret`

### Requirement: Stream failures reach the error hook
The error hook SHALL be told, after the answer ends, of every stream failure
the framework logs, with kind `stream`, the stream's name and the status of
the answer: 500 before the first frame, 200 once the answer is a stream that
ends with `["fail"]`. It SHALL NOT be told of a stream whose client went
away, a redirect or a chosen status before the first frame, or a refused
stream request.

#### Scenario: Panic before the first frame
- **WHEN** stream `hello.ticks` panics before it sends a value
- **THEN** the answer is 500 and the hook is told once with kind `stream`, name `hello.ticks`, status 500 and the panic value

#### Scenario: Failure after the first frame
- **WHEN** a stream sends one value and then returns an error, breaks a limit, redirects or calls `cx.Fail(409)`
- **THEN** the answer ends with `["fail"]` and the hook is told once with kind `stream` and status 200

#### Scenario: Function that outlives its limit
- **WHEN** a stream's function ignores its context past its duration and the grace, its client still there
- **THEN** the hook is told once with kind `stream` and status 200

#### Scenario: Function slow to notice the client left
- **WHEN** the client of a stream goes away and the function, ignoring its context, outlives the grace
- **THEN** the hook is not told and the log holds the line at debug level only

#### Scenario: Client gone
- **WHEN** the client of a stream goes away and the function returns
- **THEN** the hook is not told

#### Scenario: Chosen status before the first frame
- **WHEN** a stream calls `cx.Fail(409)` before it sends a value
- **THEN** the answer is 409 and the hook is not told
