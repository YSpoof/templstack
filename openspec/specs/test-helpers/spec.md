# test-helpers Specification

## Purpose

Lets an application test its pages, procedures, streams, shards and forms
through its `http.Handler`, as the browser and its runtime use them, without
a browser and without writing the wire format by hand.

## Requirements

### Requirement: A client is one visitor of one handler
`uitest.New(t, h)` SHALL return a client that serves each request to `h` in
the same process, without a network and without following redirects, as an
HTTPS request to the host `localhost`. A client SHALL reach only what `h`
serves: with a handler of one tree, a name of another tree is answered as
that handler answers it.

#### Scenario: Development mode
- **WHEN** a test with `TEMPLSTACK_DEV=1` gets `/` through a client
- **THEN** the development host check passes and the page is served

#### Scenario: Redirect not followed
- **WHEN** a page answers 303 to `/signin`
- **THEN** the answer has status 303 and `Redirect()` returns `/signin`

#### Scenario: Another tree
- **WHEN** a client of one tree's handler calls a procedure that belongs to another tree
- **THEN** the answer is 404

### Requirement: Failures of a helper
Every helper SHALL mark itself with `t.Helper()` and fail with `t.Fatalf`,
on the `t` of the client that made the request. A value of the wrong kind
SHALL fail naming the helper, before any request. A handler panic SHALL be
recovered and fail the test with the value and the stack; a panic with
`http.ErrAbortHandler` SHALL be raised again, as `net/http` lets it pass.

#### Scenario: Wrong value
- **WHEN** a test passes a shard to `Call`
- **THEN** the test fails with a message that names `uitest.Call` and the handler receives no request

#### Scenario: Handler panics
- **WHEN** a page panics with `"broken"`
- **THEN** the test fails with a message that holds `broken` and the stack

### Requirement: Subtests
`c.With(t)` SHALL return a client that shares the handler and the cookie jar
of `c`, starts with a copy of its `Header`, and reports to `t`. An answer
SHALL report to the `t` of the client that made it, so a subtest or a
parallel test never fails its parent from its own goroutine.

#### Scenario: Parallel subtest
- **WHEN** a subtest calls `t.Parallel()` and fails through `c.With(t).Call(...)`
- **THEN** the subtest fails and the parent test only reports the subtest's failure

#### Scenario: Shared visitor
- **WHEN** a parent signs in through `c` and a subtest gets a guarded page through `c.With(t)`
- **THEN** the subtest sees the session

### Requirement: Fake time
A client SHALL start no goroutine of its own, so it works inside a
`testing/synctest` bubble. Goroutines the handler starts, such as a
stream's function, run in the bubble.

#### Scenario: Stream in a bubble
- **WHEN** a test inside `synctest.Test` reads a stream that sends a value every second for ten seconds
- **THEN** the answer holds ten values and the test takes no real ten seconds

### Requirement: What each request carries
Every request SHALL carry the client's `Header` under the helper's own
headers, and the jar's cookies. `Get` SHALL send `Sec-Fetch-Site: none`.
Every other helper SHALL send `Sec-Fetch-Site: same-origin`, and each POST
`Origin: https://localhost`. `Call`, `Refresh`, `Stream` and an `InPlace`
submission SHALL send `X-Templstack-Request: 1`; `Navigate` SHALL send
`X-Templstack-Navigate: 1`.

#### Scenario: Header of the client
- **WHEN** a test sets `c.Header.Set("Accept-Language", "pt-BR")` and gets a page
- **THEN** the handler receives `Accept-Language: pt-BR`

#### Scenario: Call headers
- **WHEN** a test calls a procedure
- **THEN** the request is a POST with `Sec-Fetch-Site: same-origin`, `Origin: https://localhost` and `X-Templstack-Request: 1`

### Requirement: No build header
The helpers SHALL NOT send `X-Templstack-Page`, which a browser's runtime
always sends, so no request of theirs is refused as coming from a page of
another build. A test of that refusal SHALL send the header through `Do`.

#### Scenario: Call served
- **WHEN** a test calls a procedure through `Call`
- **THEN** the request carries no `X-Templstack-Page` and is served

### Requirement: Cookies between requests
A client of `New` SHALL keep the cookies its answers set, the `Secure` ones
with the `__Host-` prefix included, send them with later requests, and drop
deleted ones. `c.Cookie(name)` SHALL return the value as `ui.Cookie` reads
it, "" when there is none; `c.SetCookie(name, value)` SHALL store it as
`ui.SetCookie` writes it, the session's name included. The name is given
without a prefix in either mode. Two clients SHALL share no cookie.

#### Scenario: Signed in outside development mode
- **WHEN** a client calls a procedure that starts a session and then gets a page that reads it
- **THEN** the page sees the session

#### Scenario: Same test in both modes
- **WHEN** a test calls `c.SetCookie("theme", "dark")` and gets a page that reads `ui.Cookie(ctx, "theme")`, with and without `TEMPLSTACK_DEV=1`
- **THEN** the page reads `dark` in both runs

#### Scenario: Another visitor
- **WHEN** a second client gets the same page
- **THEN** it carries no cookie of the first

#### Scenario: Jar of a plain client
- **WHEN** a plain client gets a page whose answer sets a `Secure` cookie and a `__Host-` cookie beside a plain one
- **THEN** the next request carries only the plain cookie

### Requirement: Answers
Every request SHALL return an answer with the status, the headers and the
body as the handler wrote them. `Redirect()` SHALL return the `Location` of
a 3xx answer, the `X-Templstack-Redirect` of a 204 answer, and "" for any
other answer.

#### Scenario: Redirect answer in place
- **WHEN** a procedure redirects to `/` and the call answers 204 with `X-Templstack-Redirect: /`
- **THEN** `Redirect()` returns `/`

#### Scenario: Not found
- **WHEN** a client gets a path that names no page
- **THEN** the answer has status 404 and the error page as its body

### Requirement: Clean bodies
`Clean()` SHALL return the body without the marker comments, the signal
table and the `data-ts-` attributes that carry the token of its render, or
every one when there is no token. It SHALL also remove every attribute named
in `browser/testdata/protocol.json` (`data-templstack-`), the runtime's
script element and the framework's stylesheet link. Nothing else SHALL
change.

#### Scenario: Counter page
- **WHEN** a test gets the counter page and reads `Clean()`
- **THEN** it holds `<p class="count">0</p>`, and no `<script` of the runtime, no `data-templstack-token` and no `<!--ts=` comment

#### Scenario: Marker in user data
- **WHEN** a page spreads visitor data that holds `data-ts-x="b a 1 []"`, without the render's token
- **THEN** `Clean()` keeps that attribute, as the browser ignores it

#### Scenario: Author attribute of the framework
- **WHEN** a link carries `data-templstack-reload`
- **THEN** `Clean()` removes it, and `Body` keeps it

### Requirement: Loading pages
`Get(path)` SHALL request the page as a document load, and `Navigate(path)`
as the runtime's fetch, so a page that redirects answers 204 with
`X-Templstack-Redirect`. `path` is a string: a typed link is passed as
`string(link)`.

#### Scenario: Guarded page as a document
- **WHEN** a client that is not signed in gets a guarded page with `Get`
- **THEN** the answer is 303 and `Redirect()` returns the sign-in page

#### Scenario: Guarded page in place
- **WHEN** the same client requests it with `Navigate`
- **THEN** the answer is 204 and `Redirect()` returns the sign-in page

### Requirement: Arguments are checked as a call site checks them
`Call`, `Refresh` and `Stream` SHALL check the count, then take each argument
assignable to its parameter's type. An argument of type `int`, `float64`,
`string` or `bool` SHALL be converted to a parameter of that underlying type
when no value is lost: `int` to `float64` within 2^53, `float64` to `int`
when whole and in range. Any other argument SHALL fail the test before the
request, naming its position, its type and the parameter's type.

#### Scenario: Integer constant for a float
- **WHEN** a test calls `c.Call(scale, 2)` for a procedure that takes a `float64`
- **THEN** the procedure receives `2.0`

#### Scenario: Integer constant for a named type
- **WHEN** a test calls `c.Call(toggle, 1)` for a procedure that takes `type ID int`
- **THEN** the procedure receives `ID(1)`

#### Scenario: Fraction for an int
- **WHEN** a test calls `c.Call(toggle, 1.5)`
- **THEN** the test fails with a message that argument 1 is a float64 that is not a whole number, and no request is sent

#### Scenario: Another named type
- **WHEN** a test passes a value of `type Count int` for a parameter of `type ID int`
- **THEN** the test fails naming both types, and no request is sent

#### Scenario: Wrong count
- **WHEN** a test calls `c.Call(greet)` for a procedure with one parameter
- **THEN** the test fails with a message that the procedure takes 1 argument

### Requirement: Calling a procedure
`Call(proc, args...)` SHALL call the procedure declared as `proc` as the
runtime does, with the checked arguments.

#### Scenario: Greeting
- **WHEN** a test calls `c.Call(greet, "Ada")`
- **THEN** the answer is 200 and `uitest.Value[string](answer)` is `Hello, Ada, from the server.`

### Requirement: Reading a result
`uitest.Value[R](answer)` SHALL return the result of a procedure call as a
value of type `R`. It SHALL fail the test when the answer is not a 200
result, or when the result's type is not `R`.

#### Scenario: Boolean result
- **WHEN** a sign-in with a wrong password answers 200 with the result `false`
- **THEN** `uitest.Value[bool](answer)` returns `false`

#### Scenario: Redirect instead of a result
- **WHEN** `uitest.Value[bool]` reads a 204 redirect answer
- **THEN** the test fails with a message that holds the status 204

### Requirement: What a call asks of the page
`a.Refreshes(shard)` SHALL report whether the answer asks the browser to
render the shard declared as `shard` again. `a.Emitted()` SHALL return the
events the answer carries, in order, each with its name and its detail (""
when it has none), and none when it carries none.

#### Scenario: Refresh after adding
- **WHEN** a call to the procedure `add` refreshes the shard `list`
- **THEN** `Refreshes(list)` is true and `Refreshes(results)` is false

#### Scenario: Toast
- **WHEN** a call emits `app:toast` with the detail `saved: milk`
- **THEN** `Emitted()` returns one event with name `app:toast` and detail `saved: milk`

### Requirement: Streams
`Stream(stream, args...)` SHALL open the stream declared as `stream` as the
runtime does and return its answer once the handler returns.
`uitest.Frames[V](answer)` SHALL return the values sent, as `V`, and whether
the stream failed (`["fail"]` or `["shutdown"]`), skipping ping frames. It
SHALL fail the test when the answer is no stream, a value is not a `V`, or
the last frame is missing, unless `StreamFirst` cut the stream.

#### Scenario: Count to three
- **WHEN** a stream sends 1, 2 and 3 and returns `nil`
- **THEN** `Frames[int]` returns `[1 2 3]` and `false`

#### Scenario: Failing stream
- **WHEN** a stream sends 1 and returns an error
- **THEN** `Frames[int]` returns `[1]` and `true`

#### Scenario: Idle stream in a bubble
- **WHEN** a test inside `synctest.Test` reads a stream that sends 1, waits 50 seconds, sends 2 and returns `nil`
- **THEN** `Frames[int]` returns `[1 2]` and `false`

### Requirement: Finding a shard on a page
`a.Shard(shard, n)` SHALL return the nth placement, counting from 1 in
document order, nested ones included, of the shard declared as `shard` among
the markers that carry the render's token. With no such placement it SHALL
fail the test naming the shard, `n` and the count found.

#### Scenario: Second placement
- **WHEN** a page places a shard twice and a test asks for `Shard(results, 2)`
- **THEN** it gets the second placement, with its instance and its arguments

#### Scenario: Nested placement
- **WHEN** a shard places another shard in its content
- **THEN** `Shard(inner, 1)` finds the inner placement in the page and in the outer shard's answer

#### Scenario: Missing shard
- **WHEN** a test asks for `Shard(results, 3)` on that page
- **THEN** the test fails with a message that names the shard, 3 and the 2 placements found

### Requirement: Rendering a shard again
`Refresh(placement, args...)` SHALL request the shard's content as the
runtime does, for the placement's instance: with the placed arguments, or
with `args`, checked as call arguments, a signal argument keeping its
identity. It SHALL send the signals of the instance's scope with the values
the page rendered, as a browser does on its first refresh.

#### Scenario: New value for a signal argument
- **WHEN** a test refreshes the first placement of a search shard with `"gol"` and `5`
- **THEN** the answer is 200 and its `Clean()` lists only `golang`

#### Scenario: Own state
- **WHEN** a shard keeps a step in a signal of its own scope, which the page rendered at 3 from its query where the shard's initial value is 0, and a test refreshes it
- **THEN** the request carries the step's identity with 3, and the content renders the step at 3

### Requirement: Submitting a form
`Submit(page, form, values, options...)` SHALL post `values` to the URL the
form declared as `form` posts to from `page`, as a browser without
JavaScript does, and with `InPlace()` as the runtime does. Field names are
those of the form, rows included (`Items.0.Description`).

#### Scenario: Success without JavaScript
- **WHEN** a test submits valid values to the sign-up form
- **THEN** the answer is 303 and `Redirect()` returns the destination

#### Scenario: Failure without JavaScript
- **WHEN** a test submits an age of `12`
- **THEN** the answer is 422 and `Clean()` shows the page with the error next to the field

#### Scenario: Rows
- **WHEN** a test submits `Items.0.Description=Pump` and `Items.1.Description=Hose`
- **THEN** the form's function receives two rows

### Requirement: Files
A form with a file field SHALL be submitted as multipart.
`File(field, filename, content)` SHALL add a file, its content type taken
from the file name's extension, `application/octet-stream` when unknown;
`FileType` SHALL state it. A file field without a file SHALL be sent as the
empty part with `filename=""` that a browser sends.

#### Scenario: Upload
- **WHEN** a test submits `File("Avatar", "a.png", data)`
- **THEN** the function receives one file named `a.png` of type `image/png` holding `data`

#### Scenario: No file chosen
- **WHEN** a test submits a form with a file field and no `File` option
- **THEN** the field is `nil` in the function, as for a browser

### Requirement: Answers to a submission
`FormErrors()` SHALL return the field errors of a 422 answer to a submission
in place, keyed by field path, "" for the form's own error, an empty map
when there are none, and nil for any other answer. `Stayed()` SHALL report
whether the answer is a success that stays on the page, and whether it
keeps the values.

#### Scenario: Name taken
- **WHEN** the form answers in place that the name is taken
- **THEN** the answer is 422 and `FormErrors()` returns `{"": "This name is taken: try another."}`

#### Scenario: Row error
- **WHEN** the second row's description is missing
- **THEN** `FormErrors()` holds the key `Items.1.Description`

#### Scenario: Stay and keep the values
- **WHEN** a form's function calls `cx.Stay(ui.KeepValues)` for a submission in place
- **THEN** the answer is 204 and `Stayed()` returns true and true

### Requirement: Flash of an answer
`a.Flash()` SHALL return the kind and text of the flash the answer delivers,
by the cookie of a redirect answer or by the header of an answer that does
not navigate, and two empty strings when it delivers none.

#### Scenario: Flash before a redirect
- **WHEN** a form's function sets the flash `success` `Saved` and redirects, for a document submission
- **THEN** `Flash()` on the 303 returns `success` and `Saved`, and the destination's render reads it through the jar

#### Scenario: Flash in place
- **WHEN** a form's function sets a flash and stays, for a submission in place
- **THEN** `Flash()` on the 204 returns that flash

### Requirement: Any other request
`Do(r)` SHALL send `r` with its method, path, headers and body, made a
request to the client's origin (HTTPS to `localhost`, or `http://host` for a
plain client), with the client's `Header` under its own headers. It SHALL
add the jar's cookies unless `r` has a `Cookie` header, keep the cookies of
the answer, and add no other header. Through `Do` of the HTTPS client the
development host refusal cannot be reached, as the host is replaced.

#### Scenario: Call without the runtime's header
- **WHEN** a test sends a POST to a procedure's endpoint through `Do` without `X-Templstack-Request`
- **THEN** the answer is 403

#### Scenario: Planted cookie
- **WHEN** a test sends a request through `Do` with its own `Cookie` header
- **THEN** the handler receives that header and none of the jar's cookies

### Requirement: Reading the first values of a stream
`c.StreamFirst(n, stream, args...)` SHALL open the stream as `Stream` does,
cancel its request once it sent `n` values, as a page that goes away does,
and return the answer once the handler returned, also when the stream ended
sooner. An `n` below 1 SHALL fail the test.

#### Scenario: Clock that never ends
- **WHEN** a test inside `synctest.Test` calls `c.StreamFirst(3, clock)` for a stream that sends a value a second until its client goes away
- **THEN** it returns, and `Frames[string]` returns the three values and `false`

### Requirement: Placed signal arguments come from the table
`a.Shard(shard, n)` SHALL give each signal argument of the placement the
identity, type and value that the signal table of the answer's render holds,
so `Refresh` without arguments sends what the runtime would send for an
untouched page.

#### Scenario: Refresh with the placed value
- **WHEN** a page places a search shard with its query signal holding `go` and a test refreshes that placement without arguments
- **THEN** the request's first argument is `[0,"t","go"]` and the answer lists the results for `go`

#### Scenario: Placement without a table entry
- **WHEN** a placement's argument refers to an identity the answer's table lacks
- **THEN** `Refresh` fails the test with a message that names the shard and the identity

### Requirement: Cookies of a handler declared plain HTTP
A client's requests are HTTPS, so a handler wrapped in `ui.PlainHTTP` SHALL
answer them with the cookies of the secure form, which `c.Cookie`,
`c.SetCookie` and `a.Flash()` use too.

#### Scenario: Handler declared plain HTTP
- **WHEN** a client of `ui.PlainHTTP(h, "localhost")` sets and reads cookies, signs in and reads a redirect's flash, outside development mode
- **THEN** `c.Cookie`, `c.SetCookie` and `a.Flash()` work as for `ui.Hosts(h, "localhost")`

### Requirement: The state a refresh sends
The signals `Refresh` sends SHALL be those of the instance and of the shards
nested in it that the signal table of the answer the placement came from
holds, each with the table's type and value, as a browser sends them. A
signal the shard creates with `State` SHALL be sent whether or not a marker
captures it, as it reaches the browser either way; an answer without a
signal table SHALL send none.

#### Scenario: Uncaptured signal
- **WHEN** a shard creates a signal of its own scope that no marker captures, and a test refreshes it
- **THEN** the request carries it, with the value the table holds

#### Scenario: Nested scope
- **WHEN** a shard places another shard in its content and a test refreshes the outer one
- **THEN** the request carries the outer shard's signals and those of the inner instance, and nothing else

#### Scenario: Placement of a shard's answer
- **WHEN** a test refreshes the inner placement found in the outer shard's answer
- **THEN** the request carries the values of that answer's signal table

### Requirement: A client of a plain HTTP page
`uitest.NewPlain(t, h, host)` SHALL return a client as `New` does whose
origin is `http://host`, as a browser on a plain HTTP page. `host` SHALL pass the checks of an entry of `ui.Hosts`, else the
test fails naming `uitest.NewPlain`. Its requests SHALL carry no TLS, `Host:
host` and the scheme `http`. `c.With(t)` SHALL keep the origin.

#### Scenario: Host not in the allowlist
- **WHEN** a plain client of another host gets a page of `ui.PlainHTTP(h, host)`
- **THEN** the answer is 403

#### Scenario: Bad host
- **WHEN** a test calls `NewPlain` with `http://lan.example`
- **THEN** the test fails naming `uitest.NewPlain` and the entry rule

### Requirement: What a plain client's requests carry
A client of `NewPlain` on a host that is not local SHALL send no `Sec-Fetch-Site`, `Sec-Fetch-Mode`,
`Sec-Fetch-Dest` or `Sec-Fetch-User` header, as a browser sends none to an
origin that is not trustworthy, and `Origin: http://host` on the requests
where the HTTPS client sends `Origin`. Its other headers SHALL be those of
the HTTPS client.

#### Scenario: Plain client's headers
- **WHEN** a plain client of `192.168.1.5:8080` gets, navigates, calls, submits, refreshes and opens a stream
- **THEN** no request carries TLS or a `Sec-Fetch-*` header, each has `Host: 192.168.1.5:8080`, and each POST carries `Origin: http://192.168.1.5:8080`

#### Scenario: Cross-origin check by Origin and Host
- **WHEN** a plain client calls a procedure and refreshes a shard, and sends a call through `Do` with the `Origin` of another host
- **THEN** the call and the refresh are served and the forged call answers 403

### Requirement: Cookies of a plain client
The jar of a client of `NewPlain` on a host that is not local SHALL NOT store a cookie with `Secure` or
a `__Host-` or `__Secure-` name, as a browser on that origin. Its `c.Cookie`,
`c.SetCookie` and `a.Flash()` SHALL use the plain name, and a planted cookie
SHALL have no `Secure`.

#### Scenario: Handler declared plain HTTP
- **WHEN** a plain client of `ui.PlainHTTP(h, host)` sets a cookie, signs in, reads the session, signs out and reads a redirect's flash, in either mode
- **THEN** every step works as for the HTTPS client, under the plain names

#### Scenario: Handler of plain HTTP behind Hosts
- **WHEN** a plain client of `ui.Hosts(h, host)` signs in outside development mode
- **THEN** the jar keeps no framework cookie and the next page has no session

### Requirement: A client of a local host
A client of `NewPlain` whose host is local (`localhost`, a name under
`.localhost`, a loopback address) SHALL behave as a browser on that page,
which treats it as a secure context without TLS: its requests carry no TLS,
`Host: host`, and the headers of the HTTPS client's requests per kind but
for `Origin: http://host`, `Sec-Fetch-*` included; its jar keeps `Secure`,
`__Host-` and `__Secure-` cookies. A host that is not local SHALL keep the
behavior above.

#### Scenario: Foreign origin and host
- **WHEN** a local client sends a call through `Do` with another host's `Origin`, or a client of an unlisted host gets a page behind `ui.HostsFunc`
- **THEN** the answer is 403

#### Scenario: LAN host
- **WHEN** a plain client of `192.168.1.5:8080` sends any request
- **THEN** it carries no `Sec-Fetch-*` header, as before

### Requirement: Cookies of a local host's client
`c.Cookie` of a `NewPlain` client of a local host SHALL read the secure
name if the jar holds it, else the plain one; `c.SetCookie` SHALL plant both
forms and `a.Flash()` SHALL read either, so a test works behind `ui.Hosts`,
`ui.HostsFunc` and `ui.PlainHTTP`. A cookie the handler sets SHALL replace
the other form of the same name.

#### Scenario: Local tool behind Hosts
- **WHEN** a client of `127.0.0.1:47600` signs in, sets and plants a cookie, and reads a redirect's flash behind `ui.Hosts(h, "127.0.0.1:47600")`
- **THEN** the session and the cookies are there on the next request, in the secure form outside development mode, and the call passes the cross-origin check through `Sec-Fetch-Site`

#### Scenario: Local tool behind PlainHTTP
- **WHEN** the same steps run behind `ui.PlainHTTP(h, "127.0.0.1:47600")`
- **THEN** they work under the plain names

### Requirement: Direct uploads in a submission
`uitest.Direct(field, filename, content)` SHALL, before `Submit` sends the
form, upload the file as the runtime does: the begin hook, a PUT of each
part to its URL over a plain HTTP client, sign when needed, the complete
hook, and then send the stored token as the field's value. A begin or
complete answered 422 SHALL be the answer `Submit` returns; any other
failure SHALL fail the test, naming the step.

#### Scenario: Upload to a fake store
- **WHEN** a test submits a form with `Direct` through `uitest.Direct("Cover", "a.png", data)` against an `httptest` store
- **THEN** the store receives the bytes and the form's function receives `Cover` with the reference `Begin` returned

#### Scenario: Begin refuses
- **WHEN** `Begin` returns an `Invalid` error for the file
- **THEN** `Submit` returns that 422 answer, whose `FormErrors` hold the error, and sends no submission

### Requirement: Stored files in a submission
`uitest.Stored(field, ref, name, typ, size)` SHALL send a stored token for
the field sealed as the framework seals one, so a test reaches the form's
function without a store. A stored field without either option SHALL be
sent empty.

#### Scenario: The function alone
- **WHEN** a test submits with `uitest.Stored("Cover", "asset-1", "a.png", "image/png", 3)`
- **THEN** the function receives `Cover` with those values and no hook runs

### Requirement: Recording server events
`uitest.RecordEmits(t)` SHALL return a recorder whose `Taken()` lists every
accepted `ui.Emit` and `ui.EmitFor` since the call, in order, as
`uitest.ServerEvent{Name, Audience, Detail}`, until the test's cleanup;
it SHALL need no connection and no goroutine, and work in a
`testing/synctest` bubble.

#### Scenario: Job done
- **WHEN** a test records emits and calls a procedure that runs `ui.EmitFor(jobDone, "a1", "ok")`
- **THEN** `Taken()` is `[{Name: "tool:jobDone", Audience: "a1", Detail: "ok"}]`

### Requirement: Observing a live connection
`Client.Live(page)` SHALL open the live connection the answer `page` would
hold while shown, listing each live shard it places with its marker's
generation and each server event a handler of it listens to, with the
client's cookies; `Shards()` and `Events()` SHALL return what the open
frame kept and `Next()` the next frame other than a ping, waiting for it.
The connection SHALL end with the test or `Close()`.

#### Scenario: The wake alone brings the rows
- **WHEN** a test opens `Client.Live` for a page with live shard `tool.cards` and calls `ui.Invalidate(cards)`
- **THEN** `Next()` returns a refresh frame naming `tool.cards`

#### Scenario: Event for the page
- **WHEN** a test opens `Client.Live` for a page whose handler listens to `player:toast` and calls `ui.Emit(toast, "Saved")`
- **THEN** `Events()` lists `player:toast` and `Next()` returns the event with detail `Saved`

### Requirement: Attaching a stream in a test
`Live.Attach(stream, args...)` SHALL attach a stream to the connection as
the runtime does, with the next ID, and return the attach request's answer;
the stream's frames SHALL then come from `Next()`, a value frame decoded by
`uitest.LiveValue`.

#### Scenario: Clock on the connection
- **WHEN** a test attaches a restarting clock stream and reads two frames
- **THEN** they are the attach frame and a value frame, and `uitest.LiveValue[Time]` reads the value

### Requirement: Page data and views in tests
`c.PageData(path, uitest.Read(res, args...)...)` SHALL send the page data
request of the page at path and return its answer, whose `Item(i)` reads
read i as `Resource`'s answer does; `c.HasView(pattern)` SHALL report
whether that page has a view, and fail the test for a pattern no tree has.

#### Scenario: Items
- **WHEN** a test reads a page's resource through `PageData`
- **THEN** `uitest.Value` of its item equals `uitest.Embedded` of the first load

#### Scenario: Unknown pattern
- **WHEN** `HasView` gets a pattern no route tree has
- **THEN** the test fails

#### Scenario: The root page
- **WHEN** `HasView` gets `/` or `/{$}` for a root page with a view
- **THEN** both are true
