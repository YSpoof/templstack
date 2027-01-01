# resources Specification

## Purpose

A resource is a named server function with typed arguments and a typed
result that a template reads while it renders: the server runs it inline,
the page carries the reads the browser follows, and the browser asks
`POST /_templstack/resource/NAME` for the sets it lacks, follows refreshes
and argument changes, and waits without `await` (`docs/resources.md`).

## Requirements

### Requirement: Declaring a resource
`ui.NewResource0` to `ui.NewResource3` SHALL create a resource from a name of
the procedure name form and a function that takes `*ui.Cx` and zero to three
arguments and returns a value and an error. Arguments and result SHALL be
values of the reactive vocabulary. Any other type, a nil function, an invalid
name, or a name already used by a procedure, a stream or a resource SHALL
panic at declaration, naming the resource.

#### Scenario: Declared at package level
- **WHEN** a package declares `var posts = ui.NewResource1("posts.list", func(cx *ui.Cx, page int) ([]PostRow, error) {...})`
- **THEN** the program serves `POST /_templstack/resource/posts.list`

#### Scenario: Name of a procedure
- **WHEN** a resource is declared with the name of a procedure
- **THEN** the declaration panics naming the resource

#### Scenario: A result that cannot travel
- **WHEN** a resource's result is a struct with an unexported field
- **THEN** the declaration panics naming the resource and the result

### Requirement: Options of a resource
A resource SHALL accept `ui.Debounce`, `ui.Live` (capability `live-resources`)
and `ui.TimeLimit`. `ui.TimeLimit(d)` SHALL set how long the browser waits
for one request of the resource, as "A resource request has a time limit" of
`browser-runtime` says, in whole milliseconds rounded down;
`ui.TimeLimit(ui.NoLimit)` lifts it. A duration out of the range of
procedures' (1 ms to 2^31-1 ms, else `ui.NoLimit`), `ui.Every`, an option made
otherwise, and a second option of one kind SHALL panic at declaration, naming
the resource.

#### Scenario: A shard option
- **WHEN** a resource is declared with `ui.Every(time.Second)`
- **THEN** the declaration panics naming the resource

#### Scenario: A limit out of range or twice
- **WHEN** a resource is declared with a `ui.TimeLimit` one millisecond above 2^31-1 ms, or with `ui.TimeLimit(time.Second), ui.TimeLimit(ui.NoLimit)`
- **THEN** the declaration panics naming the resource (`ui: resource "x": ui.TimeLimit(` ... `) is out of range`, `ui: resource "x" is declared with 2 ui.TimeLimit`), and nothing is registered (`ui` `TestTimeLimitKindsRefused`)

### Requirement: Reading a resource in a render
`Get(ctx, args...)` in a render SHALL run the resource's function and return
its result. Within one render (a page, its layouts and the shards placed in
it) the function SHALL run once per name and encoded arguments; different
arguments SHALL run separately. A shard's render again SHALL have its own
memo. `Get` with a context that carries no render SHALL panic with a message
that names the resource.

#### Scenario: Three reads of one set
- **WHEN** a page, its layout and a shard placed in it read `posts.Get(ctx, 1)`
- **THEN** the function runs once

#### Scenario: Two sets
- **WHEN** a page reads `posts.Get(ctx, 1)` and `posts.Get(ctx, 2)`
- **THEN** the function runs twice

#### Scenario: Outside a render
- **WHEN** a procedure calls `posts.Get(cx, 1)`
- **THEN** it panics naming `posts.list` and the ctx of a component

### Requirement: Statuses of a page whose resource fails
A read SHALL end the render at the `Get` when the function fails: with
`cx.Redirect(to)` as `ui.Redirect(to)` does, with `cx.Fail(status)` for 400
to 599 as `ui.Fail(status)` does, and with a returned error, a panic or
`cx.Fail` of another status as a failed render (500, error page, logged with
kind `page`, the resource named in the error or its stack). A consumer read
(`ref.Consumed`) whose result holds text that is not valid UTF-8 SHALL end the
render as a returned error does; a read the browser does not follow SHALL NOT
(capability `typed-values`, "Text that does not travel as a value is shown
with U+FFFD"). A shard's render again SHALL answer as its own redirect or
failure.

A read in a render whose argument holds text that is not valid UTF-8, in a
string, behind an optional value, in a slice's element or in a field of a
struct that travels, SHALL end the render with status 400 without running the
resource's function. A field that never travels, a file or a stored file, is
not read for this.

#### Scenario: Redirect
- **WHEN** a page's resource calls `cx.Redirect("/signin")`
- **THEN** the answer is a 303 to `/signin` and the components after the read do not render

#### Scenario: Chosen status
- **WHEN** a page's resource calls `cx.Fail(404)`
- **THEN** the answer is 404 with the nearest error page, and nothing is logged

#### Scenario: Returned error
- **WHEN** a page's resource returns an error
- **THEN** the answer is a 500 and the failure is logged with kind `page`, naming the resource

#### Scenario: An argument that is not UTF-8
- **WHEN** a page passes the query value of `?q=%ff` to a resource
- **THEN** the page answers 400 with its error page, a warning naming the resource and the argument's position (not its value) is logged, and the function does not run

#### Scenario: Text behind an optional value
- **WHEN** an argument is `"\xff"` behind a `*string`, alone, as a struct's field, in a row or in a slice, or a named string type holds it
- **THEN** encoding the arguments fails with the error of text that is not UTF-8, so two such arguments never share a memo key, and optional text that is UTF-8 encodes (`internal/render` `TestEncodeArgsOptionalTextNotUTF8`)

#### Scenario: A field that never travels
- **WHEN** a struct argument holds a file and a stored file whose names are not UTF-8 beside a title that is
- **THEN** the arguments encode without them (`internal/render` `TestEncodeArgsLeavesOutWhatNeverTravels`)

#### Scenario: A result that is not UTF-8
- **WHEN** a page makes a consumer read of a resource that returns the byte `0xff` in a string
- **THEN** the answer is 500, the hook is told with kind `page` and `ui: resource "NAME": value holds text that is not valid UTF-8`, and neither holds the text (`ui` `TestInvalidTextFailsThePage`; `internal/render` `TestInvalidTextOfAResource`)

### Requirement: Order of a read's outcomes
Of the outcomes of one read, a panic SHALL win over a redirect, a redirect
over a chosen status, and a chosen status over a returned error. A later
read of the same set in the render SHALL stop the same way without running
the function again.

#### Scenario: Redirect after a chosen status
- **WHEN** a resource calls `cx.Fail(410)`, then `cx.Redirect("/signin")`
- **THEN** the page answers the redirect

#### Scenario: Chosen status and an error
- **WHEN** a resource calls `cx.Fail(410)` and returns an error
- **THEN** the page answers 410, not logged

### Requirement: Form submissions to a page that reads resources
The check that a form's page names a page SHALL count a page function whose
resource read stops it (a redirect, a chosen status, a failure) as a page,
so the submission is served on a tree's page and on a hand-mounted one,
unless the read failed with status 404: then the path names no page.

#### Scenario: A guard in the page function
- **WHEN** a form is posted in place to a page whose function reads a resource that redirects
- **THEN** the submission is served and the form's function runs

#### Scenario: The page's data is not there
- **WHEN** a form is posted to `/posts/999` whose page function reads a resource that calls `cx.Fail(404)` for 999
- **THEN** the answer is 404 and the form's function does not run

### Requirement: The page check of a form runs the page function's resources
The check that a form's page names a page SHALL run the page function with
the submission's request, so a resource the page function itself reads
SHALL run there, before the form's checks on a hand-mounted page; a
resource read in the page's templates SHALL NOT run in the check. The Go
doc of `NewResource0` SHALL say so.

#### Scenario: A read in the page function
- **WHEN** a form is posted to a page whose Go page function reads a resource
- **THEN** the resource's function runs in the page check, then once per render of the page

### Requirement: Resources only read
A resource's function SHALL NOT change the visitor's state or the page:
`cx.Emit`, `cx.Refresh`, `cx.RefreshPage`, `cx.Stay`, `ui.SetCookie`,
`ui.Flash`, `ui.Flashed` (which consumes the flash), `ui.StartSession`,
`ui.EndSession` and `ui.SnapshotVisitor` SHALL panic, naming the resource, in a read during a render and in a request of the endpoint alike,
also through `cx.Request().Context()`. Reading cookies and the session SHALL
work. Its context SHALL carry no render context.

#### Scenario: A cookie inline
- **WHEN** a resource calls `ui.SetCookie(cx, "a", "1", 0)` during a page render
- **THEN** the page fails with a 500 naming the resource, and no cookie is sent

#### Scenario: A flash on the wire
- **WHEN** a resource calls `ui.Flash(cx, "info", "x")` in a request of its endpoint
- **THEN** the set's item is `[500]` and the failure is logged naming the resource

#### Scenario: Reading the session
- **WHEN** a resource calls `ui.Session(cx)`
- **THEN** it gets the visitor's session id

### Requirement: The request a resource sees
`cx.Request()` SHALL be the page's request during a render and the
endpoint's request in a request of the endpoint, each with the function's
read-only context. A resource SHALL receive from the page what it needs of
the page's URL as arguments.

#### Scenario: Path of the request
- **WHEN** a resource reads `cx.Request().URL.Path` in a render of `/posts` and in a request of its endpoint
- **THEN** it gets `/posts`, then `/_templstack/resource/posts.list`

### Requirement: Resources behind middleware
A resource SHALL be served behind the chain of the packages that created it,
as a procedure. A read in a render SHALL run only when the request ran every
middleware of the resource's chain as the start of its own chain (the
placement rule of shards and forms); otherwise the render SHALL fail with a
500, logged, naming the resource and the package of its middleware. A
resource of another route tree SHALL fail the render as a shard of another
tree does.

#### Scenario: Chain of the page
- **WHEN** a page behind `admin`'s middleware reads a resource created in `admin`
- **THEN** the function runs

#### Scenario: Another guarded package
- **WHEN** a public page reads a resource created in `admin`, behind middleware
- **THEN** the page fails with a 500 naming the resource and `admin`

### Requirement: The resource endpoint
`POST /_templstack/resource/NAME` SHALL check a request as a procedure call
is checked, in the same order: the name (404, also one the handler does not
serve), the method (405), the runtime's header, the site and the origin
(403), the build (412), a JSON body (415), the resource's middleware, then
the body: over 1 MiB 413; not an array of 1 to 32 argument arrays, a set
given twice, or an argument the parameters refuse 400. No function SHALL run
before every check passed.

#### Scenario: A set given twice
- **WHEN** the body is `[["1"],["2"],["1"]]`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Too many sets
- **WHEN** the body holds 33 argument arrays
- **THEN** the answer is 400 and the function does not run

#### Scenario: Middleware first
- **WHEN** the resource's middleware answers 403
- **THEN** the body is not read and the function does not run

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
page data request and a view navigation SHALL end alike. A failure of the
function's own in the set after whose run the context is found done (a
panic, an error that is not the context's, a status outside 400 to 599 given
to `cx.Fail`) SHALL be told to the error hook with kind `resource`, the name
and the status 503 while the client is there, and 500 when it went away; a
chosen status SHALL NOT be told.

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

#### Scenario: A set that fails by itself on an ended context
- **WHEN** a resource panics, or returns an error of its own, behind a chain that cancelled the context it handed on or whose deadline passed, once with the client still there and once with the client gone
- **THEN** the hook is told once with kind `resource`, the name, the function's panic or error, and status 503 with the 503 answered, or status 500 with nothing written (`ui` `TestFailureOfAnEndedRequestToldAsAnswered`: `resource,_panic`, `resource,_error`)

#### Scenario: A panic after the deadline
- **WHEN** a set panics after the chain's deadline passed, between two other sets
- **THEN** the answer is 503 without the panic's text, and the failure is told once with status 503 (`ui` `TestResourceEndpointDeadline`)

#### Scenario: A page data request and a view navigation on an ended context
- **WHEN** the read's chain cancels the context it hands on and the read returns an error, in a page data request and in a view navigation
- **THEN** each answers 503 and the hook is told once with kind `resource` and status 503 (`ui` `TestEndedRequestToldOnEveryPath`: `page_data_request`, `view_navigation,_the_read's_chain`)

#### Scenario: A chosen and a refused status on an ended context
- **WHEN** a set of an endpoint request on such a chain calls `cx.Fail(403)`, and another's `cx.Fail(302)`
- **THEN** both are answered 503; the 403 is not told, the 302 is told with kind `resource`, status 503 and an error naming the status (`ui` `TestEndedRequestToldOnEveryPath`: `resource,_chosen`, `resource,_outside`)

### Requirement: A page carries the results its browser reads
A page render, and a shard's render again, SHALL write in its signal table
the member `r`: one entry `[NAME, ARGS, TYPE, VALUE]` per consumer read (a
read made with `ref.Consumed(ctx)`), once per set, in order of the reads. A
read made with any other context SHALL never be carried, whatever other
reads of the same resource the render makes. A render without a table and
a discarded fallback SHALL carry nothing; a shard answer's digest SHALL
cover `r`.

#### Scenario: A reactive read
- **WHEN** a page reads `posts.Get(templstackref.Consumed(ctx), 2)`
- **THEN** the table holds `"r":[["posts.list",["2"],TYPE,VALUE]]`

#### Scenario: A server-only read
- **WHEN** a page reads `posts.Get(ctx, 2)`
- **THEN** the table holds no `r`

#### Scenario: A static read beside a consumer read
- **WHEN** a page reads `posts.Get(ctx, 1)` and `posts.Get(templstackref.Consumed(ctx), 2)`
- **THEN** only the read of 2 is in `r`, and the page holds nothing of the read of 1

#### Scenario: One set read both ways
- **WHEN** a page reads `posts.Get(ctx, 2)` and `posts.Get(templstackref.Consumed(ctx), 2)`
- **THEN** the function runs once and the read is in `r` once

### Requirement: A captured resource in a payload
A resource captured in a payload SHALL be written as its name, or as
`[NAME, WORDS…]` for one declared with options, the words in the order
`debounce=MS` (`ui.Debounce`), `limit=MS` (`ui.TimeLimit`, `limit=0` for
`ui.NoLimit`, nothing for the default) and `live` (`ui.Live`); a capture
SHALL decide nothing about what the table carries. An embedded result SHALL
equal the endpoint's item for the same visitor and arguments. The runtime
SHALL refuse an entry whose `limit` is negative, above 2^31-1, written with a
leading zero or twice, or out of its place.

#### Scenario: Debounced
- **WHEN** a marker captures a resource `shop.quote` declared with `ui.Debounce(300*time.Millisecond)`
- **THEN** its entry is `["shop.quote","debounce=300"]`

#### Scenario: Limited
- **WHEN** a payload captures a resource declared with `ui.Live(), ui.TimeLimit(1500*time.Microsecond), ui.Debounce(300*time.Millisecond)` and one with `ui.TimeLimit(ui.NoLimit)`
- **THEN** the entries are `["uiLimitKindsTest.resource","debounce=300","limit=1","live"]` and `["uiLimitKindsTest.resourceNone","limit=0"]` (`ui` `TestResourceTimeLimitWord`)

#### Scenario: The browser reads the word
- **WHEN** the runtime reads the entries `["r.x","limit=300"]`, `["r.x","debounce=5","limit=0","live"]` and `["r.x","limit=2147483647","live"]`, and then `["r.x","limit=-1"]`, `["r.x","limit=2147483648"]`, `["r.x","live","limit=3"]`, `["r.x","limit=3","debounce=5"]`, `["r.x","limit=3","limit=3"]` and `["r.x","limit=01"]`
- **THEN** the first three give the resource's name and each of the others is refused (`browser` `limit.wire.test.mjs`: `a resource's entry takes the limit word between debounce and live`)

### Requirement: Procedures and forms refresh resources
`cx.Refresh` SHALL take resources beside shards (`ui.Refreshable`). A
successful answer of a procedure, and the stay answer of a form submitted in
place, SHALL carry `X-Templstack-Resources` with the names of the refreshed
resources the answering handler serves, joined by `,`, each once, in order
of first naming. A failed or redirected answer SHALL carry none. The
browser SHALL ask again for every set of each named resource it shows.

#### Scenario: A shard and a resource
- **WHEN** a procedure calls `cx.Refresh(todoList, posts)`
- **THEN** the answer carries `X-Templstack-Refresh: todos.list` and `X-Templstack-Resources: posts.list`

#### Scenario: Redirect
- **WHEN** a procedure calls `cx.Refresh(posts)` and `cx.Redirect("/done")`
- **THEN** the answer carries no `X-Templstack-Resources`

### Requirement: Resources read reactively in the browser
A reactive expression, attribute or block that reads `Get` SHALL be
reactive: the generator SHALL capture the resource (type `q`) and write the
read as `Get(templstackref.Consumed(ctx), ...)`. The browser SHALL read the
page's cache, bound from `r` without a request, ask once per update and
name for the sets it misses (up to 32 per request, after `ui.Debounce`),
keep what it shows until the answer lands, and set `Pending()` and
`Failed()` per resource name.

#### Scenario: First load
- **WHEN** a page whose text reads `posts.Get(ctx, page.Get())` loads
- **THEN** the browser sends no resource request

#### Scenario: A read in an event handler
- **WHEN** a handler reads `posts.Get(ctx, 3)` and the page holds no value for 3
- **THEN** the handler waits for the server's answer

#### Scenario: An argument changes
- **WHEN** `page` changes from 1 to 2
- **THEN** one request carries `[["2"]]`, the text keeps its value until the answer, and shows the new result

### Requirement: Test helpers read resources
`Client.Resource(resource, args...)` SHALL send one set as the runtime does,
arguments checked as `Call` checks them; `uitest.Value` SHALL read its
result, `Answer.Status` SHALL be the set's status for `[STATUS]`, and a
redirect SHALL read as `Answer.Redirect`. `uitest.Embedded[T](page,
resource, args...)` SHALL return the result the page carries for those
arguments and whether it carries one. `Answer.Refreshes` SHALL accept a
resource and read `X-Templstack-Resources`.

#### Scenario: Embedded equals the endpoint
- **WHEN** a test reads `Embedded[[]PostRow](page, posts, 1)` and `Value[[]PostRow](c.Resource(posts, 1))`
- **THEN** both give the same rows

#### Scenario: Nothing embedded
- **WHEN** the page reads `posts` only on the server
- **THEN** `Embedded` reports false

### Requirement: Waiting for a resource's answer
A browser read of a set without a value SHALL stop its binding silently:
texts, attributes, toggles and effects SHALL keep what they show and run
again when the answer lands; a derived value SHALL keep its last value, and
before its first one its readers SHALL wait too. Other errors SHALL be
reported as before.

#### Scenario: A text whose argument changes
- **WHEN** a text shows `posts.Get(ctx, page.Get())` and `page` changes to a set the page does not hold
- **THEN** the text keeps its value, nothing is logged, and the answer's value shows when it lands

#### Scenario: A derived value before its first answer
- **WHEN** a text shows a derived value that reads a resource the page holds no value of
- **THEN** the text keeps what the server rendered and shows no `undefined`

### Requirement: Waiting reads outside a binding
A leave guard whose condition waits SHALL keep its last value. An Effect's
first value, from the page or an answer, SHALL be its start value, and a
wait after its own write SHALL count as its own change. A handler or
`ui.After` function that reads a waiting derived value SHALL stop there,
warn once naming it, and ask for the value.

#### Scenario: A handler reads a waiting derived value
- **WHEN** a handler reads a derived value over a resource that no binding shows
- **THEN** the handler stops after its earlier writes, the console warns once to read the resource in the handler or show the value, and the next click finds the value

### Requirement: Batched resource requests
The browser SHALL send the sets of one resource name that one task wants in
one request, at most 32 sets each, more in further requests, each set once,
once the task is over: after a 0 ms timer, so that every listener of the
event that changed the arguments has run; with `ui.Debounce` it SHALL send
after the delay without a new want. Sets that no binding shows when the
request is built SHALL NOT be sent. A refresh SHALL send the sets wanted in
its update with it, the debounced ones included, and none of them again after
the delay.

#### Scenario: Twenty rows
- **WHEN** forty rows read `price.Get(ctx, row.ID)` for forty ids the page does not hold
- **THEN** two requests carry 32 and 8 sets (`browser/test/resource.test.mjs`: `twenty rows send one request of twenty sets; forty send 32 and 8`)

#### Scenario: A debounced burst
- **WHEN** a debounced resource's argument changes five times within the delay
- **THEN** one request carries the last set only (`browser/test/resource.test.mjs`: `debounce: a burst of changes sends one request with the last set, after the delay`)

#### Scenario: A change and a refresh in one turn
- **WHEN** a handler changes a debounced resource's argument and calls `Refresh()`, in either order
- **THEN** one request carries the new set at once, and none follows the delay

#### Scenario: One event, two listeners
- **WHEN** one `change` event of a field with `Bind(q)` and `on.Change(page.Set(1))` sets two arguments of a resource's read
- **THEN** one request asks for one set, `go` and `1`, and none for the set with `go` and the old page (`browser/test/shard.oneTask.test.mjs`: `one change event of a field with Bind(q) and on.Change(page.Set(1)) asks a resource for one set`)

### Requirement: Order of resource answers
An answer SHALL count only for the latest request of a set still in the
page's cache: an answer of an older request, or of a set refreshed or
dropped since, SHALL be ignored.

#### Scenario: Two refreshes
- **WHEN** a set is refreshed twice and the second answer lands before the first
- **THEN** the page shows the second answer's value

### Requirement: Failed resource requests
A set answered `[STATUS]`, a request answered with another status than
200 or 204, a network failure, a request without an answer read whole within
its time limit or a malformed answer SHALL keep the values shown, set
`Failed()` to `status N`, `stale page`, `network`, `timeout` (capability
`browser-runtime`, requirement "A resource request has a time limit") or
`malformed response`, and dispatch `templstack:error` with kind
`resource`. A success SHALL clear `Failed()`. A redirect answer SHALL be
followed as a shard's, unless none of its sets is current. That of a request
that only another tab's news of a session change caused SHALL NOT be followed
unless a handler of another cause waits for one of its current sets; the sets
then end without a value, silently ("What only another tab's news makes a tab ask never navigates it", capability `live-shards`).

#### Scenario: One set fails
- **WHEN** an answer holds `[404]` for one set and a value for another
- **THEN** the other set shows its value and `Failed()` is `status 404`

#### Scenario: No answer within the limit
- **WHEN** a resource request has no answer for 30 seconds
- **THEN** each set of it fails with `timeout`, keeping the value shown, and one `templstack:error` with `{ kind: "resource", status: 0, reason: "timeout" }` is dispatched (`browser` `resource.limit.test.mjs`: `a request without an answer fails with timeout at 30 s, once, and is not sent again`)

#### Scenario: A redirect after another tab's news
- **WHEN** a live resource asked again for another tab's sign-out is answered with a redirect to `/login`, with no handler waiting
- **THEN** nothing navigates, the value shown stays and no `templstack:error` is dispatched (`browser/test/sessionNews.redirect.test.mjs`: `a live resource asked again for another tab's sign-out does not take the page to the login`)

### Requirement: Retrying a failed set
A set that failed without a value SHALL be asked for again only by
`Refresh()`, the retry a page offers beside `Failed()`, by a handler's
read, or by a read after an update in which nothing showed it.

#### Scenario: A retry button
- **WHEN** a set failed and a handler calls `posts.Refresh()`
- **THEN** one request asks again for every set of posts the page shows

### Requirement: Pending resource requests
`Pending()` SHALL be true from the moment a set of the name is wanted until
its answer lands or it is dropped; a request under way SHALL count in the
page's busy mark. The sets of a request whose redirect answer is followed
SHALL stay pending until the destination is shown, its document load leaves
the page or, when another navigation takes the redirect's place first, that
one ended ("A redirect whose place another navigation takes", capability
`procedures`).

#### Scenario: Next page
- **WHEN** `page` changes to a set the page does not hold
- **THEN** `Pending()` is true until the answer lands

#### Scenario: A redirect whose place another navigation takes
- **WHEN** a refresh is answered with a redirect, another redirect takes its place, and that navigation is later refused
- **THEN** `Pending()` stays true until then and is false afterwards (`browser/test/redirectSuperseded.parts.test.mjs`: `a resource whose redirect is superseded stays pending until the other navigation ended`)

### Requirement: A handler's read of a resource
A handler SHALL read a resource with the page's value when it holds one
and no refresh of it is under way, without a request; otherwise it SHALL
wait for the answer, sent at once, without the debounce. A refresh named
by a call's answer SHALL be under way before the code after the call runs. A failure SHALL stop the handler as a failed call
does and set `Failed()`. A page left while it waits SHALL stop it silently.

#### Scenario: A cached set
- **WHEN** a handler reads `posts.Get(ctx, 1)` and the page holds the set
- **THEN** no request is sent

### Requirement: The page's resource cache
The cache SHALL belong to the page: a navigation in place or a refresh of
the page SHALL start a new one filled from its own table, a shard answer's
table SHALL overwrite the sets it carries unless the resource was refreshed
after the shard's request was sent, a name SHALL keep at most 256 sets
nothing shows, and leaving the page SHALL abort its requests and stop its
timers.

#### Scenario: A shard answer
- **WHEN** a shard answer's table carries a set that a text outside the shard shows
- **THEN** the text shows the new value without a request

#### Scenario: A shard answer older than a refresh
- **WHEN** a shard request is sent, then a call's answer refreshes posts, then the shard's answer lands
- **THEN** the page shows the refreshed value of posts, whichever answer lands first

### Requirement: Resources after a mutation
When a procedure call or a form submission is sent, the browser SHALL drop
the sets nothing shows, and a refreshed set that nothing shows when its
request is built SHALL be dropped, not kept with its old value. The names of `X-Templstack-Resources` SHALL be
asked again, one request per name with every set the page shows, unless
the answer refreshes the page. A set whose item the answer carries (a
resource declared with `ui.Refreshes`, see `single-flight`) SHALL not be
asked for; the other sets of the name, those that did not ride, SHALL be.

#### Scenario: A call refreshes posts
- **WHEN** a call's answer carries `X-Templstack-Resources: posts.list` while the page shows pages 1 and 2 of it
- **THEN** one request carries the sets of 1 and 2

#### Scenario: A set did not ride
- **WHEN** the answer carries `X-Templstack-Resources: posts.list` and `null` for the one set the page shows
- **THEN** one request carries that set, and the page shows its answer

#### Scenario: A set rode
- **WHEN** the answer carries `X-Templstack-Resources: posts.list` and the item of the one set the page shows
- **THEN** no resource request is sent

### Requirement: Resource reads in templates
The generator SHALL treat a resource's `Get`, `Pending` and `Failed` as
state: an expression that reads one SHALL become a binding, and an `if`,
`for` or `switch` whose header reads one a block. It SHALL write a read
the browser follows (a marker's expression, a derived value, an Effect's
value, anywhere in a block) as `res.Get(templstackref.Consumed(ctx), ...)`
and SHALL leave every other read with the plain context.

#### Scenario: A list over a resource
- **WHEN** a template has `for _, p := range posts.Get(ctx, page.Get()) { ... }`
- **THEN** the loop is a block whose header reads `posts.Get(templstackref.Consumed(ctx), page.Get())`

#### Scenario: A static read beside a followed one
- **WHEN** a template reads `{{ first := posts.Get(ctx, 1) }}` and shows `{ len(posts.Get(ctx, page.Get())) }`
- **THEN** the first read keeps `ctx` and the second is written with `templstackref.Consumed(ctx)`

#### Scenario: A read in a handler
- **WHEN** a handler reads `posts.Get(ctx, page.Get())`
- **THEN** its Go keeps `ctx`

#### Scenario: A block over a result with fields it does not show
- **WHEN** a block reads `account.Get(ctx).Name` of a result that also has `Email`
- **THEN** the block is built, without the warning about unshown fields

### Requirement: Warnings about resource reads
The generator SHALL warn at a resource read in a component's argument
outside a block, at a read, in a handler, an Effect's function or a
`ui.After` function, of a derived value of a resource that the file reads
nowhere else, and at a resource read in a `{{ }}` statement outside every
block whose argument, outside function literals and markers, reads state that
is not a `Get` of URL state the page declares, nor a read of a value `Derived`
from such a key (`count.Get()`, `Derived` values of other state, `State`
signals): nothing renders that read again when the state changes. The
text SHALL be `READ takes STATE, which is state, outside every block: it is
read once per render and never follows STATE; read READ in the markup that
shows it, or pass the signal to a component that reads it there`, READ being
the resource read and STATE the first read of state in its arguments. A `Get`
of URL state the page declares in that argument SHALL NOT warn: its key is a
render key (capability `url-state`), which a navigation renders again.

The warning at a component's argument SHALL be `READ is read once here: a
component given the value does not show a later refresh or argument change;
read the resource in the component, or keep the first value with {{ v := READ
}}`. It SHALL NOT be made in a function whose markup the browser never renders,
and in a component, a layout or a `csr=false` page that other markup places it
SHALL go on with `; nothing to do where every page that shows it is marked
csr=false (the browser renders nothing again there)`, as "A value read once is not warned where the browser renders nothing"
(capability `templ-integration`)
says.

#### Scenario: A component's argument
- **WHEN** a template calls `@List(posts.Get(ctx, 1))` outside a block
- **THEN** the generator warns that `posts.Get(ctx, 1)` is read once here

#### Scenario: A derived value read in a handler only
- **WHEN** a handler reads `cost.Get()` of `Derived(ctx, price.Get(ctx, id.Get()))` and nothing else reads `cost`
- **THEN** the generator warns that the read stops the function while the value waits

#### Scenario: A statement's read from local state
- **WHEN** a page declares `{{ page := State(ctx, 1) }}` and reads `{{ list := items.Get(ctx, page.Get()) }}` outside every block
- **THEN** the warning is `app.templ:77:13: items.Get(ctx, page.Get()) takes page.Get(), which is state, outside every block: it is read once per render and never follows page.Get(); read items.Get(ctx, page.Get()) in the markup that shows it, or pass the signal to a component that reads it there` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: A statement's read from URL state
- **WHEN** a page declares `{{ page := Query(ctx, "page", 1) }}` and reads `{{ list := items.Get(ctx, page.Get()) }}` outside every block
- **THEN** no warning is made for the read and `page` is a render key (`internal/templgen` `TestRenderKeys`: `Statement`)

#### Scenario: A component's argument in a component
- **WHEN** a component gives `posts.Get(ctx, 1)` to another outside a block
- **THEN** the warning at the read goes on after `{{ v := posts.Get(ctx, 1) }}` with `; nothing to do where every page that shows it is marked csr=false (the browser renders nothing again there)` (`internal/templgen` `TestWarnings`, case `waits`)

#### Scenario: A component's argument where the browser renders nothing
- **WHEN** a `csr=false` page, or an unexported component that only such pages place, gives `posts.Get(ctx, 1)` to a component
- **THEN** no warning is made for it (`internal/templgen` `TestReadOnceOnPages`, `TestReadOnceInComponents`)

### Requirement: Blocks waiting for a resource
A block whose run reads a set without a value SHALL keep its region,
report nothing, and render again when the answer lands.

#### Scenario: A header waiting
- **WHEN** a block's header reads a set the page does not hold
- **THEN** the block shows the server's render until the answer, then renders from it

#### Scenario: A row the browser makes
- **WHEN** a block makes a row whose text reads a set that never answers
- **THEN** the block stays at its previous render and nothing is logged

### Requirement: A resource capture is checked
A marker's or a block's capture whose descriptor is `q` SHALL be a
resource; a plain value or a shard there SHALL fail the render.

#### Scenario: A name written as a string
- **WHEN** generated code passes `"posts.list"` where the expression takes a resource
- **THEN** the render fails with `capture 0 is a value of type t where the expression takes a resource`

### Requirement: Warning about published fields
The generator SHALL warn, once per resource and file, when the result of
a followed read holds an exported field the file never reads, and SHALL
generate the page all the same. A field that a binding names by a constant,
`BindField(s, "F")` or `BindAt(rows, key, "F")` (and `Key`, which `BindAt` binds
by), SHALL count as read: the browser reads and writes it. A name that is not a
constant counts nothing.
A struct passed to a component counts as read by what that component reads:
a component the generator can read (of the file's package or of another package
of the module) adds the fields its form reads, through the components it
renders; anything else (a Go function, a component value, a component of
another module, a component marked `//templstack:server`, a shard placement)
counts every field of the struct, since the whole value travels. A call of
`rx`, `on` or `templ` counts nothing. A field that no one reads SHALL still
warn.

#### Scenario: An unread field
- **WHEN** a template shows `account.Get(ctx).Name` and nothing reads `Account.Email`
- **THEN** the generator warns that `Account.Email` is read nowhere in this file

#### Scenario: A field read in a handler
- **WHEN** a template shows `profile.Get(ctx).Name` and a handler reads `profile.Get(ctx).Bio`
- **THEN** the generator does not warn

#### Scenario: A field a binding names
- **WHEN** a page binds `BindField(n, "Text")` of a `Note` with `Text` and `Extra`, and another binds `BindAt(rows, t.Key, "Done")` of a `Task`
- **THEN** the generator warns only that `Note.Extra` is read nowhere in this file, and not of `Note.Text`, `Task.Done` or `Task.Key` (`internal/templgen` `TestBindingsReadFields`)

#### Scenario: A struct passed to components
- **WHEN** a page ranges the followed `cards` and passes each `Card` to `kit.ItemCard`, which shows `Title` and passes the card on to `kit.Badge`, which shows `Kind`, and `Extra` is read by no component
- **THEN** the generator warns only that `Card.Extra` is read nowhere in this file, and not of `Card.Title`, `Card.Kind` or `Card.ID` (`internal/templgen` `TestPassedReadsCountTheCallee`, page `Cards`)

#### Scenario: A field of struct type passed on
- **WHEN** a page reads `shelf.Get(ctx)`, shows `s.Name` and passes `s.Top`, a struct, to `kit.Row`, which shows its `Name` and `Length`
- **THEN** the generator does not warn (`internal/templgen` `TestPassedReadsCountTheCallee`, page `Tracks`)

#### Scenario: A struct the generator cannot read
- **WHEN** a page passes a followed result whole to a shard placement, `@dealShard.Component(d)`, or to a component marked `//templstack:server`, `@kit.Vault(s)`
- **THEN** every field of the struct counts as read, and the generator does not warn (`internal/templgen` `TestPassedReadsCountTheCallee`, pages `Deals`, `Followed`)

### Requirement: A mutation's shard content fills the cache
A mutation that refreshes a shard and a resource SHALL refresh the
resource first, so the results that the shard's content rendered after the
mutation carries fill the cache.

#### Scenario: A rider's content shows a new set
- **WHEN** a call's answer carries a shard's content showing posts at 2 and names posts as refreshed
- **THEN** posts at 2 shows with no request of its own

### Requirement: Resources in the frame of layouts
The frame digest SHALL cover the results of a layout's followed reads and
SHALL leave out those of the page's.

#### Scenario: Two pages reading other sets
- **WHEN** two pages of one layout read posts at 1 and at 2
- **THEN** they announce the same frame

#### Scenario: A layout's value differs
- **WHEN** a layout's followed read gives another result with the same markup
- **THEN** the page announces another frame

### Requirement: A page swap and the resource cache
A page swap SHALL put the new region's resource results in the cache
before the region binds, skipping the resources refreshed since the page
was fetched.

#### Scenario: A swap to a page of another set
- **WHEN** a navigation swaps the region to a page that reads posts at 2
- **THEN** posts at 2 shows with no resource request, and the layout keeps its value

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
form's answer in place that carries resources; and, for a live connection and
for each update of its names, once per live shard, live resource and server
event it lists, each at its own endpoint path, with none of its own. Two reads of one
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

#### Scenario: An update of a live connection's names
- **WHEN** a live connection that listed one live shard updates its names to two live shards, a live resource and a server event
- **THEN** the root middleware runs once for each, at its own endpoint path, and not for the update itself (`ui` `TestMiddlewareRunsLiveNamesUpdate`)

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

### Requirement: Resource reads asked again after a network failure
A resource request, one set or a batch, whose fetch failed without an answer
SHALL be sent again as one request with the same body, as a shard request is
(Shard requests asked again after a network failure): after 100, 200, 400,
800 and 1600 ms, five retries, while a set of it is still the latest of its
entry and something still reads it: a binding the page shows, a waiting
handler's read, a forced read until it settles (a handler stopped at a
derived value that waits for it) or a refresh. A set that nothing reads when a retry is due
SHALL leave the cache and be dropped from the retry; when no set is left,
nothing is sent. Such a set SHALL report no failure over the content shown
and SHALL be read anew when it is shown again. A change of the argument or a
refresh SHALL send its own read at once (after the delay for a debounced
resource), as for a shard; one that comes while a try is in flight keeps
that try, which is not aborted, and its answer SHALL be ignored. Meanwhile `Pending()` SHALL stay true and nothing
be reported; after the last retry each set SHALL fail as before
(`network`). An answer of any status SHALL NOT be sent again.

#### Scenario: A read heals
- **WHEN** a resource read fails without an answer and its second send answers
- **THEN** the second send goes out after 100 ms with the same body, the value shows, `Pending()` was true meanwhile, and no failure is reported (`browser` `networkChange.reads.test.mjs`)

#### Scenario: A batch
- **WHEN** a request of three sets fails without an answer
- **THEN** one request of the same three sets is sent again, and each set shows its value (`browser` `networkChange.reads.test.mjs`)

#### Scenario: Retries used up
- **WHEN** a read and each of its five retries fail without an answer
- **THEN** six requests were sent, `Failed()` is `network` and one `templstack:error` of kind `resource` is dispatched (`browser` `networkChange.reads.test.mjs`)

#### Scenario: Refresh while a retry waits
- **WHEN** a set is refreshed while a retry waits
- **THEN** the retry is dropped and the newer answer shows (`browser` `networkChange.reads.test.mjs`)

#### Scenario: A page changes while a retry waits
- **WHEN** a read of page 2 fails without an answer and the page changes to 3 while the retry waits
- **THEN** page 3 is read at once, page 2 is not retried and leaves the cache, no failure is reported, and page 2 is read anew when shown again (`browser` `retryTurn.reads.test.mjs`: `G A1: a page change while a read's retry waits reads the new page; the retry is dropped`)

#### Scenario: A page no longer shown keeps failing
- **WHEN** a read of a page the visitor left would keep failing
- **THEN** it is read once, the content shown stays, and no failure, `templstack:error` or console line results (`browser` `retryTurn.reads.test.mjs`: `G A1: a read of a page no longer shown that keeps failing reports no failure`)

#### Scenario: A debounced page change
- **WHEN** a debounced read fails and the page changes while the retry waits
- **THEN** the retry is not sent for a page nothing shows, and the new page is read after the delay (`browser` `retryTurn.reads.test.mjs`: `G A2: a debounced page change while a read's retry waits reads the new page after the debounce`)

#### Scenario: A page changed and back
- **WHEN** the page changes and changes back while a retry waits
- **THEN** the retry answers it (`browser` `retryTurn.reads.test.mjs`: `G A3: a page changed and back while a read's retry waits: the retry answers it`)

#### Scenario: A Refresh while a retry waits, as the page shows
- **WHEN** `Refresh()` runs on the set while a retry waits
- **THEN** the read is sent at once and the retry is dropped (`browser` `retryTurn.reads.test.mjs`: `G A4: a Refresh() while a read's retry waits reads at once; the retry is dropped`)

#### Scenario: A page back after the retries
- **WHEN** a read and its five retries fail, and the page changes away and back
- **THEN** the failure was reported once, and each page change sends its read, the answer of the page shown replacing the failure (`browser` `retryTurn.reads.test.mjs`: `G B: a read whose retries are used up is read again when its page comes back`)

#### Scenario: A Refresh while a try is under way
- **WHEN** `Refresh()` runs on the set while a retry of its read is in flight, and the retry's answer arrives after the refresh's
- **THEN** the refresh's read is sent at once, the retry is not aborted, its answer is ignored, the refresh's answer shows and no failure is reported (`browser` `retryTurn.reads.test.mjs`: `G A4: a Refresh() while a read's retry is under way reads at once; the retry's answer is ignored`)

#### Scenario: A handler's read that nothing shows
- **WHEN** a handler's read of a set no binding shows fails without an answer
- **THEN** it is sent again after 100 ms, the handler gets the value and no failure is reported (`browser` `retryTurn.reads.test.mjs`: `G: a handler's read that nothing shows keeps its retry`)

#### Scenario: A forced read that nothing shows
- **WHEN** a forced read of a set no binding shows fails without an answer
- **THEN** it is sent again after 100 ms, the handler's next run finds its value, and no failure is reported (`browser` `retryTurn.reads.test.mjs`: `G: a forced read that nothing shows keeps its retry`)

### Requirement: Optional values in a resource
A resource SHALL take optional values (`*bool`, `*int`, `*float64`, `*string`) as
arguments and hold them in its result, in a struct field or a slice element, as
`null` for nil and the scalar's form otherwise, with the descriptor of the type
in each entry of its answer. Pointer identity SHALL NOT travel: two fields never
share a pointer in the browser.

#### Scenario: A result with optional fields
- **WHEN** a resource whose result is a struct of a title and a `*bool`, `*int`, `*float64` and `*string` is read for `0` and for `2`
- **THEN** the entries are `["{Title:t,News:?b,Count:?i,Rate:?f,Note:?t}",{"Title":"none","News":null,"Count":null,"Rate":null,"Note":null}]` and `[...,{"Title":"some","News":true,"Count":"2","Rate":"1.5","Note":""}]` (`ui` `TestCallOptionalValues`)

#### Scenario: Nil as an argument in a view
- **WHEN** an expression reads `picks.Get(ctx, nil, 1)` of a resource whose first argument is a `*bool`
- **THEN** it passes `null` (`internal/transpile` `TestResourceSources`: `resourceNil`)

### Requirement: A refused body is told without more than a little of it
A 400 for a body of a framework endpoint that does not decode (a procedure
call, a resource, a shard, a live connection and its detach, a stream's
attach, a page data request and a view navigation) SHALL say what did not
decode, quoting at most 40 characters of a text the client sent; a well-formed
shard instance or signal identity, at most 67 characters, SHALL be quoted
whole.

Malformed arguments of a procedure or a resource SHALL be told only as `the
body is not a JSON array`. Other malformed JSON, of a shard or live connection
request, of the rest of a resource request and of the object a procedure with
`ui.Refreshes` gets, SHALL be told by its cause and its offset. A detach body
of another form SHALL get one fixed text that says the form expected and
quotes nothing.

The text of an error the framework did not make of the body, such as what the
body's reader failed with, SHALL NOT be sent: the 400 SHALL say `the body
could not be read` in its place, or, where arguments were being read, `the
body is not a JSON array`.

#### Scenario: Long names and numbers
- **WHEN** a shard gets a signal identity of 5000 digits, a member twice under a name of 5000 bytes or a syntax error below it, a live connection a name of 5000 bytes twice, and a detach an unknown member of 500 bytes
- **THEN** each answers 400 saying why, holding at most 40 characters of the name or the digits (`ui` `TestRefusalQuotesAtMostFortyCharacters`)

#### Scenario: A body that cannot be read
- **WHEN** a live connection's body arrives late and a detach's ends early
- **THEN** both answer `400 bad request: the body could not be read`, which names no address (`ui` `TestRefusalOfUnreadBodyHoldsNoAddress`)
