## MODIFIED Requirements

### Requirement: What a failure holds
A failure SHALL hold its kind (`page`, `error page`, `procedure`, `shard`,
`stream`, `resource`, `form`, `event`, `middleware` or `live`), the name of
the procedure, shard, stream, resource, form or event (empty
otherwise), the status of the answer (for a failure of a function whose
request's context ended, the status `A page render that fails with its
context ended`, `resources`, `single-flight` and `procedures` name, also
where nothing is answered), the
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

### Requirement: A page render that fails with its context ended
A page render that fails while the request's context is done, whatever the
failure, SHALL try no error page. With the client still there (a deadline
passed, or a middleware of the chain cancelled the context it handed on) the
answer SHALL be 503 `503 service unavailable`, written through the
framework's writer, so that it carries the cookies an answer with a 5xx
status carries: those a kept function of `ui.OncePerRequest` set and a
deletion of the session's cookie (`sessions`, "Failed answers carry no
cookies"). It SHALL carry `Cache-Control: no-store`, whatever the chain set.
For a middleware's cancel one `WARN` SHALL be logged per answer, as
`ui: a middleware handed on a context it cancelled: answered 503` with the
request's path; a deadline SHALL not be warned. Neither ended context SHALL
be told to the error hook. A failure of the page's own on such a request (a
panic, an error that is not the context's, a status outside 400 to 599 given
to `ui.Fail`) SHALL be told, with the error and the panic as ever and with
the status 503 while the client is there, and 500 when it went away. A
status chosen with `ui.Fail` SHALL be answered 503 there and not told.
Whether the client went away SHALL be read once, for the status told and for
the answer. What a chain writes after that 503 SHALL NOT
change its status; its text follows the body. When the client went away
nothing SHALL be written. The client SHALL count as gone when the context its
request arrived with at the framework's outermost handler was cancelled, not
only one a middleware derived from it; a handler around the framework's that
cancels its own context counts as the client, and so does a context of
`http.Server.BaseContext` that the application cancels at a shutdown.

#### Scenario: A chain that ends the context it hands on
- **WHEN** a page's middleware sets a cookie inside `ui.OncePerRequest` and hands the request on with a context it cancelled, or one whose deadline passed, the client still reading, and a read inline in the page fails the render
- **THEN** the answer is 503 `503 service unavailable`, carries the cookie and `Cache-Control: no-store` although the chain set `public, max-age=60`, and the cancel is warned once with the path, the deadline not (`ui` `TestChainEndsItsContextAnswered`: `cancelled/inline_render`, `deadline/inline_render`)

#### Scenario: Behind such a chain, a client that went away
- **WHEN** the client's context is cancelled and the page's middleware cancels its own too
- **THEN** nothing is written, no cookie either, and no cancel is warned (`ui` `TestChainEndsItsContextClientGone`: `inline_render`)

#### Scenario: A chain that writes after the 503
- **WHEN** a page's middleware cancels the context it hands on and writes a 504 of its own after `next`, with no buffer between, and the page's read fails the render
- **THEN** the status stays 503, the chain's text follows the body and the page rendered once (`ui` `TestChainAnswersAfterItsCancel`)

#### Scenario: A page that fails by itself on an ended context
- **WHEN** a page panics, or returns an error of its own, behind a chain that cancelled the context it handed on or whose deadline passed, once with the client still there and once with the client gone
- **THEN** the hook is told once with kind `page`, the function's panic or error, and status 503 with the 503 answered, or status 500 with nothing written (`ui` `TestFailureOfAnEndedRequestToldAsAnswered`: `page,_panic`, `page,_error`)

#### Scenario: A chosen and a refused status on an ended context
- **WHEN** such a page, the client there, renders `ui.Fail(403)`, and another `ui.Fail(302)`
- **THEN** both are answered 503; the hook is not told of the 403, and is told of the 302 once with kind `page`, status 503 and an error naming the status (`ui` `TestEndedRequestToldOnEveryPath`: `page,_chosen`, `page,_outside`)

#### Scenario: A client that leaves while the failure is logged
- **WHEN** the client leaves between the log's line of a page's, a resource's or a direct stream's own error on an ended request and the answer
- **THEN** the hook is told status 503 and the 503 is written (`ui` `TestClientLeavesWhileTheFailureIsTold`)
