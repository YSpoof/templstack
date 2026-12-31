# single-flight Specification

## Purpose

A procedure or form declared with `ui.Refreshes` carries the requests of its
shards' instances on the page, and its answer their new content: a mutation
that refreshes shards costs one round trip.

## Requirements

### Requirement: Declaring the shards a mutation refreshes
`ui.Refreshes(items...)` SHALL be accepted as an option by `NewProc0` to
`NewProc3`, beside a call policy, and by `NewForm`; each item is a shard or
a resource (`ui.Refreshable`, what `cx.Refresh` takes). It SHALL panic at
declaration, naming the procedure or form, when it names nothing, is given
twice to one declaration, or names a shard or a resource twice.

#### Scenario: Declaration with a policy
- **WHEN** `ui.NewProc1("todos.add", fn, ui.Drop, ui.Refreshes(todoList))` is declared
- **THEN** the procedure has the policy drop and declares `todos.list`

#### Scenario: A shard and a resource
- **WHEN** `ui.Refreshes(posts, list)` is declared for a procedure, `posts` a resource and `list` a shard
- **THEN** the procedure declares the shard `list` and the resource `posts`

#### Scenario: Refreshes without a shard
- **WHEN** `ui.NewProc0("x.a", fn, ui.Refreshes())` is declared
- **THEN** the declaration panics naming `x.a` and saying it names no shard or resource

#### Scenario: A shard named twice
- **WHEN** `ui.Refreshes(list, list)` is given to procedure `todos.add`
- **THEN** the declaration panics naming `todos.add` and the shard

#### Scenario: A resource named twice
- **WHEN** `ui.Refreshes(posts, list, posts)` is given to form `items.add`
- **THEN** the declaration panics naming `items.add` and the resource

#### Scenario: Refreshes given twice
- **WHEN** a form is declared with two `ui.Refreshes` options
- **THEN** the declaration panics naming the form

#### Scenario: A resource not created yet
- **WHEN** a zero `ui.Resource0` value is given to `ui.Refreshes`
- **THEN** the declaration panics naming the procedure and saying the resource is not created yet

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
the declared names in order; one that declares resources SHALL travel as
`[NAME, POLICY, SHARDS, RESOURCES]`, SHARDS `[]` when it declares none. A
form that declares shards SHALL have the marker `[NAME, LIMIT, KEY, FIELDS,
SENSITIVE, SHARDS]`, KEY `""` for the form itself and FIELDS and SENSITIVE
`[]` when it has none; one that declares resources SHALL have `RESOURCES`
after SHARDS, SHARDS `[]` when it declares none. Every other entry and
marker SHALL stay as before.

#### Scenario: Procedure entry
- **WHEN** a handler captures procedure `todos.add` declared with `ui.Refreshes(todoList, summary)`
- **THEN** its payload entry is `["todos.add","overlap",["todos.list","todos.summary"]]`

#### Scenario: Procedure entry with a resource
- **WHEN** a handler captures a procedure declared with `ui.Refreshes(posts, list)`, or with `ui.Queue` and `ui.Refreshes(posts)`
- **THEN** its entry is `["NAME","overlap",["todos.list"],["posts.list"]]`, or `["NAME","queue",[],["posts.list"]]`

#### Scenario: Form marker
- **WHEN** a page renders the form `items.add` declared with `ui.Refreshes(itemList)`
- **THEN** its marker is `["items.add",0,"",[],[],["items.list"]]`

#### Scenario: Form marker with a resource
- **WHEN** a page renders a form declared with `ui.Refreshes(posts)`, or with `ui.Refreshes(posts, list)`
- **THEN** its marker ends `[],["posts"]` after the fields, or `["list"],["posts"]`

#### Scenario: Malformed entries in the browser
- **WHEN** the runtime reads a procedure entry whose third element is an empty array, repeats a name, or holds a name of another form
- **THEN** it refuses the entry as for any malformed procedure entry

#### Scenario: Malformed resources in the browser
- **WHEN** the runtime reads a procedure entry or form marker whose resources are an empty array, repeat a name, hold an empty name, are not an array, or are followed by another element
- **THEN** it refuses the entry or marker as for any malformed one

### Requirement: The runtime sends the declared instances with a mutation
When a procedure that declares shards is sent, or a form that declares
shards is submitted in place, the runtime SHALL send in the same request
the request each live instance of a declared shard would send for itself,
in document order, at most 16, within the body's limits. An instance whose
request does not fit the room the call's body leaves (its limit less the
arguments and the rides before it) SHALL NOT ride and SHALL take over nothing
it owes: a change waiting in its debounce keeps its wait, a request of its own
under way is not aborted, and the answer's refresh of the shard asks for the
instance once after that, merged with what it owes, while an answer that
refreshes nothing leaves the wait to end and send as it would. An instance sent so
SHALL be pending from the send. Without an instance the body SHALL stay as
before. An instance whose request waits to be sent again SHALL ride at once
and its retry SHALL be dropped; one whose retry is in flight SHALL have it
aborted, and its late answer SHALL be ignored. A ride SHALL record no values
sent: a change of an argument away and back after it SHALL send again.

#### Scenario: Call with two instances
- **WHEN** a handler calls `todos.add("milk")` on a page with two instances of `todos.list`
- **THEN** one request goes out, carrying both instances' requests, and both instances are pending

#### Scenario: No instance on the page
- **WHEN** the same call is made on a page without `todos.list`
- **THEN** its body is `[["t","milk"]]`

#### Scenario: Over the room
- **WHEN** the instances' requests would take the call body over 1 MiB, or there are more than 16
- **THEN** the call carries those that fit and the others are asked for after the answer

#### Scenario: A debounced change over the room keeps its wait
- **WHEN** `q` changed and its instance waits for its debounce of 300 ms, and a call whose arguments leave no room for a ride is sent and answered with a refresh of the shard
- **THEN** the wait goes on during the call, nothing is sent at 250 ms, and after the answer the instance sends one request for the new value when its wait ends (`browser/test/shard.rideNotes.room.test.mjs`: `a debounced change over the room keeps its wait; the answer's refresh sends it once`)

#### Scenario: A debounced change over the room, nothing refreshed
- **WHEN** the same call is answered without a refresh of the shard
- **THEN** nothing is sent at 299 ms and the request for the new value is sent at 300 ms (`browser/test/shard.rideNotes.room.test.mjs`: `a debounced change over the room is sent when its wait ends, the answer refreshing nothing`)

#### Scenario: A request under way over the room
- **WHEN** the instance's request for the new value is under way when a call that leaves it no room is sent
- **THEN** that request is not aborted, and after the answer's refresh the instance sends one more (`browser/test/shard.rideNotes.room.test.mjs`: `a request under way over the room is not aborted; the answer's refresh follows it`)

#### Scenario: An instance over the room that owes nothing
- **WHEN** a call that leaves the instance no room is answered with a refresh of the shard
- **THEN** the instance sends one request after the answer and none before (`browser/test/shard.rideNotes.room.test.mjs`: `an instance over the room that owes nothing is refreshed once after the answer`)

#### Scenario: A ride while a retry waits
- **WHEN** an instance's refresh fails without an answer and a call that declares it is made 50 ms later
- **THEN** the call carries the instance's request, the retry is never sent, the answer's entry shows and nothing is reported (`browser` `retryTurn.ride.test.mjs`: `F: a ride while a retry waits takes its place; the retry is dropped`)

#### Scenario: A ride while a retry is under way
- **WHEN** a call that declares the instance is made while its retry is in flight, and the retry's answer arrives after the call's
- **THEN** the retry was aborted, the late answer is ignored and the call's entry stays shown (`browser` `retryTurn.ride.test.mjs`: `F: a retry under way when a ride starts is aborted; its late answer is ignored`)

#### Scenario: A change after a ride
- **WHEN** an argument changes away and back after a ride landed
- **THEN** one request is sent for each change, the second of them for the old values (`browser` `retryTurn.ride.test.mjs`: `F: a ride records no values sent: a change away and back after it asks again`)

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
is an object when the procedure declares no shard and no resource, an
object with another member or without `args` or without `shards` or
`resources`, a member given twice, `shards` empty or over 16 entries, an
entry naming an undeclared shard, the same instance twice, a digest not of
22 base64url characters, or a request its shard refuses. A `shards` member
SHALL be refused when the procedure declares no shard, and a `resources`
member when it declares no resource.

#### Scenario: Undeclared shard
- **WHEN** a call of `todos.add` carries an entry named `admin.stats`, which it does not declare
- **THEN** the answer is 400 and the procedure's function does not run

#### Scenario: Seventeen entries
- **WHEN** a call carries 17 entries
- **THEN** the answer is 400 and the function does not run

#### Scenario: Object body without a declaration
- **WHEN** a procedure without `ui.Refreshes` gets `{"args":[],"shards":[]}` or a body with `resources`
- **THEN** the answer is 400

### Requirement: Submissions that carry instances are checked
A submission in place whose `_shards` or `_resources` breaks the rules of a
call's `shards` or `resources`, or of a form that declares no shard or no
resource, SHALL be answered 400 before the function runs; either pair
given twice SHALL be a 400. A document submission's `_shards` and
`_resources` SHALL be ignored, also when malformed.

#### Scenario: Form without a declaration
- **WHEN** a submission in place of a form without `ui.Refreshes` carries `_shards` or `_resources`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Document submission
- **WHEN** a form submitted without JavaScript carries `_shards` or `_resources`, also one that is not JSON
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
A shard's render SHALL be the same bytes whichever answer carries it, its
own or a mutation's: what the framework writes from the request, a form's
action `?_form=NAME`, is the same in each, so the digest of an entry is the
one the shard's own request gives.
`X-Templstack-Refresh` SHALL still name every refreshed shard served.

#### Scenario: Unchanged content
- **WHEN** the instance sent the digest of the content the render gives
- **THEN** its entry has the digest and no `html`

#### Scenario: A ridden render is the shard's own
- **WHEN** a live shard whose rows place a form rides in that form's stay answer at `/items/7?q=go`, or in a procedure's answer, and the page then asks for the shard with the entry's digest
- **THEN** the entry's `html` is the shard's own answer byte for byte and the shard request answers 204 (`ui` `TestRiddenRenderMatchesTheShardRequest`)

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
also when the shard has rendered again meanwhile. A change of an argument
made after the answer was read SHALL send once its own task is over, after
the task of the riders: the entry lands and the answer of that newer request
replaces it, with no other request.

#### Scenario: Handler inside the refreshed shard
- **WHEN** a handler inside the list runs `msg.Set(toggle.Call(id)); done.Set(true)` and the answer carries the list
- **THEN** `msg` and `done` are set before the list's new content lands

#### Scenario: A second call
- **WHEN** the same handler then calls another procedure and sets a signal after it
- **THEN** the second call is sent and the statement after it runs when its answer arrives, against the list's new content

#### Scenario: A change in the gap
- **WHEN** an argument of the refreshed instance changes between the call's answer and the landing of its entries
- **THEN** one request carries the new value, sent after the entry landed; the entry shows while it is under way and its answer replaces it (`browser` `runtime.singleflight.test.mjs`: `a shard request asked for in the gap replaces the ride's entry`)

### Requirement: Answers that carry shard content are not sniffed
A call's or a stay's answer that carries the render of shards SHALL be sent
with `X-Content-Type-Options: nosniff`.

#### Scenario: Call envelope
- **WHEN** a call's answer carries the render of a shard
- **THEN** it has `X-Content-Type-Options: nosniff`

### Requirement: The runtime sends the shown sets of declared resources
When a procedure that declares resources is sent, or a form that declares
resources is submitted in place, the runtime SHALL send in the same request,
for each declared resource, every set of arguments the page shows or a
handler waits for (the sets a refresh would ask for), in declaration order,
at most 32 in all, within the body's room after the shards'. A call SHALL
carry them as the member `resources`, `[[NAME, ARGS], ...]`; a submission
as one more pair `_resources` holding the same array, URL-encoded and
multipart alike. A call of a leave handler SHALL send none. A set beyond
the bound SHALL be asked for after the answer, as without the declaration.

#### Scenario: Call with the shown set
- **WHEN** a handler calls `app.save`, declared with `posts.list`, on a page that shows page 1 of it
- **THEN** one request goes out, its body `{"args":[],"resources":[["posts.list",["1"]]]}`

#### Scenario: Beyond the bound
- **WHEN** the page shows 33 sets of a declared resource
- **THEN** the call carries 32 and the 33rd is asked for after the answer

#### Scenario: Submission in place
- **WHEN** a form whose marker declares `posts` is submitted in place on a page showing page 1
- **THEN** the body holds the pair `_resources` with `[["posts",["1"]]]`

### Requirement: The reads that ride are checked
Before the function runs, the server SHALL answer 400 to a call or
submission whose reads are not an array of 1 to 32 reads `[NAME, ARGS]`,
NAME a resource the procedure or form declares, ARGS decoded strictly into
the resource's parameters as its endpoint decodes them, no read twice, no
other element in a read.

#### Scenario: Refusals
- **WHEN** a call carries an undeclared resource, an unknown name, the name of a procedure, 33 reads, a read twice, arguments of the wrong type or count, no read, a read that is not an array, or a read with a third element
- **THEN** the answer is 400 and the function does not run

#### Scenario: A declaration of shards only
- **WHEN** a call carries `resources` for a procedure that declares shards alone or nothing, or a body has `args` alone for a procedure that declares resources
- **THEN** the answer is 400 and the function does not run

#### Scenario: The bound itself
- **WHEN** a call carries exactly 32 reads
- **THEN** the answer carries 32 items

#### Scenario: Form pair
- **WHEN** a submission in place carries `_resources` twice, one that is not JSON, one that names an undeclared resource, or one with data after the array
- **THEN** the answer is 400 and the function does not run

### Requirement: A declared resource rides when the function refreshes it
After a successful function, the server SHALL run the reads of each
resource the function named with `cx.Refresh`, and only those, and the
answer SHALL carry their items. A resource that is declared and not
refreshed, and one refreshed and not declared, SHALL carry nothing and
SHALL be asked for by the browser as before. `X-Templstack-Resources` SHALL
still name every refreshed resource the handler serves, those that ride
included.

#### Scenario: A declared resource rides
- **WHEN** `ui.Refreshes(posts)` is declared, the function calls `cx.Refresh(posts)` and the call carried page 1
- **THEN** one POST runs the function and the read, and the answer carries the item of page 1

#### Scenario: Declared but not refreshed
- **WHEN** the function returns without calling `cx.Refresh` for `posts`
- **THEN** no read runs and the answer is the plain result

#### Scenario: Refreshed but not declared
- **WHEN** the function calls `cx.Refresh(other)` and `other` is not declared
- **THEN** nothing of it rides, the header names `other`, and the browser asks for it

#### Scenario: Shards and resources together
- **WHEN** a call carries an instance of a declared shard and a set of a declared resource, and the function refreshes both
- **THEN** the answer carries `shards` and `resources` in one envelope

### Requirement: Each read runs as its endpoint would
The reads of one resource SHALL run as a batch of that resource's endpoint
calls, in request order, against the request its endpoint would get for the
visitor, built from the mutation's request as it entered the mutation's
middleware, behind the resource's whole middleware chain, once per riding
resource. A failing set SHALL be its item, as at the endpoint (`[STATUS]`
for `cx.Fail`, `[500]` for a failure, logged once) and SHALL leave the
other sets standing. A middleware that refuses or panics (logged), a set
that redirects, a read that
ended its request (its chain's deadline passed while it ran, or its chain
cancelled the context it handed on), or the mutation's request ending SHALL leave the resource's
sets out (`null`). What the mutation's middleware stored, headers a read's
chain sets and an answer it writes SHALL NOT cross over. A riding read
has no client of its own: it answers no 503, and no `WARN` of a cancel
(`page-rendering`, "A page render that fails with its context ended") is
logged for it. A failure of the function's own in a riding read that ended
its request SHALL be told to the error hook with kind `resource` and status
500: the set is left out of an answer that is sent. The cookies the function
set SHALL be seen by the reads.

#### Scenario: One request
- **WHEN** a call carries four sets of a declared resource and the function refreshes it
- **THEN** one POST runs the function and the four reads, in order

#### Scenario: A failing set beside a good one
- **WHEN** the sets are pages 2, 13 (fails), 4 (`cx.Fail(404)`) and 1
- **THEN** the items are the results of 2 and 1, `[500]` and `[404]`, and the failure is logged once

#### Scenario: A middleware that refuses
- **WHEN** a read's resource sits behind a middleware that refuses the visitor
- **THEN** the answer is the plain result and the header names the resource; for a visitor it admits, the answer carries the item and the middleware ran once

#### Scenario: The call's request does not cross over
- **WHEN** a resource that shows the user its context carries and its request path rides in the answer of a call whose chain handed a user on
- **THEN** the item shows no user and the resource endpoint's path, and the answer carries no header the read's chain set

#### Scenario: A middleware that panics
- **WHEN** one resource's middleware panics and another resource rides
- **THEN** the panic is logged with the resource's name, its item is `null`, the other rides, and the mutation's answer stands

#### Scenario: A set that redirects
- **WHEN** a set's read redirects
- **THEN** the sets of that resource are left out, and the answer is the plain result

#### Scenario: Cookies the mutation set
- **WHEN** the function sets a cookie with `ui.SetCookie` and a riding read reads it
- **THEN** the item shows the cookie's value, as a following request would

#### Scenario: The mutation's request ends
- **WHEN** the call's context ended before the reads ran
- **THEN** no read runs and nothing rides

#### Scenario: A read that ends its request
- **WHEN** a riding resource's chain gives its request a deadline of 20 ms and the read takes 80 ms, beside another riding resource
- **THEN** the slow read's item is `null`, the other rides, and the result stands; when the slow read is the only one riding, the answer is the plain one, and the endpoint answers the same read 503 (`ui` `TestResourceRideDeadlineEndsTheRead`)

#### Scenario: A chain that cancels a riding read's context
- **WHEN** a resource's middleware cancels the context it hands on and the read rides in a procedure's answer and in a form's
- **THEN** the read runs once and is left out, the mutation's answer stands (200 `["t",""]`, 204) and no cancel is warned (`ui` `TestChainEndsItsContextOfARider`)

#### Scenario: A riding read that fails on an ended context
- **WHEN** a riding read's chain cancels the context it hands on and the read returns an error
- **THEN** the mutation answers 200 and the hook is told once with kind `resource`, the name, status 500 and the function's error (`ui` `TestEndedRequestToldOnEveryPath`: `rider`)

### Requirement: The answer carries the items of the resources
With at least one item, a call SHALL answer `{"result": RESULT, "shards":
ENTRIES, "resources": ITEMS}`, each member only when it carries something,
and a stay of a submission in place SHALL answer 200 with its stay header
and `{"shards": ENTRIES, "resources": ITEMS}`, both `application/json`
with `X-Content-Type-Options: nosniff`. ITEMS SHALL hold one item per read
sent, in order: the endpoint's item `[TYPE, VALUE]`, `[STATUS]` or `[500]`,
`null` for a read not run. An answer whose items are all `null` SHALL be
the answer without reads. Resources SHALL ride only on a route tree's
page: on a page mounted by hand with `ui.Page` nothing rides.

#### Scenario: Call envelope
- **WHEN** a call of a procedure that refreshes the resource carries one set
- **THEN** the answer is `{"result":["t",""],"resources":[["t","page 1"]]}`

#### Scenario: Form stay
- **WHEN** a form that declares `posts` calls `cx.Refresh(posts)` and `cx.Stay()` for a submission in place that carried page 1
- **THEN** the answer is 200 with `X-Templstack-Stay: 1` and `{"resources":[...]}`

#### Scenario: Page mounted by hand
- **WHEN** the same submission goes to a page mounted by hand with `ui.Page`
- **THEN** the answer is the 204 of before and no read runs

### Requirement: Nothing rides in an answer that is not a plain success
A call or submission that redirects, fails, panics or calls
`cx.RefreshPage`, a submission answered 422 and a document submission
SHALL run no read and SHALL answer as without reads, byte for byte.

#### Scenario: Redirect, failure, panic and page refresh
- **WHEN** the function redirects, fails, panics or calls `cx.RefreshPage` and the call carried reads
- **THEN** the answer and its headers equal those of the same call without reads, and no read runs

#### Scenario: Form redirect, field errors and failure
- **WHEN** a submission in place with reads redirects, returns a field error, or fails
- **THEN** the answer is the 204, the 422 or the failure status without items

#### Scenario: Document submission
- **WHEN** a form submitted without JavaScript carries `_resources` and stays
- **THEN** the answer is the redirect of before and no read runs

### Requirement: The runtime lands the items before the code after the call
The runtime SHALL put each item of an answer in the page's cache in a task
of its own, after the answer was read and before the code after the awaited
call goes on, which then reads the new value at once with no request: a
value as an answer of the set would, a `[STATUS]` as a failed refresh
(`Failed()` true, the value kept). An item SHALL be dropped when its set
left the page or its resource was refreshed while the call was under way
(that request is newer), and one of a resource the answer does not name
SHALL land nothing. Every set of a refreshed resource that did not ride
(`null`, over the bound, not shown when the call left) SHALL be asked for as
before, one request per name. A shard answer sent before the call that
lands after it SHALL NOT replace the carried values. A call that fails or
redirects SHALL land nothing and ask nothing.

#### Scenario: The answer fills the cache
- **WHEN** the call's answer carries an item for the set shown
- **THEN** the set shows the new value with no resource request

#### Scenario: The handler's continuation
- **WHEN** a handler reads the resource after `Call` returns
- **THEN** it reads the carried value at once, with no resource request

#### Scenario: What did not ride is asked for
- **WHEN** the answer's item is `null`
- **THEN** the set is asked for after the answer, once, and a plain answer later refreshes as before

#### Scenario: Failed
- **WHEN** the item is `[500]`
- **THEN** the set is `Failed()` with `status 500`, keeps its value and nothing is asked

#### Scenario: Not refreshed
- **WHEN** the answer carries an item but its header does not name the resource
- **THEN** nothing lands

#### Scenario: A failed call
- **WHEN** the call is answered 409
- **THEN** nothing lands and no resource is asked for

#### Scenario: A refresh while the call is under way
- **WHEN** a handler refreshes the resource while the call is under way and the answer then carries an item
- **THEN** the page shows the result of the refresh, not the item

#### Scenario: An older shard answer
- **WHEN** a shard request sent before the call is answered after the call's items landed
- **THEN** the carried values stay

#### Scenario: Submission in place
- **WHEN** a stay answer carries `{"resources":[ITEM]}`
- **THEN** the item lands in the cache and nothing is asked for

### Requirement: The answer carries the generation of a live resource that rides
When the reads that ride in a call's answer or in a form's stay belong to a
resource declared with `ui.Live`, the answer SHALL carry, beside
`"resources"`, the member `"live"`: `[[NAME, GEN]...]`, one pair for each
live resource among them, in the order of its first read, GEN the generation
of the resource for the audience the caller's request gives, read before that
resource's reads run, so that a change during the runs is told by a frame
newer than the answer's generation. An answer whose riders are no live
resource SHALL have no member `live`, and the members of the answer without
live riders SHALL be as before. A resource whose audience fails or whose
middleware panics SHALL ride in no answer: it SHALL be logged, its items
SHALL be `null` and it SHALL have no pair. `browser/testdata/procedures.json`
(`singleFlight`, `liveRiders`) SHALL list the answers both sides read: GEN an
integer from 1 to 2^53 - 1, a name once and a valid name, at least one pair,
and the member only beside `"resources"`.

#### Scenario: A live resource rides
- **WHEN** a procedure moves the generation of a live resource, refreshes it and a non-live resource, and the call carried two sets of the first and one of the second
- **THEN** the answer is `{"result":["t",""],"resources":[ITEM,ITEM,ITEM],"live":[["NAME",GEN]]}` with GEN the generation after the function moved it

#### Scenario: No live rider
- **WHEN** a call carries one set of a resource that is not live
- **THEN** the answer has `result` and `resources` and no `live`

#### Scenario: The generation is read before the reads
- **WHEN** the reads of a live resource move its generation as they run
- **THEN** the answer's pair holds the generation from before them, older than the one after

#### Scenario: The caller's audience
- **WHEN** a mutation of the audience `ride1` carries a read of a live resource whose generation for `ride1` differs from the resource's own
- **THEN** the pair holds the generation for `ride1`

#### Scenario: A failing audience
- **WHEN** the audience of the live resource fails for the caller
- **THEN** the answer's item for that read is `null`, it has no pair and the failure is logged naming the resource

#### Scenario: A form's stay
- **WHEN** a submission in place of a form that declares a live resource carries a set of it and stays
- **THEN** the answer is 200 with the stay header and `{"resources":[ITEM],"live":[["NAME",GEN]]}`

#### Scenario: The shared table
- **WHEN** the valid answers of `liveRiders` are decoded strictly and encoded again by the server, and read by the browser's `takeLive`
- **THEN** each encodes to the same text, and the browser takes the member of the valid ones and refuses the invalid (an empty list, GEN 0, negative, above 2^53 - 1, not an integer or a string, a pair of three, a name twice or with a space, an object or `null` for the list, no `resources`)

### Requirement: A ride covers a change of the values it carries
A ride sent with the instance's current argument values SHALL cover a change
of the instance's arguments to exactly those values while it is under way: no
request of its own SHALL be sent for that change, and the ride's entry SHALL
show. A ride that shows nothing (the call fails, its answer carries no entry)
SHALL send the covered values as a request of the instance's own. A ride that
takes over a change SHALL cover it as it covers one made while it runs: a
waiting change whose wait the ride ends, a request queued or under way that
the ride aborts, and a change an earlier ride covered. A ride that took over or
covered a change SHALL either show the instance's content for the current
values or send them: one whose entry lands but is not shown (a replace that
throws, a view transition that is rejected, no entry for the instance) SHALL
send the values after all, as one request of the instance's own (merged with
one a refresh asks for). A ride that ends after its instance's owner was
released SHALL schedule nothing: no timer, no task and no request. A load or a
poll (a deferred shard's load, a polled shard's request) that a ride took over,
queued or under way, and that shows nothing SHALL go out again as a load, through the
fetch a load or a poll uses and not as a change of values. A `cancel` of a ride that
took over a debounced wait sends nothing, as a cancelled request sends nothing,
the content kept standing for the answer. With two calls the second ride takes over the cover of
the first. A change to other values
during the ride SHALL be sent as any change and the ride's entry SHALL NOT be
shown over it. A change away from the ride's values and back after the ride
landed SHALL send, as the ride records no values sent.

#### Scenario: A change and a call in one handler
- **WHEN** a handler runs `q.Set(x); save.Call()` and `save` declares the shard over `q`
- **THEN** one request is sent, the call, carrying `x` for the instance, no shard request leaves, and the ride's entry shows (`browser/test/shard.rideCover.test.mjs`: `q.Set(x); save.Call() sends the call alone, and its ride's entry shows`)

#### Scenario: The call fails
- **WHEN** the same call answers 500
- **THEN** a shard request for `x` is sent after it and its answer shows (`browser/test/shard.rideCover.test.mjs`: `a ride covering a change that fails sends the covered values`)

#### Scenario: The answer carries no entry
- **WHEN** the same call answers without an entry for the instance
- **THEN** a shard request for `x` is sent after it and its answer shows (`browser/test/shard.rideCover.test.mjs`: `a ride covering a change that answers without an entry sends the covered values`)

#### Scenario: A waiting change a call takes as its ride
- **WHEN** a change to `x` waits in a debounce, a call takes it as its ride, and the ride's entry fails to show (a replace that throws, also in a view transition) or the answer carries no entry
- **THEN** the call carries `x`, no shard request leaves while it runs, and after it a shard request for `x` is sent and its answer shows (`browser/test/shard.rideCover.test.mjs`: `a waiting change a call takes as its ride is sent when its entry fails to show`, `... when its entry fails to show in a view transition`, `... when the answer carries no entry`)

#### Scenario: A second ride takes over the first's cover
- **WHEN** `q.Set(x); save.Call()` covers `x` by a first ride, a second call's ride takes the first's place and its entry fails to show
- **THEN** the second call carries `x`, the first call's request is not aborted, and after the second's answer a shard request for `x` is sent and its answer shows (`browser/test/shard.rideCover.test.mjs`: `a second call's ride that takes over a covering ride and fails to show sends the covered values`)

#### Scenario: A change to other values during the ride
- **WHEN** `q` is set to `y` while the call is under way
- **THEN** a request for `y` is sent, the ride's entry is not shown over it, and the page ends showing `y` (`browser/test/shard.rideCover.test.mjs`: `a change to other values while the ride runs is sent, and the ride's entry does not show over it`)

#### Scenario: A request under way that the ride takes over
- **WHEN** the instance's request for `x` is under way and a call that declares the shard is made, and the call's answer carries the instance's entry
- **THEN** the request for `x` is aborted, the call carries `x` for the instance, no other shard request leaves, and the entry's content shows (`browser/test/pins.rideTakesOver.test.mjs`: `a ride that takes over a request under way shows its entry and sends nothing more`)

#### Scenario: A ride that took over a request under way shows nothing
- **WHEN** the same call fails, or is answered without an entry for the instance
- **THEN** one request for `x` is sent after the call, and its answer shows, the aborted request being the only other (`browser/test/pins.rideTakesOver.test.mjs`: `a ride that took over a request under way and fails sends the values once`, and `... and shows nothing sends the values once`)

#### Scenario: A released owner
- **WHEN** `q.Set(x); save.Call()` rides one instance, the page's owner is released while the call is under way and the call fails
- **THEN** the end of the ride schedules no timer and no task, and sends no request (`browser/test/shard.rideNotes.test.mjs`: `a covering ride of a released owner schedules nothing when it ends`)

#### Scenario: A deferred load or a poll that a ride took over
- **WHEN** the load of a deferred shard, or a poll of a shard with `every=1000`, is under way and a call that declares the shard is made and fails
- **THEN** the load or poll is aborted by the ride and sent again once through the load fetch, and nothing is sent through the page's plain fetch (`browser/test/shard.rideNotes.test.mjs`: `a deferred load a ride took over and did not show goes out again as a load`, and `a poll a ride took over ...`)
