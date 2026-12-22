# One round trip: shards and resources in a mutation's answer

A procedure or a form that changes data names the shards and resources it
made stale with `cx.Refresh`. By default the answer names them and the
browser then asks for each shard instance and each resource on the page:
two round trips. Declare them with `ui.Refreshes` and the browser sends
their instances' requests and the resource sets it shows with the call or
the submission, and the answer carries their new content: one round trip,
as Next.js server actions, SvelteKit's remote functions and form actions
and Nuxt's refresh helpers do (`ui/singleflight.go`, `ui/resourceride.go`,
`browser/shardRefresh.js`, `browser/resource.js`,
`openspec/specs/single-flight/`).

```go
var addTask = ui.NewProc1("todos.add", addFn, ui.Refreshes(todoList))
var pay = ui.NewProc1("shop.pay", payFn, ui.Drop, ui.Refreshes(cart, summary))
var addItem = ui.NewForm("items.add", fn, ui.Refreshes(itemList)) // fn calls cx.Refresh and cx.Stay
var addPost = ui.NewProc1("posts.add", addPostFn, ui.Refreshes(listPosts)) // a resource
```

Only the declaration changes: the function still calls `cx.Refresh`, and
only a declared shard or resource it names comes back. A call that changed
nothing (a validation message) carries nothing. `cx.Refresh` of a shard or
resource the declaration does not name works as before: the browser asks
for it. Resources: [below](#resources).

## Declaring

- `ui.Refreshes(items...)` takes shards and resources (`ui.Refreshable`,
  what `cx.Refresh` takes). It is an option of `NewProc0` to `NewProc3`, beside a
  call policy (`ui.ProcOption`), and of `NewForm` (`ui.FormOption`). A
  stream refreshes nothing: the compiler refuses the option there. Two
  former spellings no longer compile: options passed as a `[]ui.CallPolicy`
  (`NewProc1(name, fn, pols...)`), which become a `[]ui.ProcOption`, and a
  `ui.FormOption{}` literal, which was never an option of its own.
- A shard whose component calls the procedure refers to itself and is
  assigned in `init` (see [shards.md](shards.md#rendering-again-on-request)):
  pass it by address, `ui.Refreshes(&list)`. Its name is read when the
  declaration is first used (the first page that captures the procedure or
  form, the first call); one still not created then panics there, as a
  failed render or call.
- Refreshes with nothing, an item named twice, a second Refreshes, or a
  shard or resource value not created yet (not by address) panic at start,
  naming the procedure or form. A `[]ui.Shard` spread into it no longer
  compiles: build a `[]ui.Refreshable`.
- A form's stay answer carries the renders (`cx.Stay`); a redirect, a 422, a
  failure and a submission without JavaScript render nothing, as
  `cx.Refresh` reaches only the stay answer.

## What the browser does

- When the call is sent (a queued call when it leaves the queue), each live
  instance of a declared shard on the page, in document order, at most 16,
  sends its next request inside the call. A lazy instance not loaded yet
  does not; a debounced change's wait ends in it; a request of the instance
  under way is superseded, as by any newer request. A leave handler's call
  carries none. Instances that do not fit the body's 1 MiB (or a form's own
  limits) are asked for after the answer.
- `x.Pending()` of a declared shard is true from the moment the call or
  submission is sent, whether or not the function refreshes it, until the
  inline content is shown, or at once when the answer brings none for it.
- Each entry of the answer goes through the instance's own path:
  `templstack:beforeshard` and its holds, view transitions, the morph,
  `templstack:shard`, the digest, the poll. Optimistic layers end when the
  inline content is shown (a ride is a shard request pending when the run
  ends), the same moment as before, one trip earlier.
- A refreshed instance without an entry (behind other middleware, its render
  failed, it appeared during the call, or it started a newer request) asks
  for itself after the answer, as before. An instance that rode but gets no
  entry (not refreshed, a failed call, a redirect, `cx.RefreshPage`, a 422, a
  cancel, a network error) keeps its content and `Failed()`; the work its
  ride took over, a change queued in the same handler, a debounced change
  waiting or a request under way, is then sent as its own request, with the
  values of that moment.
- The entries land in a task of their own, after the answer was read, so
  the code after the awaited call runs first, also in a handler inside the
  shard it refreshes: its statements after the `Call`, up to the next `Call`
  or other wait, run before the shard's new content lands. Statements after
  that second wait run when it ends, against the new content, as for any
  handler whose part of the page was replaced
  ([shards.md](shardstate.md#updated-in-place)). A statement after the
  call that writes a signal the shard takes as an argument makes it ask
  again: a second request, as before; its entry is then not shown.
- Policies: `Drop` sends nothing, so nothing rides; `Latest` aborts the
  replaced call, whose rides end; `Queue` rides when the call is sent.

## What the server does

- The shard instances are decoded before the function runs, by the rules of
  the shard's own request; a body that names an undeclared shard, more than
  16 instances, an instance twice or a malformed digest is answered 400 and
  the function does not run. So one POST renders up to 16 shard instances,
  and the instance ids and their values are the visitor's: middleware that
  limits by request counts such a POST once, as it counts a page.
- After a successful function, each instance of a shard it named with
  `cx.Refresh` renders, in request order, as its own request would render it,
  with the same arguments and signal values. A render runs only when the
  shard's whole middleware chain ran for the mutation's request, as the start
  of its chain: the rule that lets a page place the shard. Otherwise it is
  left to its own request, behind its own middleware, and a warning names the
  procedure or form and the shard once. No middleware runs a second time.
- `ui.Request(ctx)` in an inline render is the mutation's request as its
  chain handed it on (the call's POST, or the page's for a form), not a
  shard request. Middleware that decides by the path sees the call's path:
  decide by the visitor, not the path ([server.md](server.md#middleware)).
- That request is the one middleware prepared before the function ran: the
  visitor, session and role it carries are those of before the call. A
  procedure or form that signs in, signs out or changes a role must not
  declare `ui.Refreshes`: the shards would render for the visitor as they
  were. Use `cx.RefreshPage()` or a redirect, which load the page anew,
  through the middleware, for the visitor as they are now.
- A render that panics, fails, calls `ui.Fail`, redirects, or cannot use a
  sent value is left out; the browser asks for that instance and gets the
  real outcome. The result and status of the mutation stand. A 500 of a
  render is logged here, and again by the instance's own request.
- `ui.Flash` inside an inline render panics (it is left out); the
  function's flash goes out as before.

## On the wire

A call without instances is unchanged (`["milk"]`). With them, the body is:

```json
{"args": ["milk"],
 "shards": [
  {"name": "todos.list", "digest": "pQ3n0Yb8m0k2Zt7J1x9aWg",
   "request": {"instance": "1", "args": [], "signals": {"1:0": ["i", "0"]}}},
  {"name": "todos.list", "request": {"instance": "3", "args": [], "signals": {}}}
 ]}
```

`request` is the shard request body ([shards.md](shards.md#the-request-on-the-wire));
`digest` is what the instance would send as `X-Templstack-Digest`. An answer
with at least one entry is `{"result": RESULT, "shards": ENTRIES}`, else the
plain result:

```json
{"result": ["t", ""],
 "shards": [
  {"name": "todos.list", "instance": "1", "html": "<ul>…</ul>",
   "token": "TOKEN", "digest": "x1…", "poll": 5000},
  {"name": "todos.list", "instance": "3", "digest": "pQ3n0Yb8m0k2Zt7J1x9aWg"}
 ]}
```

An entry with `html` stands for a 200 shard answer (`token`, left out when
empty, `digest`, and `poll` in whole milliseconds when the render asked);
one without stands for the 204 of an unchanged digest. `X-Templstack-Refresh`
still names every refreshed shard. A form's submission in place carries the
same array as one more pair, `_shards`, URL-encoded or a multipart text
part; it counts toward the form's limits. A stay with entries is
`200 application/json` with `X-Templstack-Stay` and `{"shards": ENTRIES}`;
without, the 204 of before.

## Resources

A declared resource follows the shards' rule: it rides only when the
function names it with `cx.Refresh` and succeeds.

- **The browser** sends, when the call or submission leaves, every set of
  arguments of each declared resource the page shows or a handler waits for
  (the sets a refresh would ask for), in declaration order, at most 32 in
  all (`browser/testdata/procedures.json`, `maxResourceSets`), within the
  body's room after the shards'. A leave handler's call sends none.
- **The server** checks them before the function runs, as the page data
  request does (`docs/pageviews.md`): a read is `[NAME, ARGS]`, NAME a
  resource the procedure or form declares, ARGS decoded strictly into its
  parameters; an undeclared name, more than 32 reads, a read twice or bad
  arguments is a 400 and nothing runs.
- After a successful function (no redirect, failure, 422 or
  `cx.RefreshPage`), the reads of each resource it refreshed run as a batch
  of that resource's endpoint calls: behind the resource's own middleware,
  against the request its endpoint would get, built from the mutation's
  request as it entered the mutation's middleware. Nothing the mutation's
  middleware stored reaches it; the visitor's cookies do, as they were
  sent, and `ui.Cookie` and `ui.Session` in the function read what the
  mutation set, as a following request would. A middleware that decides by
  the raw `Cookie` header sees the visitor as before the call: a procedure
  or form that signs in or out must not declare resources either. A
  resource's middleware runs once per riding resource, as one endpoint call
  per resource does. Headers it sets and an answer it writes are dropped (a
  cookie set with `ui.SetCookie` goes out with the mutation's answer).
- Each set's item is the endpoint's: `[TYPE, VALUE]`, `[STATUS]` for
  `cx.Fail`, `[500]` for a failure, logged once. A middleware that refuses
  or panics (logged), a set that redirects, or the mutation's request ending (a middleware's
  timeout, a client gone: the read under way sees its context end) leaves
  the resource's sets out; the browser asks for them and gets that answer.
  The mutation's result stands.
- **The answer** carries `"resources": ITEMS`, one item per read sent, in
  order, `null` for a read not run, beside `result` and `shards` (each
  member only when it carries something): `{"result": ["t",""],
  "resources": [["t","page 1"], null]}`. A form's submission in place sends
  the reads as the pair `_resources`; its stay answers `{"resources":
  ITEMS}`, with `{"shards": ...}` beside when shards ride too. Only a route
  tree's page takes them: on a page mounted by hand with `ui.Page` the
  application's own middleware may hold what the endpoint would not see, so
  nothing rides there.
- **A live resource** (`ui.Live`, `docs/resources.md#live`) among the
  riders adds `"live": [[NAME, GEN], ...]` after `resources`: for each live
  resource whose sets ride, its generation for the audience of the request
  the resource's own middleware hands on (read behind that chain), read
  before its reads ran, as a page's table holds it (member `l`). An answer
  without a live rider has no such member: byte for byte as before. The
  browser refuses an empty list, a name twice, a generation outside 1 to
  2^53 - 1, or the member without `resources`
  (`browser/testdata/procedures.json`, `liveRiders`). An audience that
  fails leaves the resource's sets out, logged, as a failing middleware
  does.
- **The browser** lands each item in the page's cache before the code
  after the awaited call goes on, which reads the new value at once: a
  value as an answer of the set would, a `[STATUS]` as a failed refresh
  (`Failed()`, the value kept). An item is dropped when the set left the
  page or its resource was refreshed while the call was under way (that
  request is newer). A landed live resource holds the answer's generation:
  its frame asks nothing. A frame of a live resource that rides a call or
  submission under way waits for its answer: settled when the answer
  carries its generation, else every set shown is asked for once (with the
  resource's refresh, or after a failure on its own). An answer without
  riders whose `X-Templstack-Resources` names the resource makes the held
  frame join that refresh: one request for every set shown, `Pending()`
  true while it runs. Then every set of
  a refreshed resource that did not
  ride (not shown when the call left, over the bound, `null`) is asked for
  as before: one request per name. A shard answer sent before the call that
  lands after it does not replace the carried values. `Pending()` of the
  resource stays false for the sets that ride: no request of it is under
  way.

## Testing

`c.Showing(placements...)` sends the placements' requests with the next
call or submission in place; `a.Rendered(p)` reads the render the answer
carries for `p` ([testingfeatures.md](testingfeatures.md#shards)):

```go
page := c.Get("/")
list := page.Shard(todoList, 1)
a := c.Showing(list).Call(addTask, "milk")
if r := a.Rendered(list); r == nil || !strings.Contains(r.Clean(), "milk") {
	t.Fatal(a.Body)
}
```

A shard and a shard nested in it, both declared, both render: the nested
render is wasted when the outer one lands.
