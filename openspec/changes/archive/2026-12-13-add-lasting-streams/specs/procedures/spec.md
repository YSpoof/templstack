## MODIFIED Requirements

### Requirement: Declaring a stream
`ui.NewStream0` to `ui.NewStream3` SHALL create a stream from a name unique
among procedures and streams and a function that takes `*ui.Cx`, zero to
three arguments and `send func(V) error`, and returns an error. Options SHALL
be at most one call policy, at most one `ui.StreamLimits` and at most one
`ui.Restart`; anything else, and `ui.Restart` with `ui.Queue`, SHALL panic at
start-up naming the stream.

#### Scenario: Declared at package level
- **WHEN** a package declares `var feed = ui.NewStream1("app.feed", feedFn, ui.Latest)`
- **THEN** the program has a stream endpoint for `app.feed`

#### Scenario: Name of a procedure
- **WHEN** a stream is declared with the name of a procedure
- **THEN** the program panics while starting, naming it

#### Scenario: Restart with a queue
- **WHEN** a stream is declared with `ui.Queue, ui.Restart`
- **THEN** the program panics while starting, naming the stream

### Requirement: Stream framing
A stream SHALL answer 200 with `application/x-ndjson`, `Cache-Control:
no-store` and `X-Accel-Buffering: no`, one JSON array per line:
`["value", TYPE, VALUE]` per value, `["ping"]` after 15 s without a frame,
then `["end"]` (returned `nil`), `["fail"]` (failed) or `["shutdown"]` (the
server's shutdown), as `browser/testdata/procedures.json` pins them. Each
frame SHALL be flushed, with a write deadline; a ping before the first value
SHALL start the answer.

#### Scenario: Three rows
- **WHEN** a stream sends three values and returns `nil`
- **THEN** the body holds three value frames and `["end"]`, in order

#### Scenario: Error after a value
- **WHEN** a stream sends a value and returns an error holding `secret`
- **THEN** the body ends with `["fail"]`, does not hold `secret`, and the log does

#### Scenario: Idle stream
- **WHEN** a stream sends one value and then waits 40 seconds before it returns `nil`
- **THEN** the body holds the value frame, two `["ping"]` frames and `["end"]`

### Requirement: Stream limits
A stream SHALL end with `["fail"]`, logged, when it runs past its duration,
sends more values than its limit, or a frame over its byte limit; `send`
SHALL return an error from then on and the request's context SHALL be
cancelled. The defaults SHALL be 5 minutes, 10000 values and 1 MiB per frame,
which is also the maximum. `ui.NoLimit` as `Duration` or `Values` SHALL lift
that limit; for `ValueBytes`, and any other negative value, it SHALL panic.

#### Scenario: Duration over
- **WHEN** a stream with `ui.StreamLimits{Duration: time.Second}` keeps sending past one second
- **THEN** `send` returns an error and the body ends with `["fail"]`

#### Scenario: Value over the byte limit
- **WHEN** a stream sends a value whose frame exceeds its byte limit
- **THEN** `send` returns an error, the value is not written and the body ends with `["fail"]`

#### Scenario: No time limit
- **WHEN** a stream with `ui.StreamLimits{Duration: ui.NoLimit}` sends ten values 50 seconds apart and returns `nil`
- **THEN** every `send` succeeds, three `["ping"]` frames precede each value and the body ends with `["end"]`

#### Scenario: No limit on the frame size
- **WHEN** a stream is declared with `ui.StreamLimits{ValueBytes: ui.NoLimit}`
- **THEN** the program panics while starting, naming the stream

## ADDED Requirements

### Requirement: Streams end at shutdown
When the server of a stream starts `Shutdown`, or had started it when the
stream begins, its context SHALL be cancelled and `send` SHALL fail; the
answer SHALL end with `["shutdown"]`, logged at debug level and not told to
the error hook, also when the function outlives the grace. A function that
returned before SHALL end as it returned. A server SHALL be registered at its
first request through the framework's assets handler.

#### Scenario: Shutdown with an open stream
- **WHEN** a server with an open stream declared with `ui.StreamLimits{Duration: ui.NoLimit}` is shut down
- **THEN** `Shutdown` returns within a second, the function's context is cancelled and the body ends with `["shutdown"]`

#### Scenario: Function that ignores its context
- **WHEN** a stream's function ignores its context while its server shuts down
- **THEN** after the grace the body ends with `["shutdown"]` and the error hook is not told

#### Scenario: Stream after the shutdown began
- **WHEN** a stream starts on a server whose shutdown began after an earlier request
- **THEN** it ends at once with `["shutdown"]`

#### Scenario: Function returned first
- **WHEN** the shutdown begins after a stream's function returned `nil`
- **THEN** the body ends with `["end"]`

### Requirement: Read timeout and streams
A server's `ReadTimeout` SHALL NOT cut a stream that stays open longer, over
HTTP/1.1 or HTTP/2: the stream's body is read before its function runs.

#### Scenario: Short read timeout
- **WHEN** a server with a `ReadTimeout` of 200 ms serves a stream that sends a value after one second
- **THEN** the value arrives and the function's context was not cancelled

### Requirement: Frame write deadline
The write deadline of a frame SHALL bound its write and be cleared once it
is written, over HTTP/1.1 and HTTP/2: a client that stops reading is
dropped, and a stream that writes nothing for longer is not cut.

#### Scenario: Quiet stream over HTTP/2
- **WHEN** a stream served over HTTP/2 sends a value, waits longer than the write deadline of a frame and sends another
- **THEN** both values and `["end"]` arrive and the function's context was not cancelled

#### Scenario: Client that never reads over HTTP/2
- **WHEN** a client over HTTP/2 opens a stream that sends large values and never reads
- **THEN** a write fails at its deadline and `send` returns an error

### Requirement: Write timeout and streams
A server's `WriteTimeout` SHALL NOT cut a stream that stays open longer, over
HTTP/1.1 or HTTP/2, behind a response writer that supports write deadlines:
the stream clears it when it starts, and each frame's write has a deadline
of its own.

#### Scenario: Short write timeout over HTTP/2
- **WHEN** a server over HTTP/2 with a `WriteTimeout` of 150 ms serves a stream that sends a value after 400 ms and another 400 ms later
- **THEN** both values and `["end"]` arrive and the function's context was not cancelled

### Requirement: Restart reaches the browser in the payload
The payload entry of a stream declared with `ui.Restart` SHALL be
`[name, policy, "restart"]`, with policy `drop`, `latest` or, for
`ui.Overlap`, `overlap`. A stream without it SHALL keep its entry.

#### Scenario: Restarting stream
- **WHEN** a handler reads `clock`, declared with `ui.Restart` and no policy
- **THEN** its payload entry is `["app.clock","latest","restart"]`

#### Scenario: Restarting stream side by side
- **WHEN** a handler reads `prices`, declared with `ui.Overlap, ui.Restart`
- **THEN** its payload entry is `["app.prices","overlap","restart"]`

#### Scenario: Shared table
- **WHEN** the entries of `restartEntries` in `browser/testdata/procedures.json` are read by the Go and the browser tests
- **THEN** the server writes each valid one for its policy, and the runtime accepts the valid ones and refuses the others
