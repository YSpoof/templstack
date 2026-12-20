## MODIFIED Requirements

### Requirement: Back and forward between URL states
Back or forward to an entry of the page on screen that differs from the
current URL only in the page's URL-state keys, none of them a render key
(requirement "Render keys"), SHALL set each such signal from the entry's URL
(its initial value when absent or invalid), restore the entry's scroll
position, and fetch nothing. An entry that differs in a render key SHALL be
shown as any navigation in place to the same page.

#### Scenario: Back to the previous page number
- **WHEN** a visitor on `/posts?page=2`, reached by a link from `/posts`, goes back
- **THEN** `page` is 1, the shards that take it render again, and the page itself is not fetched

#### Scenario: Back over a render key
- **WHEN** a visitor on `/a`, whose key `page` is a render key, follows a link to `/a?page=2` and goes back, under the History driver and under the Navigation API driver
- **THEN** the address is `/a`, the page was requested for `/a?page=2` and again for `/a`, and the body is the one answered for `/a` (`browser/test/navigate.renderKeys.test.mjs`: `history: back over a render key change shows the earlier page again`, `api: back over a render key change shows the earlier page again`)

### Requirement: Links that change only URL state
A link or GET form followed in place whose destination has the page's path,
no fragment, and differs from the current URL only in the page's URL-state
keys, none of them a render key (requirement "Render keys"), SHALL add a
history entry (or replace it when asked), set the signals from the
destination, keep the scroll position, fetch and prefetch nothing, and fire
`templstack:navigate`. Any other destination SHALL be navigated as before.

#### Scenario: Pager link
- **WHEN** a visitor on `/posts` clicks `<a href="/posts?page=2">`, and `/posts` declares `page` and reads it only where the browser follows it
- **THEN** the address is `/posts?page=2`, `page` is 2, a history entry was added and no request for `/posts?page=2` was made (`browser/test/navigate.urlstate.test.mjs`: `history: a link that changes only URL state sets the signal, adds an entry and fetches nothing; back sets it again`, and `api: ...`)

#### Scenario: Another parameter
- **WHEN** the link is `/posts?page=2&tag=go` and `tag` is not declared
- **THEN** the destination is fetched and shown as for any link

#### Scenario: A render key beside a followed key
- **WHEN** the page `/a` declares `page` as a render key and `add` as a presence flag every read of which is followed, and a visitor follows a link to `/a?add=`
- **THEN** the signal `add` is true, the address is `/a?add=` and nothing was fetched, under both drivers (`browser/test/navigate.renderKeys.test.mjs`: `history: a link that changes a followed key alone beside a render key fetches nothing`, and `api: ...`)

### Requirement: Go and Replace to URL state
`ui.Go` and `ui.Replace` to a destination that differs from the current URL
only in the page's URL-state keys, none of them a render key (requirement
"Render keys"), SHALL set the signals from the destination without a fetch,
adding or replacing the history entry, and SHALL resolve as any navigation
shown.

#### Scenario: Next page from a handler
- **WHEN** a handler on `/posts` runs `ui.Go("/posts?page=2")` and `/posts` declares `page`, which it reads only where the browser follows it
- **THEN** `page` is 2, a history entry was added and no request for the page was made (`browser/test/navigate.urlstate.test.mjs`: `history: ui.Go to a URL-state change sets the signal without a fetch`, and `api: ...`)

## ADDED Requirements

### Requirement: Render keys
A key of URL state that the page reads where the browser does not follow it
SHALL be a render key. The generator SHALL decide it: the key of a `Query` or
`QueryFlag` call with a constant key, declared by a `{{ }}` statement, is a
render key when its signal's `Get` is called, outside function literals and
outside the markers (`@Text`, `@Effect` and the like, whose arguments follow
their state), in a `{{ }}` statement outside every block (`{{ n := page.Get()
}}`, a resource read's argument as in `{{ list := posts.Get(ctx, page.Get())
}}`, the initial value of another signal as in `{{ shown := State(ctx,
open.Get()) }}`, a term that a function literal captures later as in `{{ term
:= q.Get() }}`) or in a component's argument outside every block
(`@Pager(page.Get())`); a title computed from such a value is one more reading
of it. A key whose every read the browser follows (a text, an attribute, a
block, a `Derived`, a handler, the signal given to a component or a shard) SHALL
NOT be one. The generator SHALL write a render key's `Query` or `QueryFlag`
call in the server's generated code as `templstackref.RenderKey(...)`, whose
signal's binding carries the member `"render"` after the initial value (after
`"flag"` for a presence flag), and the page's view SHALL declare it with
`$.query(b, key, type, initial, true)` or `$.queryFlag(b, key, true)`, so a
page the server rendered and one the browser rendered treat a key alike. The
browser SHALL accept the words `flag` and `render` after a URL-state binding's
initial value in that order, each once, and refuse any other form (a console
error, the signal not bound), as it refuses a malformed binding. A render key
SHALL stay URL state (the key space, the write-back and the initial value are
as for any key) but SHALL NOT be one of the keys whose change alone is "a
change of URL state alone": wherever these specifications say a navigation
changes only URL state or only the page's URL-state keys, a render key is not
counted. These limits stand: a read in a block that stops counts as followed;
a read through a `Derived` or through a signal given to another template is not
traced; a statement of a layout read with a reused frame is not rendered again;
and a field bound to a render key leaves the reads of statements stale until a
navigation.

#### Scenario: Reads that make a render key
- **WHEN** a route tree has a page that reads `page` in `{{ list := items.Get(ctx, page.Get()) }}`, a page that reads it in `{{ n := page.Get() }}` and in a text, and a page that gives `page.Get()` to a component outside a block, reads `open` in `State(ctx, open.Get())` and `q` in `{{ term := q.Get() }}` captured by a function literal
- **THEN** the generated server code writes `templstackref.RenderKey(Query(ctx, "page", ...))` three times, `RenderKey(QueryFlag(ctx, "open")` once and `RenderKey(Query(ctx, "q", ...))` once, and the views declare `page` three times, `open` and `q` with `true` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys`: `Statement`, `Both`, `Given`)

#### Scenario: Reads that follow
- **WHEN** a page reads `page` and `open` only in a text, in the condition of an `if`, in a `Derived` and in a handler
- **THEN** neither key is written with `RenderKey` and neither view declaration carries `true` (`internal/templgen` `TestRenderKeys`: `Markup`)

#### Scenario: The binding
- **WHEN** the server renders `ref.RenderKey(rx.Query(ctx, "page", 1))` and `ref.RenderKey(rx.QueryFlag(ctx, "add"))` on `/?page=3`, and the same call around `rx.State(ctx, 1)`
- **THEN** the entries' bindings are `["q","page","1","render"]` and `["q","add",false,"flag","render"]`, and the state's entry has none (`rx` `TestRenderKeyEntriesCarryRender`)

#### Scenario: The binding is checked strictly
- **WHEN** a signal table binds `["q","page","1","render"]`, a flag `["q","open",false,"flag","render"]`, and then `["q","a","","render","flag"]`, `["q","b","","render","render"]` and `["s","c","render"]`
- **THEN** the first two are bound, `page` and `open` are URL-state keys but not state keys (keys whose change alone renders nothing), and three console errors report the others (`browser/test/runtime.urlstate.test.mjs`: `a render key binds in Query's key space, checked strictly, and is no state key`)

#### Scenario: A view declares a render key
- **WHEN** a page's view declares `page` with `$.query(b, "page", "i", 1n, true)` and `sort` without the flag, and the page is rendered by the browser for `/a?page=2`
- **THEN** `page` is bound as URL state and is not a state key, `sort` is (`browser/test/blockIsland.renderKey.test.mjs`: `a view's render key: a navigation that changes it renders the page again for the new address; a followed key changes alone`)

### Requirement: A navigation that changes a render key shows the page
A link, a GET form, `ui.Go`, `ui.Replace`, back or forward to an address of
the page on screen that changes a render key, alone or with other URL state,
SHALL be an ordinary navigation in place to the same page, as between two
addresses of one page with other path parameters: the page SHALL be fetched
from the server, or rendered by its view, for the new address, with its reads
and its head (the title too), under the pending mark and after the leave
guard's question, scrolled to the top unless the link says
`data-templstack-noscroll`, and `templstack:navigate` SHALL fire with the
swap and the renderer it had. A page whose every changed key is followed SHALL
stay a change of URL state alone. A change of the signal of a render key by
`Set`, from a handler or a bound field, SHALL write the address as for any key
and SHALL render nothing and fetch nothing, add no history entry, so a search
field keeps its focus while the visitor types. Both drivers SHALL behave alike.

#### Scenario: A link
- **WHEN** a visitor on `/a`, whose `page` is a render key, follows a link to `/a?page=2`, under the History driver and under the Navigation API driver
- **THEN** the address is `/a?page=2`, one request was made for `/a?page=2`, a second history entry exists, the body and the title are those answered for it, and `templstack:navigate` fired once with `swap` `body` and `render` `server` (`browser/test/navigate.renderKeys.test.mjs`: `history: a link that changes a render key shows the page again with its title, and announces it`, and `api: ...`)

#### Scenario: A render key and a followed key at once
- **WHEN** the visitor follows a link to `/a?page=2&add=`, where `add` is a followed flag
- **THEN** the page is fetched for `/a?page=2&add=` and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: a link that changes a render key and a followed key at once shows the page again`, and `api: ...`)

#### Scenario: A GET form
- **WHEN** a GET form to `/a` submits the field `page` with `4`
- **THEN** the default is prevented, the page is fetched for `/a?page=4` and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: a GET form that changes a render key shows the page again`, and `api: ...`)

#### Scenario: A view renders the page again
- **WHEN** a page rendered by its view in the browser has `page` as a render key and `sort` as a followed key, and navigations go to `/a?page=3`, then `/a?page=3&sort=new`
- **THEN** the first is one request to `/a?page=3` whose reads get the query `page=3` and the page shows `3`; the second makes no request, shows `new` for `sort` and announces `swap` `none` (`browser/test/blockIsland.renderKey.test.mjs`: `a view's render key: a navigation that changes it renders the page again for the new address; a followed key changes alone`)

#### Scenario: Set of a render key
- **WHEN** the signal of the render key `page` is set to 3 on `/a`, as a handler or a bound field does
- **THEN** 300 ms later the address is `/a?page=3`, no request was made and history holds no new entry, under both drivers (`browser/test/navigate.renderKeys.test.mjs`: `history: a change of a render key's signal writes the address and fetches nothing`, and `api: ...`)

### Requirement: The generator warns of a Set of a render key
The generator SHALL warn, at each call of `Set` or `SetOptimistic` of the
signal of a render key in the template that declares it, `NAME.Set changes URL
state "KEY", which this page reads where the browser does not follow it (READ):
the address changes but the page is not rendered again; link to the address
instead (a link, a GET form or ui.Go render the page for it), or read NAME
where the browser follows it`, READ being the first read of the key the browser
does not follow. Generation SHALL still succeed. A `Set` of a key whose every
read is followed SHALL NOT warn.

#### Scenario: A handler sets a render key
- **WHEN** a page reads `page.Get()` in a statement and a text and a handler calls `page.Set(2)`
- **THEN** the warning at the call is `app.templ:52:30: page.Set changes URL state "page", which this page reads where the browser does not follow it (page.Get()): the address changes but the page is not rendered again; link to the address instead (a link, a GET form or ui.Go render the page for it), or read page where the browser follows it`, and the handler of a page that reads its key only where the browser follows it, `page.Set(page.Get() + 1)` in `Markup`, has none (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)
