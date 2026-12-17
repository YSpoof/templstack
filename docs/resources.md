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
| Markup that follows browser state with no server data | a block (`docs/structure.md`) |

A resource moves data, a shard moves HTML. A shard can read a resource; its
answer then carries the result too.

## Declaring

`ui.NewResource0` to `ui.NewResource3` take a name, a function
`func(cx *ui.Cx, a A, ...) (T, error)` and options. Declare them as
package-level variables. Names are unique in a program across procedures,
streams and resources; the arguments and the result have the types of
procedures. `ui.Debounce(d)`, 1 ms to 10 s, is the one option: the browser
waits for a pause of `d` in the changes of the arguments before it asks.

A resource read in the Go function of a page mounted with `ui.Page` (not in
its templates) runs once more per form POST to that page: the form's check
that the path names a page runs the page function, which may return
`NoPage` after reading its data, and once more for a submission answered
with the page again (422). Read resources in the templates, or keep those
of the page function cheap.

A returned error is a failure, logged, status 500. `cx.Fail(status)` chooses
a status, `cx.Redirect(to)` redirects, as in a procedure. A resource only
reads: `cx.Emit`, `cx.Refresh`, `cx.RefreshPage`, `cx.Stay`, `ui.SetCookie`,
`ui.Flash`, `ui.Flashed`, `ui.StartSession`, `ui.EndSession` and
`ui.SnapshotVisitor` panic in its function, in a render and on the wire
alike. Reading cookies and the session is fine.

## Where Get may stand

| Place | Server | Browser |
| --- | --- | --- |
| `{ expr }`, an attribute, `Class`, `Style`, `Attr` | runs the function | follows it; the page carries the read |
| an `if`, `for` or `switch` header, or anywhere in its body | runs the function | the block renders again; carried |
| `Derived(ctx, expr)`, `@Effect`'s value | runs the function | the derived value or effect runs again; carried |
| `{{ x := res.Get(ctx, a) }}` outside a block | runs the function | nothing: a server-only value |
| a structure after `//templstack:static` | runs the function | nothing |
| a component's argument outside a block, `@List(res.Get(ctx))` | runs the function | nothing, and a warning |
| a handler, an `Effect`'s function | does not run | waits for the server when the page holds no value |
| Go code during a render | runs the function | - |
| Go code outside a render | panics: call the function itself | - |

On the server `Get` runs the function inline, once per render for the same
arguments: a page, its layouts and the shards placed in it share one run.
A failure ends the render at any depth, as `ui.Fail` or `ui.Redirect`:

| The function | The page |
| --- | --- |
| returns a value | renders |
| `cx.Redirect(to)` | 303, as `@ui.Redirect(to)` |
| `cx.Fail(404)` | 404 with the nearest error page, not logged |
| returns an error, panics, `cx.Fail(200)` | 500 with the error page, logged with the resource's name |
| a resource of a guarded package, on a page whose request did not run that middleware | 500, logged: read it on a page behind that middleware |

The first argument is the component's `ctx`; another context is refused.
The expression rules are those of `docs/expressions.md`: in a handler, a read
inside a nested function literal or inside a called function is refused.

A read in a reactive expression, a derived value or a block is state for the
generator, so an expression that reads a resource follows it whatever its
arguments: `{ stats.Get(ctx) }` follows `cx.Refresh(stats)` too.

In the browser, a read whose set has no value yet keeps what the binding
shows and asks for it; the binding updates when the answer lands. Several
reads of one set send it once, and the sets a name misses in one update go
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

A component given a resource's value renders it once:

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
template shows. Return a view type per resource with what the page shows
(`PostRow`, not the database row with its staff note). A block's check of
the fields it shows (`docs/structure.md`) does not cover a resource's result:
reading it where the browser follows it publishes it.

The generator warns, once per resource and file, when a followed resource's
result holds an exported field the file never reads: a selector in the
file or in a function of the package it calls counts, and so does a result
handed whole to a call in a handler. It only warns, since you may want the
data in the browser:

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
extra.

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

A newer request of a set supersedes an older one's answer; nothing retries on
its own. The page keeps up to 256 sets per name that nothing shows, so going
back to an earlier search reads from the page; a refreshed set nothing
shows is dropped.

## After a mutation

`cx.Refresh(res)` in a procedure or a form names the resource in the answer
(`X-Templstack-Resources`); the browser asks again, once per name, for every
set the page shows. A call or submission that fails or redirects refreshes
nothing; `cx.RefreshPage` wins. `ui.Refreshes` (`docs/singleflight.md`)
carries shards only: a resource always costs the second request.

## The request a resource sees

In a render, `cx.Request()` is the page's request; on the wire it is the
endpoint's, `POST /_templstack/resource/NAME`, with another URL and no path
values; a page data request is such a request too. Pass what the function
needs of the page's URL as arguments. The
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
package only behind that package's middleware, so a page never shows what
the endpoint refuses. The framework applies **no rate limit** of its own: put
one in the resource's middleware. Do not call `ui.Invalidate` in a
resource: a visitor could make every page of a live shard render again, 32
times per request. `docs/security.md` lists the checks every endpoint has.

A POST to a page's URL with `X-Templstack-Data: 1`, the page data request
(`docs/pageviews.md`), off until `ui.ServerNavigation(false)` turns it on, is a
batch of endpoint calls: a route tree's page with a view answers the results
of the reads its body names. It passes the checks
of a resource request (403 cross-site, cross-origin or without
`X-Templstack-Request: 1`, 412 another build, 415 not JSON, 413 over 1 MiB,
400 for an empty body, more than 32 reads, a read twice, bad arguments or a
resource the page may not read), then the page's middleware, then each
resource's own middleware, run against the request its endpoint would get,
built from the request as it arrived (nothing the page's middleware stored
reaches it), which a refusal there answers for the whole request. A data request naming
N resources runs their middleware N times, as N endpoint calls do: a rate
limiter there should count it as N calls (a header line those runs add
alike, a session's `Set-Cookie`, goes out once). Its arguments are the
visitor's, as at the endpoint: authorise them in the function. It publishes
nothing the endpoint would not answer the same visitor. No page function,
layout or render runs.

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
| A resource's result inside a mutation's answer (single flight) | `cx.Refresh`: one request per name after the answer |
| A result that follows other visitors' changes (`ui.Invalidate`) | read it in a live shard, or refresh on `on.Interval` |
| `Pending`/`Failed` per set | per name |
| A cache that outlives the page | the page's cache, 256 unshown sets per name |
| A read in a component a block calls | carried only when the block reads it itself |
| A batch function taking every set at once | one call of the function per set, in one request |
