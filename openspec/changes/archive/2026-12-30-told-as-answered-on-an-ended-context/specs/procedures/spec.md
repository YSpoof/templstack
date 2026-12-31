## MODIFIED Requirements

### Requirement: Stream failures reach the error hook
The error hook SHALL be told, after the answer ends, of every stream failure
the framework logs, with kind `stream`, the stream's name and the status of
the answer: 500 before the first frame (503 for a direct stream's own error
on an ended request, "A stream whose context ended before its first
frame"), 200 once the answer is a stream that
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

### Requirement: A stream whose context ended before its first frame
A direct stream whose request's context is done before its first frame SHALL,
once its function returned or outlived the grace, answer 503
`503 service unavailable` through the framework's writer, with the cookies a 5xx answer carries and `Cache-Control: no-store`, while the client is there (a deadline passed, or a
middleware of the chain cancelled the context it handed on), and SHALL write
nothing when the client went away: the context the request arrived with at
the framework's outermost handler was cancelled, also by a handler around it
that cancels its own, or `http.Server.BaseContext`'s by the application.
A middleware's cancel SHALL be warned and neither ended context told to the
error hook, as for a page (`page-rendering`, "A page render that fails with
its context ended"). This SHALL stand in place of a redirect, a status
chosen with `cx.Fail` and an error the function returned; a panic is still a
500. An error of the function's own that this 503 stands in place of (one
it returned that is not the context's and not the one `send` returned for
the ended stream, or a status outside 400 to 599 given to `cx.Fail`) SHALL
be told to the error hook with kind `stream`, the name and status 503. It
SHALL NOT be told when the client went away. A redirect and a status chosen
with `cx.Fail` SHALL NOT be told. The stream's own limits do not end the
request's context.

#### Scenario: A chain that ends the context it hands on
- **WHEN** a stream's middleware sets a cookie inside `ui.OncePerRequest` and hands the request on with a context it cancelled, or one whose deadline passed, the client still reading, and the stream sends nothing
- **THEN** the answer is 503 `503 service unavailable`, carries the cookie and `Cache-Control: no-store` although the chain set `public, max-age=60`, and the cancel is warned once with the path, the deadline not (`ui` `TestChainEndsItsContextAnswered`: `cancelled/stream`, `deadline/stream`)

#### Scenario: Behind such a chain, a client that went away
- **WHEN** the client's context is cancelled and the stream's middleware cancels its own too
- **THEN** nothing is written, no cookie either, and no cancel is warned (`ui` `TestChainEndsItsContextClientGone`: `stream`)

#### Scenario: A function's own error before the first frame
- **WHEN** the stream's chain cancels the context it hands on, the client still there, and the function returns an error of its own, or calls `cx.Fail(302)`, before it sends
- **THEN** the answer is 503 and the hook is told once with kind `stream`, the name, status 503 and that error (`ui` `TestEndedRequestToldOnEveryPath`: `stream`, `stream,_outside`)

#### Scenario: What is not the function's own failure
- **WHEN** on such a request the function calls `cx.Fail(403)` or `cx.Redirect`, or returns the context's error or the error of `send`
- **THEN** the answer is 503 and the hook is not told (`ui` `TestEndedRequestToldOnEveryPath`: `stream,_chosen`, `stream,_redirect`, `stream,_the_context's`, `stream,_send's`)

#### Scenario: An error of a stream whose client left
- **WHEN** the client is gone, the stream's chain ends its context too and the function returns an error of its own
- **THEN** nothing is written and the hook is not told (`ui` `TestEndedStreamClientGoneNotTold`)
