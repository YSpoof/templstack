# single-flight Specification

## Purpose

A procedure or form declared with `ui.Refreshes` carries the requests of its
shards' instances on the page, and its answer their new content: a mutation
that refreshes shards costs one round trip.

## Requirements

### Requirement: Declaring the shards a mutation refreshes
`ui.Refreshes(shards...)` SHALL be accepted as an option by `NewProc0` to
`NewProc3`, beside a call policy, and by `NewForm`. It SHALL panic at
declaration, naming the procedure or form, when it names no shard, is given
twice to one declaration, or names a shard twice.

#### Scenario: Declaration with a policy
- **WHEN** `ui.NewProc1("todos.add", fn, ui.Drop, ui.Refreshes(todoList))` is declared
- **THEN** the procedure has the policy drop and declares `todos.list`

#### Scenario: Refreshes without a shard
- **WHEN** `ui.NewProc0("x.a", fn, ui.Refreshes())` is declared
- **THEN** the declaration panics naming `x.a`

#### Scenario: A shard named twice
- **WHEN** `ui.Refreshes(list, list)` is given to procedure `todos.add`
- **THEN** the declaration panics naming `todos.add` and the shard

#### Scenario: Refreshes given twice
- **WHEN** a form is declared with two `ui.Refreshes` options
- **THEN** the declaration panics naming the form

### Requirement: Shards assigned in init
A shard value not created yet SHALL make the declaration panic, naming the
procedure or form and telling to pass a shard assigned in `init` by
address. A shard passed by address SHALL be read when the declaration is
first used, so one assigned in `init` works; one still not created then
SHALL panic there.

#### Scenario: Shard not created yet
- **WHEN** a zero `ui.Shard0` value is given to `ui.Refreshes`
- **THEN** the declaration panics naming the procedure and `&`

#### Scenario: Shard assigned in init
- **WHEN** `ui.Refreshes(&list)` is declared with `list` assigned in an `init` function
- **THEN** the program starts and the procedure declares `list`'s name

### Requirement: The declaration reaches the browser
A procedure that declares shards SHALL travel in a payload as `[NAME,
POLICY, SHARDS]`, POLICY written out (`overlap` for the default) and SHARDS
the declared names in order. A form that declares shards SHALL have the
marker `[NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS]`, KEY `""` for the
form itself and FIELDS and SENSITIVE `[]` when it has none. Every other
entry and marker SHALL stay as before.

#### Scenario: Procedure entry
- **WHEN** a handler captures procedure `todos.add` declared with `ui.Refreshes(todoList, summary)`
- **THEN** its payload entry is `["todos.add","overlap",["todos.list","todos.summary"]]`

#### Scenario: Form marker
- **WHEN** a page renders the form `items.add` declared with `ui.Refreshes(itemList)`
- **THEN** its marker is `["items.add",0,"",[],[],["items.list"]]`

#### Scenario: Malformed entries in the browser
- **WHEN** the runtime reads a procedure entry whose third element is an empty array, repeats a name, or holds a name of another form
- **THEN** it refuses the entry as for any malformed procedure entry

### Requirement: The runtime sends the declared instances with a mutation
When a procedure that declares shards is sent, or a form that declares
shards is submitted in place, the runtime SHALL send in the same request
the request each live instance of a declared shard would send for itself,
in document order, at most 16, within the body's limits. An instance sent so
SHALL be pending from the send. Without an instance the body SHALL stay as
before.

#### Scenario: Call with two instances
- **WHEN** a handler calls `todos.add("milk")` on a page with two instances of `todos.list`
- **THEN** one request goes out, carrying both instances' requests, and both instances are pending

#### Scenario: No instance on the page
- **WHEN** the same call is made on a page without `todos.list`
- **THEN** its body is `[["t","milk"]]`

#### Scenario: Over the room
- **WHEN** the instances' requests would take the call body over 1 MiB, or there are more than 16
- **THEN** the call carries those that fit and the others are asked for after the answer

### Requirement: Mutations that send no instance
A call of a leave handler, a call its policy drops and a lazy instance not
loaded yet SHALL send no instance; a queued call SHALL send them when it is
sent, not while it waits. A submission whose body with the instances is over
the form's limits SHALL be sent without them.

#### Scenario: Lazy instance
- **WHEN** a lazy instance of a declared shard has not loaded yet
- **THEN** the call does not carry it

#### Scenario: Form over its limit
- **WHEN** a submission's body with `_shards` is over the form's limits and without it is not
- **THEN** the runtime sends it without `_shards`

### Requirement: Request forms that carry instances
A call with instances SHALL have the body `{"args": ARGS, "shards":
[{"name": NAME, "digest": DIGEST, "request": REQUEST}, ...]}`, REQUEST the
instance's shard request body and `digest` present only when the instance
would send one. A submission in place SHALL carry the same array as the
value of one more pair `_shards`, URL-encoded and multipart alike.

#### Scenario: Call body
- **WHEN** a call of `todos.add("milk")` carries instance 1 of `todos.list`
- **THEN** its body is `{"args":[["t","milk"]],"shards":[{"name":"todos.list","request":{"instance":"1","args":[],"signals":{}}}]}`

#### Scenario: Multipart submission
- **WHEN** a multipart form that declares a shard is submitted in place
- **THEN** the body holds one text part `_shards`

### Requirement: Requests that carry instances are checked
Before the function runs, the server SHALL answer 400 to a call whose body
is an object when the procedure declares no shard, an object with another
member or without `args` or `shards`, `shards` empty or over 16 entries, an
entry naming an undeclared shard, the same instance twice, a digest not of
22 base64url characters, or a request its shard refuses.

#### Scenario: Undeclared shard
- **WHEN** a call of `todos.add` carries an entry named `admin.stats`, which it does not declare
- **THEN** the answer is 400 and the procedure's function does not run

#### Scenario: Seventeen entries
- **WHEN** a call carries 17 entries
- **THEN** the answer is 400 and the function does not run

#### Scenario: Object body without a declaration
- **WHEN** a procedure without `ui.Refreshes` gets `{"args":[],"shards":[]}`
- **THEN** the answer is 400

### Requirement: Submissions that carry instances are checked
A submission in place whose `_shards` breaks the rules of a call's
`shards`, or of a form that declares no shard, SHALL be answered 400 before
the function runs; `_shards` given twice SHALL be a 400. A document
submission's `_shards` SHALL be ignored.

#### Scenario: Form without a declaration
- **WHEN** a submission in place of a form without `ui.Refreshes` carries `_shards`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Document submission
- **WHEN** a form submitted without JavaScript carries `_shards`
- **THEN** the pair is ignored and the submission is served as before

### Requirement: The answer carries the instances the function refreshed
After a successful call, or a stay of a submission in place, the server
SHALL render each sent instance of a shard the function named with
`cx.Refresh`, in request order, as a shard request with the same body
renders it. With at least one entry a call SHALL answer `{"result": RESULT,
"shards": ENTRIES}` and a stay 200 with its stay header and `{"shards":
ENTRIES}`, both `application/json`; without any, as before.

#### Scenario: Refreshed and rendered
- **WHEN** `todos.add` calls `cx.Refresh(todoList)` and the call carried instance 1 of `todos.list`
- **THEN** the answer is `{"result":["t",""],"shards":[{"name":"todos.list","instance":"1","html":...,"digest":...}]}`

#### Scenario: Declared but not refreshed
- **WHEN** `todos.add` returns a validation message without calling `cx.Refresh`
- **THEN** no shard renders and the answer body is `["t","Write a title first."]`

#### Scenario: Form stay
- **WHEN** a form that declares `items.list` calls `cx.Refresh(itemList)` and `cx.Stay()` for a submission in place that carried an instance
- **THEN** the answer is 200 with `X-Templstack-Stay: 1` and `{"shards":[...]}`

### Requirement: Entries of an answer
An entry SHALL be `{"name", "instance", "html", "token", "digest",
"poll"}`: `html` the content, `token` its markers' token (left out when
empty), `digest` its digest, `poll` the interval its render asked for in
whole milliseconds (left out unless asked). An instance whose sent digest
equals its content's SHALL have an entry without `html` and `token`.
`X-Templstack-Refresh` SHALL still name every refreshed shard served.

#### Scenario: Unchanged content
- **WHEN** the instance sent the digest of the content the render gives
- **THEN** its entry has the digest and no `html`

#### Scenario: Poll asked
- **WHEN** the shard's render calls `ui.PollIn` with 5 seconds
- **THEN** its entry has `"poll":5000`

### Requirement: Answers that render nothing
A call or submission that redirects, fails, panics or calls
`cx.RefreshPage`, and a submission answered 422, SHALL render no shard and
answer as before.

#### Scenario: Redirect, failure and page refresh
- **WHEN** the function redirects, fails, panics or calls `cx.RefreshPage`
- **THEN** no shard renders and the answer is as before

#### Scenario: Form field errors
- **WHEN** the form's function returns a field error
- **THEN** the answer is the 422 without a render

### Requirement: Inline renders run behind the shard's own checks
The server SHALL render an instance inline only when the handler serves
the shard and its whole middleware chain ran for the mutation's request, as
the start of the mutation's chain; otherwise it SHALL leave it out, keep its
name in `X-Templstack-Refresh`, and log once per procedure or form and shard
that its render comes in a second request. No middleware SHALL run for an
inline render.

#### Scenario: Shard behind other middleware
- **WHEN** the shard is behind middleware the procedure's request did not run
- **THEN** no entry is rendered, the answer names the shard in `X-Templstack-Refresh`, and a warning is logged once

#### Scenario: Shard of another tree
- **WHEN** the declared shard belongs to another route tree
- **THEN** it is not rendered

### Requirement: Inline render failures
A render that panics, fails, calls `ui.Fail`, redirects, cannot decode a
sent value or nests too deep SHALL leave that instance out, the result and
status unchanged. A flash set inside an inline render SHALL panic there;
the function's flash SHALL go out as before. Renders SHALL stop when the
request's context ends.

#### Scenario: A failing render
- **WHEN** one of two refreshed instances panics in its render
- **THEN** the answer carries the other one and the result, and the failure is logged

#### Scenario: Flash in a render
- **WHEN** a shard rendered inline calls `ui.Flash`
- **THEN** its entry is left out and the function's flash goes out

### Requirement: The runtime shows the instances an answer carries
The runtime SHALL show each entry in its instance exactly as that instance
shows its own shard answer: the same events, holds, transitions, state,
digest and poll. A malformed envelope SHALL fail the call or submission with
`malformed response`.

#### Scenario: One round trip
- **WHEN** a handler awaits a call that refreshes the list, and the answer carries both instances
- **THEN** no shard request is sent and both instances show their entry

#### Scenario: Optimistic layer
- **WHEN** a handler with an optimistic layer awaits the call
- **THEN** the layer ends when the inline content is shown

### Requirement: Instances without an entry
A refreshed shard's live instance that has no entry, was not sent with the
mutation, or started a newer request before the answer was read SHALL be
asked for with its own request after the answer. An instance sent that
gets no entry SHALL keep its content and `Failed()`; when its ride took
over a queued request, a debounced change or a request under way, it SHALL
then send its own request for the current values, else none.

#### Scenario: Entry missing
- **WHEN** the answer names `todos.list` in `X-Templstack-Refresh` without an entry for instance 2
- **THEN** instance 2 sends one shard request after the answer

#### Scenario: Failed call
- **WHEN** the call fails with status 500 and no instance had pending work
- **THEN** no instance sent changes or sends a request

#### Scenario: Pending work after a release
- **WHEN** a handler writes the list's argument and calls a procedure that declares the list but does not refresh it
- **THEN** the list sends one request for the new value after the answer

### Requirement: Test helpers send instances
`Client.Showing(placements...)` SHALL return a client that sends, with its
next calls and submissions in place, each placement's request as the
runtime sends an instance. A placement of a shard the procedure or form does
not declare, more than 16, or a document submission SHALL fail the test.

#### Scenario: Undeclared placement
- **WHEN** the placement's shard is not declared by the procedure
- **THEN** the test fails naming the shard

### Requirement: Test helpers read inline instances
`Answer.Rendered(p)` SHALL return the inline render the answer carries for
placement `p` as an answer: status 200, the shard answer's headers, the
content as body; nil when there is none. `Value`, `Refreshes`, `Stayed` and
`Emitted` SHALL read envelope answers.

#### Scenario: Call through Showing
- **WHEN** a test calls `c.Showing(list).Call(addTask, "milk")`
- **THEN** `Rendered(list).Clean()` holds the new row and `Value[string]` reads the result

### Requirement: A handler runs before the riders land
The runtime SHALL apply the entries of a call's answer in a task of its
own, after the code that awaits the call has run up to its next wait of
something not yet settled, also in a handler inside the shard it
refreshes. Statements after a later wait SHALL run when that wait ends,
also when the shard has rendered again meanwhile. A request a newer change
started after the answer was read SHALL replace the instance's entry
without another request.

#### Scenario: Handler inside the refreshed shard
- **WHEN** a handler inside the list runs `msg.Set(toggle.Call(id)); done.Set(true)` and the answer carries the list
- **THEN** `msg` and `done` are set before the list's new content lands

#### Scenario: A second call
- **WHEN** the same handler then calls another procedure and sets a signal after it
- **THEN** the second call is sent and the statement after it runs when its answer arrives, against the list's new content

### Requirement: Answers that carry shard content are not sniffed
A call's or a stay's answer that carries the render of shards SHALL be sent
with `X-Content-Type-Options: nosniff`.

#### Scenario: Call envelope
- **WHEN** a call's answer carries the render of a shard
- **THEN** it has `X-Content-Type-Options: nosniff`
