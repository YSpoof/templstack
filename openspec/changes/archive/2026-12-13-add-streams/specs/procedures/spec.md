## ADDED Requirements

### Requirement: Declaring a stream
`ui.NewStream0` to `ui.NewStream3` SHALL create a stream from a name unique
among procedures and streams and a function that takes `*ui.Cx`, zero to
three arguments and `send func(V) error`, and returns an error. Options SHALL
be at most one call policy and at most one `ui.StreamLimits`; anything else
SHALL panic at start-up naming the stream.

#### Scenario: Declared at package level
- **WHEN** a package declares `var feed = ui.NewStream1("app.feed", feedFn, ui.Latest)`
- **THEN** the program has a stream endpoint for `app.feed`

#### Scenario: Name of a procedure
- **WHEN** a stream is declared with the name of a procedure
- **THEN** the program panics while starting, naming it

### Requirement: Default policy of a stream
A stream declared without a call policy SHALL have the policy `ui.Latest`,
written in its payload entry as `[name, "latest"]`; `ui.Overlap` SHALL apply
only when declared, written as the name alone.

#### Scenario: Default policy of a stream
- **WHEN** a package declares a stream without a policy
- **THEN** its payload entry is `["app.feed","latest"]`, and a new `Each` aborts the one under way

#### Scenario: Overlap declared
- **WHEN** a package declares a stream with `ui.Overlap`
- **THEN** its payload entry is `"app.feed"`

### Requirement: The stream endpoint checks requests as a call
`POST /_templstack/stream/NAME` SHALL pass the checks of the call endpoint
through the same function, with the same statuses, before the function
runs. The stream endpoint SHALL answer 404 for a procedure's name and the
call endpoint 404 for a stream's name.

#### Scenario: Missing header
- **WHEN** a stream request arrives without `X-Templstack-Request`
- **THEN** the response has status 403 and the function does not run

#### Scenario: Procedure name
- **WHEN** a stream request names a procedure
- **THEN** the response has status 404

### Requirement: Stream framing
A stream SHALL answer 200 with `application/x-ndjson`, `Cache-Control:
no-store` and `X-Accel-Buffering: no`, one JSON array per line:
`["value", TYPE, VALUE]` per value, then `["end"]` when the function
returned `nil` or `["fail"]` when it failed. Each frame SHALL be flushed when
written, with a write deadline per frame.

#### Scenario: Three rows
- **WHEN** a stream sends three values and returns `nil`
- **THEN** the body holds three value frames and `["end"]`, in order

#### Scenario: Error after a value
- **WHEN** a stream sends a value and returns an error holding `secret`
- **THEN** the body ends with `["fail"]`, does not hold `secret`, and the log does

### Requirement: Stream limits
A stream SHALL end with `["fail"]`, logged, when it runs past its duration,
sends more values than its limit, or a frame over its byte limit; `send`
SHALL return an error from then on and the request's context SHALL be
cancelled. The defaults SHALL be 5 minutes, 10000 values and 1 MiB per frame,
which is also the maximum.

#### Scenario: Duration over
- **WHEN** a stream with `ui.StreamLimits{Duration: time.Second}` keeps sending past one second
- **THEN** `send` returns an error and the body ends with `["fail"]`

#### Scenario: Value over the byte limit
- **WHEN** a stream sends a value whose frame exceeds its byte limit
- **THEN** `send` returns an error, the value is not written and the body ends with `["fail"]`

### Requirement: A client that went away stops the stream
When the client goes away, the request's context SHALL be cancelled and
`send` SHALL return an error.

#### Scenario: Aborted request
- **WHEN** the browser aborts a stream request
- **THEN** the next `send` returns an error

### Requirement: Redirects and panics in a stream
Before the first frame a stream SHALL answer a redirect and a panic as a
call does (204 with `X-Templstack-Redirect`, 500). After the first frame a
redirect SHALL be refused and logged, and a panic logged; both SHALL end the
stream with `["fail"]`. `cx.Emit` in a stream SHALL end it as failed, logged.

#### Scenario: Redirect before a value
- **WHEN** a stream calls `cx.Redirect("/login")` and returns before sending
- **THEN** the answer is 204 with `X-Templstack-Redirect: /login`

#### Scenario: Redirect after a value
- **WHEN** a stream sends a value and then calls `cx.Redirect("/login")` and returns
- **THEN** the body ends with `["fail"]` and the log names the refused redirect
