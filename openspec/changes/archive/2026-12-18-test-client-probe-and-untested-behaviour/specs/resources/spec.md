## MODIFIED Requirements

### Requirement: How often a middleware runs
A middleware SHALL run once each time a request passes a chain it is in. One
HTTP request SHALL pass its own chain (the page's, the endpoint's, the
procedure's) once, and then, for a page data request, a view navigation and
a mutation whose answer carries resources, the chain of each distinct resource
it reads, so that a root middleware, which is in every chain, runs: once for a
page's `GET` or `HEAD`, whatever its render reads; once for a resource endpoint's request whatever the number of
its reads; once for the page plus once per resource in a page data request or a
view navigation; once for the procedure plus once per resource in a procedure's
answer that carries resources; once for the page plus once per resource in a
form's answer in place that carries resources; and, for a live connection,
once per live shard, live resource and server event it lists, each at its own endpoint path, with none of its own. Two reads of one
resource SHALL be one run, and two resources of one directory two. Every run
SHALL get the request as it arrived: its cookies unchanged, the method `POST`
and, for the run of an item, the path of its endpoint
(`/_templstack/resource/NAME`, `/_templstack/shard/NAME`, `/_templstack/event/NAME`); for the page's own chain, the page's path.

#### Scenario: A page and its endpoints
- **WHEN** a root middleware counts its runs for a page's `GET`, and for a request of the resource endpoint with one set
- **THEN** each runs it once, the first with the page's path and the second with `POST /_templstack/resource/NAME` (`ui` `TestMiddlewareRunsPerRequest`: `page GET`, `resource endpoint`)

#### Scenario: A page data request and a view navigation
- **WHEN** a page data request reads one resource, two resources of one directory, resources of two directories, or two sets of one resource, and when a view navigation reads one
- **THEN** the middleware runs once for the page and once per resource named, in the order the reads name them (`ui` `TestMiddlewareRunsPerRequest`: `page data, one read`, `page data, two reads of one resource`, `page data, two resources of one directory`, `page data, resources of two directories`, `view navigation`)

#### Scenario: A mutation's answer that carries resources
- **WHEN** a procedure's answer, and a form's answer in place, each carry one resource
- **THEN** the middleware runs once for the procedure or the page and once for the resource (`ui` `TestMiddlewareRunsPerRequest`: `procedure with a riding resource`, `form post with a riding resource`)

#### Scenario: A live connection
- **WHEN** a live connection lists two live resources of two directories
- **THEN** the root middleware runs twice, at each resource's endpoint path, and not for the connection itself (`ui` `TestMiddlewareRunsPerRequest`)

#### Scenario: A page's HEAD and a render that reads a resource
- **WHEN** a page whose render reads a resource is requested with `GET` and with `HEAD`
- **THEN** each is one run of the root middleware, at the page's path, and the render's read does not pass the chain again; the `HEAD` answers 200 with no body and the `Content-Type`, `Cache-Control` and page header of the `GET` (`ui` `TestMiddlewareRunsPageRenderReadsAResource`)

#### Scenario: A live connection with shards and events
- **WHEN** a live connection lists two live shards, a live resource and a server event
- **THEN** the root middleware runs once for each, at its own endpoint path (`/_templstack/shard/NAME`, `/_templstack/resource/NAME`, `/_templstack/event/NAME`), and not for the connection itself (`ui` `TestMiddlewareRunsLiveConnectShardAndEvent`)

### Requirement: What a later run of a request's middleware sees
The runs of one HTTP request SHALL share its record: a cookie an earlier run set
with `ui.SetCookie` SHALL be what `ui.Cookie` reads in a later run, and a session
it started SHALL be what `ui.Session` gives, while `r.Cookie` SHALL stay the
request's own cookies as they arrived. A live connection is one HTTP request
too: the runs of its checks SHALL share its record, and the cookies they set
SHALL go out with its answer (`live-shards`). What a resource's chain puts in the context SHALL stay with that resource's run: the next resource of a batch gets the context of its own chain. What the page's chain puts in the
request's context SHALL reach a resource's function inline in the page's render
only, and no endpoint, page data request, view navigation or answer that carries
resources SHALL see it.

#### Scenario: Cookies and session across runs
- **WHEN** the first run of a request's middleware sets `seen` and starts a session, and the page data request, the procedure's answer or the form's answer in place then runs the resources' chains
- **THEN** each later run is on the same record, `ui.Cookie` reads `seen`, `r.Cookie` has no such cookie and `ui.Session` is the session started (`ui` `TestMiddlewareRunsShareTheRecord`: `page data`, `procedure with a riding resource`, `form post with a riding resource`)

#### Scenario: A live connection
- **WHEN** a live connection lists two live resources behind that middleware
- **THEN** the second run is on the same record as the first, `ui.Cookie` reads `seen`, `r.Cookie` has no such cookie and `ui.Session` is the session started (`ui` `TestMiddlewareRunsShareTheRecord`, the live connection at its end; with two live shards `TestLiveConnectSharesTheRecord`)

#### Scenario: The page chain's context value
- **WHEN** the page's directory chain stores a value in the context and a resource's function reads it, on each path
- **THEN** only the inline read in the render sees it (`ui` `TestPageChainValueOnlyInline`)

#### Scenario: A resource's context value stays with its run
- **WHEN** the middleware of a directory hands an identity on in the context, and a page data request and the answer of a procedure that refreshes three resources read two resources of that directory and one of the root, in either order
- **THEN** each directory's resources show the identity their own chain handed on and the root's the identity the root middleware handed on, whatever the order (`ui` `TestMiddlewareRunsContextValueStaysWithItsRun`)

### Requirement: A resource's middleware writes nothing after its read answered
A resource's middleware SHALL write through a writer that, once the resource's
read answered, drops a status, a body and a flush. A read SHALL count as
answered only when it has items that go out after every chain returned (a page
data request, a view navigation, a read that rides in a mutation's answer),
once the chain returned, or once what the read wrote itself (the endpoint's
items, a redirect, a 503) went through that writer. A read that ended its
request, its context ended by the chain or its deadline passed, has not
answered: the chain's own answer, which it writes when it returns or at its
deadline (a `http.TimeoutHandler`'s 503), SHALL be the request's, whether the
chain answers before the read runs or after it ended, at the endpoint, in a
page data request and in a view navigation. The first dropped write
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
