# procedures Specification

## Purpose

Lets an event handler in the browser call a Go function on the server and use
its result, without the application defining an API.

## Requirements

### Requirement: Declaring a procedure
`ui.NewProc0` to `ui.NewProc3` SHALL create a procedure from a unique name and
a function that takes `*ui.Cx` and zero to three arguments and returns one
value. Arguments and result SHALL be values of the reactive vocabulary:
`bool`, `int`, `float64`, `string`, structs and slices of those, or named
types of these. Creating two procedures with the same name, or a procedure
with the name of a stream or a resource, SHALL panic at start-up.

#### Scenario: Declared at package level
- **WHEN** a package declares `var double = ui.NewProc1("math.double", func(cx *ui.Cx, n int) int { return n * 2 })`
- **THEN** the program has an endpoint for `math.double`

#### Scenario: Duplicate name
- **WHEN** two procedures are created with the name `math.double`
- **THEN** the program panics while starting, naming the procedure

#### Scenario: Name of a resource
- **WHEN** a procedure is created with the name of a resource
- **THEN** the program panics while starting, naming the procedure

### Requirement: Calling from a handler
`Call` on a procedure inside an event handler SHALL send the arguments to the
server, run the function there with a context for that request, and give the
handler the result. Statements after the call SHALL run after the result has
arrived. Values SHALL arrive exactly: an `int` above 2^53 and any `float64`
including not-a-number SHALL be unchanged.

#### Scenario: Result used
- **WHEN** a handler runs `count.Set(double.Call(count.Get()))` with `count` holding `21`
- **THEN** the server function receives `21` and `count` holds `42` afterwards

#### Scenario: Large integer
- **WHEN** a procedure returns `9007199254740993`
- **THEN** the handler receives `9007199254740993`

### Requirement: Failures
When the request fails, the server function panics, or the server rejects the
request, the handler SHALL stop at the call, the failure SHALL be reported in
the browser's console, and the rest of the page SHALL keep working. The
response SHALL NOT reveal the panic's message. A call that redirected is not
a failure: it stops the handler with the rejection `redirected`, which SHALL
NOT be reported in the console and SHALL NOT change `Failed()`.

#### Scenario: Panic on the server
- **WHEN** a procedure panics
- **THEN** the response has status 500 without the panic text, the statements after the call do not run, and other handlers still work

#### Scenario: Redirect is not a failure
- **WHEN** a procedure calls `cx.Redirect("/account")`
- **THEN** the statements after the call do not run and nothing is reported in the console

### Requirement: Requests are checked
The endpoint SHALL accept only `POST` with a JSON body, with the header
`X-Templstack-Request: 1`, and SHALL reject a request whose `Sec-Fetch-Site`
header is present and is neither `same-origin` nor `none`. Arguments that do
not match the function's types or count SHALL be rejected with status 400
before the function runs. The body size SHALL be limited.

#### Scenario: Missing header
- **WHEN** a request arrives without `X-Templstack-Request`
- **THEN** the response has status 403 and the function does not run

#### Scenario: Wrong argument type
- **WHEN** a request gives text where the function takes an `int`
- **THEN** the response has status 400 and the function does not run

### Requirement: Structs and slices as arguments and results
A procedure SHALL take and return structs and slices of value types. They
SHALL travel as typed values, be decoded strictly by the function's types,
and arrive exactly as sent.

#### Scenario: Struct argument and result
- **WHEN** a handler calls `save.Call(form.Get())` with `form` a `Signal[Profile]` and the procedure returns the stored `Profile`
- **THEN** the server receives the struct field by field and the handler receives the returned struct

#### Scenario: Slice argument with a forged element
- **WHEN** a request gives a string element where the procedure takes `[]int`
- **THEN** the response has status 400 and the function does not run

### Requirement: Origin compared with Host
A procedure request whose `Sec-Fetch-Site` header is absent SHALL be refused
with status 403 when its `Origin` differs from the request's host, unless
the application trusted that origin with `ui.TrustOrigin`. A trusted origin
SHALL NOT admit a request that the browser marks as cross-site.

#### Scenario: Foreign origin
- **WHEN** a request without `Sec-Fetch-Site` carries `Origin: https://evil.example` to a server at `app.example`
- **THEN** the response has status 403 and the function does not run

#### Scenario: Behind a proxy that rewrites Host
- **WHEN** the application called `ui.TrustOrigin("https://app.example")` and a request from that origin arrives with the proxy's internal host
- **THEN** the function runs

### Requirement: Types checked at start-up
A procedure whose argument or result type cannot travel as a typed value
SHALL be reported when the program starts: creating it SHALL panic with a
message naming the procedure and the type.

#### Scenario: Map argument
- **WHEN** a package declares a procedure that takes a `map[string]int`
- **THEN** the program panics while starting, naming the procedure and `map[string]int`

### Requirement: Results are well-formed text
A procedure result that holds a string that is not valid UTF-8 SHALL fail the
call as a result that cannot be encoded: 500, logged and told to the error hook
with kind `procedure` and the name. No text of the result SHALL be sent, logged
or held by the error. `ui.ValidText` in the function makes such text valid.

#### Scenario: Invalid bytes in a result
- **WHEN** a procedure returns a slice whose second element holds the byte `0xff` in its field `Name`
- **THEN** the answer is 500, the hook is told once with kind `procedure` and an error naming `value[1].Name`, and neither holds the text (`ui` `TestInvalidTextFailsTheEndpoint`)

### Requirement: Status codes of the endpoint
The call endpoint SHALL answer 404 for an unknown name, 405 with
`Allow: POST` for another method (a preflight too, with no CORS headers),
415 for another content type and 413 for a body over the limit.

#### Scenario: Unknown name
- **WHEN** a call names a procedure that was never created
- **THEN** the response has status 404

#### Scenario: Preflight
- **WHEN** an `OPTIONS` request arrives for a procedure
- **THEN** the response has status 405, `Allow: POST`, and no CORS headers

#### Scenario: Form body
- **WHEN** a call is sent with `application/x-www-form-urlencoded`
- **THEN** the response has status 415

#### Scenario: Body too large
- **WHEN** a call body is over the limit
- **THEN** the response has status 413

### Requirement: Answers are not cached
Every answer of the call endpoint SHALL carry `Cache-Control: no-store`. A
`Cache-Control` the procedure's chain sets in its place stays on an answer that
is no failure; a failure the framework answers is `no-store` whatever the chain
set ("Every failure answer is no-store" of `routing`).

#### Scenario: Successful call
- **WHEN** a call succeeds
- **THEN** the response carries `Cache-Control: no-store`

#### Scenario: A failed call behind a public chain
- **WHEN** a procedure behind a chain that sets `Cache-Control: public, max-age=60` calls `cx.Fail(409)`
- **THEN** the 409 carries `Cache-Control: no-store` only (`ui` `TestEndpointFailureNeverStored`)

### Requirement: What the log holds
When a procedure panics, the log SHALL hold the panic and SHALL NOT hold the
arguments of the call.

#### Scenario: Panic with arguments
- **WHEN** a procedure called with the text `secret` panics
- **THEN** the log names the panic and does not contain `secret`

### Requirement: Call on the server
`Call` on a procedure on the server SHALL panic with a message that names the
procedure.

#### Scenario: Call in a render
- **WHEN** server code calls `save.Call(1)`
- **THEN** it panics and the message names `save`

### Requirement: Procedure redirects
`cx.Redirect(to)` inside a procedure SHALL make the call answer 204 with
`X-Templstack-Redirect` holding the destination, `Cache-Control: no-store` and
no body. The procedure SHALL still return its value, which SHALL be ignored.
A second call of `cx.Redirect` SHALL replace the first. A destination the
destination rule refuses SHALL give a 500 without detail, logged. A procedure
that panics after calling `cx.Redirect` SHALL still give a 500.

#### Scenario: Sign-in procedure
- **WHEN** a procedure checks a password and calls `cx.Redirect("/account")`
- **THEN** the response is a 204 with `X-Templstack-Redirect: /account`, `Cache-Control: no-store` and no body

#### Scenario: Return value ignored
- **WHEN** a procedure calls `cx.Redirect("/a")` and returns `7`
- **THEN** the response holds no result

#### Scenario: Refused destination
- **WHEN** a procedure calls `cx.Redirect("//evil.example")`
- **THEN** the response is a 500 without the destination in its body and the log names it

#### Scenario: Panic after redirect
- **WHEN** a procedure calls `cx.Redirect("/a")` and then panics
- **THEN** the response is a 500

### Requirement: Redirected calls in the browser
A call whose answer carries `X-Templstack-Redirect` SHALL reject with an error
named `redirected`, which stops the handler at the call and is neither
reported nor sets `Failed()`. `Pending()` SHALL stay `true` until the
destination is shown or, loaded as a document, until the page is left, as
for a form ("Redirect after an enhanced submission" of forms), or, when
another navigation takes the redirect's place first, until that one ended
("A redirect whose place another navigation takes"). A destination
the browser's check refuses SHALL end the call without navigation, with one
console error, and `Pending()` SHALL then be `false`. A call an `Effect`
makes while an answer to what another tab's news asked is put in place SHALL
NOT navigate: it stops the caller the same way, `Pending()` then `false` ("What only another tab's news makes a tab ask never navigates it", capability `live-shards`).

#### Scenario: Handler stops
- **WHEN** a handler runs `signIn.Call(u.Get(), p.Get()); done.Set(true)` and the procedure redirects
- **THEN** `done` is not set and nothing is logged

#### Scenario: Pending until the page changes
- **WHEN** a procedure call answers with a redirect to a page that takes a moment to fetch
- **THEN** `signIn.Pending()` is `true` until the destination is shown

#### Scenario: Pending until a document load leaves the page
- **WHEN** a call of a procedure with the drop policy redirects to a page that loads as a document, and the visitor clicks again before it arrives
- **THEN** `Pending()` stays `true` until `pagehide` and the second call is not sent

#### Scenario: Failure state untouched
- **WHEN** a call redirects
- **THEN** `signIn.Failed()` is unchanged

#### Scenario: Refused destination in the browser
- **WHEN** a call answers with `X-Templstack-Redirect: javascript:alert(1)`
- **THEN** nothing navigates, one console error is logged, and `Pending()` is `false`

#### Scenario: A call that a news answer's Effect makes
- **WHEN** the values of an answer to an ask by news run an `Effect` that calls a procedure, and the call is redirected
- **THEN** nothing navigates (`browser/test/sessionNews.redirect.test.mjs`: `what is asked for while such an answer is put in place is not followed either`)

### Requirement: Call redirects are trusted without the build header
The redirect answer of the framework's own call endpoint, reached by a
request that carries `X-Templstack-Request`, SHALL be followed without
`X-Templstack-Page`; the destination's form SHALL still be checked again. The
destination SHALL be handled by the one function of every navigation, with
a new history entry.

#### Scenario: No build header needed
- **WHEN** a call answers 204 with `X-Templstack-Redirect: /account` and no `X-Templstack-Page`
- **THEN** the browser goes to `/account`

### Requirement: Procedure failures chosen by the application
`cx.Fail(status)` inside a procedure SHALL make the call answer with that
status, `Cache-Control: no-store`, and as body only the status text as Go's
`http.StatusText` gives it, or the number when there is none, as
`http.Error` writes it (`text/plain`, one line). The procedure
SHALL still return its value, which SHALL be ignored. A later `cx.Fail` SHALL
replace an earlier one, a `cx.Redirect` SHALL win over it, and a panic SHALL
still give a 500. A chosen status SHALL NOT be logged.

#### Scenario: Refused request
- **WHEN** a procedure finds that the visitor may not delete a post and calls `cx.Fail(403)`
- **THEN** the response has status 403, `Cache-Control: no-store` and the body `Forbidden`

#### Scenario: Value ignored
- **WHEN** a procedure calls `cx.Fail(409)` and returns `"saved"`
- **THEN** the response does not contain `saved`

#### Scenario: Redirect wins
- **WHEN** a procedure calls `cx.Fail(401)` and then `cx.Redirect("/login")`
- **THEN** the response is the redirect answer to `/login`

#### Scenario: Panic after failure
- **WHEN** a procedure calls `cx.Fail(403)` and then panics
- **THEN** the response has status 500

### Requirement: Chosen failures in the browser
A call answered with a status chosen by `cx.Fail` SHALL fail in the browser as
any call answered with an error status: the handler SHALL stop at the call,
the failure SHALL be reported in the console, `p.Failed()` SHALL be
`status N`, and no text of the server's choosing SHALL reach `Failed()`.

#### Scenario: Forbidden call
- **WHEN** a handler runs `remove.Call(id); done.Set(true)` and the procedure calls `cx.Fail(403)`
- **THEN** `done` is not set, `remove.Pending()` is `false` and `remove.Failed()` is `status 403`

### Requirement: Procedures behind middleware
A procedure created by code of a package of a route tree, or of a package
attached to a directory (`//templstack:attach`), SHALL be served behind the
middleware chain of that directory, whatever its name and however the creating
code reaches `ui.NewProcN` (directly, through a wrapper function, or from a
function literal). A procedure created only by code outside those packages
SHALL have no middleware; where it is served at all is `tree-isolation`'s.

#### Scenario: Procedure in a guarded directory
- **WHEN** `admin/procs.go` declares `var Ban = ui.NewProc1("admin.ban", ban)` and a signed-out visitor calls it
- **THEN** the middleware of `admin` answers and `ban` does not run

#### Scenario: Created through a wrapper
- **WHEN** `admin` creates a procedure with `shared.Register("admin.purge", fn)`, a function of a package outside the tree that calls `ui.NewProc1`
- **THEN** the procedure is served behind the middleware of `admin`

#### Scenario: Name not a literal
- **WHEN** `admin` creates a procedure whose name is built from a constant and a variable
- **THEN** the procedure is served behind the middleware of `admin`

#### Scenario: Second mount of the browser files
- **WHEN** a program of a route tree also mounts `ui.Assets()` at `/_templstack/` on its own mux and a call to `admin.ban` arrives there
- **THEN** the response is 404 and neither the middleware of `admin` nor `ban` runs

#### Scenario: Procedure outside the tree
- **WHEN** package `shared`, outside the route tree and attached by no directory, declares a procedure at package level
- **THEN** a call through the tree's handler answers 404; in a program without route trees, calls reach it without middleware

#### Scenario: Procedure of an attached package
- **WHEN** `admin` attaches `features/ban`, whose `procs.go` declares procedure `ban.user`, and a signed-out visitor calls it
- **THEN** the middleware of `admin` answers and the function does not run

### Requirement: A procedure of two chains
When the code that created a procedure belongs to packages of two different
chains, the program SHALL panic at start-up with a message naming the
procedure and the import paths of both directories' packages. Packages whose
chains hold the same middleware SHALL count as one chain. When the panic is
recovered, as for a procedure created while serving a request, every call
of the procedure SHALL get 500.

#### Scenario: Two chains
- **WHEN** a function of `public`, which has middleware `Log`, creates a procedure on behalf of `admin`, which has `RequireAdmin`, from `admin`'s package initialization
- **THEN** the program panics while starting, naming the procedure, `public` and `admin`

#### Scenario: Panic recovered
- **WHEN** the panic of a procedure of two chains was recovered and the procedure is called
- **THEN** the response is 500 and neither chain's function runs

### Requirement: Order of the call checks and middleware
A call SHALL be checked for its name (404), method (405), content type (415),
cross-origin protection and `X-Templstack-Request` (403) before the middleware
runs, and SHALL have its body read and decoded (413, 400) only after the
middleware handed the request on.

#### Scenario: Forged call
- **WHEN** a cross-site browser request calls `admin.ban`
- **THEN** the response is 403 and the middleware does not run

#### Scenario: Refused call is not decoded
- **WHEN** the middleware refuses a call whose body is not valid JSON
- **THEN** the response is the middleware's, not 400

### Requirement: Values from middleware reach the procedure
`cx.Context()` and `cx.Request()` SHALL be the context and request that the
last middleware handed on, carrying the values middleware set.

#### Scenario: Signed-in user in a procedure
- **WHEN** the middleware of `admin` hands on a request whose context holds the user `u` and `ban` reads it from `cx.Context()`
- **THEN** `ban` receives `u`

### Requirement: Redirects from middleware to a call
A redirect (a 3xx status with `Location`) that middleware answers to a
procedure call SHALL become the procedure redirect answer: 204 with
`X-Templstack-Redirect` holding the location, `Cache-Control: no-store` and no
body; the browser SHALL treat it as a redirect from `cx.Redirect`. The
destination rule SHALL apply; a refused destination SHALL give a 500 without
detail, logged. Another refusal, such as 401 or 403, SHALL be a failed call.

#### Scenario: Signed-out click
- **WHEN** a signed-out visitor clicks a button whose handler calls `Ban.Call(id)` and the middleware answers `http.Redirect(w, r, "/signin", http.StatusSeeOther)`
- **THEN** the response is 204 with `X-Templstack-Redirect: /signin`, the handler stops at the call without a console error, and the sign-in page is shown

#### Scenario: Forbidden
- **WHEN** the middleware answers 403 to a call
- **THEN** the call fails as a rejected request does, and `Failed()` is set

### Requirement: Procedures name stale shards
`cx.Refresh(items...)` inside a procedure SHALL make a successful answer
carry the header `X-Templstack-Refresh` with the names of the shards among
items, joined by `,`, each once, in the order of their first naming. Its
parameter SHALL be `ui.Refreshable`, which only shards and resources
implement; resources go in their own header. An answer of a call that did
not name a shard, that failed, or that redirects SHALL NOT carry the header.

#### Scenario: Two shards named
- **WHEN** a procedure calls `cx.Refresh(todoList)`, then `cx.Refresh(summary, todoList)`
- **THEN** the answer carries `X-Templstack-Refresh: todos.list,todos.summary`

#### Scenario: No shard named
- **WHEN** a procedure does not call `cx.Refresh`
- **THEN** the answer has no `X-Templstack-Refresh` header

#### Scenario: Panic after naming
- **WHEN** a procedure calls `cx.Refresh(todoList)` and then panics
- **THEN** the answer is a 500 without the header

#### Scenario: Redirect wins
- **WHEN** a procedure calls `cx.Refresh(todoList)` and `cx.Redirect("/done")`
- **THEN** the answer is the redirect answer without the refresh header

#### Scenario: A resource named
- **WHEN** a procedure calls `cx.Refresh(posts)`
- **THEN** the answer carries `X-Templstack-Resources: posts.list` and no `X-Templstack-Refresh`

### Requirement: Call policy at declaration
`ui.NewProc0` to `ui.NewProc3` SHALL take an optional last argument, the call
policy: `ui.Overlap` (the default), `ui.Drop`, `ui.Latest` or `ui.Queue`.
More than one policy, or a value that is none of the four, SHALL panic at
start-up with a message naming the procedure.

#### Scenario: Declared with a policy
- **WHEN** a package declares `var pay = ui.NewProc1("shop.pay", payFn, ui.Drop)`
- **THEN** the program starts and the procedure has the policy `ui.Drop`

#### Scenario: Declared without a policy
- **WHEN** a package declares a procedure without a policy
- **THEN** the procedure has the policy `ui.Overlap`

#### Scenario: Two policies
- **WHEN** a procedure is declared with `ui.Drop, ui.Queue`
- **THEN** the program panics while starting, naming the procedure

### Requirement: The policy reaches the browser in the payload
The payload entry of a procedure capture SHALL be its name for `ui.Overlap`
and `[name, policy]` otherwise, with policy `drop`, `latest` or `queue`. The
policy names SHALL be pinned for server and browser by
`browser/testdata/procedures.json`.

#### Scenario: Default policy
- **WHEN** a handler that calls `double`, declared without a policy, is rendered
- **THEN** its payload entry for the procedure is `"math.double"`

#### Scenario: Drop policy
- **WHEN** a handler that calls `pay`, declared with `ui.Drop`, is rendered
- **THEN** its payload entry for the procedure is `["shop.pay","drop"]`

### Requirement: The server does not enforce the policy
The call endpoint SHALL serve every call it receives whatever the procedure's
policy: the policy is a browser behaviour. The documentation SHALL say that a
procedure whose effect must not happen twice has to enforce that on the
server, and that a call the browser replaced may still run to its end.

#### Scenario: Two calls of a dropping procedure
- **WHEN** two requests for a procedure declared with `ui.Drop` arrive at once
- **THEN** both run and both are answered

### Requirement: Emitting events from a procedure
`cx.Emit(name)` and `cx.Emit(name, detail)` inside a procedure SHALL add the
event to the call's answer, in the order of the calls, in the header
`X-Templstack-Emit`: a JSON array of `[name, detail]` pairs in printable
ASCII, the detail the empty string when none was given. The header SHALL be
written on the 200 answer and on the 204 redirect answer, and not when the
procedure panics. A detail that is not valid UTF-8 SHALL be sent with each
invalid sequence replaced by U+FFFD.

#### Scenario: Toast from a procedure
- **WHEN** a procedure calls `cx.Emit("app:toast", "saved")` and returns
- **THEN** the answer carries `X-Templstack-Emit: [["app:toast","saved"]]`

#### Scenario: Emit and redirect
- **WHEN** a procedure calls `cx.Emit("app:toast", "welcome")` and `cx.Redirect("/account")`
- **THEN** the 204 answer carries both headers

#### Scenario: Invalid UTF-8 in a detail
- **WHEN** a procedure emits a detail holding the byte `0xff`
- **THEN** the header holds `\ufffd` in its place

#### Scenario: Text outside ASCII
- **WHEN** a procedure emits the detail `olá ✓`
- **THEN** the header holds `ol\u00e1 \u2713`

### Requirement: Emitted events are checked
An emitted name SHALL follow the application event name rule: a valid event
name of at most 64 bytes holding `-`, `:` or `.`, not starting with
`templstack:` in any case. An answer SHALL hold at most
8 events, details of at most 256 bytes and a header of at most 4096 bytes.
Otherwise, and for a second detail, the call SHALL answer 500, logged with
the procedure and the reason, never the detail.
`browser/testdata/procedures.json` SHALL pin the rule and the limits.

#### Scenario: Standard event name
- **WHEN** a procedure calls `cx.Emit("click")`
- **THEN** the answer is a 500 and the log names the procedure and the rule

#### Scenario: Too many events
- **WHEN** a procedure emits 9 events
- **THEN** the answer is a 500

#### Scenario: Detail too long
- **WHEN** a procedure emits a detail of 257 bytes
- **THEN** the answer is a 500 and the log does not hold the detail

#### Scenario: Event of the framework
- **WHEN** a procedure calls `cx.Emit("Templstack:navigate")`
- **THEN** the answer is a 500 and the log names the rule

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

### Requirement: A client that went away stops the stream
When the client goes away, the request's context SHALL be cancelled and
`send` SHALL return an error.

#### Scenario: Aborted request
- **WHEN** the browser aborts a stream request
- **THEN** the next `send` returns an error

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

### Requirement: Procedure failures reach the error hook
The error hook SHALL be told, after the answer is written, of a procedure
that panics, whose result fails to encode, whose redirect destination is
refused, or that gives `cx.Fail` a status outside 400 to 599: kind
`procedure`, the procedure's name, status 500. It SHALL NOT be told of a
result, a redirect, a status chosen with `cx.Fail`, or a refused call (400,
403, 404, 405, 413, 415). Nothing of the failure SHALL reach the browser
beyond what the answer holds without a hook.

#### Scenario: Panicking procedure
- **WHEN** `hello.sign` panics with `boom`
- **THEN** the answer is 500 without `boom`, and the hook is told once with kind `procedure`, name `hello.sign`, status 500 and the panic value `boom`

#### Scenario: Chosen status
- **WHEN** a procedure calls `cx.Fail(409)`
- **THEN** the answer is 409 and the hook is not told

#### Scenario: Refused call
- **WHEN** a call arrives without `X-Templstack-Request: 1`, or with a body that does not decode
- **THEN** the answer is 403 or 400 and the hook is not told

#### Scenario: Refused destination
- **WHEN** a procedure calls `cx.Redirect("javascript:alert(1)")`
- **THEN** the answer is 500 and the hook is told once with kind `procedure` and an error that names the destination

#### Scenario: Arguments stay out of the report
- **WHEN** a procedure called with the text `secret` panics
- **THEN** neither the failure's error nor its stack contains `secret`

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

### Requirement: Calls of another build are refused
A procedure call or stream read whose `X-Templstack-Page` names another
build than the server's SHALL be answered `412 Precondition Failed` with
`X-Templstack-Page` naming the server's build and `Cache-Control: no-store`,
after the request checks and before its body is read; the procedure and its
middleware SHALL NOT run. A call without the header SHALL be served as
before. The build SHALL change whenever the executable changes.

#### Scenario: Old page
- **WHEN** a call carries `X-Templstack-Page: b1` and the server's build is `b2`
- **THEN** the answer is 412 with `X-Templstack-Page: b2` and the procedure did not run

#### Scenario: No header
- **WHEN** a call carries no `X-Templstack-Page`
- **THEN** it is served as before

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

### Requirement: Procedures refresh the page
`cx.RefreshPage()` inside a procedure SHALL make its successful answer carry
`X-Templstack-Refresh-Page: 1`; inside a form's function it SHALL make the
stay answer of a submission of the runtime carry it. The runtime SHALL then
refresh the page in place instead of rendering the shards the answer names.
An answer that redirects, fails, or answers a document submission SHALL NOT
carry the header.

#### Scenario: Procedure answer
- **WHEN** a procedure calls `cx.RefreshPage()` and returns
- **THEN** the answer carries `X-Templstack-Refresh-Page: 1`, and the page is refreshed with the visitor's typed text kept

#### Scenario: Redirect wins
- **WHEN** a procedure calls `cx.RefreshPage()` and `cx.Redirect("/done")`
- **THEN** the answer is the redirect answer without the header

#### Scenario: Form that stays
- **WHEN** a form's function calls `cx.Stay()` and `cx.RefreshPage()` for a submission of the runtime
- **THEN** the stay answer carries the header and the page is refreshed after the stay

#### Scenario: Form without a stay
- **WHEN** a form's function calls `cx.RefreshPage()` without `cx.Stay()`
- **THEN** the answer is its redirect answer without the header

#### Scenario: Document submission
- **WHEN** a form submitted without JavaScript calls `cx.Stay()` and `cx.RefreshPage()`
- **THEN** the answer is the 303 to the page, without the header

### Requirement: Attaching a stream to the live connection
A stream request with `X-Templstack-Attach: CONN.ID`, ID from 1 to 2^31−1,
SHALL first pass every check of a stream request (request checks, stale
build, tree, the stream's chain, argument decoding), then be answered 400
for another header form, 409 `X-Templstack-Attach: stale` when no open
connection has that id or its session is not the request's, and 409 `full`
when the connection holds 32 attached streams or ID is in use. Nothing
SHALL be attached before.

#### Scenario: Another visitor's connection
- **WHEN** a request whose session cookie is `s2` attaches to a connection whose connect carried `s1`
- **THEN** the answer is 409 `stale` and the stream's function does not run

#### Scenario: Refused by the stream's chain
- **WHEN** an attach request for a stream behind a sign-in middleware arrives without a session
- **THEN** the middleware's answer is the answer and nothing is attached

#### Scenario: Thirty-third stream
- **WHEN** a connection holds 32 attached streams and another attaches
- **THEN** the answer is 409 `full`

### Requirement: Start of an attached stream
Until the function's first frame, or 15 s without one, the attach request
SHALL be held and answer an end as a call does (redirect 204, `cx.Fail`
status, 500), freeing the ID. At start the connection SHALL receive
`["attach", ID, TYPE]` and then the frame, and the request SHALL answer 200
with an empty body, `X-Templstack-Attach: attached` and its cookies. A
cookie set after start SHALL panic, as after a direct stream's first frame.

#### Scenario: Values on the connection
- **WHEN** a restarting stream of `Pos` values attaches as ID 3 and sends two values
- **THEN** the attach answer is 200 `attached`, and the connection receives `["attach",3,"{Pos:i}"]`, `["value",3,{"Pos":"1"}]`, `["value",3,{"Pos":"2"}]`

#### Scenario: Redirect before a value
- **WHEN** an attached stream calls `cx.Redirect("/login")` and returns before sending
- **THEN** the attach answer is 204 with `X-Templstack-Redirect: /login`, the connection receives nothing, and ID can be attached again

### Requirement: Life of an attached stream
After start the function's context SHALL hold the values of the attach
request's context and SHALL be cancelled when the connection ends, a detach
names the stream, its duration is over, or the server shuts down. Its
frames SHALL keep their order under the connection's write lock and frame
deadline. It SHALL end with `["end", ID]` or `["fail", ID]`, logged and
told to the error hook as a direct stream after its first frame.

#### Scenario: Connection lost
- **WHEN** the live connection of a page with two attached streams ends
- **THEN** both functions' contexts are cancelled and no frame of them is written afterwards

#### Scenario: Shutdown
- **WHEN** the server shuts down while a connection holds an attached stream
- **THEN** the connection receives one `["shutdown"]` and the function's context is cancelled

#### Scenario: Value over its limit
- **WHEN** an attached stream sends a value whose attached frame exceeds its `ValueBytes`
- **THEN** `send` returns an error and the connection receives `["fail", ID]`

### Requirement: Detaching an attached stream
`POST /_templstack/live/detach` with the request checks of the live
connection, no chain, and the body `{"conn": CONN, "streams": [ID...]}`, at
most 32 ids and 1 KiB, SHALL cancel the named attached streams of that
connection and answer 204, whatever it found.

#### Scenario: Released handler
- **WHEN** the page releases the handler of an attached stream
- **THEN** a detach names its ID, the function's context is cancelled and the connection stays open

### Requirement: The descriptor of an attached stream travels once
An attached stream's value frames SHALL be `["value", ID, VALUE]` without the
type descriptor, which its `["attach", ID, TYPE]` frame carries once. A
direct stream's frames SHALL keep their form.

#### Scenario: Eight fields
- **WHEN** the eight-field value of the measured application is sent by a direct stream and by an attached stream as ID 3
- **THEN** the direct frame is 188 bytes and the attached frame 119

### Requirement: A held attach request outlasts the write timeout
A held attach request SHALL clear the server's `WriteTimeout`, as a direct
stream does; the end of its answer SHALL have a frame's write deadline.

#### Scenario: Silent stream
- **WHEN** a server with a `WriteTimeout` of 200 ms holds an attach request whose stream sends its first value after 400 ms
- **THEN** the request answers 200 `attached` and the value reaches the connection

### Requirement: The request of an attached stream
`cx.Request()` of an attached stream SHALL carry the stream's context: not
done while the stream runs, done when it is detached or its connection
ends.

#### Scenario: After the attach answered
- **WHEN** an attached stream reads `cx.Request().Context()` after its attach request answered, and is later detached
- **THEN** the context is not done while it runs, and done once detached

### Requirement: An attached stream aborted after its start
A function that panics with `http.ErrAbortHandler` after its attached
stream began SHALL end it with `["fail", ID]`.

#### Scenario: Abort after a value
- **WHEN** an attached stream sends a value and panics with `http.ErrAbortHandler`
- **THEN** the connection receives `["fail", ID]`

### Requirement: A stream cannot refresh anything
A stream's answer carries values only. `cx.Refresh` of a shard, `cx.Refresh`
of a resource and `cx.RefreshPage` called inside a stream function SHALL each
end the stream as failed, once the function returns: the body ends with
`["fail"]`, no `X-Templstack-Refresh`, resources or page-refresh header is
written, the log holds `ui: stream failed` with the stream's name and the
message `cx.Emit and cx.Refresh are not supported in a stream` (for a shard or
a resource) or `cx.RefreshPage is not supported in a stream`, and the error
hook SHALL be told once with kind `stream`, the stream's name and status 200.

#### Scenario: Refresh of a shard
- **WHEN** a stream calls `cx.Refresh` of a shard and returns
- **THEN** the body is `["fail"]`, no refresh header is written, the log names the stream and `cx.Emit and cx.Refresh are not supported in a stream`, and the hook is told with kind `stream` and status 200 (`ui` `TestStreamRefreshFails`, case `uiStreamTest.refresh`)

#### Scenario: Refresh of a resource
- **WHEN** a stream calls `cx.Refresh` of a resource and returns
- **THEN** the answer is as for a shard's refresh (`ui` `TestStreamRefreshFails`, case `uiStreamRefreshTest.resource`)

#### Scenario: Refresh of the page
- **WHEN** a stream calls `cx.RefreshPage` and returns
- **THEN** the body is `["fail"]`, no refresh header is written, the log names the stream and `cx.RefreshPage is not supported in a stream`, and the hook is told with kind `stream` and status 200 (`ui` `TestStreamRefreshFails`, case `uiStreamRefreshTest.page`)

### Requirement: A call that got no answer is not sent again
A procedure call that failed without an answer SHALL NOT be sent again by
the runtime, since it may have reached the server. It SHALL fail with
`Failed()` `network` and a `templstack:error`, and the application decides.

#### Scenario: Call without an answer
- **WHEN** a procedure call's fetch fails without an answer
- **THEN** one request was sent and one `templstack:error` of kind `procedure` is dispatched (`browser` `networkChange.reads.test.mjs`)

### Requirement: A procedure declares its time limit
`ui.NewProc0` to `ui.NewProc3` SHALL take an optional `ui.TimeLimit(d)` among
their options, in any position beside the call policy and `ui.Refreshes`. It
SHALL set how long the browser waits for the answer of one call of the
procedure, in whole milliseconds, rounded down. `ui.TimeLimit(ui.NoLimit)`
SHALL lift the limit; `ui.NoLimit` is an untyped `-1`, so
`ui.TimeLimit(-1 * time.Nanosecond)` is the same value. That is the Go value:
on the wire no limit is `0` ("The time limit reaches the browser in the
payload"). A duration below 1 ms
or negative other than `ui.NoLimit`, a duration above 2^31-1 ms, and more than
one `ui.TimeLimit` in one declaration SHALL panic at start-up with a message
naming the procedure, and the procedure SHALL NOT be registered. The server
SHALL enforce no limit of its own. The same `ui.TimeLimit` SHALL be an option
of the other declarations whose requests the runtime sends: `ui.NewForm`, the
resource constructors (`ui.NewResource0` to `ui.NewResource3`) and
`ui.NewShard0` to `ui.NewShard3`, under the rules above with the kind named in
the panic (`ui: form "x": ...`); `ui.Debounce`, `ui.Every` and `ui.Live` SHALL
stay options of shards and resources only, so that they do not compile on a
procedure or a form. A stream SHALL NOT take it:
its limits are `ui.StreamLimits`.

#### Scenario: Declared with a limit
- **WHEN** a package declares `ui.NewProc0("uiTimeLimitTest.minute", fn, ui.TimeLimit(3*time.Minute))`, one with `Drop, ui.TimeLimit(ui.NoLimit)` and one with `ui.TimeLimit(1500*time.Microsecond)`
- **THEN** the program starts and the limits travel as `180000`, `0` and `1` milliseconds (`ui` `TestTimeLimitInPayload`)

#### Scenario: No limit as a duration
- **WHEN** `ui.TimeLimit(-1 * time.Nanosecond)` is compared with `ui.TimeLimit(ui.NoLimit)`
- **THEN** they are equal (`ui` `TestTimeLimitInPayload`)

#### Scenario: Out of range
- **WHEN** a procedure is declared with `ui.TimeLimit(0)`, `ui.TimeLimit(time.Millisecond - 1)`, `ui.TimeLimit(-time.Second)` or a limit one millisecond above 2^31-1 ms
- **THEN** the program panics while starting, naming the procedure and the limit (for `0`: `ui.TimeLimit(0s) is out of range`, `from 1ms to 596h31m23.647s`, `ui.NoLimit`), and nothing is registered (`ui` `TestTimeLimitRefused`)

#### Scenario: Two limits
- **WHEN** a procedure is declared with `ui.TimeLimit(time.Second), ui.Drop, ui.TimeLimit(time.Minute)`
- **THEN** the program panics while starting with `is declared with 2 ui.TimeLimit; give at most one`, naming the procedure (`ui` `TestTimeLimitRefused`)

#### Scenario: One option for every kind
- **WHEN** `ui.TimeLimit(time.Second)` is held as an option of a procedure, a form, a resource and a shard, and `ui.Debounce`, `ui.Every` and `ui.Live` are tested as options of a procedure and of a form
- **THEN** the first is an option of all four, and the others are none of a procedure's or a form's (`ui` `TestShardOptionsNotOfProceduresOrForms`)

#### Scenario: Exported names
- **WHEN** the exported names of `ui` are listed
- **THEN** `TimeLimit` and `NoLimit` are among them (`ui` `TestExportedNames`)

### Requirement: The time limit reaches the browser in the payload
The payload entry of a procedure capture SHALL end with the procedure's time
limit when one was declared: a whole number of milliseconds from 1 to 2^31-1,
`0` for `ui.NoLimit` (no payload carries a negative number: "A payload in an
HTML comment is JSON after unescaping" of `page-rendering`), and nothing for
the default, so a page rendered without a limit is as it was. The policy SHALL
be written in the entry then too (`overlap` for the default policy), and the
shards and resources it holds, if any, stay between the policy and the limit.
The limit's wire values SHALL be pinned for server and browser by
`browser/testdata/procedures.json`.

#### Scenario: Default limit
- **WHEN** a handler that calls a procedure declared without `ui.TimeLimit` is rendered
- **THEN** its entry has no limit member, `"uiPolicyTest.default"` for the default policy and `["uiPolicyTest.drop","drop"]` for `ui.Drop` (`ui` `TestTimeLimitInPayload`)

#### Scenario: Declared limit
- **WHEN** a handler that calls a procedure declared with `ui.TimeLimit(3*time.Minute)`, one with `Drop, ui.TimeLimit(ui.NoLimit)`, one with a limit and `ui.Refreshes`, and one with `Queue`, `ui.Refreshes` of a shard and a resource and the longest limit is rendered
- **THEN** the entries are `["uiTimeLimitTest.minute","overlap",180000]`, `["uiTimeLimitTest.none","drop",0]`, `["uiTimeLimitTest.shards","overlap",["uiRefreshesTest.list"],1]` and `["uiTimeLimitTest.long","queue",[],["uiRefreshesTest.posts"],2147483647]` (`ui` `TestTimeLimitInPayload`)

#### Scenario: The table's values
- **WHEN** the whole numbers of the table's `timeLimits` are given to a declaration, `0` standing for `ui.NoLimit`
- **THEN** it accepts exactly those the table marks valid, and `ui.NoLimit` travels as the table's `noLimit`, `0` (`ui` `TestSharedTimeLimits`)

#### Scenario: No limit in a table comment
- **WHEN** procedures declared with `Drop` and no limit, with `Queue`, `ui.Refreshes` of a resource and no limit, with `ui.Refreshes` of a shard and no limit, with a limit of 180000 ms, with the longest limit and with a policy alone are captured by a derived value in a table comment
- **THEN** the entries are `["a","drop",0]`, `["c","queue",[],["s"],0]`, `["d","overlap",["sh"],0]`, `["b","overlap",180000]`, `["e","latest",2147483647]` and `["f","drop"]`, the comment's text holds no `-`, and it is JSON that the server's reader of tables takes (`internal/render` `TestProcLimitInComment`)

#### Scenario: A table the test client reads
- **WHEN** the table comment of a page holds an entry of a procedure declared with `ui.TimeLimit(ui.NoLimit)` and the descriptor of a form declared with it, and the test client places a shard from it
- **THEN** the table is read and the placement's arguments resolve from it (`ui/uitest` `TestNoLimitProcedureInTable`)

### Requirement: Optional values in a call
A procedure SHALL take and give optional values (`*bool`, `*int`, `*float64`,
`*string`), alone or in a struct field or a slice element, as `null` for nil and
the scalar's form otherwise, and its result SHALL come with the descriptor of
the type (`["?b",null]`). A body that holds `null` where the type is not
optional, a value of another type or out of range for the scalar, and an
optional field that is missing SHALL be refused with 400, and the function
SHALL NOT run.

#### Scenario: A struct of optional values
- **WHEN** a procedure that gives back its struct with the count raised is called with `[{"Title":"a","News":null,"Count":null,"Rate":null,"Note":null}]`, and with `[{"Note":"","Rate":"-0","Count":"-1","News":false,"Title":""}]` (fields in another order)
- **THEN** the answers are `["{Title:t,News:?b,Count:?i,Rate:?f,Note:?t}",{"Title":"a","News":null,"Count":null,"Rate":null,"Note":null}]` and `[...,{"Title":"","News":false,"Count":"0","Rate":"-0","Note":""}]` (`ui` `TestCallOptionalValues`)

#### Scenario: An optional bool alone
- **WHEN** a procedure that flips a `*bool` is called with `[null]` and `[true]`
- **THEN** the answers are `["?b",null]` and `["?b",false]` (`ui` `TestCallOptionalValues`)

#### Scenario: A forged value
- **WHEN** the body holds `null` for a string field, `"true"` for an optional bool, `"1.5"` and `"9223372036854775808"` for an optional int, `true` for an optional string, the number `1.5` for an optional float, no value for an optional field, `[true]` or `"false"` for an optional bool alone
- **THEN** each answers 400 and the function does not run (`ui` `TestCallOptionalForged`)

### Requirement: A stream value that is not well-formed text
`send` of a value that holds text that is not valid UTF-8 SHALL return the
error and SHALL NOT write the value; the stream SHALL end as failed, logged and
told to the error hook with kind `stream`. After a frame was written it SHALL
end with `["fail"]`, on the live connection `["fail", ID]`. So SHALL a first
value's, when the function returns the error: the answer is 200 holding
`["fail"]` alone. The status told SHALL be 200; only a panic before the first
frame is answered 500.

#### Scenario: A value after a value
- **WHEN** a stream, in its own answer and attached to the live connection, sends a valid value and then one whose `Name` is not UTF-8
- **THEN** the first value arrives, the second is not written, the stream ends with `["fail"]` or `["fail", ID]`, and the hook is told with kind `stream` and status 200 and an error naming `value.Name` (`ui` `TestInvalidTextFailsTheEndpoint`)

#### Scenario: The first value
- **WHEN** a stream's first `send` gets text that is not valid UTF-8 and the function returns its error
- **THEN** the answer is 200 with the one line `["fail"]`, and the hook is told once with kind `stream`, status 200 and an error naming `value` (`ui` `TestInvalidTextFailsTheEndpoint`)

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

### Requirement: A redirect whose place another navigation takes
When another navigation takes the place of the one that follows a redirect
answer before the redirect's own page was shown, the `Pending()` of what was
redirected (a procedure call or stream, a form submission, a shard, a
resource) SHALL stay `true` until no navigation is under way: the last one
that took its place ended, by its page shown (a back or forward included), a
refusal, the visitor's Stop or a question of a leave guard that kept the page.
One that loads as a document (the fallback of a failed one, `ui.Go` to
another site) SHALL keep it as the redirect's own document load does, until
the page is left. A move within the page (a fragment, a change of URL state
alone) SHALL end it at once. The redirect's events SHALL NOT be dispatched
then, on the page of the navigation that took its place or any other, also
when the History driver showed that page while the redirect's page still
waited for the capture of its view transition. A redirect whose own page was
shown SHALL wait for no later navigation, one that page starts as it is shown
included, and keeps its events. A page shown from the back-forward cache
SHALL end the wait.

A link a leave guard keeps takes no place under the History driver, which
asks first: the redirect's navigation goes on. Under the Navigation API the
browser has ended the redirect's navigation before the question, so nothing
is waited for. Also under the Navigation API, a navigation the driver leaves
to the browser (a link to another site or to a page not followed in place, a
document form, a back or forward to another document) takes the redirect's
place outside the runtime: `Pending()` SHALL then be `false` at once, while
the page is still on screen.

#### Scenario: A link takes its place
- **WHEN** a call or a submission is redirected to `/b` and, while `/b` is fetched, the visitor follows a link to `/c` or another part's redirect goes to `/c`
- **THEN** `Pending()` stays `true` until `/c` is shown, and no event of the redirect is dispatched (`browser/test/redirectSuperseded.test.mjs`, per driver and sender: `<driver>, <sender>: superseded by a link, pending until that page is shown`, `… superseded by another part's redirect, pending until that page is shown`, `… the page of the navigation that took its place gets none of its events`)

#### Scenario: Superseded twice
- **WHEN** a redirect to `/c` takes the place of the one to `/b`, and a link to `/d` that of `/c`
- **THEN** `Pending()` stays `true` until `/d` is shown (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded twice, pending until the last page is shown`)

#### Scenario: The destination navigates on
- **WHEN** the redirect's destination is shown and starts a navigation as it is shown
- **THEN** the events are dispatched and nothing waits for the next page (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: a destination that navigates on as it is shown gets the events, and nothing waits for the next page`)

#### Scenario: A page shown during the view transition's capture
- **WHEN** under the History driver the redirect's page waits for the capture of its view transition and a link without one shows another page first
- **THEN** no event of the redirect is dispatched on that page (`browser/test/redirectSuperseded.test.mjs`: `history, <sender>: a page shown while the redirect's waits in its view transition gets none of its events`)

#### Scenario: The other navigation fails
- **WHEN** the navigation that took the redirect's place fails and loads as a document
- **THEN** `Pending()` stays `true` until `pagehide` (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a navigation that fails, pending until the document load leaves the page`)

#### Scenario: Another site by ui.Go
- **WHEN** `ui.Go` to another site takes the redirect's place under the Navigation API
- **THEN** `Pending()` stays `true` until `pagehide` (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by ui.Go to another site, pending until the page is left`)

#### Scenario: The other navigation is refused or stopped
- **WHEN** the navigation that took the redirect's place is refused, or the visitor stops it
- **THEN** the page stays, `Pending()` is `false` from then and no event is dispatched (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a navigation that is refused, pending until then`, `<driver>, <sender>: superseded by a navigation the visitor stops, pending until then`)

#### Scenario: A back
- **WHEN** the visitor goes back while the redirect's destination is fetched
- **THEN** `Pending()` stays `true` until the earlier page is shown (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a back, pending until its page is shown`)

#### Scenario: A link the leave guard keeps
- **WHEN** a leave guard is true, the visitor follows a link while the redirect's destination is fetched, and keeps the page
- **THEN** under the History driver `Pending()` stays `true` until the redirect's destination is shown, and under the Navigation API it is `false` (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: a link the leave guard kept leaves nothing pending for good`)

#### Scenario: A move within the page
- **WHEN** the visitor follows a fragment link while the redirect's destination is fetched
- **THEN** `Pending()` is `false` (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a move within the page, no longer pending`)

#### Scenario: A link the browser follows itself
- **WHEN** under the Navigation API the visitor follows a link to another site while the redirect's destination is fetched
- **THEN** `Pending()` is `false` at once (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a link the browser follows itself, no longer pending`)

#### Scenario: Restored from the back-forward cache
- **WHEN** a call waits for the navigation that took its redirect's place, the page is left and then shown from the back-forward cache
- **THEN** `Pending()` is `false` (`browser/test/redirectSuperseded.parts.test.mjs`: `a call that waits for the navigation that took its redirect's place ends when the page is restored from the back-forward cache`)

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
