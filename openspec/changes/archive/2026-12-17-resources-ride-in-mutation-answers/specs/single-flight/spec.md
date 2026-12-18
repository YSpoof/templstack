## MODIFIED Requirements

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

## ADDED Requirements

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
that redirects, or the mutation's request ending SHALL leave the resource's
sets out (`null`). What the mutation's middleware stored, headers a read's
chain sets and an answer it writes SHALL NOT cross over. The cookies the
function set SHALL be seen by the reads.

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
