## MODIFIED Requirements

### Requirement: Render keys
A key of URL state whose signal has a use the browser does not follow SHALL be
a render key. The generator SHALL decide it: the key of a `Query` or
`QueryFlag` call with a constant key, declared by a `{{ }}` statement (`{{ page
:= Query(...) }}` or `{{ var page = Query(...) }}` alike), is a render key
unless EVERY use of its signal is one the browser follows. The browser follows
a use inside a function literal (a handler, an `Effect`'s function) or a
marker (`@Text`, `@Effect`, a bound attribute, a `Derived` and the like, whose
arguments follow their state), inside a block the browser renders again, the
signal given to a shard placement (the server renders the shard again when it
changes), and the signal given to a component of the same package whose own
uses of the parameter are all followed, judged the same way through the
components that pass it on. A use that makes a render key: a `Get` in a `{{ }}`
statement outside every block (`{{ n := page.Get() }}`, a resource read's
argument as in `{{ list := posts.Get(ctx, page.Get()) }}`, the initial value
of another signal as in `{{ shown := State(ctx, open.Get()) }}`, a term that a
function literal captures later as in `{{ term := q.Get() }}`) or in a
component's argument outside every block (`@Pager(page.Get())`); the signal
given to a component that does not follow every use of its parameter
(`@Pager(page)` whose body reads it in a statement, also through a component
that passes it on), or to a component of another package, a method or a
component value, which the generator cannot read and counts as a render key;
any other use outside function literals and markers and outside every block,
as an argument of a helper (`offset(page)`) or a method value (`page.Get`); a
function literal called during the render, which runs there: one called at
once (`{{ m := func() int { return c.Get() }() }}`) or through a local
variable declared in a statement (`{{ f := func() int { return c.Get() } }}`
then `{{ n := f() }}`), in a statement or a component's argument outside every
block, whose body names the signal (a handler's literal, which the render does
not call, stays followed); a function literal given to a helper, inline or by
its local variable's name, which may call it there (`{{ n := twice(func() int {
return c.Get() }) }}`, `{{ n := twice(f) }}`), and a literal another literal's
body names, each followed once; only the calls that keep a literal for later do
not count, those of package `on` (a handler) and a component's, whose literal
is treated as a handler, and `ui.OncePerRequest`'s function runs during the
render and counts. A literal such a call keeps for later is kept the same
written inline or given by the name of a local variable: the call does not
read it during the render and it makes no render key, unless a statement
calls the variable too (`{{ h() }}`), which runs it; a use of a value `Derived` from the key that is one
of these, also through a second `Derived`; a read inside a block that stops (a block the browser does
not render again, which only the server renders); and a title computed from
such a value, which is one more use of it. A `Peek` of the signal, or of a value
`Derived` from it, SHALL be no use that makes a render key, in a `State`'s
seed, a helper's argument or a `Derived`'s expression alike, and a `Derived`
that only peeks follows nothing: a key whose every other use is followed is no
render key. Only the signal `Peek` is called on is not followed: what its
receiver reads on the way (`rows[p.Get()].Peek()`) is an ordinary use
(requirement "Peek reads a value without following it"). The
generator SHALL write a render
key's `Query` or `QueryFlag` call in the server's generated code as
`templstackref.RenderKey(...)`, whose signal's binding carries the member
`"render"` after the initial value (after `"flag"` for a presence flag), and
the page's view SHALL declare it with `$.query(b, key, type, initial, true)` or
`$.queryFlag(b, key, true)`, so a page the server rendered and one the browser
rendered treat a key alike. A render key SHALL reach a page the server
rendered also when no markup reads its signal: `RenderKey` SHALL hold the
signal for the page's signal table, which SHALL then carry its entry with the
binding and the word `"render"` (a page with no render key gains no bytes),
and the runtime SHALL bind such entries before it walks the page, on a first
load and on a region the server rendered, so that the registry holds the key
as a view's declaration does and the links read its declared default: the
runtime SHALL mark the links of the document (requirement "Which links are
current" in `client-navigation`) once every key of the page is bound, on a
first load and on a body swap, after the page's and the region's held render
keys are bound (a page whose region the runtime skips binds its held keys with
the page's context before the marks). The entries of the page region (identities of its scope, `"0:"` and
`"0."`) SHALL be bound with the region's context, the others with the page's:
on a first load by `startRegion` for the region's, on a swap of the region or
a `RefreshPage` by `bindRegion`, so that the region's release ends its keys
and, after a navigation in place to another address of the same page, the key
is bound to the new region's signal, and a later write of another key keeps
the new value (`page=2`) on the address, as the old region's signal wrote
nothing any more. The browser SHALL accept the words `flag` and `render` after a
URL-state binding's initial value in that order, each once, and refuse any
other form (a console error, the signal not bound), as it refuses a malformed
binding. A render key SHALL stay URL state (the key space, the write-back and
the initial value are as for any key) but SHALL NOT be one of the keys whose
change alone is "a change of URL state alone": wherever these specifications
say a navigation changes only URL state or only the page's URL-state keys, a
render key is not counted. A navigation that changes a render key is a
navigation in place that shows the page as a fresh load shows it, but for what
it keeps (requirement "A navigation that changes a render key keeps the page's
`State`"): the page's `State` that is the same one, an open dialog or popover
and the focus, by `id`; it resets the rest, refs, effects, `on.Mount`, a
half-typed field that is not bound and the `State` of the shards inside the
page; a change of a key whose every use is followed keeps everything. These limits stand: a
signal given to a component of another package is conservatively a render key;
`Set` or `Bind` of the signal inside a component that received it does not
warn; a `State` seeded from a key with `Get` (also through a `Derived`, or in
a component that is given it) makes it a render key, even when an `Effect`
keeps that `State` current, as the generator does not match effects to seeds;
a statement of a layout read with a reused frame is not rendered again;
and a field bound to a render key leaves the reads of statements stale until a
navigation (the generator warns of it, requirement "The generator warns of a
field bound to a render key"); a component that calls a function parameter
during its render is not traced (a literal given to a component counts as a
handler).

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

#### Scenario: Every use of a signal is judged
- **WHEN** a route tree has a page that gives `pager` to a component that reads it in a statement (`{{ cur := page.Get() }}`) and `outer` to a component that passes it on to that one, a page that reads `off` in `offset(off)` as a resource's argument and `m` as the method value `m.Get`, a page that reads a value `Derived` from `d` in a statement and one `Derived` twice from `e` in a statement, a page that reads `s` in an `if` whose body holds a `<script>`, which stops the block, a page that declares `v` with `{{ var v = Query(ctx, "v", 1) }}` and reads it in a statement, and a page that binds a field to `bq` and reads it in a statement
- **THEN** the generated server code writes `templstackref.RenderKey(Query(ctx, ...))` for `pager`, `outer`, `off`, `m`, `d`, `e`, `s`, `v` and `bq`, in that order, and the page's view declares each with `true` and no other (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/uses.templ`: `Passed`, `Helper`, `Derive`, `Stopped`, `VarDecl`, `Bound`)

#### Scenario: Uses the browser follows
- **WHEN** a page gives `shown` to a component that shows it in a text, `card` to a shard placement, and reads a value `Derived` from `f` in a text only
- **THEN** none of the three is a render key (`internal/templgen` `TestRenderKeyUses`: `Passed` and `Derive` of `testdata/renderkeys/uses.templ`)

#### Scenario: Keys that are peeked
- **WHEN** a page peeks `p1` in a `State`'s seed, `p3` in a helper's argument there and `p4` in a `Derived` read in a statement, and reads `p2` with `Peek` in a seed and with `Get` in a statement
- **THEN** of these four only `p2` is written with `templstackref.RenderKey` on the server and listed as a render key, with the use `p2.Get(), a read in a statement`; the `Set` of `p2` warns and those of `p1`, `p3` and `p4` do not (`internal/templgen` `TestRenderKeyPeek`, `TestRenderKeys`, `testdata/renderkeys/peek.templ`: `Peeked`, `renderkeys.golden`)

#### Scenario: A peeked receiver's own reads
- **WHEN** a page seeds `s5` with `rows[p5.Get()].Peek()` and `s6` with `pick(rows, p6.Peek()).Peek()`, `rows` being a slice of `State` signals, and a handler calls `p5.Set(1)` and `p6.Set(0)`
- **THEN** `p5` is written with `templstackref.RenderKey` and listed with the use `p5.Get(), the seed of State s5`, and its `Set` warns with the way out of a seed; `p6` is no render key and its `Set` does not warn (`internal/templgen` `TestRenderKeyPeek`, `TestRenderKeys`, `testdata/renderkeys/peek.templ`: `Peeked`, `renderkeys.golden`)

#### Scenario: A dialog opened by its address
- **WHEN** a page seeds `shown` with `shownDialog(add.Peek(), rename.Peek())` from the keys `add` (a presence flag) and `renameModel`, and an `Effect` over `rename.Get()` sets `shown`, and a handler calls `rename.Set("")` and `add.Set(false)`
- **THEN** neither key is a render key, no `Set` warns, and no key is listed for the page (`internal/templgen` `TestRenderKeyPeek`, `testdata/renderkeys/peek.templ`: `Dialog`)

#### Scenario: A search that keeps the last settled view
- **WHEN** a page binds a field to `Query(ctx, "search", "")` with `Bind`, derives `v` from a resource read of the key, and gives `v` to `Results`, which seeds a `State` with `v.Get()` and keeps it current with an `Effect`
- **THEN** `search` is a render key, listed with the use `v.Get() in Results, the seed of State shown, through v, a Derived of it` at the seed's place, and the field's `Bind` warns with the way out of a seed (requirement "The generator warns of a field bound to a render key"); the same page whose `PeekResults` seeds with `v.Peek()` has no render key and no warning (`internal/templgen` `TestRenderKeyPeek`, `testdata/renderkeys/peek.templ`: `Search`, `PeekSearch`, `renderkeys.golden`)

#### Scenario: A function that OncePerRequest runs
- **WHEN** a page reads `page.Get()` in the function it gives to `ui.OncePerRequest` in a statement
- **THEN** the key is a render key (`internal/templgen` `TestRenderKeyOncePerRequest`, `testdata/renderkeys/once.templ`: `Once`)

#### Scenario: A search in a GET form beside a pager
- **WHEN** the page of recipe 3.3 reads `rq` (a search term) and `rpage` in statements, with a search in a GET form and a pager
- **THEN** both are render keys and the file generates without a warning (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/recipe.templ`)

#### Scenario: A render key no markup reads reaches the table
- **WHEN** a render of `/?page=3` calls `ref.RenderKey(rx.Query(ctx, "page", 1))` and nothing reads the signal, and another render calls `rx.Query(ctx, "page", 1)` plainly
- **THEN** the first signal table holds `"s":[[0,"i","3",["q","page","1","render"]]]` and the second table is empty (`rx` `TestRenderKeyInTheTable`)

#### Scenario: The default-value link on a fresh load
- **WHEN** a page the server rendered carries the entry `["q","page","1","render"]` in its signal table, no marker reads `page`, it holds links to `/items?page=1` and `/items?page=2`, and the address is the bare `/items`
- **THEN** `page` is bound before the walk, a URL-state key and no state key, and the link to `?page=1` is the one marked current (`browser/test/urlState.tableKeys.test.mjs`: `a render key only the signal table holds is bound before the walk: the default-value link is current on the bare address`)

#### Scenario: A link that changes a key only the table holds
- **WHEN** the same kind of page is shown by a History driver and a link to `/a?page=2` is followed
- **THEN** the page is fetched for `/a?page=2` and shown: an ordinary navigation, not a change of URL state alone (`browser/test/urlState.tableKeys.test.mjs`: `history: a link that changes a render key only the signal table holds is an ordinary navigation`)

#### Scenario: A key of the page region after a navigation in place
- **WHEN** a page the server rendered holds a render key `page` of its page region, which the signal table carries, and a visitor follows a link to `/a?page=2` (a region swap), or a link to another page of the layout (a body swap), or the page refreshes in place (`RefreshPage`), then a layout control writes another key `tab`, and the old region's signal is set to 9
- **THEN** the new region's signal is bound and holds 2, the address holds `page=2` and `tab=y`, the old signal writes nothing, and no console error says the key is bound to another signal (`browser/test/navigate.regionRenderKey.test.mjs`: `after a region swap to page 2 the new region's key is bound and another key's write keeps page=2`, `after a body swap to page 2 ...`, `after a refresh in place the region's key is the new region's`)

#### Scenario: A function literal called during the render
- **WHEN** a page reads `c1` in `{{ m := func() int { return c1.Get() }() }}` and `c2` in a literal `f` called as `{{ n := f() }}`, `c4` in a literal given to a helper `twice(func() int { return c4.Get() })`, `c5` in a literal `f5` given to it by name, `c6` in a literal `f6` that another literal `g6` calls, and a handler's literal `func() { c3.Set(c3.Get() + 1) }` reads `c3`, and a literal `func() { c7.Set(c7.Get() + 1) }` given to a component through `on.Click` reads `c7`
- **THEN** the server's generated code writes `RenderKey` for `c1`, `c2`, `c4`, `c5` and `c6` and not for `c3` and `c7` (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/uses.templ`: `Called`, the rows `c1` to `c7`, and `renderkeys.golden`)

#### Scenario: A literal kept for later, written or named
- **WHEN** a page declares `c8` and `c9`, a local literal `h8` that sets `c8` from `c8.Get()` and one `h9` that does so for `c9`, gives each to `on.Click` by name inside an `if` whose block stops (it holds a `<script>`), and calls `h9()` in a statement
- **THEN** the server's generated code writes `RenderKey` for `c9` and not for `c8`, so that a named literal given to `on.*` is kept for later as an inline one is, and a statement that calls it makes the read (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/uses.templ`: `Called`, rows `c8` and `c9`, and `renderkeys.golden`)

#### Scenario: A key of the region the runtime skips
- **WHEN** a page the server rendered carries the entry `["0:1","i","1",["q","page","1","render"]]` in its signal table, its page region's comments stand in a table, so that the runtime skips the region, and the layout's header holds a link to `/a?page=1` before it
- **THEN** the key is bound with the page's context, `page` is 1, and the header link is marked current; a navigation away swaps the body and binds the key anew, with no console error that it is bound to another signal (`browser/test/navigate.skippedRegionKey.test.mjs`: `a skipped region's render key is bound with the page, and the link holding its default is marked`, `a navigation from a page whose region was skipped swaps the body and binds the key anew`)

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
field keeps its focus while the visitor types. The address so written SHALL be
the page on screen's, under both drivers: back to that entry from another
page SHALL show its page in place, not load a document, and a change of URL
state alone after the write SHALL end a navigation under way. Both drivers
SHALL behave alike. The page so shown SHALL be what a fresh load of the
address shows in its region text, title, current-link marks and field values,
but for the page's own `State` that it keeps (requirement "A navigation that
changes a render key keeps the page's `State`") and what shows it, whether the server renders the navigation (the default) or the page's view
does (`ui.ServerNavigation(false)`), also after back and forward, the
default-value link of a key read only in statements included (requirement
"Which links are current" in capability `client-navigation`). A write of the
address that the browser refuses (`replaceState` throws) SHALL leave the page
on screen as it was, under both drivers: the address, the page the runtime
takes to be on screen and so the entries that are its own do not change.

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

#### Scenario: A fresh load of each step
- **WHEN** a visitor arrives by clicks at `/list` (`page` and `q` read in a statement), adds to the page's counter, types a note, opens a panel and expands a row, follows the pager to 2 and to 3, goes back and forward, searches with a GET form, follows the pager of the search and goes back, loads `/list?page=1` as a document, follows the pager to 2 and writes the order select (a `Query` key read in markup) to `za`; at `/wizard` (`step` read in a statement) follows steps 2, 3, goes back, forward and follows step 1; and at `/mixed` (`v` read in a text and in a statement) follows `b`, `c`, goes back, forward and follows `a`, in both navigation modes
- **THEN** after each step the region text, the title, the current-link marks and the field values, but for the elements marked `data-local`, which show the page's kept `State`, equal those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: `server` and `views`, pages `list`, `wizard` and `mixed`, steps `arrive again`, `more`, `type a list note`, `open the panel`, `expand row 2`, `pager 2`, `pager 3`, `back`, `forward`, `search e`, the GET form, `pager 2 of the search`, `back to the search`, `load page 1`, `pager 2 after the load`, `order Z to A`, `step 2`, `step 3`, `step 1`, `b`, `c`, `a`: every step compared, none skipped)

#### Scenario: A write the browser refuses
- **WHEN** a page declares `page` (followed) and `sort` (a render key), a visitor follows a link to `/a?page=2`, `replaceState` then throws a `SecurityError`, `sort` is set and its write falls due, `replaceState` works again, and the visitor goes back
- **THEN** the address stayed `/a?page=2` after the refused write, and back shows `/a` without a request: a change of URL state alone, as if no write had been tried, under both drivers (`browser/test/navigate.writerFails.test.mjs`: `history: a write of a render key that the browser refused leaves the page on screen the same: back over URL state fetches nothing`, and `api: ...`)

#### Scenario: Set of a render key
- **WHEN** the signal of the render key `page` is set to 3 on `/a`, as a handler or a bound field does
- **THEN** 300 ms later the address is `/a?page=3`, no request was made and history holds no new entry, under both drivers (`browser/test/navigate.renderKeys.test.mjs`: `history: a change of a render key's signal writes the address and fetches nothing`, and `api: ...`)

#### Scenario: Back to an entry a field wrote
- **WHEN** a field wrote `page=3`, a render key, to the address of `/a`, the visitor followed a link to `/b` and went back
- **THEN** the address is `/a?page=3`, the page is shown in place with no document load, and the body is the one of `/a?page=3` (`browser/test/navigate.renderKeys.test.mjs`: `history: back to an entry whose render key a field wrote shows its page in place`, and `api: ...`)

#### Scenario: A change of URL state after a field's write
- **WHEN** a field wrote `page=3` to the address, a link to `/b` is followed and its request is still open, and the visitor follows a link to `/a?page=3&add=` where `add` is a followed flag
- **THEN** the request for `/b` is aborted, the address is `/a?page=3&add=` and `add` is set (`browser/test/navigate.renderKeys.test.mjs`: `history: after a field wrote a render key, a change of URL state alone ends a navigation under way`, and `api: ...`)

### Requirement: The generator warns of a field bound to a render key
The generator SHALL warn, at each call of `Bind`, `BindAt`, `BindField` or
`BindGroup` whose signal is directly the signal of a render key (a bind of
another expression does not warn), `NAME is bound to a field, and URL state
"KEY" is read where the browser does not follow it (READ): typing changes the
address but the page is not rendered again, so that read keeps the old value;
read NAME where the browser follows it, or submit the field in a GET form
(name="KEY"), which renders the page again`, READ being the first use of the
key the browser does not follow. When that use is a signal given to a component
the generator does not read, the warning SHALL instead read `NAME is bound to a
field, and URL state "KEY" counts as read where the browser does not follow it,
NAME being given to COMPONENT, which the generator does not read (a component
of another package or module, a method or a component value): typing changes
the address but the page is not rendered again; give that component the values
it shows, read from NAME in this page, instead of the signal, or submit the
field in a GET form (name="KEY"), which renders the page again`. When that use
is a read in the seed of a `State` (directly, through a `Derived` or a helper,
or in a component), READ SHALL be that read (`v.Get()`, followed by `in COMPONENT` for a read in a
component) and `, the seed of a State`, and the warning SHALL end instead with `when an Effect keeps that State
current, seed it with PEEK, which the browser does not follow; or seed it with
a constant and show a Derived that chooses between the kept value and the live
one`, PEEK being that read written with `Peek` (`v.Peek()`). Generation SHALL still succeed. A field
bound to a key whose every use is followed, a `Peek` being none, SHALL NOT
warn.

#### Scenario: A field bound to a key read in a statement
- **WHEN** a page binds a field with `<input { Bind(q)... }/>` and reads `{{ term := q.Get() }}`, `q` being `Query(ctx, "bq", "")`
- **THEN** the warning at the `Bind` is `uses.templ:107:11: q is bound to a field, and URL state "bq" is read where the browser does not follow it (q.Get()): typing changes the address but the page is not rendered again, so that read keeps the old value; read q where the browser follows it, or submit the field in a GET form (name="bq"), which renders the page again` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: A field bound to a key that seeds a State
- **WHEN** a page binds a field to `q`, `Query(ctx, "search", "")`, whose `Derived` `v` seeds the `State` of `Results` with `v.Get()`
- **THEN** the warning at the `Bind` is `peek.templ:61:11: q is bound to a field, and URL state "search" is read where the browser does not follow it (v.Get() in Results, the seed of a State): typing changes the address but the page is not rendered again, so that read keeps the old value; when an Effect keeps that State current, seed it with v.Peek(), which the browser does not follow; or seed it with a constant and show a Derived that chooses between the kept value and the live one` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/peek.templ`: `Search`)

#### Scenario: A field bound to a key given to a component the generator does not read
- **WHEN** a page binds a field to `tq`, `Query(ctx, "tq", "")`, and gives `tq` to `kit.SearchBox`, a component of another package
- **THEN** the warning at the `Bind` is `once.templ:29:11: tq is bound to a field, and URL state "tq" counts as read where the browser does not follow it, tq being given to kit.SearchBox, which the generator does not read (a component of another package or module, a method or a component value): typing changes the address but the page is not rendered again; give that component the values it shows, read from tq in this page, instead of the signal, or submit the field in a GET form (name="tq"), which renders the page again` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/once.templ`: `Typed`)

### Requirement: Peek reads a value without following it
`Peek()` on a `Signal` and on a `Computed` SHALL read the value `Get()` reads
and say that the read is not to be followed (capability `reactive-expressions`,
requirement "Signals"). The generator SHALL count a `Peek` as no use of the
signal it is called on: of a key of URL state, it is no use that makes a render
key; of state, no read that a declaration from state or a `Derived` follows.
What the `Peek`'s receiver reads on the way is an ordinary read
(`rows[p.Get()].Peek()` reads `p`, `pick(rows, q.Peek()).Peek()` follows
nothing of `q`). `Peek` SHALL stand in a `{{ }}` statement outside every block
(a `State`'s seed, a helper's argument, the expression of a `Derived`), in a
function literal the template keeps for later (a handler, an `Effect`'s
function, a component's argument). The generator SHALL refuse it, as an error at the call, in
markup (a text, an attribute, a condition, a component's argument, an
`Effect`'s watched value), anywhere inside a block, and in a function literal
that markup or a block RUNS (one called in place, given to a helper, or a local
literal named there), with `CALL reads the value without following it, which a
{{ }} statement outside every block (a State's seed, a value computed once) and
a function literal (a handler, an Effect's function) are for; in markup and
inside a block, which the browser renders again from what they read, read it
with Get`, CALL being the call as written (`n.Peek()`); the error for a call in
a literal that markup or a block runs SHALL end with ` (it runs from USE at
FILE:LINE:COL)`, USE being the call or the name that runs it as written
(`f()`) and the place its own. A key that a page only peeks, in a `State`'s seed that an `Effect` over the key keeps
current, SHALL be no render key: a link, a back or a forward to another address
sets it without rendering the page again, and nothing shows a later change of a peeked value
unless an `Effect` or a handler writes it.

#### Scenario: Where a Peek is refused
- **WHEN** a template writes `n.Peek()` in a text, in an attribute, in the condition of an `if`, inside an `if` block in a statement, in a function literal called in place in a block's markup, in a local literal `f` that markup calls, in a component's argument and in an `Effect`'s watched value, and also in a `State`'s seed, in a handler's literal inside a block, in an `Effect`'s function and in a handler
- **THEN** generation fails with the message above at each of the first eight, the literal called in place with `(it runs from (func() int literal)() at peek.templ:25:21)` and the local literal `f` with `(it runs from f() at peek.templ:30:40)` at its own body, and the others are not reported (`internal/templgen` `TestErrors` case `peek`, `testdata/errors/peek/errors`)

### Requirement: The generator notes the render keys of a package
After each package it generated that has render keys, `templstack generate`
SHALL print one note line on standard error, after the package's warnings:
`DIR: note: N keys of URL state in M templates are render keys: a link, a GET
form or a history move that changes one renders the whole page again;
templstack generate -explain lists each with the use that makes it one`, DIR
being the package's directory from the working directory, N the number of its
render keys and M the number of templates that declare them (`1 key` and `is a
render key` for one, `1 template` for one). The note SHALL change neither the
exit status nor the number of warnings, and a package without a render key SHALL
get none. It SHALL be printed in the write phase, for a package the run wrote
only, so that a package a failed tree leaves unwritten gets none; `templstack
generate -mark` SHALL print it once, from the generation that follows its
marks. `templstack dev` SHALL print a package's note on the first generation of
the run and afterwards only when the package's set of render keys (its sorted
page and key pairs) changed, with the counts as they are then.

#### Scenario: A note for a package with render keys
- **WHEN** `templstack generate a b` runs over a package `a` with a key read in a statement and a key that seeds a `State` with `Get`, in one template, and a package `b` whose key seeds a `State` with `Peek` and is followed by an `Effect`
- **THEN** the exit status is 0 and standard error holds the one line `a: note: 2 keys of URL state in 1 template are render keys: a link, a GET form or a history move that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one` (`cmd/templstack` `TestRenderKeysNote`)

#### Scenario: The note in development
- **WHEN** `templstack dev` generates a package with one render key twice with no change, and then again after a second key became a render key
- **THEN** standard error holds the note for `1 key` once, and after the third generation the note for `2 keys` (`cmd/templstack` `TestDevRenderKeysNoteOnChange`)

#### Scenario: A tree left unwritten
- **WHEN** `templstack generate` runs over a route tree in which one package has a render key and another fails with `undefined: missing`
- **THEN** the exit status is 1, standard error holds the error and no note (`cmd/templstack` `TestRenderKeysNoteOnlyWritten`)

#### Scenario: Marking
- **WHEN** `templstack generate -mark` runs over a module with a page that has a render key
- **THEN** the exit status is 0 and the note is printed once, after `generating again` (`cmd/templstack` `TestMarkRenderKeysNoteOnce`)

## ADDED Requirements

### Requirement: A navigation that changes a render key keeps the page's State
A navigation that changes a render key and stays on the same page SHALL keep
the value of each `State` and `LiveState` of the page region that is THE SAME
ONE in the render it shows: a region swap that is not a refresh
(`ui.RefreshPage` SHALL be as it was) between two addresses that are equal
once every `Query` key the page binds is left out and in which the value of
some such key differs, under both drivers, rendered by the server or by the
page's view. A `State` SHALL be the same one when it is declared at the same
site, reached unconditionally, and of the same type. A site SHALL name the
place of its call in the program, written `HASH:N` (eight hexadecimal digits
and the call's order among its template's `State` calls), the same on the
server and in the view, and no two `State` SHALL share one. It is reached unconditionally when no `if`, `else`, `for` or `switch` of
any template on the path to it, at any depth of components, children or
component values, no Go control flow of a `{{ }}` statement (an `if`, `for`,
`switch`, `select` or function literal) and no Go helper makes it; the
generated code of the server and of the view SHALL say so to the render around
each such template structure that holds a `State`, a component call, the
children or a component value (`templstackref.VaryIn` and `VaryOut` on the
server, `b.vary(1)` and `b.vary(-1)` in a view), and a `State` made while that
runs SHALL be unknown, whatever its seed. A render SHALL keep the value
according to the class of the seed, which the generator decides for each
`State` and `LiveState` call and writes as `templstackref.SeedKeys(call, SITE,
KEYS...)` on the server and `$.seed(b.state(...), [KEYS...], SITE)` in a view:

- a CONSTANT seed (literals, constants, package-level variables and calls of package-level functions on such values, reading no state, parameter or local) SHALL be kept;
- a KEYED seed (it reads declared `Query` or `QueryFlag` keys with a constant key, with `Get` or `Peek`, directly or through a `Derived`, and otherwise only what a constant seed reads) SHALL be kept unless one of its keys changed in the navigation, and then start again from the new seed; a `Peek` of a key SHALL count as a read of it here;
- an UNKNOWN seed (a component's parameter, a local, a resource's value, a helper given `ctx`, a `State`'s `Peek`, any other expression) SHALL start again from its seed, as a fresh load shows it (`$.seed(..., null)` in a view, no `SeedKeys` on the server);
- a `State` whose type no signal-table entry carries, or nil, SHALL never be kept.

A render with a render key SHALL list every `State` of the page region once in
member `k` of its signal table, in render order, as `[ID, TYPE, SITE, KEYS]`:
its identity, its type, its site (`""` when the generator did not classify it),
and the keys its seed reads (`[]` for a constant seed, `null` for an unknown
one); URL state, which takes an identity too, and the `State` of the layouts and
of the shards SHALL NOT be listed, a `State` of no wire type SHALL be listed with
the type `"?"`; a render without a render key SHALL write no member `k`. The
browser SHALL read member `k` whole, and refuse the table (a console error)
for an identity twice, one not of the page region, an empty type, a site or
a key that is not a string, an entry of another length, and a member that is not
a list. A view SHALL list the same `State` in the same order with the same
types, sites and keys as the server does. When the lists of the old and the new
render do not agree, in identities, types or, where both may be kept, sites (a
`State` came or went, a component value chosen by code declares another), nothing
SHALL be kept, and in development the console SHALL say once per page `templstack:
the page PATH keeps none of its State across a navigation that changes a render
key: its State calls differ from the last render's (a State under a condition
came or went); declare its States unconditionally, before any that depend on
data`. A `State` unknown on both sides SHALL NOT make the others differ.

The kept values SHALL be in place before the new region binds, so that no
effect runs for a kept value or for one that started again, and an effect, a
reference and `on.Mount` SHALL be made anew; the text of a field that is not
bound and the `State` of the shards inside the page SHALL start again. A shard
placed in the new page region whose argument is a kept `State` SHALL ask the
server once for its content for the kept value; one whose argument started again
or was not kept SHALL ask nothing, and a shard rendered again SHALL ask by its own
follow-up. Besides the `State`, the open dialogs and popovers, by `id`, and the
focus and its selection, by `id`, SHALL stay as they are on a refresh; the
scroll SHALL go to the top unless the link says `data-templstack-noscroll`. A
navigation to another page SHALL keep none of it. After a write of URL state
(`page.Set(2)` writes the address and renders nothing) the address the
navigation changes SHALL be compared with the address as written. The kept
value of a `State` that the server's render read where the browser does not
follow it SHALL show in the bindings while that content follows the seed (the
limit).

#### Scenario: The State is kept, and started again from a key that changed
- **WHEN** a page region holds a counter and an open flag of constant seeds and a draft seeded from `q`, a visitor increments the counter and opens the flag, follows a link to `?page=2` and `?page=3`, then one to `?q=e`, goes back and forward, increments again, follows a link to another page and goes back, under both drivers
- **THEN** the counter and the flag keep their values over the pager links, the draft shows `e` after `q` changed and `""` after back, as a fresh load shows, no effect runs for a kept or a restarted value and one runs for the next change, another page shows the seeds, and no console error is made (`browser/test/navigate.keepState.test.mjs`: `History: a render-key navigation keeps the region's State, and starts again a State seeded from a key it changed`, and `Navigation API: ...`)

#### Scenario: A view renders the navigation
- **WHEN** the same page is rendered by its view in the browser and the same steps are followed
- **THEN** the shown values are the same, every render is the browser's and no console error is made (`browser/test/navigate.keepState.view.test.mjs`: `a view's render-key navigation keeps the region's State, and starts again a State seeded from a key it changed`)

#### Scenario: A peeked key
- **WHEN** a `State` is seeded from `page.Peek()` through a helper, `page` being a render key, it is bumped, and a link changes `page`, then another changes only `q`
- **THEN** it starts again after the first link and keeps its value after the second, as a `State` seeded with `Get` does, on a page the server rendered and on one its view rendered (`browser/test/navigate.keepState.test.mjs`: `History: a State seeded from a peeked render key starts again when that key changes, and is kept when another does`, and `Navigation API: ...`; `browser/test/navigate.keepState.view.test.mjs`: `a view's State seeded from a peeked render key starts again when that key changes, and is kept when another does`)

#### Scenario: Nothing lands on another State
- **WHEN** a note is typed in a component under `if mode == "notes"` whose `else` declares a search `State` at the same position, a row's open `State` in a loop through a component is set, and the counter at the top level is incremented, and the visitor follows the tab link and a link to another page of rows, on a page the server rendered and one its view rendered
- **THEN** the search field shows nothing typed in the note, no row is open on the other page of rows and the counter is kept (`browser/test/navigate.keepState.places.test.mjs`: `History: nothing lands on another State: a branch's or a row's starts again, the top level's is kept`, `Navigation API: ...`, `a view: ...`)

#### Scenario: A component value that declares another State
- **WHEN** code chooses between two component values that each declare a `State` at the same position, and a navigation changes the choice
- **THEN** nothing is kept, not the counter and not the text in the other component, and the console says it once in development (`browser/test/navigate.keepState.places.test.mjs`: `History: a component value chosen by code declares its State at another site: nothing is kept, said once in development`, `Navigation API: ...`, `a view: ...`)

#### Scenario: States that moved
- **WHEN** a link brings a `State` under a condition that comes before the others, and a later link takes it away, then a link goes to an address with the same `State` as at first
- **THEN** the first two navigations keep nothing and the console says so once with the note above, and the third keeps the values again (`browser/test/navigate.keepState.test.mjs`: `History: when the region's States moved nothing is kept, said once in development`, `Navigation API: ...`; `browser/test/navigate.keepState.view.test.mjs`: `a view's region whose States moved keeps nothing, said once in development`)

#### Scenario: A write, then a link
- **WHEN** a handler sets the render key `page` to 2 (the address is written, nothing is rendered) and a link then goes to `?page=1`
- **THEN** the key changed from the written 2, so the page's `State` is kept (`browser/test/navigate.keepState.test.mjs`: `History: after a write of a render key to the address, a link back to the rendered value is a render-key navigation`, and `Navigation API: ...`)

#### Scenario: Dialogs, popovers, focus and scroll
- **WHEN** a dialog is open as a modal, a popover is open and a field with a selection has the focus, the window is scrolled, and a link to the same page changes a render key, then one with `data-templstack-noscroll` does, then a link goes to another page
- **THEN** the dialog, the popover, the focus and the selection are as before after each of the first two; the scroll is at the top after the first and where it was after the second; the other page keeps none (`browser/test/navigate.keepState.carry.test.mjs`: `History: a render-key navigation keeps the open dialog and popover and the focus, not the scroll`, and `Navigation API: ...`)

#### Scenario: A shard whose argument is kept
- **WHEN** two shard instances in the region are given the counter and the draft, the counter was incremented, and links change `page`, then `q`, then go to another page
- **THEN** the first asks for its content once, for the kept counter; after the `q` link one request is made, the counter's, and the draft's shard, whose draft started again, asks nothing; after the last none is made (`browser/test/navigate.keepState.shard.test.mjs`: `History: a shard whose argument is a kept State asks once for its value`, and `Navigation API: ...`)

#### Scenario: Every State of the list, as the generator classifies it
- **WHEN** a template declares a `State` of a constant seed, one of a constant function of a constant, one seeded from `q.Get()`, one from a `Derived` of `q` and `page`, one from a local read from a key, one from a helper given `ctx`, one from `q.Peek()`, one from the `Peek` of another `State`, one from a `Derived` that peeks `page`, one under a `{{ if }}` in a statement, one in a component with a parameter and one in a component of another file
- **THEN** the server writes `templstackref.SeedKeys(call, SITE, KEYS...)` for the constant, the keyed and the peeked, with no key for a constant seed and the sorted keys for the others, and leaves the rest as they are; the view's `$.seed` agrees (`null` for the unclassified, except those no view translates) with the same site, and no two `State` share a site (`internal/templgen` `TestStateSeedKeys`, `testdata/statekeys`: `Seeds`, `Helper`, `Panel`, `Counter`)

#### Scenario: Structures that vary
- **WHEN** a template (`Places`) holds a `State` under an `if` with a component under its `else`, and a loop over plain markup; another (`Rows`) calls a component that declares a `State` in a `for`; two others (`Seeds`, `Helper`) have no such structure
- **THEN** the generated code of `Places` and of `Rows` says `templstackref.VaryIn(ctx)` before and `templstackref.VaryOut(ctx)` after the whole `if` with its `else`, and the whole `for`, once each, and none around the loop of plain markup; that of `Seeds` and `Helper` says neither; the view says `b.vary(1)` as often as `b.vary(-1)` and at least once (`internal/templgen` `TestVaryingStructures`, `testdata/statekeys`)

#### Scenario: Member k of a render
- **WHEN** a render of `/?q=e&page=2` with the render key `page` makes a `State` of constant seed, a `LiveState` seeded from `q`, one the generator did not classify, one of a map type, one of a nil interface, then, between `VaryIn` and `VaryOut`, one `State`, a nested `VaryIn` and `VaryOut` and another, and after the `VaryOut` one more; a `State` of the layouts and a `Query` of the region are also made
- **THEN** the table ends with `"k":[["0:1","i","a1b2c3d4:0",[]],["0:2","t","a1b2c3d4:1",["q"]],["0:3","b","",null],["0:4","?","",null],["0:5","?","",null],["0:6","i","a1b2c3d4:2",null],["0:7","i","a1b2c3d4:3",null],["0:8","i","a1b2c3d4:4",[]]]`, and without a render key the table holds no `"k":` (`rx/ref` `TestSeedKeysMember`)

#### Scenario: Member k is read whole
- **WHEN** a table's member `k` lists an identity twice, an entry whose identity is a number or of a shard (`1:0`), an empty type, a site that is a number, a key that is a number, an entry of three items, or is an object, and one lists `[]`, or three well-formed entries
- **THEN** the server's reader and the browser's refuse the first seven and the object, and accept the others, which the browser reads as `{ id, typeText, site, keys }` and a table without `k` as no list (`internal/render` `TestKeepMemberRead`; `browser/test/navigate.keepState.table.test.mjs`: `member k is read whole, or the table refused`)

#### Scenario: A view marks its State
- **WHEN** a view declares `$.seed(state, ["q"], "a1b2c3d4:0")` and `$.seed(state, null)`
- **THEN** the call returns the signal and the registry holds the keys and the site for the first, `null` keys and `""` for the second (`browser/test/navigate.keepState.table.test.mjs`: `$.seed marks a view's State with its seed's keys and its site and returns it`)

#### Scenario: A State of no wire type
- **WHEN** a region lists a `State` with the type `"?"` and one with `i`, and a navigation changes `page`
- **THEN** only the second is kept (`browser/test/navigate.keepState.table.test.mjs`: `a State listed with the type "?" (no wire type, or nil) is never kept; the others are`)

#### Scenario: The view's list is the server's
- **WHEN** the page `KeepSites`, with a render key, a `State` at the top level, one seeded from the key, one under an `if`, a component under that `if`, one in the children of a component and a component at the top level, is rendered by the server and by its view at `/keepsites?page=2`
- **THEN** member `k` of the server's table and the view's list are equal (`internal/coherence/pages` `TestPagesCoherence`, `/keepsites?page=2`, `view/keepsites.templ`)

#### Scenario: A fresh load of a list page's State
- **WHEN** a visitor at `/list` adds to the counter, types a note in a bound field, opens a panel of a component in another file, expands a row, follows the pager, goes back and forward, searches `e`, follows the pager of the search and goes back, and then loads `/list?page=1` as a document, in both navigation modes
- **THEN** after each navigation that changes `page` or `q` the counter, the note and the panel are as they were, the draft, seeded from `q`, and the one seeded from `q.Peek()` show `e` after the search and nothing before; a row opened on page 1 is not open on page 2; a `State` seeded from the page's parameter shows what a fresh load shows; after the document load all start from their seeds (`browser/e2e/freshload` `TestFreshLoad`, page `list`: its `check`)
