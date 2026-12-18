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
`ui.Debounce` SHALL be the one option a resource accepts; `ui.Every`,
`ui.Live` or a second `ui.Debounce` SHALL panic at declaration, naming the
resource.

#### Scenario: A shard option
- **WHEN** a resource is declared with `ui.Every(time.Second)`
- **THEN** the declaration panics naming the resource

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
kind `page`, the resource named in the error or its stack). A shard's render
again SHALL answer as its own redirect or failure.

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
for a chosen status, `[500]` for a returned error, a panic or a refused
write (logged with kind `resource` and the name). Each set SHALL run with a
Cx of its own. A redirect SHALL end the request: the sets after it SHALL
NOT run, and the answer SHALL be the redirect answer of a call.

#### Scenario: A deadline mid-batch
- **WHEN** a middleware's deadline passes while the second of three sets runs, the client still there
- **THEN** the answer is 503 and the third set does not run

#### Scenario: Results
- **WHEN** the body is `[["1"],["2"]]` for a resource that returns its argument as text
- **THEN** the answer is `[["t","1"],["t","2"]]`

#### Scenario: One set fails
- **WHEN** the second of three sets calls `cx.Fail(404)`
- **THEN** the answer is 200 with the first and third results and `[404]` between them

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
`[NAME, "debounce=MS"]` for one declared with `ui.Debounce`; a capture SHALL
decide nothing about what the table carries. An embedded result SHALL equal
the endpoint's item for the same visitor and arguments.

#### Scenario: Debounced
- **WHEN** a marker captures a resource `shop.quote` declared with `ui.Debounce(300*time.Millisecond)`
- **THEN** its entry is `["shop.quote","debounce=300"]`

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
The browser SHALL send the sets of one resource name that one update
wants in one request, at most 32 sets each, more in further requests,
each set once; with `ui.Debounce` it SHALL send after the delay without a
new want. Sets that no binding shows when the request is built SHALL NOT
be sent.

#### Scenario: Twenty rows
- **WHEN** forty rows read `price.Get(ctx, row.ID)` for forty ids the page does not hold
- **THEN** two requests carry 32 and 8 sets

#### Scenario: A debounced burst
- **WHEN** a debounced resource's argument changes five times within the delay
- **THEN** one request carries the last set only

### Requirement: Order of resource answers
An answer SHALL count only for the latest request of a set still in the
page's cache: an answer of an older request, or of a set refreshed or
dropped since, SHALL be ignored.

#### Scenario: Two refreshes
- **WHEN** a set is refreshed twice and the second answer lands before the first
- **THEN** the page shows the second answer's value

### Requirement: Failed resource requests
A set answered `[STATUS]`, a request answered with another status than
200 or 204, a network failure or a malformed answer SHALL keep the values
shown, set `Failed()` to `status N`, `stale page`, `network` or
`malformed response`, and dispatch `templstack:error` with kind
`resource`. A success SHALL clear `Failed()`. A redirect answer SHALL be
followed as a shard's, unless none of its sets is current.

#### Scenario: One set fails
- **WHEN** an answer holds `[404]` for one set and a value for another
- **THEN** the other set shows its value and `Failed()` is `status 404`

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
page's busy mark.

#### Scenario: Next page
- **WHEN** `page` changes to a set the page does not hold
- **THEN** `Pending()` is true until the answer lands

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
outside a block, and at a read, in a handler, an Effect's function or a
`ui.After` function, of a derived value of a resource that the file reads
nowhere else.

#### Scenario: A component's argument
- **WHEN** a template calls `@List(posts.Get(ctx, 1))` outside a block
- **THEN** the generator warns that `posts.Get(ctx, 1)` is read once here

#### Scenario: A derived value read in a handler only
- **WHEN** a handler reads `cost.Get()` of `Derived(ctx, price.Get(ctx, id.Get()))` and nothing else reads `cost`
- **THEN** the generator warns that the read stops the function while the value waits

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

#### Scenario: An unread field
- **WHEN** a template shows `account.Get(ctx).Name` and nothing reads `Account.Email`
- **THEN** the generator warns that `Account.Email` is read nowhere in this file

#### Scenario: A field read in a handler
- **WHEN** a template shows `profile.Get(ctx).Name` and a handler reads `profile.Get(ctx).Bio`
- **THEN** the generator does not warn

#### Scenario: A field a binding names
- **WHEN** a page binds `BindField(n, "Text")` of a `Note` with `Text` and `Extra`, and another binds `BindAt(rows, t.Key, "Done")` of a `Task`
- **THEN** the generator warns only that `Note.Extra` is read nowhere in this file, and not of `Note.Text`, `Task.Done` or `Task.Key` (`internal/templgen` `TestBindingsReadFields`)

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
