# Resources

A **resource** is a named server function with typed arguments and a typed
result that a template reads while it renders: what SvelteKit calls a
query. The server runs it inline; the browser reads the result the page
carries, follows it when its arguments change, and asks the server for a
new set only then.

```go
// PostRow is a view type: what a row shows, nothing more.
type PostRow struct{ ID, Title string }

var listPosts = ui.NewResource2("posts.list", func(cx *ui.Cx, query string, page int) ([]PostRow, error) {
	return db.Posts(cx, query, min(max(page, 1), 1000), 20)
}, ui.Debounce(300*time.Millisecond))

var addPost = ui.NewProc1("posts.add", func(cx *ui.Cx, title string) string {
	db.Add(cx, title)
	cx.Refresh(listPosts) // the browser asks again for every set the page shows
	return ""
})
```

```templ
templ Posts() {
	{{ query := State(ctx, "") }}
	{{ page := State(ctx, 1) }}
	<input type="search" { Bind(query)... }/>
	<ul>
		for _, p := range listPosts.Get(ctx, query.Get(), page.Get()) {
			<li data-templstack-key={ p.ID }>{ p.Title }</li>
		}
	</ul>
	<button { on.Click(func() { page.Set(page.Get() + 1) })... }>Next</button>
	<p hidden?={ !listPosts.Pending() }>Loading…</p>
}
```

The `for` is a block (`docs/structure.md`): the server renders it from the
function's result and puts that result in the page; when `query` or `page`
changes, the browser asks `POST /_templstack/resource/posts.list` for the
new set and renders the rows again from the answer, with no page load.
`examples/resources` has all of it.

## Resources, shards, procedures, blocks

| Need | Use |
| --- | --- |
| Data a component shows, read on the server, following signals and refreshes, in markup the browser can render | a resource read in the template |
| Markup the browser cannot render (another package's components, `templ.Component`, scripts, user HTML), a heavy list cheaper as HTML, or work whose result must not travel as data | a shard (`docs/shards.md`) |
| A change on the server from a handler | a procedure or a form, with `cx.Refresh` (`docs/server.md`, `docs/forms.md`) |
| Data that changes on the server, which every open page should show | a live resource (`ui.Live`, below) |
| Markup that follows browser state with no server data | a block (`docs/structure.md`) |

A resource moves data, a shard moves HTML. A shard can read a resource; its
answer then carries the result too.

## Declaring

`ui.NewResource0` to `ui.NewResource3` take a name, a function
`func(cx *ui.Cx, a A, ...) (T, error)` and options. Declare them as
package-level variables. Names are unique in a program across procedures,
streams and resources; the arguments and the result have the types of
procedures. `templstack generate` reports two declarations that give one
constant name among a package it generates and the packages of the module
that package imports; the program panics at start for any other clash, such
as a computed name. `ui.Debounce(d)`, 1 ms to 10 s: the browser waits for a pause
of `d` in the changes of the arguments before it asks; a `Refresh()` sends at
once, and a change of an argument made in the same handler goes out with it.
`ui.Live(...)` makes
the resource live (below). `ui.Every` belongs to shards and panics here.

A resource read in the Go function of a page mounted with `ui.Page` (not in
its templates) runs once more per form POST to that page: the form's check
that the path names a page runs the page function, which may return
`NoPage` after reading its data, and once more for a submission answered
with the page again (422). Read resources in the templates, or keep those
of the page function cheap.

A returned error is a failure, logged, status 500. `cx.Fail(status)` chooses
a status, `cx.Redirect(to)` redirects, as in a procedure. A resource only
reads: `cx.Emit`, `cx.Refresh`, `cx.RefreshPage`, `cx.Stay`, `ui.SetCookie`,
`ui.Flash`, `ui.Flashed`, `ui.StartSession`, `ui.RenewSession`, `ui.EndSession` and
`ui.SnapshotVisitor` panic in its function, whether it runs inline in a render
or at an endpoint; the resource's directory middleware may call them (it runs
before the function's read-only context exists). Reading cookies and the
session is fine. A resource's function
cannot call another resource's `Get`: its context carries no render, so the
call panics (`ui: resource "NAME": Get needs the ctx of a component; outside
a render call its function`); share a Go function between the two.
A resource's function also runs for a prefetch (a pointer resting on a link,
a link in view, a press: `docs/navigation.md`), before any click and maybe
for none, so it must be safe to run without the visitor acting: the page's
middleware and the resource's own chain both tell that request by
`ui.IsPrefetch` (`docs/middlewareruns.md`).

## Where Get may stand

| Place | Server | Browser, after a refresh or an argument change |
| --- | --- | --- |
| `{ expr }`, an attribute, `Class`, `Style`, `Attr` | runs the function | follows it; the page carries the read |
| an `if`, `for` or `switch` header, or anywhere in its body | runs the function | the block renders again; carried |
| `Derived(ctx, expr)`, `@Effect`'s value | runs the function | the derived value or effect runs again; carried |
| `{{ x := res.Get(ctx, a) }}` outside a block | runs the function | not followed: read once per render (the server's, or the view's on a navigation, where it is listed and carried); an argument that reads `Query` state makes its key a render key, whose change by a link renders the page again (`docs/urlstate.md`, "Render keys"), and one that reads other state warns `… takes s.Get(), which is state, outside every block: …` |
| a structure after `//templstack:static` | runs the function | nothing; on a navigation a view renders, its whole result reaches the browser |
| a component's argument outside a block, `@List(res.Get(ctx))` | runs the function | not followed, and the warning `… is read once here: a component given the value does not show a later refresh or argument change; read the resource in the component, or keep the first value with {{ v := … }}` |
| a handler, an `Effect`'s function | does not run | waits for the server when the page holds no value |
| Go code during a render | runs the function | - |
| Go code outside a render | panics: call the function itself | - |

A page's view lists and carries both forms (the `{{ }}` declaration and a call
written as a component's or a shard placement's argument) in the one request
of a navigation the browser renders, and the browser's render uses them
(`docs/pageviews.md`; `docs/migrationrecipes.md` 3.1 and 3.18 show them).

On the server `Get` runs the function inline, once per render for the same
arguments: a page, its layouts and the shards placed in it share one run.
A failure ends the render at any depth, as `ui.Fail` or `ui.Redirect`:

| The function | The page |
| --- | --- |
| returns a value | renders |
| `cx.Redirect(to)` | 303, as `@ui.Redirect(to)` |
| `cx.Fail(404)` | 404 with the nearest error page, not logged; without one, `404 page not found`, as a path that names no page |
| returns an error, panics, `cx.Fail(200)` | 500 with the error page, logged with the resource's name |
| returns text that is not valid UTF-8, to a read the browser follows | the same; `ui.ValidText` in the function makes it valid (`docs/values.md`, "Strings") |
| does not run: an argument holds text that is not valid UTF-8 (a query value such as `%FF` passed on), in a string, behind an optional value, in a slice's element or in a struct's field, but for a file field, which never travels | 400, as its endpoint answers; a warning in the log names the resource |
| a resource of a guarded package, on a page whose request did not run that middleware | 500, logged: read it on a page behind that middleware |

The first argument is the component's `ctx`; another context is refused.
The expression rules are those of `docs/expressions.md`: in a handler, a read
inside a nested function literal or inside a called function is refused.

A read in a reactive expression, a derived value or a block is state for the
generator, so an expression that reads a resource follows it whatever its
arguments: `{ stats.Get(ctx) }` follows `cx.Refresh(stats)` too.

In the browser, a read whose set has no value yet keeps what the binding
shows and asks for it; the binding updates when the answer lands. The request
leaves as a shard's does, once the task that changed the arguments is over
(`docs/shards.md`, "When it renders again"); a set no binding reads by then is
not asked for. Several
reads of one set send it once, and the sets a name misses in one task go
in one request, 32 at most: twenty rows reading `price.Get(ctx, row.ID)` ask
once. Different names never share a request, since their middleware may
differ.

A handler's `res.Get(ctx, a)` returns the page's value when it has one;
otherwise it sends one request at once (no debounce) and waits. A
**derived value of a resource** read in a handler, an `Effect`'s function or
a `ui.After` function does not wait: while it is waiting, the read stops the
function, and the console says so. The generator warns where the file reads
the value nowhere else:

```
total.Get() reads a value derived from the resource quote: while the value waits for the resource's answer, the read stops this function; read the resource here (quote.Get, which waits for it), or show total on the page
```

A component given a resource's value renders it once. The warning is not said
for a page marked `csr=false`, nor for an unexported component only such pages
show:

```
listPosts.Get(ctx) is read once here: a component given the value does not show a later refresh or argument change; read the resource in the component, or keep the first value with {{ v := listPosts.Get(ctx) }}
```

## What the page carries

A read the browser follows is a **consumer read**. The generator writes it
as `res.Get(templstackref.Consumed(ctx), ...)`, and the page's signal table
carries its arguments and its whole result (member `r`), so the browser
binds with no request. Every other read keeps the plain `ctx` and carries
nothing, whatever else the page reads of the same resource. In
`examples/resources` the count above the list is a `{{ }}` read: not in the
page.

The result travels whole: **every exported field of `T`**, also fields no
template shows. An optional scalar field (`*bool`, `*int`, `*float64`,
`*string`) travels as `nil` or its value; pointer identity does not travel:
two fields never share one pointer in the browser (`docs/values.md`). Return a view type per resource with what the page shows
(`PostRow`, not the database row with its staff note). A block's check of
the fields it shows (`docs/structure.md`) does not cover a resource's result:
reading it where the browser follows it publishes it.

The generator warns, once per resource and file, when a followed resource's
result holds an exported field the file never reads: a selector in the
file or in a function of the package it calls counts, and so does a result
handed whole to a call in a handler. A struct passed to a component of
another package of the module (`@kit.Card(c)`, also an element of a ranged
slice or a field of struct type) counts the fields that component, and those
it renders, read; one passed to anything the generator cannot read (a Go
function, a component of another module or marked `//templstack:server`, a
shard placement) counts every field, since the whole value travels. It only
warns, since you may want the data in the browser:

```
the resource account is followed by the browser, so its whole result is written into the page: field Account.Email is read nowhere in this file; return a view type that holds only what the page shows
```

A page's followed reads stay out of the frame of its layouts
(`docs/layouts.md`): two pages of one layout that read other sets still swap
the page region alone. A layout's followed read is part of the frame: when
its result differs, a navigation replaces the body, as for any layout whose
bytes differ per render. A page swap puts the new page's results in the
page's cache before it binds, so it asks nothing, and a later refresh asks
only for the sets shown then.

A carried result costs its bytes in the page, as a block's captures do.
For a long list read once, `{{ }}` or `//templstack:static` costs nothing
extra in a page the server renders; on a navigation a view renders, its whole
result reaches the browser.

## Pending, Failed, Refresh

`res.Pending()` is true while a request of the name waits or is under way,
debounce included; `res.Failed()` is the text of the last failure of the
name (`status 500`), empty after a success. Both are per name, shared by all
of its sets, as for procedures and shards; on the server they are `false`
and `""`. A failed set keeps what the page shows and is not asked for again
on its own: `res.Refresh()` in a handler asks again for every set the page
shows, which makes the retry button:

```templ
<p hidden?={ listPosts.Failed() == "" }>{ listPosts.Failed() } <button { on.Click(func() { listPosts.Refresh() })... }>Retry</button></p>
```

A newer request of a set supersedes an older one's answer. A request that got
no answer at all (its fetch failed, as Chrome's `net::ERR_NETWORK_CHANGED`
does when an interface of the machine changes) is sent again as a shard's is
(`docs/shards.md`, Request state): after 100 ms, backing off, up to five
times, while a set of it is still the latest of its entry; meanwhile
`Pending()` stays true and `Failed()` keeps its value. Only then does it fail
with `network`; an answer of any status is never sent again. A request not
read whole within 30 s, resends included, or the resource's `ui.TimeLimit`,
fails every set of it with `timeout` as with `network`
(`docs/timelimits.md`). The page keeps up to 256 sets per name that nothing shows, so going
back to an earlier search reads from the page; a refreshed set nothing
shows is dropped.

## After a mutation

`cx.Refresh(res)` in a procedure or a form names the resource in the answer
(`X-Templstack-Resources`); the browser asks again, once per name, for every
set the page shows. A call or submission that fails or redirects refreshes
nothing; `cx.RefreshPage` wins. Declared with `ui.Refreshes(res)`
(`docs/singleflight.md#resources`), the sets the page shows, 32 at most,
go with the call or submission and its answer carries their new results:
no second request. Only the sets that did not ride cost one.

## Live

```go
var queue = ui.NewResource1("queue.rows", func(cx *ui.Cx, room string) ([]RowView, error) {
	return rooms.Snapshot(cx, room), nil
}, ui.Live()) // or ui.Live(ui.Audience(accountOf), ui.Reconnect(5*time.Second))

ui.Invalidate(queue)               // every open page that shows queue asks again
ui.InvalidateFor(queue, accountID) // only the pages of that audience
```

A page that shows a live resource where the browser follows it lists its
name on the page's one live connection, beside its live shards and server
events (`docs/liveshards.md`). `ui.Invalidate` and `ui.InvalidateFor`, the
calls of live shards, write a frame that names the resource and a
generation, never data; each page that shows it then sends one ordinary
`POST /_templstack/resource/NAME` with every set it shows, through the
resource's middleware and function with the visitor's current session. The
first value rides in the page as for any followed read; the page's table
also holds the generation read before the function ran (member `l`), so a
change during the render is never missed. A hidden page holds no
connection: shown again, it lists the generations it holds and asks once
for each resource that moved.

The refresh a frame causes is quiet: `Pending()` does not show it,
`Failed()` and `templstack:error` report a failure. One is under way per
name at a time; frames meanwhile ask once more after it, and so does a
mutation's refresh of the name (`ui.Refreshes`): the newest request wins
and no two of a name run at once. A frame while a mutation that rides the
name is under way waits for its answer (below). A layout that shows a live resource stays
on screen across a navigation on a page that names its visitor: its value
counts in the frame digest by name and arguments only (`docs/layouts.md`),
and a destination of another generation makes the page ask again for the
sets its table did not bring.

What an invalidation costs: one request per viewing page, through the
middleware and the function. A queue that changes once a second with 500
pages on it, without an audience, is 500 frames (about 22 KB/s), 500
requests, 500 middleware runs and 500 function runs a second, and 500 times
the result's size out: let the function return a snapshot it keeps in
memory rather than query a database per run. The 100 ms rule of live shards
holds per resource and per audience (10 requests a second per page at
most). `ui.Audience` cuts the cost to the pages that care when the data
belongs to the visitor (my inbox, the room of my session); the audience
comes from the visitor, never from the arguments, so an invalidation asks
every page for all the sets of the name it shows: a resource whose
arguments select shared data (rooms chosen by URL) refetches on every
page that shows any room. Code a visitor can trigger must not invalidate
per call without its own rate limit; a connect runs the resource's
middleware once per listed name with an empty body, so a rate limiter
there counts connects too. `examples/live_resource` shows a shared counter.

A mutation that does both, `cx.Refresh(res)` with `ui.Refreshes(res)` for
the caller and `ui.Invalidate(res)` for everyone else, costs the caller no
request: its answer carries the riding sets with the resource's generation
read before they ran (`docs/singleflight.md#resources`), which the page
then holds, so the frame of the mutation's own invalidation asks nothing.
A frame that reaches the page while such a call or submission is under
way waits for its answer: one of the answer's generation asks nothing,
any other (another change, or one during the riding reads) asks once for
every set shown, also after a failure. An invalidation held back by the
100 ms rule frames after the riding reads: the caller asks once more,
never keeps a stale value.

A live shard is still the tool for markup the browser cannot render
(another package's components, user HTML, scripts) and for a heavy list
cheaper as HTML; both share the connection, the generations, audiences,
rate rule and the limit of 64 names a page lists.

## The request a resource sees

In a render inside a page, `cx.Request()` is the page's request, its `GET`;
on the wire it is the endpoint's, `POST /_templstack/resource/NAME`, with
another URL and no path values. A page data request, which a view
navigation sends (`docs/pageviews.md`), gives each read that endpoint
request too, not the page's. Pass what the function needs of the page's URL
as arguments. The
same holds when the resource rides in a mutation's answer and for a live
resource's `Audience` function at connect. Inline in a page's render the
resource also sees what the page's chain stored: do not rely on that; a
resource may rely only on what its own directory's middleware provides. The
middleware is the resource's own, that of the package that created it; a
render never runs a second chain, so a page reads a guarded resource only
when its own request ran that middleware.

## Security

A resource is public to whoever can call its endpoint, like a procedure:
its middleware is its guard, and its function checks what the visitor may
read. Its arguments are the visitor's, also when a page passed them on first
render: the endpoint answers any. Clamp and check them in the function.
What travels: everything the endpoint answers, and in a page the consumer
reads' arguments and results. `uitest.Embedded` and a search of the page
body show it. The endpoint takes 1 to 32 argument sets per POST, runs them
in order with a `Cx` each and logs each failing set once, so one POST may
write 32 records; the body is limited to 1 MiB and a value to 100000
elements, a result has no size limit. A render reads a resource of a guarded
package only behind that package's middleware, which ran for the page's
request, not the endpoint's: a middleware that decides by the path can admit
one and refuse the other, so decide by the visitor. A check in the page or a
layout covers no resource. The framework applies **no rate limit** of its own: put
one in the resource's middleware. Do not call `ui.Invalidate` in a
resource: a visitor could make every page of a live shard or resource ask
again, 32 times per request. A live resource's name on the connection tells
whoever passes its middleware that it exists and when it changes; unknown,
not live and refused names look alike. `docs/security.md` lists the checks every endpoint has, `docs/securityanswers.md` the order they run in.

A POST to a page's URL with `X-Templstack-Data: 1`, the page data request
(`docs/pageviews.md`), off until `ui.ServerNavigation(false)` turns it on, is a
batch of endpoint calls: a route tree's page with a view answers the results
of the reads its body names. It passes the checks
of a resource request that read no body (403 cross-site, cross-origin or
without `X-Templstack-Request: 1`, 412 another build, 415 not JSON), then
the page's middleware, which may read the body, bounded at 1 MiB; behind it
the body is read (413 over 1 MiB, 400 for an empty body, more than 32
reads, a read twice, bad arguments or a resource the page may not read), so
a visitor the page's guard refuses learns nothing of what the page reads;
then each
resource's own middleware, run against the request its endpoint would get,
built from the request as it reached the page's middleware (values a wrapper
around `Handler()` put into its context, and a deadline it set, are there;
nothing the page's own chain stored is: context values, deadlines, header
edits), which a refusal there answers for the whole request. A data request naming
N resources runs their middleware N times, as N endpoint calls do: a rate
limiter there should count it as N calls (a header line those runs add
alike, a session's `Set-Cookie`, goes out once). Its arguments are the
visitor's, as at the endpoint: authorise them in the function. It publishes
nothing the endpoint would not answer the same visitor. No page function,
layout or render runs.

A resource's middleware may refuse or redirect before `next`, which answers
the whole request. What it writes to the status or the body after `next`
returned, once the read answered, is dropped and logged once (`WARN`), at the
endpoint, in a batch and for a read that rides; header lines it adds go out. A
cookie added inside a wrapper's `WriteHeader` or `Write` hook is sent at the
endpoint, which writes the items through the wrapper, and not in a batch,
which writes them after every chain returned: set cookies from the page's
middleware or a procedure, never from a read's chain (`docs/middleware.md`).

## Testing

```go
c := uitest.New(t, Handler())
page := c.Get("/")
rows, ok := uitest.Embedded[[]PostRow](page, listPosts, "", 1) // carried, decoded
fetched := uitest.Value[[]PostRow](c.Resource(listPosts, "", 1)) // through the endpoint
if strings.Contains(page.Body, "staff only") { t.Error("a staff note is in the page") }
a := c.Call(addPost, "Fresh")
_ = a.Refreshes(listPosts) // the answer names the resource
```

`Embedded` reports `false` for a read the browser does not follow. A set
that failed reads as its status on the answer (`c.Resource(r, "x").Status`).

## Limits

| Left out | Instead |
| --- | --- |
| A resource's result inside a mutation's answer without `ui.Refreshes`, or beyond 32 sets | `cx.Refresh`: one request per name after the answer |
| An invalidation of one set of arguments | `ui.InvalidateFor` by audience; each page asks again for all its sets of the name |
| `Pending`/`Failed` per set | per name |
| A cache that outlives the page | the page's cache, 256 unshown sets per name |
| A read in a component a block calls | carried only when the block reads it itself |
| A batch function taking every set at once | one call of the function per set, in one request |
