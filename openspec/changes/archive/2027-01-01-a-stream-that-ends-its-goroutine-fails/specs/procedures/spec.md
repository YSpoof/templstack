## MODIFIED Requirements

### Requirement: Redirects and panics in a stream
Before the first frame a stream SHALL answer a panic as a call does (500),
and, while the request's context is not done, a redirect as a call does
(204 with `X-Templstack-Redirect`). After the first frame a
redirect SHALL be refused and logged, and a panic logged; both SHALL end the
stream with `["fail"]`. `cx.Emit` in a stream SHALL end it as failed, logged.

A function that ends its goroutine (`runtime.Goexit`, which `t.FailNow`
calls) SHALL fail its stream as one that panics: 500 before the first frame,
else `["fail"]`, on the live connection `["fail", ID]`, and the program SHALL
serve on. The log SHALL hold it in one line and the error hook SHALL be told
of it, with neither a panic value nor a stack. So SHALL `panic(nil)` in a
program that runs with `GODEBUG=panicnil=1`. A panic in a deferred call of the
function that runs after `runtime.Goexit` SHALL be the failure logged and
told, with its value and stack.

#### Scenario: Redirect before a value
- **WHEN** a stream calls `cx.Redirect("/login")` and returns before sending
- **THEN** the answer is 204 with `X-Templstack-Redirect: /login`

#### Scenario: Redirect after a value
- **WHEN** a stream sends a value and then calls `cx.Redirect("/login")` and returns
- **THEN** the body ends with `["fail"]` and the log names the refused redirect

#### Scenario: A goroutine ended before a value
- **WHEN** a stream, in its own answer and attached to the live connection, calls `runtime.Goexit` before it sends
- **THEN** each answers 500 (`ui` `TestGoexitStreamBeforeValue`)

#### Scenario: A goroutine ended after a value
- **WHEN** a stream in its own answer sends a value and calls `runtime.Goexit`
- **THEN** the body ends with `["fail"]`, the log holds `ui: stream failed` once, with the stream's name and `runtime.Goexit`, and the hook is told once with kind `stream`, status 200, an error and no panic value (`ui` `TestGoexitStreamTold`)

#### Scenario: A goroutine ended after a value on the connection
- **WHEN** an attached stream sends a value and calls `runtime.Goexit`
- **THEN** the connection receives the value and `["fail", ID]`, and the next stream attaches (`ui` `TestGoexitAttached`)

#### Scenario: A panic in a deferred call after the goroutine ended
- **WHEN** a stream sends a value and calls `runtime.Goexit`, and a deferred call of it panics
- **THEN** the body ends with `["fail"]`, the log holds the panic in the one line of the failure, and the hook is told once with that panic value (`ui` `TestGoexitThenPanic`)

#### Scenario: A nil panic
- **WHEN** in a program that runs with `GODEBUG=panicnil=1` an attached stream sends a value and calls `panic(nil)`
- **THEN** the connection receives `["fail", ID]` and the log holds `ui: stream failed` once, naming `panicnil` (`ui` `TestStreamPanicsNil`)

### Requirement: Stream failures reach the error hook
The error hook SHALL be told, after the answer ends, of every stream failure
the framework logs, with kind `stream`, the stream's name and the status of
the answer: 500 before the first frame (503 for a direct stream's own error
on an ended request, "A stream whose context ended before its first
frame"), 200 once the answer is a stream that
ends with `["fail"]`. It SHALL NOT be told of a stream whose client went
away, a redirect or a chosen status before the first frame, or a refused
stream request.

An attached stream that failed after its attach request was answered has no
answer left to end: its hook SHALL be told on the stream's own goroutine. A
hook that ends that goroutine (`runtime.Goexit`) SHALL NOT keep the stream's
last frame from the page. Not guaranteed: a failure before the first frame is
told on the request's goroutine, so a hook that ends it there closes the
connection with the 500 unsent.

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

#### Scenario: A hook that ends an attached stream's goroutine
- **WHEN** the error hook calls `runtime.Goexit`, and an attached stream panics after its attach request was answered
- **THEN** the connection receives the value sent before and `["fail", ID]` (`ui` `TestGoexitHookOfAttached`)

## ADDED Requirements

### Requirement: A panic beside a stream's function does not end the program
A panic of the application's code outside the stream's function, on the
goroutine of an attached stream or on that of a stream's ping (a log handler
that panics, a wrapped writer that panics on a frame), SHALL NOT end the
program. The stream SHALL end as failed, its ID free again, and the page SHALL
get `["fail"]`, on the live connection `["fail", ID]`, where the connection
takes it; a writer that panics on that frame too leaves the page without it.
One line with the stream's name, the panic value and its stack SHALL go to
standard error, not through the logger. A writer that ends the ping's
goroutine (`runtime.Goexit`), or panics with nil, SHALL count as one that
panics there, and a panic value whose own text panics SHALL NOT end the
program either (neither has a test). Not guaranteed: a failure whose log
line panicked is not told to the error hook.

#### Scenario: A log handler that panics
- **WHEN** the log handler panics on the line of an attached stream's failure
- **THEN** the connection receives `["fail", ID]`, standard error holds the line, and the next stream attaches (`ui` `TestStreamLogPanics`)

#### Scenario: A writer that panics once
- **WHEN** a middleware's writer panics on the `["end", ID]` frame of an attached stream
- **THEN** the connection receives `["fail", ID]` and standard error holds the line (`ui` `TestStreamWriterPanicsOnce`)

#### Scenario: A writer that panics each time
- **WHEN** a middleware's writer panics on each `["fail", ID]` frame of a stream
- **THEN** the page gets no last frame, the ID can be attached again, the program serves on and standard error holds the line (`ui` `TestStreamWriterPanicsAlways`)

#### Scenario: A ping that panics
- **WHEN** a middleware's writer panics on the `["ping"]` frame of a stream whose function waits for its context
- **THEN** the context is cancelled, the body is `["fail"]` and standard error holds the line (`ui` `TestStreamPingPanics`)
