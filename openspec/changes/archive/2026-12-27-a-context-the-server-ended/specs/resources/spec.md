## MODIFIED Requirements

### Requirement: A wrapper around the handler reaches every read
A wrapper an application puts around `Handler()` (a value in the context, a
deadline, a cancel at the end of the request) SHALL reach every function the
framework runs for a request: a resource's function, from `cx` and from
`cx.Request()`, on the endpoint, in a page data request, in a view navigation,
inline in a render and in the answers of a procedure and a form that carry
resources; and the audience function of a live resource, on the paths that ask
it and when a connection lists it, whose open frame is then followed by no
stale frame. The wrapper's deadline SHALL be the deadline of every read's
context and of the audience function's, and the context SHALL end with the
request. A read that waits on its context SHALL return when that context ends. The
client SHALL count as gone when the context its request arrived with at the
framework's outermost handler was cancelled; a wrapper around that handler
that cancels a context of its own counts as the client. For a client that
went away the endpoint, a page data request, a view navigation and a page
whose inline read fails its render SHALL answer nothing (no error page is
tried). With the client still there (a deadline passed, or a middleware of
the chain cancelled the context it handed on) they SHALL answer 503
`503 service unavailable` through the framework's writer, with the cookies
an answer with a 5xx status carries (`sessions`, "Failed answers carry no
cookies") and `Cache-Control: no-store`, whatever the chain set. For a
middleware's cancel one `WARN` SHALL be logged per answer, as
`ui: a middleware handed on a context it cancelled: answered 503` with the request's path, and
the error hook SHALL NOT be told of the cancel; a deadline SHALL be neither
warned nor told. A context of `http.Server.BaseContext` that the application
cancels at a shutdown counts as the client going away. Behind a mutation's request whose context ended, a rider SHALL
not run, the mutation's answer standing. The context's own error SHALL NOT
be told to the error hook.

#### Scenario: The wrapper's value
- **WHEN** a wrapper puts a value in the context, and a resource is read on each path
- **THEN** the function sees it from `cx` and `cx.Request()`, and the audience function sees it on the paths that carry its generation (`ui` `TestWrapperValueReachesEveryRead`)

#### Scenario: At a live connect
- **WHEN** a connection lists a live resource behind the wrapper
- **THEN** the audience function sees the wrapper's value and deadline, the open frame names the audience's generation and nothing follows it (`ui` `TestWrapperValueAtLiveConnect`)

#### Scenario: The deadline and the end of the request
- **WHEN** a wrapper sets a deadline and cancels when the request ends
- **THEN** each read's context has that deadline and is cancelled afterwards, on each path (`ui` `TestWrapperDeadlineAndCancel`)

#### Scenario: A cancelled client and a passed deadline
- **WHEN** a read waits on its context while the client's context is cancelled, and while the wrapper's deadline passed
- **THEN** the function returns with its context done, and the answers are those above, nothing told to the error hook (`ui` `TestWrapperCancelledParent`, `TestWrapperDeadlinePassed`)

### Requirement: The resource endpoint's answer
The answer SHALL be 200 `application/json` with `Cache-Control: no-store`
and one item per set, in order: `[TYPE, VALUE]` for a result, `[STATUS]`
for a chosen status, `[500]` for a returned error, a panic, a refused write
or a result that holds text that is not valid UTF-8 (logged with kind
`resource` and the name). Each set SHALL run with a
Cx of its own. A redirect SHALL end the request: the sets after it SHALL
NOT run, and the answer SHALL be the redirect answer of a call. A context of
the request found done after a set ran SHALL end the request too, before
that set's outcome is written: 503 through the framework's writer while the
client is there (a middleware's deadline or its own cancel), with the
cookies a 5xx answer carries and `Cache-Control: no-store`, and nothing for a client that went away
("A wrapper around the handler reaches every read" says which is which). A
page data request and a view navigation SHALL end alike.

#### Scenario: A deadline mid-batch
- **WHEN** a middleware's deadline passes while the second of three sets runs, the client still there
- **THEN** the answer is 503 and the third set does not run

#### Scenario: Results
- **WHEN** the body is `[["1"],["2"]]` for a resource that returns its argument as text
- **THEN** the answer is `[["t","1"],["t","2"]]`

#### Scenario: One set fails
- **WHEN** the second of three sets calls `cx.Fail(404)`
- **THEN** the answer is 200 with the first and third results and `[404]` between them

#### Scenario: A result that is not UTF-8
- **WHEN** the second of two sets returns text that is not valid UTF-8, at the endpoint, and a riding set of a procedure's answer does
- **THEN** that set's item is `[500]`, the other sets and the procedure's result stand, and the hook is told with kind `resource`, the name, status 500 and no text of the result (`ui` `TestInvalidTextFailsTheEndpoint`)

#### Scenario: A chain that ends the context it hands on
- **WHEN** a middleware of the chain sets a cookie inside `ui.OncePerRequest` and hands the request on with a context it cancelled, or one whose deadline passed, the client still reading, and the resource is read at the endpoint, in a page data request and in a view navigation
- **THEN** each answer is 503 `503 service unavailable`, carries the cookie and `Cache-Control: no-store` although the chain set `public, max-age=60`, and a cancel is warned once per answer with the path, a deadline not (`ui` `TestChainEndsItsContextAnswered`: `cancelled/` and `deadline/` with `endpoint`, `page_data_request`, `view_navigation`)

#### Scenario: Behind such a chain, a client that went away
- **WHEN** the client's context is cancelled and the chain cancels its own too, on the same three paths
- **THEN** nothing is written, no cookie either, and no cancel is warned (`ui` `TestChainEndsItsContextClientGone`)

### Requirement: A resource's middleware writes nothing after its read answered
A resource's middleware SHALL write through a writer that, once the resource's
read answered, drops a status, a body and a flush. A read SHALL count as
answered only when it has items that go out after every chain returned (a page
data request, a view navigation, a read that rides in a mutation's answer),
once the chain returned, or once what the read wrote itself (the endpoint's
items, a redirect, a 503) went through that writer. A read that ended its request, its context ended by the chain or its
deadline passed, and whose 503 did not go through that writer (the chain
handed the read a writer of its own, such as a buffer), has not answered:
the chain's own answer, which it writes when it returns or at its
deadline (a `http.TimeoutHandler`'s 503), SHALL be the request's, whether the
chain answers before the read runs or after it ended, at the endpoint, in a page data request and in a view navigation. With no such buffer the
framework's 503 went through that writer: it SHALL be the answer, and what
the chain writes after it is dropped. The first dropped write
that would change the answer SHALL be logged once for the chain's run, at
`WARN`, as `ui: the middleware of DIR wrote after the resource NAME had
answered: dropped`, and SHALL NOT be told to the error hook. The answer's
header map SHALL stay the answer's: a header line the middleware adds goes out
with the items as far as the answer can still send it (before `next` on every
path, after `next` in a batch only). A middleware that answers without calling
`next` SHALL answer the whole request, a read that redirects SHALL keep its
redirect answer, and a middleware that buffers the endpoint's answer and sends
it after `next` (`http.TimeoutHandler`) SHALL still answer the items, with
nothing dropped or logged.

#### Scenario: A chain writes a status or a body after next at the endpoint
- **WHEN** a resource's middleware calls `WriteHeader(418)`, `Write("late")` or both after `next` on a request of the endpoint, for one set or several
- **THEN** the answer is 200 `application/json` with the items alone, and the drop is logged once and not told (`ui` `TestResourceChainWritesAfterNextEndpoint`: `status`, `body`, `both`, `several sets`)

#### Scenario: A chain writes after next in a batch
- **WHEN** the same middleware writes after `next` while a page data request or a view navigation reads the resource, whichever read comes first
- **THEN** the answer is 200 with the items alone, or the frame document alone with `X-Templstack-View: 1`, and the drop is logged once (`ui` `TestResourceChainWritesAfterNextPageData`: `status`, `body`, `both`, `the other read first`; `TestResourceChainWritesAfterNextViewNavigation`; `TestLateWriteDroppedInBatch`)

#### Scenario: A rider
- **WHEN** the middleware writes a status or a body after `next` for a read that rides in a procedure's answer
- **THEN** the read rides, the late write is dropped and logged once (`ui` `TestResourceChainWritesAfterNextRider`)

#### Scenario: Header lines
- **WHEN** the middleware adds a header line before `next`, or after `next`
- **THEN** the line before goes out once on every path, the line after goes out in a page data request and a view navigation and is lost at the endpoint, where the header was sent with the items; neither is logged (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`, `TestResourceChainWritesAfterNextViewNavigation`: `before`, `after`)

#### Scenario: A wrapper that sets a cookie
- **WHEN** the middleware wraps the writer with one whose `Write` adds a `Set-Cookie`
- **THEN** the cookie is sent at the endpoint, which writes the items through the wrapper, and not in a page data request or a view navigation, which write them after every chain returned (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`: `hook`)

#### Scenario: A refusal and a redirect
- **WHEN** the middleware answers 403 without `next`, and when it writes late after a read that redirected
- **THEN** the first answers the whole request 403 with nothing logged, and the second leaves the redirect answer as it is without the late write, which is logged once (`ui` `TestResourceChainWritesAfterNextEndpoint`, `TestResourceChainWritesAfterNextPageData`, `TestResourceChainWritesAfterNextViewNavigation`: `unchanged`)

#### Scenario: A chain that buffers the endpoint's answer
- **WHEN** a resource's middleware is `http.TimeoutHandler` and the endpoint reads two sets
- **THEN** the answer is 200 with both items, and nothing is logged (`ui` `TestResourceEndpointBufferedChain`)

#### Scenario: A chain that answers by itself when its read ended
- **WHEN** a resource's middleware runs `next` in a goroutine of its own against a buffer and answers 503 itself once the chain ended the read's context (a read that waits on it ends the request into the buffer, which is never sent), and a page data request and a view navigation read that resource, with another
- **THEN** both answer 503 with the chain's body, and the view navigation carries no `X-Templstack-View` header (`ui` `TestBatchChainAnswersBeforeItsRead`: mode `ended`, arguments `wait` and `3`)

#### Scenario: A chain that answers before its read runs
- **WHEN** the same middleware answers 503 before the read runs, which runs once the chain returned
- **THEN** both answer 503 with the chain's body and the read gives nothing to the answer (`ui` `TestBatchChainAnswersBeforeItsRead`: mode `first`, run with `-race`)

#### Scenario: The same at the endpoint
- **WHEN** the same middleware answers at the endpoint, once the read ended or before it runs
- **THEN** the answer is 503 with the chain's body and none of the read's items (`ui` `TestEndpointChainAnswersBeforeItsRead`)

#### Scenario: A flush after the read answered
- **WHEN** a resource's middleware sets a status, writes a body and flushes after `next`, and the writer it writes through is flushed before and after the answer
- **THEN** before the answer the flush passes; after it the flush is dropped with no log line, a status or a body that would change the answer is logged once, and the endpoint's answer equals the answer without the late writes, flush included (`ui` `TestAnswerWriterFlush`, `TestResourceChainLateWritesDropped`)

#### Scenario: A chain with no buffer that answers after its cancel
- **WHEN** a resource's middleware cancels the context it hands on and writes a 504 of its own after `next`, on a request of the endpoint
- **THEN** the answer is the framework's 503 `503 service unavailable` and the drop of the chain's write is logged (`ui` `TestChainAnswersAfterItsCancel`)
