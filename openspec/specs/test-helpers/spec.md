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
`c.With(t)` SHALL return a client equal to `c` in everything but `t`, to which
it reports: it shares the handler and the cookie jar, keeps the origin, the
page of `From` and the stand-in of `PastGuards`, and has its own copies of
`Header` and of the lists of `Showing` and `ShowingResources`. An answer SHALL
report to the `t` of the client that made it, so a subtest or a parallel test
never fails its parent from its own goroutine.

#### Scenario: Parallel subtest
- **WHEN** a subtest calls `t.Parallel()` and fails through `c.With(t).Call(...)`
- **THEN** the subtest fails and the parent test only reports the subtest's failure

#### Scenario: Shared visitor
- **WHEN** a parent signs in through `c` and a subtest gets a guarded page through `c.With(t)`
- **THEN** the subtest sees the session

#### Scenario: The placements go with it
- **WHEN** a client of `Showing` and one of `ShowingResources` are given a subtest with `With` and call a procedure
- **THEN** each call carries the placement or the set, and the lists are the new client's own (`ui/uitest` `TestWithKeepsShowing`)

### Requirement: Fake time
A client SHALL start no goroutine of its own, so it works inside a
`testing/synctest` bubble. Goroutines the handler starts, such as a
stream's function, run in the bubble.

#### Scenario: Stream in a bubble
- **WHEN** a test inside `synctest.Test` reads a stream that sends a value every second for ten seconds
- **THEN** the answer holds ten values and the test takes no real ten seconds

### Requirement: What each request carries
Every request SHALL carry the client's `Header` under the helper's own
headers, and the jar's cookies. `Get` SHALL send `Sec-Fetch-Site: none` and
`Accept: text/html`, as a browser names it for a document, so that it gets the
error page of a missing page; when the test set an `Accept` in the client's
`Header`, `Get` SHALL send that one instead. Every other helper SHALL send
`Sec-Fetch-Site: same-origin`, and each POST `Origin: https://localhost`.
`Call`, `Refresh`, `Stream` and an `InPlace` submission SHALL send
`X-Templstack-Request: 1`; `Navigate` and `NavigateFrom` SHALL send
`X-Templstack-Navigate: 1` and `Accept: text/html`, as the runtime's
navigation in place does. `Follow` and `FollowFrom` SHALL send the headers of
the helper that would send the request they follow: `Get`'s for a document
redirect, `Navigate`'s for the runtime's redirect, and `NavigateFrom`'s for
`FollowFrom` (requirement "Following a redirect"). `Do` SHALL add no `Accept`, so a request of it
without one gets the plain error answer, as a program's does; every other
helper SHALL send none (`Call`, `Stream`, `Refresh`, `Submit`, and the
helpers of a page data request).

#### Scenario: Header of the client
- **WHEN** a test sets `c.Header.Set("Accept-Language", "pt-BR")` and gets a page
- **THEN** the handler receives `Accept-Language: pt-BR` (`ui/uitest` `TestRequestHeaders`)

#### Scenario: Call headers
- **WHEN** a test calls a procedure
- **THEN** the request is a POST with `Sec-Fetch-Site: same-origin`, `Origin: https://localhost` and `X-Templstack-Request: 1`

#### Scenario: Get and Navigate
- **WHEN** a test gets a page and navigates to it
- **THEN** the first request carries `Sec-Fetch-Site: none` and `Accept: text/html`, the second `X-Templstack-Navigate: 1`, `Sec-Fetch-Site: same-origin` and `Accept: text/html` (`ui/uitest` `TestRequestHeaders`, `TestHTTPSHeadersUnchanged`)

#### Scenario: Get with the test's own Accept
- **WHEN** a test sets `Accept: application/json` in the client's `Header` and gets a page
- **THEN** the request carries that one `Accept` alone (`ui/uitest` `TestRequestHeaders`)

#### Scenario: What the Accept of each helper gets
- **WHEN** `Get` asks a path that names nothing, with and without `Accept: */*` in the client's `Header`, `Navigate` and `NavigateFrom` are sent by a client whose `Header` has an `Accept`, and `PageData`, `ViewNavigate` and `PrefetchView` are sent
- **THEN** `Get` gets the error page, and the plain 404 with the test's `*/*`; `Navigate` and `NavigateFrom` send `text/html` over the client's `Accept`; the page data requests send no `Accept` (`ui/uitest` `TestHelpersAccept`)

#### Scenario: Do adds no Accept
- **WHEN** a test sends a request built with `httptest.NewRequest` and no `Accept` through `Do`
- **THEN** the handler receives no `Accept` (`ui/uitest` `TestRequestHeaders`)

#### Scenario: NavigateFrom
- **WHEN** a test gets a page and then navigates from it with `NavigateFrom`
- **THEN** `Get` carries the one `Accept: text/html`, and `NavigateFrom` `Accept: text/html`, `X-Templstack-Navigate: 1` and `Sec-Fetch-Site: same-origin` (`ui/uitest` `TestNavigateFromSendsAcceptHTML`)

#### Scenario: Each kind of request
- **WHEN** the headers of a document load, a navigation, a call, a shard, a stream and the two submissions are built
- **THEN** a document load and a navigation alone carry `Accept: text/html`, and no kind carries a header beyond those of its row (`ui` `TestRequestHeaders`)

#### Scenario: Follow sends what the helper sends
- **WHEN** a client with `Accept: text/plain` and `Accept-Language: pt-BR` in its `Header`, a plain client of `NewPlain` and a client of `From` follow a 303 of `Get` and a 204 of `Navigate`
- **THEN** the request of each hop is the one `Get("/echo")` sends for the first and `Navigate("/echo")` for the second, header for header (`ui/uitest` `TestFollowSendsWhatTheHelperSends`)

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
`string(link)`. `Navigate` names no page on screen, so it SHALL always get the
page whole; `NavigateFrom` is the runtime's request from a page on screen
(requirement "Navigating in place from a page on screen").

#### Scenario: Guarded page as a document
- **WHEN** a client that is not signed in gets a guarded page with `Get`
- **THEN** the answer is 303 and `Redirect()` returns the sign-in page

#### Scenario: Guarded page in place
- **WHEN** the same client requests it with `Navigate`
- **THEN** the answer is 204 and `Redirect()` returns the sign-in page

#### Scenario: Navigate names no head
- **WHEN** `Navigate("/welcome")` is sent
- **THEN** the request carries no `X-Templstack-Head` and the page comes whole (`ui/uitest` `TestNavigateFromRedirectAndNavigate`)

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
form declared as `form` posts to from `page`, as a browser without JavaScript
does, and with `InPlace()` as the runtime does on a page where the
application's code renders no form. `InPlaceValues(passwords...)` SHALL submit
in place as the runtime does on a page that renders forms or their values in
the browser: it also sends `X-Templstack-Values`, `1` followed by the field
paths of `passwords`, the password inputs the server does not know; a path
that is empty or holds white space SHALL fail the test before any request. For
a form declared with `ui.Action` that URL is its action, whatever `page` is,
with `_form` and `_key` appended as the browser writes them. Field names are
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

#### Scenario: A form with an action
- **WHEN** the target of the form declared with `ui.Action("/?save")` is asked for from `/other?x=1` and from `/missing`, for its instance `k 1`, and of the form declared with `ui.Action("/")` from `/a`
- **THEN** the targets are `/?save&_form=uiAction.save`, `/?save&_form=uiAction.save&_key=k+1` and `/?_form=uiAction.direct`, the URLs `Submit` posts to (`ui` `TestActionFormTarget`)

#### Scenario: From a page that renders forms
- **WHEN** a test submits with `InPlaceValues("Raw")` and a file, then with `InPlaceValues()`
- **THEN** the request carries `X-Templstack-Request: 1` and `X-Templstack-Values`, `1 Raw` then `1` (`ui/uitest` `TestInPlaceValuesSendsNoSecretBack`)

#### Scenario: No field path
- **WHEN** `InPlaceValues` is given `""`, `"Raw Secret"` or a name ending in a line break
- **THEN** the test fails naming `uitest.InPlaceValues` (`ui/uitest` `TestSentBackNeedsTheValues`)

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
in place, keyed by field path, "" for the form's own error, an empty map when
there are none, and nil for any other answer. It SHALL read a 422 with or
without member `o`, what was sent, and SHALL fail the test for a malformed
one, as the runtime refuses it. `SentBack()` SHALL return the texts that
member gives back, by field path, and SHALL fail the test for an answer that
gives none: one to `InPlace()` alone, one without JavaScript or a success.
`Stayed()` SHALL report whether the answer is a success that stays on the
page, and whether it keeps the values.

#### Scenario: Name taken
- **WHEN** the form answers in place that the name is taken
- **THEN** the answer is 422 and `FormErrors()` returns `{"": "This name is taken: try another."}`

#### Scenario: Row error
- **WHEN** the second row's description is missing
- **THEN** `FormErrors()` holds the key `Items.1.Description`

#### Scenario: Stay and keep the values
- **WHEN** a form's function calls `cx.Stay(ui.KeepValues)` for a submission in place
- **THEN** the answer is 204 and `Stayed()` returns true and true

#### Scenario: The values sent back
- **WHEN** a refused submission with `InPlaceValues` holds a sensitive field, password inputs in rows, one in raw HTML and a file, the raw one named and not, and the function answers `ui.Invalid` or `ui.Again`
- **THEN** `SentBack()` holds the other fields' texts (after `Again`, those of the input the function gave), the raw input's only when it was not named, and the body holds no secret (`ui/uitest` `TestInPlaceValuesSendsNoSecretBack`)

#### Scenario: No values to read
- **WHEN** `SentBack` is called on the answer of `InPlace()`, of a document submission and of a success
- **THEN** the test fails naming `uitest.SentBack` and `InPlaceValues` (`ui/uitest` `TestSentBackNeedsTheValues`)

#### Scenario: Errors beside the values
- **WHEN** the client sets `X-Templstack-Values: 1` itself and submits in place, and members `o` well formed and malformed are read
- **THEN** `FormErrors()` reads the errors beside a well-formed `o` and fails for a malformed one (`ui/uitest` `TestFormErrorsReadsAnAnswerWithValues`; `ui` `TestReadFormErrors`)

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
function without a store. `uitest.StoredExpired(field, ref, name, typ, size)`
SHALL send one whose life has ended: the submission SHALL be answered with the
field error `ui.UploadExpired`, worded by `ui.ProblemText`, and the form's
function SHALL NOT run. `uitest.StoredAsText(field, text)` SHALL send `text` as
the field's value, as a browser without JavaScript sends the chosen file's
name: the submission SHALL be answered with the field error
`ui.UploadNeedsScript`, worded by `ui.ProblemText`, and the function SHALL NOT
run. A field that is no stored file field of the form SHALL fail the test,
naming the option and the field. A stored field without any of these options
and without `uitest.Direct` SHALL NOT be sent.

#### Scenario: The function alone
- **WHEN** a test submits with `uitest.Stored("Cover", "asset-1", "a.png", "image/png", 3)`
- **THEN** the function receives `Cover` with those values and no hook runs

#### Scenario: A token that expired
- **WHEN** a test submits in place with `uitest.StoredExpired("Cover", "asset-1", "a.png", "image/png", 3)`, then for an instance with a fresh `uitest.Stored` for `Cover` and an expired one for `Files`, then as a document, with a function that words `UploadExpired`
- **THEN** each answer is 422, its `FormErrors` hold only the expired field's text (`Cover`, `Files`, and for the document the function was told `Cover` and `UploadExpired`), and the form's function did not run (`ui/uitest` `TestStoredExpired`)

#### Scenario: A file name where a token belongs
- **WHEN** a test submits with `uitest.StoredAsText("Cover", "photo.jpg")` in place, with two of `Files`, and as a document, with a function that words `UploadNeedsScript`
- **THEN** each answer is 422 with `FormErrors` of that field's worded text, the document's function was told `Cover` and `UploadNeedsScript`, and the form's function did not run (`ui/uitest` `TestStoredAsText`)

#### Scenario: A field that is no stored field
- **WHEN** a test gives `uitest.StoredExpired` or `uitest.StoredAsText` for `Title`, a text field
- **THEN** the test fails with `"Title" is no stored file field of form fixture.direct`, naming the option (`ui/uitest` `TestStoredExpired`, `TestStoredAsText`)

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
`Client.Live(page, resources...)` SHALL open the live connection the answer `page` would hold while shown, listing each live shard it places with its marker's generation, each server event a handler of it listens to, and the live resources given as `Listening(res)` or `ListeningAt(res, gen)`, with the client's cookies; `Shards()`, `Resources()` and `Events()` SHALL return what the open frame kept and `Next()` the next frame other than a ping, waiting for it. The connection SHALL end with the test or `Close()`.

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
whether that page has a view, and `c.RendersInBrowser(pattern)` whether the
browser renders it on navigation, both in the route tree the client's handler
hands an address of that page to, so that with two trees that both have the
pattern each tree's client answers for its own. Both SHALL fail the test for a
pattern that tree does not have. Both SHALL find the tree by a request the
tree's handler ends at once, answered `400`, before any middleware or page of
the tree runs and without a panic, so that no recovering middleware around the
client's handler is entered and a guard's answer does not matter.

#### Scenario: Items
- **WHEN** a test reads a page's resource through `PageData`
- **THEN** `uitest.Value` of its item equals `uitest.Embedded` of the first load

#### Scenario: Unknown pattern
- **WHEN** `HasView` gets a pattern no route tree has
- **THEN** the test fails

#### Scenario: The root page
- **WHEN** `HasView` gets `/` or `/{$}` for a root page with a view
- **THEN** both are true

#### Scenario: Two trees with one pattern
- **WHEN** two route trees of one binary both have the pages `/` and `/members`, the second with views, and a client of each tree's handler asks `HasView` and `RendersInBrowser`
- **THEN** the first tree's client gets false for both patterns, the second's true, and each tree's `pages.js` names no view of the other

#### Scenario: The tree is found without a panic
- **WHEN** a client of a handler wrapped in a recovering middleware (which recovers, logs and answers 500) asks `HasView` and `RendersInBrowser` for a page with a view, a marked page, a guarded one, the pages of a slash tree, a pattern the tree lacks and a malformed one
- **THEN** the middleware never recovers anything, each answer equals the bare handler's client's, and the two failures are those of the bare client (`ui/uitest` `TestViewProbeEntersNoRecover`)

#### Scenario: The probe runs no middleware
- **WHEN** the handler gets the probe's request for the guarded page `/data/guarded`, which answers 403 without its cookie
- **THEN** the tree is learned and the answer is the mux's 400, and the same page without the probe answers 403 (`ui/uitest` `TestViewProbeRunsNoMiddleware`)

### Requirement: Listening to live resources in a test
`Listening(res)` SHALL list the live resource declared as `res` with the generation the page's table carries for it, and `ListeningAt(res, gen)` with the generation stated (`0`, or an old one, to be told at once). `Live.Resources()` SHALL return the names of the resources the connection kept, a resource the visitor's middleware refuses left out, an empty non-nil list when all are refused and nil when none was listed. `ui.Invalidate(res)` and `ui.InvalidateFor(res, audience)` SHALL reach it as a frame of kind `resource` with `Name` and no data, an invalidation of another audience not at all; a resource listed with a generation other than the current one SHALL be answered with one such frame at once, and one listed with the current one with none.

#### Scenario: Kept and invalidated
- **WHEN** a test lists `Listening(Visits)` and `Listening(Mine)` for the page `/live`, a visitor with the cookie `acct` of `ann`, then calls `ui.Invalidate(Visits)`, `ui.InvalidateFor(Mine, "bob")` and `ui.InvalidateFor(Mine, "ann")`
- **THEN** `Resources()` is `fixture.mine`, `fixture.visits`; no frame waits at connect; the frames are `resource` `fixture.visits` and `resource` `fixture.mine`, and no more

#### Scenario: A stale generation
- **WHEN** the page's table is read, `ui.Invalidate(Visits)` is called, and a connection lists `Listening(Visits)`
- **THEN** one `resource` frame for `fixture.visits` follows the open frame, and no more

#### Scenario: A current generation
- **WHEN** a connection lists `Listening(Visits)` for a page loaded after the last invalidation
- **THEN** no frame waits

#### Scenario: Generation zero
- **WHEN** a connection lists `ListeningAt(Visits, 0)` for the page
- **THEN** one `resource` frame for `fixture.visits` follows

#### Scenario: A refused resource
- **WHEN** a connection lists `ListeningAt(guarded.Tally, 0)` as a visitor the middleware refuses, and then as a member (cookie `member` of `1`)
- **THEN** the first `Resources()` is an empty list and no frame waits; the member's is `guarded.tally` and a `resource` frame follows

#### Scenario: No resource listed
- **WHEN** a connection lists no resource
- **THEN** `Resources()` is nil

### Requirement: Listing refused
`Client.Live` SHALL fail the test, naming `uitest.Live`, for: `Listening(res)` of a resource the page's table carries no generation for (a page shows a live resource only where a reactive read follows it), the message naming the resource and `ListeningAt`; a resource listed twice; a value that is no resource; and an empty `LiveResource`.

#### Scenario: A page that does not show it
- **WHEN** `Live(home, Listening(Visits))` is called for a page that shows none
- **THEN** the test fails with `uitest.Live`, `fixture.visits` and `ListeningAt`

#### Scenario: Twice
- **WHEN** `Live(page, ListeningAt(Visits, 1), Listening(Visits))` is called
- **THEN** the test fails with `uitest.Live` and `twice`

#### Scenario: Not a resource
- **WHEN** `Live(page, Listening(List))` is called with a shard
- **THEN** the test fails with `uitest.Live` and `no resource`

#### Scenario: Empty
- **WHEN** `Live(page, LiveResource{})` is called
- **THEN** the test fails with `uitest.Live` and `empty`

### Requirement: Sending the sets a page shows
`c.ShowingResources(uitest.Shown(res, args...)...)` SHALL return a client that is the same visitor and sends, with its next calls and submissions in place, the argument sets a page shows of the resources a procedure or form declares with `ui.Refreshes`, as the runtime does, and shows the `Showing` placements too; other clients SHALL send none. It SHALL fail the test, before any request is sent, for: a set of a resource the procedure or form does not declare (naming the resource and `ui.Refreshes`), arguments that do not fit the resource's parameters, a set twice, a value that is no resource, more than 32 sets, an empty set (`ResourceSet{}`), and a submission without `InPlace()`.

#### Scenario: Placements and sets together
- **WHEN** a client with `Showing(list)` and `ShowingResources(Shown(Posts, 1), Shown(Visits))` calls a procedure that refreshes `visits`
- **THEN** both ride in one request, and a client without `ShowingResources` that makes the same call sends none

#### Scenario: A resource the procedure does not declare
- **WHEN** `ShowingResources(Shown(Posts, 1)).Call(Add, "x")` is called, `Add` declaring no `Refreshes`, or `Call(Greet, "x")`
- **THEN** the test fails with `uitest.Call` and `fixture.posts`, the first also with `ui.Refreshes`

#### Scenario: Arguments that do not fit
- **WHEN** a set is `Shown(Posts, "one")` or `Shown(Posts)` for a resource that takes an `int`
- **THEN** the test fails with `uitest.Call` and `argument 1` or `argument`

#### Scenario: A set twice and a non-resource
- **WHEN** `Shown(Posts, 1)` is given twice, or `Shown(List)` of a shard
- **THEN** the test fails with `uitest.Call` and `twice`, or `no resource`

#### Scenario: Too many sets
- **WHEN** 33 sets are given
- **THEN** the test fails naming `33` and `32`

#### Scenario: An empty set
- **WHEN** `ShowingResources(ResourceSet{})` is called
- **THEN** the test fails with `uitest.ShowingResources` and `empty`

#### Scenario: A submission
- **WHEN** a submission is sent without `InPlace()`, or in place for a form that does not declare the resource
- **THEN** the test fails with `uitest.Submit` and `InPlace`, or `fixture.posts`

#### Scenario: Nothing is sent for a refusal
- **WHEN** any of these calls is refused
- **THEN** the handler received no request for it

### Requirement: Reading what rode
`answer.Carried(res, args...)` SHALL return the item the answer carries for the set, as the answer of the resource's own request (as `Client.Resource` returns it): `Value` reads its result as the caller's type, `Status` is 200 or the status the resource chose (`cx.Fail`), and `Value` fails the test for a status that is not 2xx and for a type other than the result's. It SHALL return nil when nothing rides for the set: the function did not refresh the resource, failed, redirected or refreshed the page. It SHALL fail the test for a set the request did not carry (naming the resource and `ShowingResources`), for arguments that do not fit (`argument`), and for a value that is no resource (`no resource`).

#### Scenario: Two sets ride
- **WHEN** a client shows `Posts` for pages 2 and 1 and calls a procedure that returns `posts` and refreshes it
- **THEN** `Value[string]` is `posts`, `answer.Refreshes(Posts)` is true, each page's `Carried` has status 200 and the rows of that page, and equals `c.Resource(Posts, 2)`'s value

#### Scenario: A type other than the result's
- **WHEN** `Value[[]string]` reads a carried item whose result is rows
- **THEN** the test fails with `uitest.Value`

#### Scenario: Not refreshed
- **WHEN** the procedure refreshes `visits` and the client shows `Posts` and `Visits`
- **THEN** `Carried(Posts, 1)` is nil, `Carried(Visits)` has `c.Resource(Visits)`'s value, and the shard of `Showing` that was not refreshed renders nothing

#### Scenario: Nothing refreshed
- **WHEN** the procedure answers `none` and refreshes nothing
- **THEN** its value is `none` and `Carried` is nil

#### Scenario: The resource's status
- **WHEN** the client shows `Posts` for pages 0 and 1, and page 0 is a 404
- **THEN** `Carried(Posts, 0).Status` is 404, `Value` of it fails the test with `uitest.Value` and `404`, and page 1 rides beside it

#### Scenario: Failure, redirect and a page refresh
- **WHEN** the procedure fails with 409, redirects to `/signin` or refreshes the page
- **THEN** `Carried` is nil, the status is 409, `Redirect()` is `/signin`, or `RefreshesPage()` is true

#### Scenario: A submission in place
- **WHEN** a client shows `Posts` for page 3 and submits a form declared with `ui.Refreshes(Posts)` with `InPlace()`
- **THEN** the answer stayed and `Carried(Posts, 3)` has the rows of page 3

#### Scenario: A set the request did not carry
- **WHEN** `Carried(Posts, 2)`, `Carried(Posts)` or `Carried(List, 1)` is called for a request that carried only `Posts` page 1
- **THEN** the test fails with `uitest.Carried` and respectively `fixture.posts` and `ShowingResources`, `argument`, `no resource`

### Requirement: Sending the view navigation from a page on screen
`c.ViewNavigate(from, path, uitest.Read(res, args...)...)` SHALL send the view
navigation of `path` from the page `from` (an answer on screen) as the runtime
sends it for a navigation in place the browser renders: the page data request of
`PageData` with `X-Templstack-Navigate: 1` and the frame digest in
`X-Templstack-Frame`, the visitor's tag in `X-Templstack-Visitor` (`""` for none)
the build in `X-Templstack-Page` and the head digest in `X-Templstack-Head`
(none when `from` carries none), each read from the runtime's own script
element of `from` and from no other element. `a.Viewed()` SHALL report whether the
answer is the frame document (the page rendered with its region empty), whose
`Item(i)` reads the result of read i as `PageData`'s answer does, which the
server answers for a destination of the same frame whatever head is named (the
runtime compares the document's head itself); any other answer
SHALL be the one the runtime gets: the page's answer to its navigation in place,
which for a destination of another head is the short answer (`LoadsDocument()`,
requirement "Navigating in place from a page on screen"), else whole, when the frame digest or the visitor's tag differ from the page's, a read
failed, a flash waits, or the page fails, redirects or places a form behind
middleware that did not run; a redirect answer, which `Redirect` reads; a refusal
as its status, as the page's navigation gets it; or `412` with the server's build
in `X-Templstack-Page` for a page on screen of another build. The helper SHALL
send the request whether or not the runtime would make it. A `from` that is nil,
announces no build, or a path that is no path SHALL fail the test. While
navigations are the server's (the default of `ui.ServerNavigation`) the page
SHALL answer the request as a `POST` without `X-Templstack-Data`.

#### Scenario: The same frame
- **WHEN** a client navigates from `/data/guarded/login` to `/data` with `Read(data.Posts, 1)` while views are on
- **THEN** the answer is `200`, `Viewed()` is true, its `X-Templstack-Page` is the build of `from`, `Item(0)` equals the resource's endpoint answer, the frame document holds no `<li>`, and `Item(1)` fails the test with `holds 1 items` (`ui/uitest` `TestViewNavigate`)

#### Scenario: Another frame
- **WHEN** the page on screen is `/signin`, of another frame and another head than `/data`, and then the same page with no head digest
- **THEN** the first answer is `204` with `LoadsDocument()` true and `Viewed()` false, and `Item(0)` fails the test with `holds 0 items`; the second is `200`, `Viewed()` is false and its clean body equals `Navigate("/data")`'s (`TestViewNavigateOtherFrame`)

#### Scenario: The head on screen
- **WHEN** a client navigates to `/data` from `/data` naming its own head, from `/data` with the head of another page, from `/data` with no head, and from `/signin`
- **THEN** the first sends one `X-Templstack-Head` equal to the digest on screen and gets the frame document; the second gets the frame document too; the third sends no head and gets the frame document; the last gets `204` with `LoadsDocument()` true, `Viewed()` false, no redirect and no body (`TestViewNavigateHead`)

#### Scenario: A guarded page
- **WHEN** a client without the cookie `member` navigates to `/data/guarded`, then with it, and a read answers with a redirect
- **THEN** the first answer is `403` as its navigation's, with no secret and `Viewed()` false; the second is the frame document with `the members' secret`; the redirect is `204` with `Redirect()` equal to `/signin` (`TestViewNavigateGuarded`)

#### Scenario: Another build, another visitor, no build
- **WHEN** the page on screen announces build `0`, or the tag of another visitor, or no build
- **THEN** the first answer is `412` with the server's build, the second is `200` with the whole page, and the third, a nil `from` and a path without a slash fail the test with `no build`, `nil` and `not a path` (`TestViewNavigateStale`)

#### Scenario: Navigations are the server's
- **WHEN** `ui.ServerNavigation` has its default
- **THEN** the answer is `405` with `Allow: GET, HEAD`, `Viewed()` is false and `RendersInBrowser("/data")` is false (`TestViewNavigateServerNavigation`)

#### Scenario: The request
- **WHEN** a page on screen holds, besides the runtime's script element, an element with `data-templstack-frame="forged"` and `data-templstack-visitor="forged"`
- **THEN** the request is a `POST` to `/data` with `Content-Type: application/json`, `X-Templstack-Request`, `X-Templstack-Data`, `X-Templstack-Navigate` equal to `1`, the frame digest and build of the runtime's element, an empty `X-Templstack-Visitor`, `Origin: https://localhost` and `Sec-Fetch-Site: same-origin` (`TestViewNavigateRequest`)

### Requirement: A client that forges a request from another origin
`c.From(origin)` SHALL return a client that shares everything with `c`, the
cookie jar included, whose helpers send their requests as a page of `origin`
would in a browser: `Origin: origin` where a browser sends `Origin` (a `POST`,
a fetch of a page from another origin; not a document load) and the
`Sec-Fetch-Site` a browser computes: `same-origin` for the client's own
origin, `same-site` for its host on another port, `cross-site` for any other
host or scheme and for `null`. A client of `NewPlain` on a host outside the
local machine SHALL send no `Sec-Fetch-Site`, so `Origin` alone tells; a
loopback address is `same-site` for another port of the host and `cross-site`
for `localhost`. `Do` SHALL NOT change. An origin a browser never sends
(empty, no scheme, a path, a query, another scheme than http or https,
credentials, upper case, the default port written, `nul`) SHALL fail the test
before any request, and so SHALL, for the client's scheme, another host that
shares its last two labels with the client's host under `.localhost` (a
subdomain, the reverse, or a sibling under one name), since whether it is the
same site depends on the browser's list of public suffixes. A host of another
scheme SHALL be `cross-site`, whatever its labels. `Live` SHALL name the
status of a refused connection.

#### Scenario: Another site or an opaque origin
- **WHEN** a client `From("https://evil.example")`, `From("null")` or `From("https://localhost:8443")` calls a procedure, a stream, `Submit` (also in place), `Refresh`, `Resource`, `PageData`, `ViewNavigate`, a `Showing` call and a `ShowingResources` call
- **THEN** every answer is `403`, the function did not run (no event emitted, no note recorded), `Live` fails the test with `status 403`, a page from there still answers `200`, and the client it was made of, with its cookies, is not refused (`ui/uitest` `TestFromRefused`)

#### Scenario: Its own origin
- **WHEN** a client `From` its own origin calls a procedure
- **THEN** the call passes (`TestFromOwnOrigin`)

#### Scenario: The headers
- **WHEN** clients `From` `https://evil.example`, `http://localhost`, `https://app.localhost`, `https://localhost:8443`, `null` and their own origin, and plain clients `From` `http://evil.example`, `null`, `http://127.0.0.1:3000` and `http://localhost:47600`, call `Get`, `Navigate`, a procedure and `Do`
- **THEN** `Sec-Fetch-Site` is `cross-site`, `cross-site`, `cross-site`, `same-site`, `cross-site` and `same-origin` for the first six, none, none, `same-site` and `cross-site` for the plain ones; `Get` sends no `Origin`, `Navigate` sends it except from the client's own origin, the call sends it, and `Do` sends neither (`TestFromHeaders`)

#### Scenario: An origin that fails
- **WHEN** `From` gets `""`, `evil.example`, `https://evil.example/`, `https://evil.example/x`, `https://evil.example?q`, `ftp://evil.example`, `https://user@evil.example`, `https://Evil.example`, `https://localhost:443`, `https://` or `nul`, a plain client on `app.localhost:3000` gets `http://x.app.localhost:3000`, or one on `a.app.localhost:3000` gets `http://b.app.localhost:3000` or `http://x.y.app.localhost:3000`
- **THEN** each fails the test (`uitest.From` and the origin, or `public suffixes`) and no request reaches the handler (`TestFromRefusesOrigins`)

#### Scenario: A sibling of another scheme
- **WHEN** a plain client on `a.app.localhost:3000` gets `From("https://b.app.localhost")`
- **THEN** its `Sec-Fetch-Site` is `cross-site` (`ui/uitest` `TestFromRefusesOrigins`)

### Requirement: The readers read a page as a browser parses it
`Shard`, `Clean`, the page token, the server events and the table readers SHALL
cut a document by the browser's ten raw text elements (`script`, `style`,
`textarea`, `title`, `xmp`, `noembed`, `noframes`, `noscript`, `iframe` and the
text after `plaintext`) and SHALL skip the content of a `<template>` element
(nested, with an end tag shown as text, unclosed, in any case), which the
runtime's walk of the document does not reach: a marker there is bound by nothing,
so no reader SHALL report a shard, a handler, a table or a script element there.
`Clean` SHALL leave what a visitor reads as text as written, with its framework
attributes, marker comments and script element; the template element itself, with
its attributes, SHALL stay in the document. A script start tag shown as text before
the runtime's script element SHALL announce no token: the markers of the page are
of another token, `Shard` finds none and `Clean` keeps them all.

#### Scenario: A marker inside a raw text element
- **WHEN** a shard's start comment, a handler attribute, a table comment or the runtime's script element is written inside `<xmp>`, `<noscript>`, `<noembed>`, `<noframes>`, `<iframe>` or after `<plaintext>`
- **THEN** `ShardStarts`, `ServerEvents`, `PageToken`, `TableEntries` and `TableLive` report none, `StripFramework` leaves the text as written, and `PlaceTable` sees no end tag in the text (`internal/render` `TestReadersSkipWhatTheBrowserReadsAsText`); `Shard` fails with `the answer holds 0` (`ui/uitest` `TestRawTextShardIsNoPlacement`)

#### Scenario: Text a visitor reads
- **WHEN** markup is shown as text in `<xmp>`
- **THEN** `Clean` keeps its framework attributes, its script element and its marker comments (`ui/uitest` `TestRawTextCleanKeepsVisibleText`)

#### Scenario: A template's content
- **WHEN** the runtime's script element, a shard, a handler and a table are inside `<template>`, `<template><template></template>`, a template with `</template>` in a comment and in a script, an unclosed template, or `<TEMPLATE>`
- **THEN** no reader reports any of them (`internal/render` `TestReadersSkipTemplateContent`)

#### Scenario: A token shown as text
- **WHEN** a script start tag with another token is written as text before the runtime's script element
- **THEN** the page's token is the runtime element's, and every marker reads as of another token (`ui/uitest` `TestRawTextTokenIsNotThePagesToken`)

### Requirement: A page data answer must be JSON
`Item(i)` of an answer of status 200 to a page data request SHALL fail the test with
`the answer is of type "T", not application/json` when its content type is not
`application/json`, whatever its body: the status an item states (`[404]`) SHALL
NEVER be read as 200 from an answer of another type.

#### Scenario: HTML that looks like items
- **WHEN** `PageData` is answered `200` `text/html` with the body `[["s","a"],[404]]`
- **THEN** the test fails, naming `uitest.PageData` and `application/json` (`ui/uitest` `TestPageDataAnswerNotJSON`)

### Requirement: Listing the resources a handler serves
`Client.Resources()` SHALL return the resources the client's handler serves,
sorted by name: those created at package level in the packages of its route
tree, as its endpoint answers them, and no procedure, shard, form or stream.
Each SHALL be a `uitest.ResourceInfo`: `Name`, the registered name; `Args`, the
Go type of each argument as text; `Live`, set for a resource made with
`ui.Live`; and `ZeroArgs()`, the zero value of each argument. A client of
another tree SHALL list that tree's resources only, and a client of a handler that
reaches no route tree SHALL fail the test, naming `uitest.Resources`.

#### Scenario: A tree's list
- **WHEN** a test lists the resources of the fixture handler
- **THEN** it gets exactly `data.posts`, `data.where`, `fixture.mine`, `fixture.posts`, `fixture.visits`, `guarded.secret`, `guarded.tally` and `share.files`; `fixture.posts` has `Args` `["int"]`, `data.where` none, `share.files` has `ZeroArgs()` `[""]`, and `fixture.visits`, `guarded.tally` and `fixture.mine` are live (`ui/uitest` `TestResourcesListTheTree`)

#### Scenario: Two trees
- **WHEN** one test binary holds a client of the fixture and one of a slash tree
- **THEN** each lists its own resources and reaches none of the other's (`ui/uitest` `TestResourcesTwoTrees`)

#### Scenario: A handler without a route tree
- **WHEN** a client of a handler that reaches no route tree lists the resources or reads one by name
- **THEN** the test fails, naming `uitest.Resources` and saying `the client's handler reaches no route tree at /` (`ui/uitest` `TestResourcesNoRouteTree`)

#### Scenario: Slice, struct, bool and float arguments
- **WHEN** a tree has resources that take a `[]int`, an `args.Point`, a `bool` and a `float64`
- **THEN** `Args` holds `[]int`, `args.Point`, `bool` and `float64` as Go writes them, and `ZeroArgs()` gives `[]int(nil)`, `args.Point{}`, `false` and `0.0` (`ui/uitest` `TestResourcesOfOtherArgumentTypes`)

### Requirement: Reading a resource by name
`Client.ResourceByName(name, args...)` SHALL read the resource `name`, one of
`Resources()`, as `Resource` does and return the same answer; the arguments
SHALL be checked against the resource's parameters as a call is checked
(`ResourceInfo.ZeroArgs()` gives zero values). It SHALL fail the test for a name
the handler does not serve, also one of another tree, and for a wrong number of
arguments. Its answer SHALL show what the resource's middleware does before
the arguments are read: a resource of a guarded directory refuses an anonymous
visitor whatever the arguments, so a test that sends every resource its zero
arguments proves that a guard refuses, and an answer other than 200 for a
resource without a guard may be the function failing for zero values
(`cx.Fail(404)`), not a rule.

#### Scenario: Guarded and open resources
- **WHEN** an anonymous client reads `guarded.secret`, `guarded.tally` and `data.where` by name, then as a visitor with the cookie `member` of `1`
- **THEN** the first two answer 403 and `data.where` 200 with a text; the member reads `guarded.secret` as `the members' secret` (`ui/uitest` `TestResourceByNameAnonymous`)

#### Scenario: Arguments
- **WHEN** `fixture.posts` is read by name with `1`, and with `0`, and every listed resource is read with its `ZeroArgs()`
- **THEN** the first equals `Resource` by handle, `0` answers 404, and every read gets an answer (`ui/uitest` `TestResourceByNameArguments`)

#### Scenario: Misuse
- **WHEN** a test reads `nothing.here`, `slashed.notes` (a resource of another tree) or `fixture.posts` without its argument
- **THEN** the test fails with `serves no resource "NAME"` for the first two and `takes 1 argument, got 0` for the third (`ui/uitest` `TestResourceByNameMisuse`)

#### Scenario: Every resource refuses an anonymous visitor
- **WHEN** a test reads each listed resource with its zero arguments as an anonymous client and fails for any answered 200 that is not listed as open
- **THEN** it passes for the fixture (`ui/uitest` `TestResourcesRefuseAnonymous`)

#### Scenario: Arguments of a slice, a struct, a bool and a float
- **WHEN** a resource that takes a `[]int` is read by name with `[]int{1, 2, 3}`, one that takes an `args.Point` with `{X: 3, Y: 4}`, one that takes a `bool` with `true` and one that takes a `float64` with `1.5`, and each listed resource is read with its `ZeroArgs()`
- **THEN** the answers are `6`, `3,4`, `flag true` and `3`, and every zero-argument read is answered 200 (`ui/uitest` `TestResourcesOfOtherArgumentTypes`)

#### Scenario: An argument of another type
- **WHEN** the `bool` resource is read by name with `"yes"`
- **THEN** the test fails, naming `uitest.ResourceByName` and the type `string`, as a call is refused (`ui/uitest` `TestResourcesOfOtherArgumentTypes`)

#### Scenario: A handler without a route tree
- **WHEN** a client of a handler that reaches no route tree reads `fixture.posts` by name
- **THEN** the test fails, naming `uitest.Resources` and saying the handler reaches no route tree (`ui/uitest` `TestResourcesNoRouteTree`)

### Requirement: A client past the guards
`c.PastGuards(stand)` SHALL return a copy of `c` whose requests run behind
`stand`, a `func(http.Handler) http.Handler` the test writes, wherever they
would run behind a directory's middleware chain (a page, a navigation, a page
data request, a resource, a procedure, a stream, a form, a shard, a direct
upload's hook, and a route's chain), instead of that chain. The stand-in SHALL
be constructed for the request and SHALL count as the chain having run: a page
past the guards places the shards and reads the resources of its directory,
and the placement check SHALL see the real chain. What a declaration behind no
middleware serves SHALL run as before. The origin and token checks, the
decoding and bounds of arguments, the rule of reads that write and the
request's shape SHALL stay real, and a request refused by the origin check
SHALL never reach the stand-in. The stand-in SHALL travel in the request's
context under a key internal to the module, so no header, cookie, query or
body of a request from the network SHALL turn it on. The copy SHALL share the
cookies of `c`; `c`, and a client `With` or `From` makes of `c` before or
after, SHALL stay behind the real chains, while a client `With` or `From` makes
of the copy SHALL be past the guards too. A nil `stand` SHALL fail the test,
naming `uitest.PastGuards`. A path that names no page SHALL be answered past
the guards as it is without them, the guard's own answer aside: with the 404
error page of the deepest directory the path is under, or the plain 404 where
the tree has none. A stand-in that answers with `ui.ErrorPage` SHALL be
answered as `routing` says.
The stand-in MAY be one middleware under test, run alone on a routed request
of the kind the test sends: `ui.IsDataRequest` and `ui.IsViewNavigation` SHALL
tell that kind inside it, `ui.AnswerWithPage`, `ui.ErrorPage`, `ui.SetCookie`
and `ui.OncePerRequest` SHALL work in it, what it hands on SHALL carry the
context it set, and its cookie SHALL be in the answer. A client none of whose
requests ran behind a directory's middleware chain, though one was answered
with a success, SHALL fail the test at its end, naming `uitest.PastGuards`,
that the stand-in never ran, and that request: a path outside the directory
whose middleware the stand-in stands for, or a tree without middleware, runs
no chain. A client whose requests were all refused before any chain, or one
request of which ran behind a chain, SHALL NOT fail; each `PastGuards` call
SHALL be checked alone, the `With` copies of its client with it. The check is
made for the client, not for each request: a client that sends a request of no
chain, answered with a success, and another behind a chain, in either order,
SHALL NOT fail, and the first is not named. A client that made no request, or
was used only for a live connection, SHALL NOT fail: a live connection is no
request the check counts.

#### Scenario: The function's own check answers
- **WHEN** a resource, a procedure, a form, a shard, a page data read, a page and a navigation, each behind a guard that answers 401 without a visitor, are reached anonymously, as a visitor the guard refuses, past the guards as a viewer who is not the owner, and past the guards as the owner
- **THEN** the first two answer 401 and the third 404 from the function's own check; the owner's answers 200 (a form's stay 204), with the owner's note, call result, page data value and shard markup (`ui/uitest` `TestPastGuards`)

#### Scenario: A page past the guards places its shard
- **WHEN** the page `/` of the directory is got past the guards as the owner
- **THEN** it answers 200 with the owner's card, and the card's shard is found on it and refreshed past the guards (`ui/uitest` `TestPastGuards`)

#### Scenario: The origin check stays
- **WHEN** a copy that counts how often the stand-in is built is made `From` another site and calls a procedure, reads a resource and submits a form
- **THEN** each answers 403 and the stand-in was never built (`ui/uitest` `TestPastGuardsKeepsTheOriginCheck`)

#### Scenario: A copy changes nothing else
- **WHEN** the original, its `With` and its `From` read the guarded resource, and so do the copy, its `With` and its `From`
- **THEN** the first three answer 401 from the guard and the other three 200 (`ui/uitest` `TestPastGuardsIsACopy`)

#### Scenario: A nil stand-in
- **WHEN** a test passes `nil` to `PastGuards`
- **THEN** the test fails, naming `uitest.PastGuards` and `nil` (`ui/uitest` `TestPastGuardsIsACopy`)

#### Scenario: Nothing from the network turns it on
- **WHEN** a plain client sends, with every request, headers named like a stand-in or a viewer, an `Authorization` header, cookies `viewer` and `stand-in`, and a query naming the owner
- **THEN** a resource, a call and a page answer 401 from the guard (`ui/uitest` `TestPastGuardsNotFromTheNetwork`)

#### Scenario: A view navigation
- **WHEN** a view navigation of a guarded page is sent from the page on screen to the page of a note, anonymously, past the guards as a viewer who is not the owner, and past the guards as the owner
- **THEN** the first is 401 from the guard, not viewed; the second 404 from the function's own check, not viewed, with the body of the page's navigation; the owner's 200, viewed, with the read's result as its first item (`ui/uitest` `TestPastGuardsViewNavigation`)

#### Scenario: A path that names no page
- **WHEN** a document load and a navigation in place ask for `/nothing` and `/admin/nothing` of a tree with error pages, by a plain client and by one past the guards, and a guarded tree without error pages is asked for `/nothing` by each
- **THEN** both clients get 404 with the error page of the deepest directory the path is under inside its layouts (`<root>root oops 404</root>`, `<root><admin>admin oops 404</admin></root>`); in the guarded tree the plain client gets 401 from the guard, and the client past the guards 404 `Not Found` (`ui/uitest` `TestPastGuardsUnknownPath`)

#### Scenario: The hooks of a direct upload
- **WHEN** the begin, sign and complete hooks of a guarded direct upload form are sent anonymously, by a visitor the guard refuses, past the guards as a viewer who is not the owner, and the hooks, then abort, past the guards as the owner
- **THEN** the first two get 401 from the guard and the third 404 from the hook's own check, and no hook but the owner's begin ran; as the owner begin, sign (one URL for each of two parts) and complete (the stored file) answer 200; abort answers 401 anonymously and 204 as the owner, and its `Abort` ran (`ui/uitest` `TestDirectHooksPastGuards`)

#### Scenario: Abort past the guards as another viewer
- **WHEN** the abort hook is sent with an owner's begun token, anonymously and past the guards as another viewer
- **THEN** the first is 401 and `Abort` did not run; the second is 204 and `Abort` ran seeing a viewer who is not the owner (`ui/uitest` `TestDirectAbortPastGuardsAsAnotherViewer`)

#### Scenario: A whole direct upload
- **WHEN** `Submit` with `Direct` sends a file of ten bytes past the guards as the owner, as another viewer and by the plain client
- **THEN** as the owner the answer is 204, the function got the file and the store holds its ten bytes, with one sign and one complete; as another viewer the test fails naming `uitest.Direct` and `begin: status 404`, and for the plain client `begin: status 401` (`ui/uitest` `TestDirectSubmitPastGuards`)

#### Scenario: A stream
- **WHEN** a guarded stream is read anonymously, by a visitor the guard refuses, past the guards as a viewer who is not the owner and as the owner, the owner's also with `StreamFirst(2, ...)`
- **THEN** the first two are 401, the third 404, and the owner gets the frames `one two three` (`one two` for `StreamFirst`) with no failure frame (`ui/uitest` `TestPastGuardsStream`)

#### Scenario: A read that writes is still refused
- **WHEN** a resource whose function sets a cookie is read anonymously, and past the guards as the owner, as another viewer and as the owner by name
- **THEN** the first is 401, and each of the others is a 500 whose body does not hold what the function wrote and which carries no `Set-Cookie` (`ui/uitest` `TestPastGuardsReadsDoNotWrite`)

#### Scenario: The placement check sees the real chain
- **WHEN** a page data request and a view navigation of `/`, `/pub/` and `/items/7/`, none of them in the members' guarded package, read a resource of that package beside a public one, by a plain client and by a client past the guards
- **THEN** both answer 400 with the same body, which holds no secret; a read of resources outside every guard answers 200; the members' own page reads the secret with 403 for the plain client and 200 past the guards (`ui/uitest` `TestPastGuardsPlacementKeepsTheRealChain`)

#### Scenario: A stand-in that answers with the error page
- **WHEN** the stand-in answers every request with `ui.ErrorPage(w, r, 404)`
- **THEN** the answers are those of the scenarios of `ui.ErrorPage` in `routing` (`ui/uitest` `TestPastGuardsStandInErrorPage`, `TestPastGuardsStandInErrorPageOfItsDirectory`, `TestPastGuardsSkipsTheGuardsErrorPage`)

#### Scenario: One middleware, every kind of request
- **WHEN** a middleware that tells `ui.IsDataRequest` and `ui.IsViewNavigation`, runs `ui.OncePerRequest`, refuses a visitor without the cookie `user` with `ui.ErrorPage`, and for a member sets the cookie `seen` and hands on with the viewer in the context, is the stand-in of a client with that cookie, and the client sends a document load, a navigation, a view navigation, a page data request, a form, a resource and a call
- **THEN** each answers as the function does for the owner (200, a form's 204), `IsDataRequest` is true for the view navigation and the page data request alone and `IsViewNavigation` for the view navigation alone, the function sees the viewer handed on, and the cookie `seen` is in each answer (`ui/uitest` `TestOneMiddlewareEveryKind`)

#### Scenario: A view navigation answered with the whole page, and once per request
- **WHEN** the middleware calls `ui.AnswerWithPage` for a view navigation, and a page data request runs it for the page and again for its read behind the resource's chain
- **THEN** the view navigation's answer is the whole page, not a frame document; the stand-in is built twice for the page data request and the function of `OncePerRequest` runs once (`ui/uitest` `TestOneMiddlewareViewNavigationAndOnce`)

#### Scenario: A visitor the middleware refuses with the error page
- **WHEN** the middleware calls `ui.ErrorPage(w, r, 404)` for an anonymous visitor in a tree whose root and `admin` directories have error pages
- **THEN** a document load and a navigation of `/` answer 404 with `root error 404`, of `/admin/` with `admin error 404`; a resource answers the plain 404 without markup; and nothing is handed on (`ui/uitest` `TestOneMiddlewareErrorPage`)

#### Scenario: A stand-in that never ran
- **WHEN** a client past the guards sends a document load, a navigation, a page data request, or a resource read of a path whose directory has no middleware, and it is answered 200
- **THEN** the test fails at its end with a message holding `the stand-in never ran`, and for the first three ` /data was answered` (`ui/uitest` `TestPastGuardsBehindNoChain`)

#### Scenario: A stand-in that ran, or could not
- **WHEN** a client past the guards sends a request refused by the origin check alone, or a request to a path with no chain and another to a guarded path
- **THEN** the test does not fail for it (`TestPastGuardsBehindNoChain`)

#### Scenario: Two calls checked alone
- **WHEN** one client makes two clients past the guards, the first sends a request to a guarded path and the second to a path with no chain
- **THEN** one failure is reported, for the second (`TestPastGuardsBehindNoChain`)

#### Scenario: A public request and a guarded one
- **WHEN** a client past the guards sends a request to a path with no chain, answered 200, and another to a guarded path, in either order
- **THEN** the test does not fail and the stand-in ran once, for the guarded path alone (`ui/uitest` `TestPastGuardsEndChecksTheClientNotEachRequest`)

#### Scenario: A client without requests
- **WHEN** a client past the guards makes no request
- **THEN** the test does not fail and the stand-in never ran (`ui/uitest` `TestPastGuardsEndWithoutRequests`)

#### Scenario: A client used only for a live connection
- **WHEN** three clients past the guards each do one thing: get a guarded page, open and close a live connection to a live resource behind a chain, and open and close one to a live resource of no chain
- **THEN** the test does not fail; the stand-ins ran once, once and not at all (`ui/uitest` `TestPastGuardsEndWithOnlyALiveConnection`)

### Requirement: The resources are listed through a recovering middleware
`Client.Resources()` and `ResourceByName` SHALL find the route tree through
the tree's probe request, which the tree's handler ends at once, so that a
panic SHALL NOT reach a middleware an application wraps around the handler.

#### Scenario: A recovery middleware around the handler
- **WHEN** a client of a handler wrapped in a recovering middleware lists the resources and, past the guards, reads one by name
- **THEN** the list is the tree's one resource, the read gives its value, and the middleware recovered nothing (`ui/uitest` `TestResourcesThroughRecovery`)

### Requirement: One hook request of a direct upload
`Client.DirectHook(page, form, hook, body) *Answer` SHALL send one request of
a direct upload (`ui.Direct`, as `Direct` runs it) to the form's URL from
`page`, as the runtime does, and return its answer whatever the status:
`hook` is `begin`, `sign`, `complete` or `abort`, `body` the JSON the runtime
sends for it. It SHALL be answered by the guard's chain for the plain client
and by the hook for a client past the guards, so that a test asserts what a
hook answers for a viewer it refuses, which `Direct` does not (it fails the
test on a refusal). Any other hook, a page the client cannot reach and a form
that is none SHALL fail the test, naming `uitest.DirectHook`.
The body SHALL be a map, a struct or a pointer to a struct, sent as JSON with
`Content-Type: application/json`, the same text for the same fields; a body
that cannot be encoded SHALL fail the test, naming `uitest.DirectHook: the
body:`, before any request is sent. Where the answer is what a refusal is, it
SHALL NOT fail the test: a page that does not exist is the tree's own 404 and
a form that is no direct upload is the form's own 404. A client `With` or
`From` makes SHALL send its own headers and the cookies of the shared jar, and
the hook of a request from another origin SHALL be refused with 403.

#### Scenario: Each hook, for each viewer
- **WHEN** `begin`, `sign`, `complete` and `abort` are sent to the owned upload of the `ownedup` fixture by the plain client, by a client past the guards as another viewer, and as the owner
- **THEN** begin is 401 for the plain client and 404 for the other viewer; as the owner begin is 200 with a token and 3 parts, sign is 200 with the two part URLs of the store, complete is 200 with `stored`, and abort is 204 with an empty body; sign and complete are 404 for the other viewer (`ui/uitest` `TestDirectHook`)

#### Scenario: A hook, a page or a form that is none
- **WHEN** the hook is `put`, the page is another site's address, or the form is no form of the page
- **THEN** the test fails, naming `uitest.DirectHook`, and for the hook `"put"` (`ui/uitest` `TestDirectHookMisuse`)

#### Scenario: A map, a struct and a pointer
- **WHEN** one hook is sent three times with the same fields as a map, a struct and a pointer to it
- **THEN** each answers 200 and the three bodies hold the same JSON, with `Content-Type: application/json` (`ui/uitest` `TestDirectHookBodyEncoding`)

#### Scenario: A body that cannot be encoded
- **WHEN** the body is a channel
- **THEN** the test fails, naming `uitest.DirectHook: the body:` and `chan`, and no request was sent (`ui/uitest` `TestDirectHookBodyUnencodable`)

#### Scenario: A page that is none and a form that is no upload
- **WHEN** a hook is sent to a page that does not exist, or to a form of a page that is not a direct upload
- **THEN** the answers are the page's own 404 `Not Found` and the form's own 404 `404 page not found`, and the test does not fail (`ui/uitest` `TestDirectHookOtherTargets`)

#### Scenario: Copies
- **WHEN** a hook is sent by the client before it holds the cookie, by a `With` copy with the header `X-Probe`, by the original, by a `From` copy of another origin, and after a cookie is set through a copy
- **THEN** the first is 401; the `With` copy's request carries `X-Probe` and the member's cookie `__Host-user`, and the original's does not carry the header; the `From` copy's is 403 with its `Origin` and the cookie; the original sends the cookie set through the copy (`ui/uitest` `TestDirectHookCopies`)

### Requirement: Navigating in place from a page on screen
`c.NavigateFrom(from, path)` SHALL send the runtime's navigation in place of
`path` from the page `from` (an answer on screen): `Navigate`'s request plus
`X-Templstack-Head` with the head digest read from `from`'s body as the
runtime reads it (the one script element that carries `data-templstack-head`),
and no such header when the page carries none (a `csr=false` page). A `from`
that is nil, or a path that is no path, SHALL fail the test. A destination of
another head than `from`'s SHALL answer the short answer: `204`, the build in
`X-Templstack-Page`, `Cache-Control: no-store`, no redirect and no body, on
which the runtime loads the address as a document. `a.LoadsDocument()` SHALL
report it: true for a `204` that carries the page's build, no redirect and an
empty body only, false for a redirect answer, a `204` of no page (the
prefetch's "not fetched ahead", which `a.NotFetchedAhead()` reads, requirement
"Prefetching a view navigation"), a `204` with a body, a whole page and a frame
document. A body in the short answer is page content leaked: a real connection
drops a `204`'s body but the test client's recorder keeps it, so such an answer
SHALL NOT load as a document, and the leak shows. For the short answer `Redirect()` SHALL be `""` and `Viewed()` false,
and it SHALL have consumed nothing: a flash set before it is shown by the
`Get` that follows. A redirecting destination SHALL still answer its redirect.

#### Scenario: The same head
- **WHEN** a test navigates from `/signin` to `/welcome`, a page of the same head
- **THEN** the answer is `200` with the page whole, `LoadsDocument()`, `Viewed()` and `Redirect()` are false, and the request is a `GET` with `X-Templstack-Navigate: 1` and one `X-Templstack-Head` equal to the digest of `/signin` (`ui/uitest` `TestNavigateFromSameHead`)

#### Scenario: Another head
- **WHEN** a client with a flash cookie navigates from `/signin` to `/data`, a page of another head
- **THEN** the answer is `204` with `LoadsDocument()` true, `Redirect()` empty, `Viewed()` false, no body, `X-Templstack-Page` and `Cache-Control: no-store`, the flash cookie is still set, and `Get("/data")` answers the page (`TestNavigateFromOtherHead`)

#### Scenario: A redirect, and Navigate
- **WHEN** a view navigation from a page naming another head goes to a page that redirects, and then `Navigate("/welcome")` is sent with a flash waiting
- **THEN** the first answer is `204` with `Redirect()` equal to `/signin`, `LoadsDocument()` and `Viewed()` false; the second is `200` whole, not `LoadsDocument()`, and carries no `X-Templstack-Head` (`TestNavigateFromRedirectAndNavigate`)

#### Scenario: No head on screen, nil and no path
- **WHEN** the page on screen carries no head digest, and `NavigateFrom` is called with a nil `from` or with `welcome`
- **THEN** the page comes whole and no `X-Templstack-Head` is sent; the two calls fail the test naming `uitest.NavigateFrom` and `nil` and `not a path` (`TestNavigateFromNoHead`)

#### Scenario: What LoadsDocument reads
- **WHEN** `LoadsDocument()` reads a `204` with the build, one with the build and a redirect, a `204` without a build, a `200` with the build, a `204` with the build and a body, and a `200` with the build and `X-Templstack-View: 1`
- **THEN** it is true for the first only (`TestLoadsDocument`)

#### Scenario: A body leaked into the short answer
- **WHEN** a handler writes `<main>secret</main>` after a `204` that carries `X-Templstack-Page`, which the recorder keeps, and a test gets it
- **THEN** the answer's `Body` holds the page, `LoadsDocument()` is false for it, and true once the body is emptied (`TestLoadsDocumentNeedsEmptyBody`)

### Requirement: A test's call gives nil for an optional parameter
`Call`, `Refresh` and `Stream` SHALL take `nil` for a parameter that is an optional
value (a pointer), as its nil, and a pointer to a value for it as that value;
`nil` for any other parameter SHALL fail the test before the request, naming the
parameter's type.

#### Scenario: Nil and a pointer
- **WHEN** an argument is `nil` for a `*bool`, `nil` for a `bool`, and a pointer to `3` for a `*int`
- **THEN** the first is a nil `*bool`, the second is an error, and the third is the pointer's value `3` (`ui` `TestConvertArgOptionalNil`)

### Requirement: Prefetching a view navigation
`c.PrefetchView(from, path, uitest.Read(res, args...)...)` SHALL send the view
navigation of `path` from the page `from` on screen as `ViewNavigate` sends it,
plus the header `X-Templstack-Prefetch: 1`, as the runtime sends it ahead of
the click, and every other header SHALL be `ViewNavigate`'s. Its answer SHALL
be what `ViewNavigate`'s is: the frame document, `a.Viewed()` true, with
`a.Item(i)` for the reads. A prefetch SHALL consume nothing, no flash and no
one-time value. A page that would show a flash SHALL not be fetched ahead: the
answer SHALL be `204` with `Cache-Control: no-store`, no redirect, no body and
no build in `X-Templstack-Page`, which `a.NotFetchedAhead()` SHALL report;
`LoadsDocument()`, `Redirect()` and `Viewed()` SHALL be false for it. The
runtime drops it and the click's request, `ViewNavigate`, gets the page with
the flash, which the prefetch left. `a.NotFetchedAhead()` SHALL be true for a
`204` that carries no build, no redirect and no body only, false for the short
answer that carries the build, a redirect answer, a whole page and a `204`
with a body. A `from` that is nil, or a path that is no path, SHALL fail the
test, naming `uitest.PrefetchView`. The request SHALL be sent whether or not
the runtime would prefetch, as for `ViewNavigate`.

#### Scenario: The prefetch of a view navigation
- **WHEN** a test prefetches `/data` from the page `/data` with `Read(data.Posts, 1)`, and then sends the view navigation of the same
- **THEN** the prefetch is a `POST` of `/data` with the one header `X-Templstack-Prefetch: 1`, which the navigation lacks, every other header is equal, and the answer is `Viewed()` with the status, the `Clean()` page and the item 0 of the navigation's (`ui/uitest` `TestPrefetchView`)

#### Scenario: Nil and no path
- **WHEN** `PrefetchView` is called with a nil `from`, or with the path `data`
- **THEN** the test fails naming `uitest.PrefetchView` and `nil`, or `not a path` (`TestPrefetchView`)

#### Scenario: A page that would show a flash
- **WHEN** a client with a flash cookie `success:Saved` prefetches `/data` from `/data`, and then sends the view navigation
- **THEN** the prefetch's answer is `204` with `NotFetchedAhead()` true, `LoadsDocument()`, `Redirect()` and `Viewed()` false, no body, `Cache-Control: no-store` and no `X-Templstack-Page`, the flash cookie is still set, and the navigation's answer is `200` whole with `NotFetchedAhead()` and `Viewed()` false (`TestPrefetchViewNotFetchedAhead`)

#### Scenario: What NotFetchedAhead reads
- **WHEN** `NotFetchedAhead()` reads a `204` without headers, a `204` with the build, a `204` with a redirect, a `200` and a `204` with a body
- **THEN** it is true for the first only (`TestNotFetchedAhead`)

#### Scenario: The exported names
- **WHEN** the exported names of package `uitest` are listed
- **THEN** they hold `Client.PrefetchView func(from *Answer, path string, reads ...PageRead) *Answer` and `Answer.NotFetchedAhead func() bool` (`TestExportedNames`)

### Requirement: A test caps the time limits of its pages
`uitest.CapTimeLimits(t, d)` SHALL make every page the process serves, for the
rest of the test, tell its runtime to wait at most `d` for the requests whose
lapse the page sees as a `timeout`, and for a direct-upload hook, whose lapse
fails its file, a hook's declared `HookLimit` being capped as `min(declared,
cap)` and `ui.NoLimit` staying unlimited ("A test's cap shortens the limit
timers" of `browser-runtime`), so that a test of a browser reaches one without waiting
for the default 30 seconds or a declared limit. `d` SHALL be taken in whole
milliseconds, rounded down, and SHALL be from 1 ms to 2^31-1 ms: any other
value SHALL fail the test (`t.Fatalf`, naming `uitest.CapTimeLimits` and the
range) and change nothing. A second call in the same test SHALL replace the
first. The cleanup of the test SHALL restore the cap the call found, so that a
call in a subtest ends with the parent's cap again and the parent's end with
none. The cap SHALL be one value of the process, and nothing outside the
process SHALL be able to set it. The cap is part of the script element
("The script element carries a test's time cap" of `page-rendering`), which
the head digest covers: a navigation in place from a page served under one cap
to a page served under another, or from a page served before the cap was set,
SHALL load the document, and one under a steady cap SHALL stay in place.

#### Scenario: The cap is announced for the length of the test
- **WHEN** a test calls `CapTimeLimits(t, 300*time.Millisecond)` and then `CapTimeLimits(t, 1500*time.Microsecond)` in one subtest, and gets a page after each
- **THEN** the page carries `data-templstack-timecap="300"` after the first call and `"1"` after the second (the last call wins, in whole milliseconds rounded down), and after the subtest ends the page is, but for its token, what it was before the first call (`ui/uitest` `TestCapTimeLimitsAnnouncesTheCapOnPages`)

#### Scenario: The range
- **WHEN** `CapTimeLimits` is called with 0, a negative duration, 999 µs and 2^31 ms plus 1 ms, and with 1 ms and 2^31-1 ms
- **THEN** each of the first four fails the test with a message naming `uitest.CapTimeLimits`, `1ms` and `2147483647ms`, the last two do not fail it, and a failed call turned no cap on (`ui/uitest` `TestCapTimeLimitsRange`)

#### Scenario: A subtest's call restores its parent's cap
- **WHEN** a test calls `CapTimeLimits(t, 300ms)`, its subtest calls `CapTimeLimits(t, time.Second)`, and a page is got inside the subtest, after it and after the test
- **THEN** the pages carry `1000`, `300` and no option, in that order (`ui/uitest` `TestCapTimeLimitsNested`)

#### Scenario: A navigation between pages under different caps loads the document
- **WHEN** a client gets `/signin` before any cap, sets a cap of 300 ms and gets `/signin` again, and then navigates in place to `/welcome` from the page got under the cap, from the page got before it, and, after a cap of one second, from the page got under 300 ms
- **THEN** the first navigation answers 200 and stays in place, the other two load the document (`ui/uitest` `TestCapTimeLimitsAndNavigationInPlace`)

### Requirement: A test lists the declared time limits
`uitest.DeclaredTimeLimits()` SHALL return every procedure, form, resource and
shard of the test binary declared with `ui.TimeLimit`, and every form whose
direct uploads declare a `HookLimit` (`ui.DirectUpload`), as `{Kind, Name,
Limit}`, `Kind` being `procedure`, `form`, `resource`, `shard` or `upload`, the
last with the form's name and its hook limit, sorted by kind and then by name
(`form`, `procedure`, `resource`, `shard`, `upload`). `Limit` SHALL be
`ui.NoLimit` where the declared limit is `ui.NoLimit` and else that limit in whole
milliseconds, as it travels to the browser. A declaration without
`ui.TimeLimit`, which waits the browser's default, and a form without a
`HookLimit` SHALL not be listed, nor a stream, which takes no limit. The list SHALL hold the
declarations of the whole test binary, the package's own and its
dependencies'.

#### Scenario: Every kind, with and without a limit
- **WHEN** a procedure, a form, a resource and a shard are each declared with a limit, with `ui.NoLimit` and without one, one limit being `2*time.Minute+1500*time.Microsecond`
- **THEN** the list holds, for the names of the test, the form, procedure, resource and shard with their limits in that order, each pair of kind and name sorted, the `ui.NoLimit` ones as `ui.NoLimit`, the shard of `2*time.Minute+1500*time.Microsecond` as 2 minutes and 1 ms, and none of the declarations without a limit (`ui/uitest` `TestDeclaredTimeLimits`)

#### Scenario: A form's hook limit
- **WHEN** a form is declared with `ui.TimeLimit(time.Minute)` and a `HookLimit` of 3 minutes, another with `HookLimit: ui.NoLimit` and no `ui.TimeLimit`, and a third with no `HookLimit`
- **THEN** the list holds `{form, declaredLimits.upload, 1m}` among the forms, and `{upload, declaredLimits.upload, 3m}` and `{upload, declaredLimits.uploadFree, ui.NoLimit}` after the shards, and nothing for the second as a form nor for the third at all (`ui/uitest` `TestDeclaredTimeLimits`)

#### Scenario: The whole list is sorted
- **WHEN** the list is read in a binary that declares more than the test's own
- **THEN** it is sorted by kind, then by name (`ui/uitest` `TestDeclaredTimeLimitsAreSorted`)

### Requirement: A program caps the time limits of its pages
`uitest.CapTimeLimitsForProcess(d)` SHALL set the cap of
`uitest.CapTimeLimits` without a test, for the life of the process: for a
program built for a check of a browser, behind a build tag of its own, that
serves the application to a browser driven from outside. `d` SHALL be taken as
`CapTimeLimits` takes it, and 0 SHALL lift the cap; any other value SHALL
panic, naming the function and the range, and change nothing. A call of one of
the two functions SHALL be the only way a cap is set.

#### Scenario: A program sets and lifts the cap
- **WHEN** `CapTimeLimitsForProcess` is called with 250 ms, then with -1 ms, 1 µs and a millisecond above 2^31-1 ms, then with 0
- **THEN** a page carries `data-templstack-timecap="250"` after the first call and after each refused one, which panics, and after 0 the page is byte for byte what it was before (`ui/uitest` `TestCapTimeLimitsForProcess`; the name is in `TestExportedNames`)

### Requirement: A program links no package testing
None of the packages a program imports (`ui`, `ui/gen`, `rx`, `rx/ref`,
`rx/debug`, `on` and `format`) SHALL depend on Go's package `testing`, nor on a
package below it, so a program built from them links none of it; package
`uitest` SHALL import `testing`, and it is for tests alone. The framework SHALL
tell a test binary by the flags `go test` registers when the test binary's
main starts (the flag `test.v`), so the panics that a misuse of `ui.Invalidate`
and `ui.Emit` makes "in development mode and in a test binary" (capabilities
`live-shards` and `server-events`) SHALL stay as they are while tests run.

#### Scenario: The dependencies of a program
- **WHEN** the dependencies of the seven packages are listed with `go list -deps`
- **THEN** none is `testing` or a package below it, and the list holds at least 50 packages (`ui` `TestProductionLinksNoTesting`)

#### Scenario: A test binary is told
- **WHEN** a test of package `ui` asks whether the program is a test binary
- **THEN** the answer is yes (`ui` `TestProductionLinksNoTesting`, `TestLiveMisuseDevelopment`)

### Requirement: Following a redirect
`c.Follow(a)` SHALL send the one request a browser, or the runtime, sends next
for the redirecting answer `a`, with the client's `Header` and cookies, those
`a` set included, and return its answer, which may redirect again: a chain is
followed one call a hop, and there SHALL be no limit of hops. A document
redirect, a 301, 302 or 303 with `Location`, and a 307 or 308 of a request
that was a `GET`, SHALL be loaded as a document with `GET`, as `Get` sends it.
The runtime's redirect answer, a 204 whose destination `Answer.Redirect` reads
(from `Navigate`, `Submit` with `InPlace`, `Call`, `ViewNavigate` and the
like), SHALL be a navigation in place to that destination, as `Navigate` sends
it. A `Location` SHALL be read as a browser's URL parser reads a reference
against the request's `http` or `https` URL: the white space and control
characters around it and the tabs and line breaks inside it dropped, a
backslash before the query a slash, a run of slashes where the host starts
two, and the client's own scheme without `//` after it a relative reference.
It SHALL be resolved against the URL of the request that was answered; its
fragment SHALL be dropped and the path sent as written, an escaped slash as it
is. In the query of the hop a space, a control character, the quotes, `<`, `>`
and every byte outside ASCII SHALL be percent-encoded, a `%` and a `&` kept as
written. A destination of the same origin written absolutely, a default port
included, is its path and query. `c.FollowFrom(from, a)` SHALL send the
runtime's redirect as `NavigateFrom(from, ...)` sends it, with the head digest
of the page `from` on screen; `Follow` names no page, so it SHALL send none.
`Follow` and `FollowFrom` SHALL fail the test, naming the helper and the
reason, before any request is sent, for a nil answer, an answer that is no
redirect (a status outside 3xx and a 204 without a destination), a 3xx a
browser does not follow (not 301, 302, 303, 307 or 308), a 3xx without
`Location`, a 307 or 308 of a request that was not a `GET` (the browser
repeats it with its body, which the client does not keep: it is sent with
`Do`), an address of another origin (another host, port or scheme, or an
address that is not an `http` or `https` one), a `Location` that names an
empty host, which a browser does not load, an in-place destination the runtime
refuses (not a path that starts with one `/` or an absolute URL, in printable
ASCII without a backslash), and an address that does not parse. `FollowFrom`
SHALL fail the test also for a nil `from` and for a document redirect, which
loads a new document and leaves no page on screen. An item of a page data
answer is the answer of no request of its own, so a 307 or 308 it holds SHALL
fail `Follow` as one of a request that was not a `GET` does, the message
naming no method, and nothing SHALL be sent.

#### Scenario: A chain of document redirects
- **WHEN** `/one` answers 301 to `/two`, `/two` answers 302 to `/echo`, and a test calls `Follow` on the answer of `Get("/one")` and then on its answer
- **THEN** each call sends the request `Get` sends for that address and the last answer is the page of `/echo`, so `Follow` called twice walks the chain (`ui/uitest` `TestFollowDocument`)

#### Scenario: A 307 and a 308 of a GET
- **WHEN** a `GET` is answered 307 to `/echo?a=1` and another 308 to `/echo?a=2`
- **THEN** `Follow` sends a `GET` of each address (`TestFollowDocument`)

#### Scenario: A guard in a document and in place
- **WHEN** a client that is not signed in follows the answer of `Get("/members")`, and the answer of `Navigate("/members")`
- **THEN** each lands on the sign-in page with status 200 (`TestFollowGuard`)

#### Scenario: A form's success redirect
- **WHEN** a document submission answers 303 and a submission `InPlace` answers 204, both to `/welcome` with a flash cookie, and `Follow` is called on each
- **THEN** the hop carries the flash cookie the answer set, the page shows `Saved`, and the request is the one `Get("/welcome")` sends for the first and `Navigate("/welcome")` for the second (`TestFollowSubmission`, `TestSignUpLands`)

#### Scenario: A procedure's redirect
- **WHEN** `Follow` is called on the answer of a call that redirects to `/`
- **THEN** it sends the request `Navigate("/")` sends, and the answer is the page without a redirect (`TestFollowProcedure`)

#### Scenario: The cookies of the redirecting answer
- **WHEN** an answer of 303, and one of 204 with a destination, each set a cookie and are followed
- **THEN** the request of each hop carries that cookie (`TestFollowSendsTheCookiesOfTheRedirect`)

#### Scenario: The address of the hop
- **WHEN** `/dir/sub/page?page=1` answers 303 to `../x`, `other`, `?page=2`, `#top`, `/landing#top`, `https://localhost/echo?x=1&y=%26#f`, `https://localhost`, `https://localhost:443/echo`, `//localhost/echo/a`, `/echo/a b` and `/echo/a%2Fb?x=1&y=2`, and, as a 204, to `/echo/a%2Fb?x=1&y=2` and `https://localhost/echo?x=1&y=2`, and a client of `NewPlain` for `lan.example` follows a 303 to `http://lan.example/echo?x=1`
- **THEN** the request targets are `/dir/x`, `/dir/sub/other`, `/dir/sub/page?page=2`, `/dir/sub/page?page=1`, `/landing`, `/echo?x=1&y=%26`, `/`, `/echo`, `/echo/a`, `/echo/a%20b`, `/echo/a%2Fb?x=1&y=2`, then for the 204s `/echo/a%2Fb?x=1&y=2` and `/echo?x=1&y=2` with `X-Templstack-Navigate: 1`, and `/echo?x=1` for the plain client (`TestFollowAddress`)

#### Scenario: From the page on screen
- **WHEN** a test follows with `FollowFrom` the answer of `Navigate("/members")` and the answer of a `ViewNavigate` that redirects to `/signin`, from the page `/signin` got with `Get`, and follows the first with `Follow` too
- **THEN** each `FollowFrom` request is the one `NavigateFrom(from, "/signin")` sends, with the one `X-Templstack-Head` of that page, and the request of `Follow` carries none (`TestFollowFrom`)

#### Scenario: What is no redirect
- **WHEN** `Follow` is called with nil, with a 200, with a 204 without a destination, with a 304 and a 300 that have `Location`, and with a 301 without `Location`
- **THEN** the test fails naming `uitest.Follow` and, in turn, `nil`, `no redirect` and the status, `no redirect a browser follows`, and `no Location` (`TestFollowRefusals`)

#### Scenario: A 307 or 308 of a POST
- **WHEN** `Follow` is called on a 307 and on a 308 of a `POST`
- **THEN** the test fails naming `uitest.Follow`, the status, `POST` and `Do`, and no request is sent (`TestFollowRefusals`)

#### Scenario: Another origin and an address no browser sends
- **WHEN** `Follow` is called on a 303 to `https://evil.example/x`, to `https://localhost:8443/x`, to `http://localhost/x`, to `mailto:a@b.example`, on a 204 to `https://evil.example/x`, on a 204 to `../x` and to `//localhost/x`, and on a 303 to `/echo/%zz`
- **THEN** the test fails for each naming `uitest.Follow` and the address, with `another origin` for the first five, `runtime refuses` for the next two and `no address` for the last, and no request to a destination is sent (`TestFollowRefusals`)

#### Scenario: FollowFrom refuses
- **WHEN** `FollowFrom` is called with a nil answer, with a nil `from`, with a 303 answer of `Get`, and with a 204 to another host
- **THEN** the test fails naming `uitest.FollowFrom` and, in turn, `answer is nil`, `page on screen is nil`, `new document` with `Follow`, and `another origin` (`TestFollowRefusals`)

#### Scenario: The exported names
- **WHEN** the exported names of package `uitest` are listed
- **THEN** they hold `Client.Follow func(a *Answer) *Answer` and `Client.FollowFrom func(from, a *Answer) *Answer` (`TestExportedNames`)

#### Scenario: A derived answer
- **WHEN** the item of a page data answer, its status set to 307, is followed, without a `Location` and with `Location: /echo`
- **THEN** the test fails with `uitest.Follow: the 307 answer has no Location`, and with `uitest.Follow: the 307 answer is of no request of its own (an item, a render): follow the answer it comes from`, and no request is sent (`ui/uitest` `TestFollowDerivedAnswer`)

#### Scenario: A Location another host to a browser
- **WHEN** `Follow` is called on a 303 to `/\evil.example/x`, `\\evil.example/x`, `\/evil.example/x`, `///evil.example/x`, `/<tab>/evil.example/x`, `" //evil.example/x"` or `https:\\evil.example/x`, and on one to `/echo\a`
- **THEN** the first seven fail with `another origin` and send no hop, and the last goes to `/echo/a` (`ui/uitest` `TestFollowReadsLocationAsABrowser`)

#### Scenario: A Location without a host
- **WHEN** `Follow` is called on a 303 to `///`, `/\`, `//?x=1` or `//@/x`
- **THEN** the test fails saying it names no host, and no hop is sent (`ui/uitest` `TestFollowReadsLocationAsABrowser`)

#### Scenario: The query of the hop
- **WHEN** `Follow` is called on a 303 to `/echo?q=a b`, `/echo?q=a%20b` or `/echo?q="é"<'>&r`
- **THEN** the hops go to `/echo?q=a%20b`, `/echo?q=a%20b` and `/echo?q=%22%C3%A9%22%3C%27%3E&r` (`ui/uitest` `TestFollowEncodesTheQueryAsABrowser`)

#### Scenario: The client's own scheme without slashes
- **WHEN** a client of `https` follows a 303 of `/dir/go` to `https:/echo/x`, `https:echo/x`, `HTTPS:/echo/x?a=1`, `https:\echo\x` or `http:/echo/x`
- **THEN** the hops go to `/echo/x`, `/dir/echo/x`, `/echo/x?a=1` and `/echo/x`, and the last fails with `another origin` (`ui/uitest` `TestFollowOwnSchemeWithoutSlashesIsRelative`)

#### Scenario: A destination the runtime refuses
- **WHEN** `Follow` is called on a 204 whose destination is `/\evil.example/x`, `/echo/a b` or `/echo/é`
- **THEN** the test fails with `runtime refuses` and no hop is sent (`ui/uitest` `TestFollowRefusesWhatTheRuntimeRefuses`)

### Requirement: Comparing two answers
`Answer.Stable()` SHALL return the whole answer as one text, for `==` or a map
key: the status, one line `Name: value` per header value (the headers sorted
by name, each name's values in the order sent; `\`, CR and LF written `\\`,
`\r` and `\n` in names and values, a `:` in a name written `\x3a`), a blank
line, and the body. The text SHALL be one-to-one: every `⟦` of the answer is
written doubled, and a placeholder is `⟦KIND⟧`, numbered from 1 by first
appearance (`⟦TOKEN1⟧`, `⟦TOKEN2⟧`) when the answer holds several of a kind,
so two answers give the same text only when they are equal apart from
replaced values.

Replaced SHALL be only the values the framework makes anew for every answer,
read from where the framework wrote them and only when they have its exact
shape: the render's token (`⟦TOKEN⟧`, 26 characters of base32) wherever it
stands in the header values and the body, and the token of each shard render
a call's answer carries; the token of the session cookie (`⟦SESSION⟧`, 43
characters of base64url, the cookie's name with or without `__Host-`); the
expiry and tag of the flash cookie (`⟦FLASHSEAL⟧`, digits, `|` and a tag of 43
characters of base64url), its kind and text staying; the sealed `token` and
`stored` members (`⟦UPLOAD⟧`) and the `expires` number (`⟦EXPIRES⟧`) of a
direct upload's hook answer (a 200 to a request whose query names `_upload`;
`expires` only beside such a sealed member and of at most 12 digits, so an
application's own JSON keeps its `expires`); and the nonce of the runtime's script element
(`⟦NONCE⟧`), also in header values, when it has 16 or more characters of
base64, base64url or hexadecimal. Anything else SHALL stay as sent, so a
difference there shows: also a value at one of those places that has not the
shape (an application's own `session` or `flash` cookie, a short nonce, a
token header an application set), and a token-shaped string in visitor data
that is not this answer's.

A body sent with `Content-Encoding: gzip` SHALL be compared decoded, the
header kept and a `Content-Length` written as the decoded length; a gzip body
that does not decode SHALL fail the test. Another encoding SHALL stay bytes.
An answer derived from another by `Item` or `Carried` SHALL have that
answer's headers without `Content-Length`, and its item's JSON as body;
`Rendered` SHALL have the headers of its shard's own answer.
A nonce SHALL be read from the runtime's script element and from every closed
`'nonce-VALUE'` source, the keyword in any case, of the answer's
`Content-Security-Policy` and `Content-Security-Policy-Report-Only` headers,
whether the answer holds a page or not, and each SHALL be replaced wherever its
exact value stands in a header value or the body. The policies SHALL be read as
a browser reads them: a comma ends a policy, a semicolon a directive, ASCII
whitespace separates a directive's name and its sources, and a directive's name
is no source. A nonce under 16 characters or outside the alphabet, an unclosed
source and a nonce-shaped word that is no such source SHALL stay as sent, and
the other sources of the policy SHALL still count.
The value of a replaced nonce SHALL NOT show: a nonce of 16 or more characters
that is constant per route reads as a random one does. A shard's render
(`Rendered`) carries no policy header, so a nonce written inside it stays as
sent.

An answer built from `Status`, `Header` and `Body` alone is a whole answer:
`Stable` SHALL give the text of a client's answer of the same three: it is read
as a client's, a gzip body decoded and its `Content-Length` the decoded
length. It names no request, so a direct
upload hook's token and `expires` SHALL stay as sent. It has no test to fail,
so its gzip body that does not decode SHALL panic with the same message. The
other methods of `Answer` need an answer that came from a `Client`.

#### Scenario: Two answers of one handler
- **WHEN** a client asks twice the same page, error page, plain error, navigation, resource, stream, shard refresh, 204 redirect, view navigation, page data request, call that starts a session, form that sets a flash, and a page and an error page of a handler that gives each request a nonce
- **THEN** the two texts of each pair are equal, the recorder adds no `Date`, and a render's token is no longer in the text (`ui/uitest` `TestStableAlike`)

#### Scenario: The placeholders
- **WHEN** a call signs a visitor in, a form sets a flash, and a handler with a nonce renders the page
- **THEN** the texts hold the line `Set-Cookie: __Host-session=⟦SESSION⟧; Path=/`, the line `Set-Cookie: __Host-flash=success%3ASaved|⟦FLASHSEAL⟧; Path=/`, the line `Content-Security-Policy: script-src 'nonce-⟦NONCE⟧'` and the script element ` nonce="⟦NONCE⟧" data-templstack-token="⟦TOKEN⟧"` (`ui/uitest` `TestStableAlike`)

#### Scenario: A refused name and an unknown one
- **WHEN** a page its guard refuses and a path under it that names no page are asked, with the client's `Get` and with a plain request without `Accept`
- **THEN** each pair is 404 with the same text (`ui/uitest` `TestStableRefusedAsUnknown`, `TestRefusedAnswersAsUnknown`)

#### Scenario: A difference that shows
- **WHEN** two answers differ in a byte of a marker comment, a byte of a `data-ts-` value beside the token, a marker of another token, a byte of a header, a header more, the order of a header's values, the status, the length of the body, or an application's cookie
- **THEN** the texts differ (`ui/uitest` `TestStableSeesDifferences`)

#### Scenario: The flash cookie
- **WHEN** two answers differ in the expiry of the flash cookie, and two others in its text
- **THEN** the first two give the same text and the others differ (`ui/uitest` `TestStableFlash`)

#### Scenario: A token-shaped string in visitor data
- **WHEN** a call's answer holds a token-shaped argument of the visitor, and a page holds one in a marker comment and in text beside its own token
- **THEN** the visitor's string stays in the call's text, which holds no `TOKEN`, and twice in the page's text, where the page's own token reads `⟦TOKEN⟧` (`ui/uitest` `TestStableVisitorToken`)

#### Scenario: Several renders in one answer
- **WHEN** a call's answer carries one shard render, and another answer carries two renders of tokens `A` and `B`, in that order
- **THEN** the first reads `"token":"⟦TOKEN⟧"` and the second `⟦TOKEN1⟧` for `A` and `⟦TOKEN2⟧` for `B` (`ui/uitest` `TestStableSeveralTokens`)

#### Scenario: A value without the framework's shape
- **WHEN** two answers differ in a `session=1` cookie, a `flash=a|11|22` cookie, an `X-Templstack-Token: 7` header with no render token, or a nonce of two characters
- **THEN** the texts differ; a token-shaped value in the `X-Templstack-Token` header and the body, and a nonce of 17 characters, read as placeholders and give the same text (`ui/uitest` `TestStableApplicationValues`)

#### Scenario: One-to-one
- **WHEN** two answers differ in a line break in a header value against a header more, a colon in a header name against a colon in a value, a backslash against a line break, a replaced token against the word `TOKEN` in the body, or a replaced token against `⟦TOKEN⟧` written in the body
- **THEN** the texts differ (`ui/uitest` `TestStableOneToOne`)

#### Scenario: A direct upload's hook answers
- **WHEN** a direct upload's `begin` and `complete` hook answers are asked twice, a second apart
- **THEN** the bodies differ and the texts are equal, with `"token":"⟦UPLOAD⟧"`, `"stored":"⟦UPLOAD⟧"` and `"expires":⟦EXPIRES⟧`; a member renamed from `expires` to `expired` shows (`ui/uitest` `TestStableUploadHooks`)

#### Scenario: An application's JSON keeps its expires
- **WHEN** two answers of an application's own JSON differ in their `expires` member, at an address whose query names `_upload`, at a path that merely contains `&_upload=1`, and at a plain path; and a hook's answer has an `expires` of 13 digits
- **THEN** the texts differ in each case, while a hook's answer with a sealed `stored` member has its `expires` replaced (`ui/uitest` `TestStableUploadHooksOnly`)

#### Scenario: A gzip body
- **WHEN** a handler compresses its answers and sets `Content-Encoding: gzip` and the compressed `Content-Length`
- **THEN** two answers give the same text, which is the uncompressed answer's text with the two header lines added, `Content-Length` the decoded length; another page differs; a body that is not gzip fails the test naming `uitest.Stable` and `does not decode`; a body sent with `Content-Encoding: br` stays bytes (`ui/uitest` `TestStableGzip`)

#### Scenario: Derived answers
- **WHEN** `Item` and `Carried` of two like answers, and `Rendered` of a call's answer, are read
- **THEN** the two items give the same text, as the two carried items do; the text of an item starts with `200` and the headers of its answer and does not end in a blank line; the render's text holds `X-Templstack-Token: ⟦TOKEN⟧` and its content (`ui/uitest` `TestStableDerived`)

#### Scenario: An item leaves out the length
- **WHEN** a handler sets `Content-Length`, and a page data request of one read and one of two reads are asked
- **THEN** the first item's text has no `Content-Length` and equals the second request's first item (`ui/uitest` `TestStableDerivedLength`)

#### Scenario: The method is in the API
- **WHEN** the exported API of `ui/uitest` is listed
- **THEN** it holds `Answer.Stable func() string` (`ui/uitest` `TestExportedNames`)

#### Scenario: The policy's nonce without a page
- **WHEN** an application that names a fresh nonce in the `Content-Security-Policy` of every answer is asked twice for a plain 404, its `HEAD`, a form's redirect and a resource's JSON
- **THEN** no body holds a script, the two texts of each pair are equal, and each holds the line `Content-Security-Policy: script-src 'nonce-⟦NONCE⟧'` (`ui/uitest` `TestStableNonceWithoutPage`)

#### Scenario: One nonce in the policy and the script element
- **WHEN** a page whose script element carries the nonce its policy header names is read
- **THEN** both read `⟦NONCE⟧`, unnumbered (`ui/uitest` `TestStableNonceOfPage`)

#### Scenario: The sources a browser reads
- **WHEN** an answer's policy names a nonce in `Content-Security-Policy-Report-Only`, two nonces in two directives, one nonce twice, `'NONCE-…'` in upper case, between tabs, in the second policy of a comma list, or beside `'nonce-abc'`, and one nonce is in two `Content-Security-Policy` lines and the report-only header
- **THEN** each such source reads `⟦NONCE⟧`, two nonces `⟦NONCE1⟧` and `⟦NONCE2⟧`, `'nonce-abc'` stays, the value is replaced in the body too, and two answers that differ only in that last nonce give the same text (`ui/uitest` `TestStableNoncePolicies`)

#### Scenario: What is no nonce source
- **WHEN** two answers differ in a nonce of 3 or 15 characters or with a `.`, in one of another header, in an unclosed source (also one a `;` ends), in a word without the opening quote or inside another source, in a hash, in a directive's name, in one after a non-ASCII space, in another directive beside the nonce, in the policy's nonce against the body's, or in which of two nonces the body holds
- **THEN** the texts differ, and a nonce source in another header stays as sent beside a policy whose nonce is replaced (`ui/uitest` `TestStableNonceSeen`)

#### Scenario: A constant nonce
- **WHEN** two answers differ only in a nonce each keeps constant, of 16 or more characters, and two others only in a short one
- **THEN** the first two give the same text and the others differ (`ui/uitest` `TestStableConstantNonceReadsAsARandomOne`)

#### Scenario: A refused name and an unknown one under a nonce policy
- **WHEN** an application names a fresh nonce in the policy of every answer, and a page its guard refuses and a path that names no page are asked, for the error page and for the plain answer
- **THEN** each pair gives the same text, the policy reading `'nonce-⟦NONCE⟧'` (`ui/uitest` `TestStableRefusedAsUnknownUnderANoncePolicy`)

#### Scenario: An answer built by hand
- **WHEN** an answer is built from the `Status`, `Header` and `Body` of a client's page and error page (with a nonce, with a `Content-Length`, and gzipped), from an `httptest.ResponseRecorder`, from a status 204 alone, from a status and a body with `⟦`, and two differ only in `Content-Length`
- **THEN** each of the client's gives the client's text, with its `Content-Length`; the recorder's starts with `404` and ends with its body; the last three read `204` with a blank line, the body with `⟦⟦`, and two different texts (`ui/uitest` `TestStableByHand`, `TestStableByHandNoHeader`)

#### Scenario: A gzip body that does not decode, without a test
- **WHEN** `Stable` is called on a hand-built answer of `Content-Encoding: gzip` whose body is not gzip, or is cut short
- **THEN** it panics with a message that starts `uitest.Stable: the body is sent with Content-Encoding gzip and does not decode: ` (`ui/uitest` `TestStableByHandBadGzip`)

#### Scenario: A hand-built upload hook answer
- **WHEN** a hand-built answer of status 200 holds a sealed `stored` member and `expires`
- **THEN** its text holds both as sent (`ui/uitest` `TestStableByHandUploadHook`)

### Requirement: What a page announces is read from the runtime's script elements
`NavigateFrom`, `FollowFrom`, `ViewNavigate` and `PrefetchView` SHALL read
what the page on screen announces to the runtime only from the runtime's
script elements of the document, never from such a tag shown as text, in a
comment or in a template's content. The runtime's script elements of a page
SHALL be all script elements in the document, however written, whose `src`,
without query and fragment, is the URL of a runtime that a `type="module"`
element of the page loads; of several such URLs, the first whose elements
agree on a token SHALL count, else the first.

A page whose runtime script elements announce different tokens, or of which
one announces none or an empty one, SHALL have no token, as the runtime then
binds nothing: `Shard` SHALL find no placement on it.

#### Scenario: A sample of the runtime's tag
- **WHEN** a page on screen holds a copy of its script tag with another head digest inside `<xmp>`, `<textarea>`, `<noscript>`, a comment or a `<template>`, and a test navigates from it
- **THEN** the request carries the head digest of the page's own element (`ui/uitest` `TestShownOfSkipsWhatABrowserReadsAsText`; `internal/render` `TestRuntimeScripts`)

#### Scenario: Script elements that disagree
- **WHEN** a page holds a second script element of the same runtime URL, however written, with another token or none
- **THEN** `Shard` fails with `the answer holds 0`, saying that the elements announce different tokens or one of them none (`ui/uitest` `TestConflictingTokensBindNothing`; `internal/render` `TestPageTokenOfDisagreeingScripts`)

#### Scenario: Elements of another URL
- **WHEN** a page's runtime stands beside the plain runtime without a token or with another, or beside scripts of another host or file
- **THEN** the token is that of the runtime the page runs (`internal/render` `TestPageTokenOfDisagreeingScripts`, `TestRuntimeScripts`)

#### Scenario: A head digest planted
- **WHEN** a page on screen holds, besides its own, the plain runtime's element with a head digest, or a second element of its runtime's URL with one
- **THEN** the navigation sends its own digest in the first case and no `X-Templstack-Head` in the second (`ui/uitest` `TestShownOfReadsTheRuntimesOwnURL`)
