## ADDED Requirements

### Requirement: Registering the error hook
`ui.OnError(hook)` SHALL make `hook` the program's one error hook. A second
registration SHALL panic with a message that names `ui.OnError`, and so SHALL
a nil hook. Registration SHALL be safe for concurrent use with requests that
are being served.

#### Scenario: One hook
- **WHEN** a program calls `ui.OnError(report)` once and a page panics
- **THEN** `report` is called once for that request

#### Scenario: Second registration
- **WHEN** a program calls `ui.OnError` a second time
- **THEN** the call panics and the message names `ui.OnError`

#### Scenario: Nil hook
- **WHEN** a program calls `ui.OnError(nil)`
- **THEN** the call panics

### Requirement: Page failures reach the error hook
The error hook SHALL be told of every failure the framework logs at level
error for a page request, once per log line and in the order of the log: a
page, layout or Go page function that returns an error or panics (kind
`page`), an error page or a layout around it that returns an error or panics
(kind `error page`), a refused redirect destination, and a status outside
400 to 599 given to `ui.Fail`. The log SHALL hold the same lines with and
without a hook.

#### Scenario: Panicking page
- **WHEN** a page's component panics with `boom` and the error page renders with 500
- **THEN** the hook is told once, with kind `page`, an empty name, status 500 and the panic value `boom`

#### Scenario: Failing page and failing error page
- **WHEN** a page returns an error, its nearest error page panics, and the next error page up renders
- **THEN** the hook is told twice, first with kind `page`, then with kind `error page`, both with status 500

#### Scenario: Refused destination
- **WHEN** a page renders `@ui.Redirect("//evil.example")`
- **THEN** the answer is 500 and the hook is told once, with kind `page`, status 500 and an error that names the destination

### Requirement: Answers the application chose are not failures
The error hook SHALL NOT be told of a redirect, a status chosen with
`ui.Fail`, `ui.NotFound`, a path that names no page, an error page passed
over because it failed with a chosen status, a render that returns the
context's error once the request's context is done, or a redirect destination
refused for its length alone, which is answered 414 and not logged.

#### Scenario: Chosen status
- **WHEN** a layout renders `@ui.Fail(403)` and the error page renders with 403
- **THEN** the hook is not told

#### Scenario: Redirect
- **WHEN** a page renders `@ui.Redirect("/signin")`
- **THEN** the hook is not told

#### Scenario: Client gone during the render
- **WHEN** the client goes away while a page renders and the page returns the context's error
- **THEN** the hook is not told, the failure is logged at debug level, and no error page is tried

#### Scenario: Unknown path
- **WHEN** a path that names no page is requested and the error page renders with 404
- **THEN** the hook is not told

#### Scenario: Destination made too long by the visitor
- **WHEN** a guard redirects to `/signin?next=` followed by a request URI of 4100 bytes
- **THEN** the answer is 414 without `Location`, nothing is logged and the hook is not told

### Requirement: What a failure holds
A failure SHALL hold its kind (`page`, `error page`, `procedure`, `shard`,
`stream` or `middleware`), the name of the procedure, shard or stream (empty
otherwise), the status of the answer, the
error as the log writes it, the value of a panic (none for an error), and a
panic's stack as the log writes it: one function and file:line per frame,
without argument values (empty for an error). An error carried by a panic
SHALL be reachable from the failure's error with `errors.Is` and `errors.As`.

#### Scenario: Panic with an error value
- **WHEN** a page panics with `context.DeadlineExceeded`
- **THEN** `errors.Is(f.Err, context.DeadlineExceeded)` is true, `f.Panic` is that error and `f.Stack` names the panicking function

#### Scenario: No argument values in the stack
- **WHEN** a Go page function called with the path value `secret` panics
- **THEN** neither the stack of the failure nor the log contains `secret`

#### Scenario: Panic in an Effect's value
- **WHEN** the value expression of an `Effect` panics while the page renders
- **THEN** the failure's error names the binding and the value, and its panic value and stack are empty

#### Scenario: Error, not a panic
- **WHEN** a component returns an error
- **THEN** the failure's panic value is none and its stack is empty

### Requirement: The error hook runs after the answer
The error hook SHALL be called after the whole answer is written, before the
framework's outermost handler (`Assets`, a page, a route's middleware chain,
a path rule's redirect) returns, with the request at the place of the
failure. It SHALL receive no means to write the answer, and the answer
(status, headers and body) SHALL be the same with and without a hook. The
hook MAY be called by several requests at the same time.

#### Scenario: Answer complete before the hook
- **WHEN** a page fails and the hook records the response writer's state when it is called
- **THEN** the status and the whole body of the error page were already written

#### Scenario: Same answer with and without a hook
- **WHEN** the same failing page is requested once without a hook and once with one
- **THEN** both answers have the same status, headers and body

#### Scenario: Values from middleware
- **WHEN** a handler around the page puts a request ID in the request's context and the page fails
- **THEN** the hook reads that request ID from `r.Context()`

#### Scenario: No cookie from the hook
- **WHEN** the hook calls `ui.SetCookie` with the request's context
- **THEN** the call panics, the panic is logged as the hook's, and the answer carries no `Set-Cookie`

### Requirement: A failing error hook
A panic in the error hook SHALL be recovered and logged once with its value
and stack, SHALL NOT be reported to the hook, and SHALL NOT change the
answer. A later failure of the same request SHALL still be reported.

#### Scenario: Hook panics
- **WHEN** the hook panics while it is told of a failed page
- **THEN** the client receives the error page with 500 and the log names the hook's panic

#### Scenario: Two failures, first report panics
- **WHEN** a page and its error page fail and the hook panics on the first report
- **THEN** the hook is still called for the second
