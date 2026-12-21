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
it keeps (requirement "The page's `State` is kept across a navigation that changes a render key"): the `State` of the page that the framework can tell is the same
`State`, an open dialog or popover and the focus, by `id`; every other `State`
starts again from its seed, and the refs, effects, `on.Mount`, a half-typed
field that is not bound and the `State` of the shards inside the page start
again, as on a fresh load; a change of a key whose every use is followed keeps
everything.
These limits stand: a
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
but for the page's own `State`, which is kept by the rules of requirement "The page's `State` is kept across a navigation that changes a render key" (each `State`
that requirement keeps shows its value, every other starts again from its seed
as on a fresh load; the refs, the effects, `on.Mount`, a half-typed field that
is not bound and the `State` of the shards inside the page start again), and
what shows it, whether the server renders the navigation (the default) or the page's view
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

## ADDED Requirements

### Requirement: The page's State is kept across a navigation that changes a render key
A navigation that changes a render key and stays on the
same page SHALL keep the value of each `State` and `LiveState` of the page
region that moves only from that `State` to ITSELF in the render it shows: a
region swap that is not a refresh (`ui.RefreshPage` SHALL be as it was) between
two addresses that are equal once every `Query` key the page binds is left out
and in which the value of some such key differs, under both drivers, rendered
by the server or by the page's view. THE INVARIANT: a value moves only from a
`State` to itself. THE PREFIX RULE: the region's list of `State` calls (member
`k` of the server's table, `$.seed` in a view) SHALL be walked from its first
position together with the list of the last render, and keeping SHALL stop at
the first position where the old and the new entry differ in identity, site,
type or keepable-ness (their keys a list or `null`), or where the old list ends:
nothing at or after that position SHALL be kept, so that two instances of one
component after a condition, which shift together, never give the first's value
to the second. Before that position the value SHALL be kept only when the entry
is keepable (its keys a list, not `null`), none of the new entry's keys changed
in the navigation, and the type is one the wire carries (not `"?"`); an unknown
entry, which agrees on both sides, starts again from its seed and the walk goes
on, and it neither gives its value to another `State` nor takes one. Whatever is
not kept SHALL start again from its seed, as a fresh load shows it. A site SHALL name the place of the call in the program, written `HASH:N`: eight
hexadecimal digits of the FNV-1a hash of the package's import path and the name
of the template the call stands in, and the order N of the call among that
template's `State` calls, the same on the server and in the view; two packages
of the same name SHALL have different sites, and no two `State` of a package
SHALL share one.

A `State` or `LiveState` call SHALL be keepable only when the generator judges
ALL of these, and unknown otherwise (the server then leaves the call as it is,
member `k` lists it with `null` keys, and a view declares it `$.seed(..., null)`):

- its call stands directly in a template's body, with the template's own `ctx`: a `State` made by a Go function, of a `.templ` or a `.go` file (one call for every caller, at any place and in any loop), and one made in a function literal, SHALL never be kept;
- it is not under an `if`, `else`, `for`, `switch` or type switch of a template, with a header or without (a tagless `switch` in any order of its clauses, a `for` without a condition, a `for` of nothing at all), nor under Go control flow of a `{{ }}` statement (an `if`, `for`, `switch`, `select` or function literal), at any depth of components, children or component values: the generated code of the server and of the view SHALL say so to the render around each such template structure that holds a `State`, a component call, the children or a component value, or whose header renders a component or gives `ctx` or a component to a Go function (`templstackref.VaryIn` and `VaryOut` on the server, `b.vary(1)` and `b.vary(-1)` in a view), and a `State` made while that runs SHALL be unknown, whatever its seed; the generator SHALL tell a structure of a template from Go written in a `{{ }}` statement by templ's source map, the brace of its body following template text on its line, so a structure is told whether its header is written in the template or not;
- what a component VALUE renders (`@c`, `c` being a value of code) is unknown, since it is not known where it is rendered which component it is: the render is told so around it, wherever the value was made, also a component value held by a package-level variable (`@plainBox`); and a component CALL is unknown territory, with the `State` it declares at any depth, whenever what it renders, or how often, is not known where it is called: a call whose callee is not a template the generator writes (a Go function that returns a component, with or without arguments, a method of any value, a function value, a component of another module, a function of the template's file) SHALL be wrapped whatever its arguments, and its children SHALL NOT take the wrapping back, since such a component may render them any number of times; a template of the package, or of another package of the module whose generated form the generator kept, SHALL be wrapped unless every argument is render-invariant or given whole. Render-invariant are only a literal, a constant, `nil`, a composite literal (of a pointer too), a conversion of such values, `templ.NopComponent` and a call of a component that does not vary: a variable (a package-level one too, which a handler may change), a parameter, a local and what a function returns (a package-level function's too) are data, and so is a `Derived` or `Computed` value, which is computed from data. Given whole, so not data, are only a writable signal declared by a call of package `rx` (`State`, `Query`, `LocalStorage` and the like), a package-level handle (a procedure, a stream, a resource, a form, a shard) and a template's parameter of either kind. A function of `ui` or of `rx/ref` that takes components (`Document`, `PageRegion`, `NotFound`, `Wrap`, `PlainChildren`), a shard's placement (`Defer`, `Lazy`) and a form's method render each component they are given once: they SHALL be wrapped only when a component they are given varies (`ui.Wrap(outer, Editor(doc))`), or an argument of theirs may render one; a call given data SHALL be wrapped as a structure is, while the children of a call of a template SHALL be judged where they are written, the render taking back, while they render, what it said around the call (`VaryOut`, then a deferred `VaryIn`);
- a `{{ }}` statement, a text, an attribute or the argument of `templ.Raw` of the template that renders a component (it calls the `Render` of a component, or gives a component, or the template's `ctx`, to a Go function that is no template and is not of package `rx`, `ui` or `rx/ref`, which may render one with it) SHALL be wrapped as a component call is, and so SHALL a structure whose header does; a statement that only makes a component, declares a `State` or calls functions of `rx` SHALL NOT be;
- WHAT HOLDS `ctx` RENDERS: in a `{{ }}` statement, a text, an attribute or a `templ.Raw` argument, a call of a function value (a local, a field, a map element, a method value, a function-typed parameter), a call of a method of a variable that may hold `ctx`, and a call given a component or such a variable, SHALL count as a render and be wrapped as a component call is (what it renders starts again), though it is given no `ctx`; and so SHALL a template given whole a signal seeded with such a value (`@Holding(sealed)`, `sealed` a `State` of a value built with `ctx`). A variable MAY hold `ctx` when its type can hold a context and it was declared, assigned, ranged over, sent on a channel or handed to a call beside `ctx` or another such variable; a method of a value whose type cannot hold a context, a call given a function that holds no `ctx`, a function literal called where it is written and a call of package `rx`, `ui` or `rx/ref` or of a template SHALL NOT count, nor SHALL the function-literal arguments of `on` calls (a handler runs on an event, not in the render);
- A STALE PACKAGE IS NO TEMPLATE: a call of a template of a package whose generated code on disk is not what this generator writes now SHALL be judged as one written in Go: wrapped whatever it is given, its children not taking the wrapping back; a package whose files are current, or that the same run writes, SHALL be judged as a template is;
- EXITS WRAP RENDERS: an `@` render written after a `return` of a `{{ }}` statement of its function SHALL be wrapped, and its children SHALL NOT take the wrapping back; the same holds in a function that holds a `goto` or a label, whose every render is conditional; from a written `defer` or `go` statement of a function on, the render SHALL say so until the function returns (`VaryIn`, then a deferred `VaryOut`, before the statement itself, wrapped), so that the deferred renders run inside it; a `return` in a component's children SHALL end the wrapping of the children alone, not of the caller's renders after the call.
- no exit of its function stands before its call; exits are judged per function: the template's own, or the children of a component call, whose `return` ends the children alone (a `return` of a Go function's or of a function literal's own does not count): a `return` written in a `{{ }}` statement before its call, a `State` after which exists on one render and not on another, SHALL make it unknown, and so SHALL a `goto` or a label, or a written `defer` or `go`, anywhere in its function's statements, which makes the function conditional as a whole;
- every use of its variable is one the browser follows, as the generator judges the uses of a render key (requirement "Render keys"): a `State` read in a `{{ }}` statement, directly or through a `Derived` read so, a statement-level resource read or a helper's argument, a block that stops, or given to a component that reads it so or one the generator does not follow, SHALL be unknown, as the server's render read it from the seed, which would show beside the kept value;
- its seed is CONSTANT (literals, constants, package-level variables and calls of package-level functions on such values, reading no state, parameter or local), which SHALL be kept, or KEYED (it reads declared `Query` or `QueryFlag` keys with a constant key, with `Get` or `Peek`, directly or through a `Derived`, and otherwise only what a constant seed reads), which SHALL be kept unless one of its keys changed in the navigation, and then start again from the new seed; a `Peek` of a key SHALL count as a read of it here. Any other seed (a component's parameter, a local, a resource's value, a helper given `ctx`, a `State`'s `Peek`) SHALL be unknown.

The generator SHALL write a keepable call as `templstackref.SeedKeys(call, SITE,
KEYS...)` on the server and `$.seed(b.state(...), [KEYS...], SITE)` in a view,
and an unknown one as it is on the server and `$.seed(b.state(...), null)` in a
view. A render with a render key SHALL list every `State` of the page region
once in member `k` of its signal table, in render order, as `[ID, TYPE, SITE,
KEYS]`: its identity, its type, its site (`""` when the generator did not
classify it), and the keys its seed reads (`[]` for a constant seed, `null` for
an unknown one); URL state, which takes an identity too, and the `State` of the
layouts and of the shards SHALL NOT be listed, a `State` of no wire type SHALL
be listed with the type `"?"`; a render without a render key SHALL write no
member `k`. The browser SHALL read member `k` whole, and refuse the table (a
console error) for an identity twice, one not of the page region, an empty type,
a site or a key that is not a string, an entry of another length, and a member
that is not a list. A view SHALL list the same `State` in the same order with
the same types, sites and keys as the server does. In development the console
SHALL say once per page, for the first `State` that differs from the one at its
position in the last render, `templstack: the State ID of the page PATH is the
first that differs from the State at its place in the last render (a State
declared under a condition before it came or went, or another component there):
it and every State after it start again from their seeds across a navigation
that changes a render key; declare the States under a condition after the
others`, ID being the identity of that `State`.

The kept values SHALL be in place before the new region binds: a value equal to
the seed the new render wrote SHALL be left as it is, so that no effect runs
for a kept or a restarted value, and an effect, a reference and `on.Mount` SHALL
be made anew; the text of a field that is not bound and the `State` of the
shards inside the page SHALL start again. A shard placed in the new page region
SHALL ask the server once for its content only when the value of one of its
arguments, a kept `State`, DIFFERS from the one the region rendered it with; a
shard whose argument was kept at the seed's value, started again or was not
kept SHALL ask nothing, a deferred or lazy instance SHALL ask nothing on its
first run (its own load carries the values it has), and a shard rendered again
SHALL ask by its own follow-up. On a page its view rendered, an island that is
given a `State` SHALL load once, with the values it shows, kept or not. Besides
the `State`, the open dialogs and popovers, by `id`, and the focus and its
selection, by `id`, SHALL stay as they are on a refresh; the scroll SHALL go to
the top unless the link says `data-templstack-noscroll`. A navigation to another
page SHALL keep none of it. After a write of URL state (`page.Set(2)` writes the
address and renders nothing) the address the navigation changes SHALL be
compared with the address as written.

THERE IS NO SETTING: keeping is the behaviour of every application, with no
setting, and EVERYTHING THE RULES ALLOW SHALL BE KEPT. THE RULES, as the
documentation promises them (`docs/urlstate.md`, "The page's State across a
render key"; `docs/reactivity.md` refers to it), SHALL be these twelve: (1) a
page-level `State` of a constant seed is kept; (2) a page-level `State` seeded
from a key is started again when that key changed and kept when another did;
(3) a page-level `State` of another seed (a parameter, a resource's value, a
local copy of a key) starts again; (4) the `State` of a component called with
constants or a signal given whole (`@Editor(id)`, `@Toggle(open)`) is kept; (5)
that of a component given data (`@Card(post)`, `@Row(items[i])`), or a signal
seeded by a function of `ctx` (`@Profile(me)`), starts again; (6) the
children of a call of a template are judged where they are written; (7) a
component written in Go with its children, a component value `@c` and a call
of a closure that holds `ctx` start again; (8) a `State` under an `if`, `else`,
`for`, `switch` or Go control flow of a `{{ }}` statement starts again; (9) one
after a `return` in a `{{ }}` statement, or in a template with a `goto`, a
label, a `defer` or a `go` there, starts again; (10) one made by a Go function
or in a function literal starts again; (11) one read in a `{{ }}` statement
(`{{ n := count.Get() }}`), as a resource's argument or by a component that
reads it so starts again; (12) every one after the first place where the list
of `State` differs starts again. A navigation to another page SHALL keep
nothing, and so SHALL another address of the same route that differs in its
path.

Besides the `State` the open dialogs and popovers and the focus with its
selection SHALL be put back by an `id` that no other element of the page has
(the scroll, the refs and the text of a field that is not bound SHALL NOT, and
no `Effect` SHALL run for a kept or a restarted value, only for the next
change).

THE DEFAULT AND ITS WARNING: any `State` seeded with a constant, on the page or
in a component given no data, keeps what was typed for record 1 under record 2
when a link changes only `?id=`, `id` being a render key: it is what the rules
say, and the documentation SHALL warn of it. THE WAYS OUT: a seed that reads
the key with `Get` or `Peek` where the key is declared, also as the argument of
a package-level function whose other arguments are constants, starts again
when that key changed and is kept when another did; giving the component its
data starts it again on every such navigation; the id in the path keeps
nothing. What does not count as reading the key, and so restarts on every such
navigation: a local copy (`{{ v := id.Get() }}` then `State(ctx,
draftFor(v))`), a key given as a parameter, a key whose name is not a constant,
a helper given `ctx`. A `State` read in a `{{ }}` statement starts again, as the
server's render read its seed there: it SHALL be read in markup, a block or a
`Derived` to be kept.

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
- **WHEN** code chooses between two component values that each declare a `State`, and a navigation changes the choice
- **THEN** the `State` of the other component starts again, not the text in it, and the counter at the top level, before it, is kept; the render says that what a value renders is unknown (`VaryIn` and `VaryOut` around `@c`, `b.vary` in a view) and the console says it once in development, naming that `State` (`the State 0:3 of the page /a is the first that differs`) (`browser/test/navigate.keepState.places.test.mjs`: `History: a component value chosen by code declares its State at another site: that State starts again, the counter is kept, said once in development`, `Navigation API: ...`, `a view: ...`)

#### Scenario: States that moved
- **WHEN** a link brings a `State` under a condition that comes before the others, and a later link takes it away, then a link goes to an address with the same `State` as at first
- **THEN** after each of the first two navigations the counter, whose position held another `State`, starts again (`0`) with every `State` from the first that differs, the console says it once for both (`the State 0:N of the page /a is the first that differs`, with `a State declared under a condition`), and after the third the values are kept again (`browser/test/navigate.keepState.test.mjs`: `History: when the region's States moved every State from the first that differs starts again, said once in development`, `Navigation API: ...`; `browser/test/navigate.keepState.view.test.mjs`: `a view's region whose States moved starts every State from the first that differs again, said once in development`)

#### Scenario: A note under a condition never gives its text to a search
- **WHEN** the old list of a region's `State` is a note's (a note `State` under a condition, then a search at the top level) and the new one a list's (the search, then a `State` under a condition), and then the reverse
- **THEN** nothing is kept either way: the first position differs, the search starts again and the note's text lands nowhere (`browser/test/navigate.keepState.entries.test.mjs`: `a note under a condition before a search does not give its value to the search after a render key's change`)

#### Scenario: Each position is judged alone
- **WHEN** the old list holds, in order, a keepable `State`, an unknown one, a keepable one seeded from `q`, a keepable one and a last keepable one, and the new list is the same but for the site of the fourth (another `State` there); then the same with the `q` `State`'s key changed by the navigation; then with the first `State`'s type changed
- **THEN** each position before the first that differs is judged alone, by its keys: the first list keeps the first and the `q` `State` (the unknown one, the same on both sides, starts again and the walk goes on; the fourth, where the lists differ, and the fifth, after it, start again); the second keeps only the first (a seed that reads a changed key starts again); the third keeps nothing (the first position differs) (`browser/test/navigate.keepState.entries.test.mjs`: `before the first difference each keepable State is judged by its keys; at and after it nothing is kept`)

#### Scenario: A list of another length
- **WHEN** the old list holds a keepable `State`, an unknown one, a keepable one seeded from `q`, and two more, and the new list is the first three, then the old list is the first three and the new one all five
- **THEN** the shorter new list keeps the first and the `q` `State`; with the longer one the positions after the old list's end start again and the first and the `q` `State` are kept (same test)

#### Scenario: Two instances of one component after a condition
- **WHEN** a page declares a `State` under a condition (a pinned panel) before two instances of one component that each declare a toggle (`Details`, `History`), `Details` is opened on a pinned document, a link goes to an unpinned one, `Details` is opened, a link goes to another unpinned one and then back to a pinned one, under both drivers and in a view
- **THEN** after the first link the pinned panel is gone and neither `Details` nor `History` is open (the first position differs: nothing after it is kept); after the link between two unpinned documents `Details` stays open, the same `State` in the same order; after the link back to a pinned one nothing is kept; the console says once that the `State` `0:1` of the page `/a` is the first that differs, and every render is the browser's (`browser/test/navigate.keepState.prefix.test.mjs`: `History: two instances of one component after a condition shift together: nothing after the first difference is kept`, `Navigation API: ...`, `a view: ...`; `browser/test/navigate.keepState.entries.test.mjs`: `two instances of one component after a condition: nothing after the first difference is kept`)

#### Scenario: The note names the State whose place moved
- **WHEN** in development a list differs from the old one at its first `State`, the same navigation is judged twice, and a navigation to the same list follows
- **THEN** the console says once, for the page, `the State 0:1 of the page /doc is the first that differs` and nothing for the same list (`browser/test/navigate.keepState.entries.test.mjs`: `development says once per page which State was the first to differ`)

#### Scenario: A write, then a link
- **WHEN** a handler sets the render key `page` to 2 (the address is written, nothing is rendered) and a link then goes to `?page=1`
- **THEN** the key changed from the written 2, so the page's `State` is kept (`browser/test/navigate.keepState.test.mjs`: `History: after a write of a render key to the address, a link back to the rendered value is a render-key navigation`, and `Navigation API: ...`)

#### Scenario: Dialogs, popovers, focus and scroll
- **WHEN** a dialog is open as a modal, a popover is open and a field with a selection has the focus, the window is scrolled, and a link to the same page changes a render key, then one with `data-templstack-noscroll` does, then a link goes to another page
- **THEN** the dialog, the popover, the focus and the selection are as before after each of the first two; the scroll is at the top after the first and where it was after the second; the other page keeps none (`browser/test/navigate.keepState.carry.test.mjs`: `History: a render-key navigation keeps the open dialog and popover and the focus, not the scroll`, and `Navigation API: ...`)

#### Scenario: A shard whose argument is kept
- **WHEN** two shard instances in the region are given the counter and the draft, the counter was incremented, and links change `page`, then `q`, then go to another page
- **THEN** the first asks for its content once, for the kept counter; after the `q` link one request is made, the counter's, and the draft's shard, whose draft started again, asks nothing; after the last none is made (`browser/test/navigate.keepState.shard.test.mjs`: `History: a shard whose argument is a kept State asks once for its value`, and `Navigation API: ...`)

#### Scenario: A shard asks only for a value that differs from the one it was rendered with
- **WHEN** two shard instances in the region are given the counter and the open flag, and a visitor follows a link that changes `page`, toggles the flag twice (back to its seed's value) and follows another, increments the counter and sets the flag, follows a link and another
- **THEN** the first link asks nothing; the second asks nothing, the flag kept at its seed's value; the third makes one request for each shard, with the counter's kept value `1` and the flag `true`; the fourth makes both again, as the content shown still follows the seed (`browser/test/navigate.keepState.shardArgs.test.mjs`: `History: a shard asks once only for arguments that differ from those the server rendered it with`, and `Navigation API: ...`)

#### Scenario: An island of a view loads once
- **WHEN** a page rendered by its view holds a `Component` island given the counter and is followed to, a link changes `page` with the counter at its seed's value, the counter is incremented and another link changes `page`
- **THEN** each load makes one request with the values shown (`0`, then `0`, then the kept `1`) and every render is the browser's (`browser/test/navigate.keepState.shardArgs.test.mjs`: `a view's island loads once, with the values it shows, whether its argument was kept or not`)

#### Scenario: Every State of the list, as the generator classifies it
- **WHEN** `testdata/statekeys` declares in `Seeds` a `State` of a constant seed (`count`), one of a constant function of a constant (`shown`), one seeded from `q.Get()` (`draft`), a `LiveState` from a `Derived` of `q` and `page` (`both`), one from a local read from a key (`local`), one from `q.Peek()` (`peeked`), one from the `Peek` of another `State` (`again`); in `Helper` one from a helper given `ctx` (`hint`), one from a `Derived` that peeks `page` (`ahead`) and one under Go control flow of a statement (`flow`); in `Places` one at the top level (`top`) and one under an `if` (`inIf`); and in a component of the page one of a constant seed (`open`) and one seeded from its parameter (`n`)
- **THEN** the server writes `templstackref.SeedKeys(call, SITE, KEYS...)` for `count`, `shown`, `draft` (`"q"`), `both` (`"page","q"`), `peeked` (`"q"`), `ahead` (`"page"`), `open` and `top`, with no key for a constant seed, and leaves `hint`, `local`, `again`, `n`, `inIf` and `flow` as they are; the view's `$.seed` agrees (`null` for the unclassified, except those no view translates: `hint`, `ahead`, `flow`) with the same site, and no two `State` share a site (`internal/templgen` `TestStateSeedKeys`, `testdata/statekeys`: `Seeds`, `Helper`, `Places`, `Panel`, `Counter`)

#### Scenario: A State made by a Go function or in a function literal
- **WHEN** a template (`Made`) makes a `State` by `newOpen(ctx)`, a Go function of its file that returns `State(ctx, false)`, by `goOpen(ctx)` of a `.go` file, in a loop by the same function, and in a function literal of a statement
- **THEN** the generated code of `Made` and of `newOpen` has no `SeedKeys`: each of these `State` is unknown, the same call for every caller; no view translates a Go function, so the page has none (`internal/templgen` `TestStateMadeByGo`, `testdata/statekeys`: `Made`)

#### Scenario: The site names the package by its import path
- **WHEN** two packages of the same name, `testdata/statekeys` and `testdata/statekeystwin`, each declare a page `Seeds` whose first `State` is `count`
- **THEN** the two sites of `count` differ (`internal/templgen` `TestStateSiteByImportPath`)

#### Scenario: A State used where the browser does not follow it
- **WHEN** a template declares `State` of constant seeds and uses one by `Bind`, one in a text, one given to a component that shows it (all followed), one in a statement passed to a function, one through a `Derived` that a statement reads, one given to a component that reads it in a statement, and one in a helper's argument
- **THEN** the first three are written with `SeedKeys`, in the server's code and in the view's `$.seed`, and the other four are not, on either side (`internal/templgen` `TestStateUsesFollowed`, `testdata/statekeys/uses.templ`: `Uses`)

#### Scenario: Structures that vary
- **WHEN** a template (`Places`) holds a `State` under an `if` with a component under its `else`, and a loop over plain markup; another (`Rows`) calls a component that declares a `State` in a `for`, given the loop's data; another (`Kinds`) calls a component in a case of a type switch; another (`Valued`) renders a component value and a component; another (`Seeds`) calls a component given a read of a key; another (`Helper`) declares a `State` from a Go function given `ctx` in a `{{ }}` statement
- **THEN** the generated code of `Places`, `Kinds` and `Valued` says `templstackref.VaryIn(ctx)` before and `templstackref.VaryOut(ctx)` after the whole `if` with its `else`, the whole type switch and the component value, once each, and none around the loop of plain markup nor `Valued`'s call of a component without arguments; that of `Rows` says it twice (the `for` and the call given data), that of `Seeds` once (the call), that of `Helper` once (the statement that gives `ctx` to `fromContext`); the view says `b.vary(1)` as often as `b.vary(-1)` and at least once (`internal/templgen` `TestVaryingStructures`, `testdata/statekeys`: `Places`, `Rows`, `Kinds`, `Valued`, `Seeds`, `Helper`)

#### Scenario: Structures without a header
- **WHEN** a template (`Headless`) holds a tagless `switch` whose first clause is `default` and whose second has a condition, a `for` of three clauses without a condition, and a `for` of nothing, each with a component call in its body
- **THEN** each of the three says `templstackref.VaryIn(ctx)` before and `templstackref.VaryOut(ctx)` after it, three of each in all, as a structure with a header does; the view wraps the same (`internal/templgen` `TestVaryingStructures`, `testdata/statekeys`: `Headless`)

#### Scenario: Every form of control flow
- **WHEN** `KeepForms` is rendered at `/keepforms?page=2`: an `if`, one with a statement before its condition, an `else if`, an `else`, a `for` over a range, one of three clauses and one with a condition alone, a `switch` on a value, and a tagless `switch` with its default first, between cases, last and with none, each holding a `State`, a component that declares one, a component value and children that declare one, which the `for`s run twice; and `KeepFormsServer`, which the server alone renders, with a `for` of three clauses without a condition, a `for` of nothing, and a type switch that binds its value and one that binds nothing, each holding the same
- **THEN** member `k` lists the top level's `State` keepable and every `State` of every structure unknown: four marks for each structure, eight for each `for`; the view of `/keepforms?page=2` lists the same as the server (`TestPagesCoherence` compares it), `/keepformsserver?page=2` has no view (`internal/coherence/pages` `TestKeepFormsEntries`, the table `keepForms`, `view/keepforms.templ`, `view/keepformsserver.templ`)

#### Scenario: A component call given data
- **WHEN** a page (`Calls`) calls a component with a value read from a key (`Editor(title)`), with an expression over it (`Labeled(title + "!")`), with what a package-level function returns (`Labeled(strconv.Itoa(start))`), with that value and children that declare a `State` (`Framed(title)`), with a constant (`Labeled("notes")`), and with a `State` signal given whole (`Toggle(open)`)
- **THEN** the first four are wrapped in `templstackref.VaryIn(ctx)` and `VaryOut(ctx)`, the other two are not; the children of `Framed` take the wrapping back while they render (`VaryOut`, then a deferred `VaryIn`) so that their `State`, the caller's, keeps its `SeedKeys` form (`internal/templgen` `TestVaryingCalls`, `testdata/statekeys/calls.templ`)

#### Scenario: A component no template writes
- **WHEN** a page (`GoCalls`) renders `goFeed()` (a Go function that renders a component once for each title of a list), `goRepeat()` (one that renders its children twice, given children that declare a `State`), `inFile()` (written in Go in the template's file), `books.Item()` (a method) and `templ.Join(Labeled("joined"))`, none given an argument that varies
- **THEN** each of the five is wrapped in `VaryIn` and `VaryOut`, and the children of `goRepeat` do not take the wrapping back: there is no deferred `VaryIn`, so their `State` is unknown (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows, `testdata/statekeys/calls.templ`; `internal/coherence/pages` `TestKeepServerEntries`, which lists the two `State` of `keepFeed`'s components as unknown)

#### Scenario: Data, a Derived value and what is given whole
- **WHEN** the page `GoCalls` renders `Viewer(doc)`, `doc` being a `Derived`, `Toggle(open)` with a `State`, `Follow(id)` with a `Query` key, `Renamer(rename)` with a package-level procedure, `Labeled(current)` and `Labeled(defaultLabel())` with a package-level variable and a package-level function's result, `Tagged(tag{Name: current})` with a composite literal that holds the variable, `Labeled(string(plainName))` with a conversion of a constant, `Tagged(tag{Name: "a"})`, `Labeled("plain")`, `@plainBox` (a component value of a package-level variable), `Shown(Labeled("shown"))` and `Shown(goFeed())`
- **THEN** `Viewer(doc)`, `Labeled(current)`, `Labeled(defaultLabel())`, `Tagged(tag{Name: current})`, `plainBox` and `Shown(goFeed())` are wrapped; the others are not (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows)

#### Scenario: A function of ui given components
- **WHEN** the page `GoCalls` renders `ui.Wrap(Framed("outer"), Editor(docTitle(id.Get())))` and `ui.Wrap(Framed("outer"), Labeled("inner"))`
- **THEN** the first is wrapped, as the component it is given varies, and the second is not (`internal/templgen` `TestVaryingCalls`, `GoCalls` rows)

#### Scenario: A statement that renders a component
- **WHEN** a page (`Rendered`) has the statements `{{ html := toHTML(ctx, Editor("a")) }}` (a Go function given a component), `{{ _ = Editor("b").Render(ctx, discard) }}`, `{{ made := Editor("c") }}` and `{{ kept := State(ctx, 0) }}`, then renders `made`, and a `switch` of plain markup
- **THEN** the first two statements and the render of `made` are wrapped, three `VaryIn` and three `VaryOut` in all; the statement that only makes a component, the one that declares a `State` and the `switch` of plain markup are not (`internal/templgen` `TestVaryingStatements`, `testdata/statekeys/calls.templ`: `Rendered`)

#### Scenario: A statement, a text and templ.Raw that give ctx to a Go function
- **WHEN** a page (`Helped`) has `{{ note := noteOf(ctx) }}`, the text `{ noteOf(ctx) }`, `@templ.Raw(noteOf(ctx))` and a statement `{{ q := Query(ctx, "q", "") }}`, `noteOf` rendering a component with the `ctx` it is given; and a page (`Gone`) renders `ui.NotFound` of a component value
- **THEN** the first three of `Helped` are wrapped and `Query`'s statement is not, three `VaryIn` in all; `Gone` is wrapped once on the server and once in the view (`b.vary(1)` and `b.vary(-1)`) (`internal/templgen` `TestVaryingHelpers`, `testdata/statekeys/calls.templ`: `Helped`, `Gone`)

#### Scenario: A State after a return
- **WHEN** a template (`Early`) declares a `State` before a `return` written in a `{{ }}` statement, one after a function literal's own `return`, and one after the statement's `return`, and calls `Labeled` before and after the `return`, and `Framed` with children after it; `SameBlock` declares a `State` in the statement of a one-line `return`, after it
- **THEN** the first two keep their `SeedKeys` form and the third and `SameBlock`'s are unknown; `Labeled("early")` is not wrapped, `Labeled("late")` and `Framed("late")` are wrapped, and the children of `Framed` do not take the wrapping back (`internal/templgen` `TestStateAfterReturn`, `testdata/statekeys/early.templ`: `Early`, `SameBlock`)

#### Scenario: A template that calls itself after a return
- **WHEN** a template (`Crumb`) declares a `State`, returns from a `{{ }}` statement when the trail is at its end and otherwise renders itself again
- **THEN** its `State`, before the `return`, keeps its `SeedKeys` form and its call of itself is wrapped (`internal/templgen` `TestStateAfterReturn`: `Crumb`; `internal/coherence/pages` `TestKeepServerEntries`: the first crumb keepable, the two after it unknown)

#### Scenario: A return in the children of a call
- **WHEN** a component's children (`Framed("box")` in `Boxed`) hold a `return` written in a `{{ }}` statement, a `State` and a call of `Labeled` after it, and the template declares a `State` and calls `Labeled` after the call of `Framed`
- **THEN** the `State` in the children is unknown and its `Labeled` is wrapped, as the `return` ends the children alone; the template's own `State` after the call keeps its `SeedKeys` form and its `Labeled` is not wrapped (`internal/templgen` `TestStateAfterReturn`: `Boxed`)

#### Scenario: A goto, a defer and a go make a template conditional as a whole
- **WHEN** a template (`Looped`) holds a label and a `goto` in its statements, one (`Deferred`) a `defer` of a render in a loop, one (`Spawned`) a `go` of a function literal that renders, each with a `State` before them and a call of `Labeled` after
- **THEN** each `State` is unknown and each `Labeled` call is wrapped; in `Deferred` and `Spawned` the render says `VaryIn`, then a deferred `VaryOut`, before the statement of the `defer` or the `go`, so that the deferred renders run inside it (`internal/templgen` `TestStateAfterReturn`: `Looped`, `Deferred`, `Spawned`; `internal/coherence/pages` `TestKeepServerEntries`: `keepLoop`'s own and its component's two `State` unknown)

#### Scenario: What holds ctx renders
- **WHEN** a page (`Carded`) renders a component through what holds `ctx` without being given it: a function literal that captured `ctx` called directly, in `templ.Raw`, from a struct's field, from a map, given to a Go function, sent on a channel and received by a call, or as a method value bound earlier; a method of a value built with `ctx` (a composite literal, what a Go function given `ctx` returns); and a template given whole a `State` seeded with such a value (`Holding(sealed)`); and calls what does not hold it: a method of a value that cannot hold a context (`rec.Upper()`), a function literal called where it is written, `strings.ToUpper(title)`, a call given a function that holds no `ctx`, `Holding(plain)`, and a handler's function literal of an `on.Click` call
- **THEN** each of the first group is wrapped in `VaryIn` and `VaryOut`, and none of the second is (`internal/templgen` `TestVaryingCalls`, `testdata/statekeys/calls.templ`: `Carded`, the `literal` button; `internal/coherence/pages` `TestKeepServerEntries`: `KeepServer`'s `card`, which renders `keepCard` for data through `templ.Raw`, its `State` unknown)

#### Scenario: A stale package is no template
- **WHEN** `testdata/keepstale/page` is generated alone, calling `kit.Box()`, whose generated files on disk are those of an older `Box`, and `fresh.Box()`, whose files are current; then `kit` and `page` are generated in one run
- **THEN** alone, the call of `kit.Box` is wrapped and that of `fresh.Box` is not; in one run, with `kit`'s files written first, neither is wrapped (`internal/templgen` `TestVaryingStaleCallee`, `testdata/keepstale`)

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

#### Scenario: Which States of KeepSites are keepable
- **WHEN** `KeepSites` is rendered at `/keepsites?page=2` in development: two `State` at the top level; under an `if`, an `else if`, an `else`, a `for` (two rows) and a `switch` case a `State` of its own, a component's, a component value's and the children's; then the top level's children, a component value and a component; then a component given data (`keepCard(n)`) with children that declare a `State`, one given a `State` signal whole and one given a constant
- **THEN** member `k` lists the first two keepable, each `State` made under a condition unknown, the top level's children keepable, its component value's unknown and its component keepable, the component given data unknown, its children's `State` keepable, and the other two components' keepable (`kk`, then unknown ones, `k-k`, then `-kkk`) (`internal/coherence/pages` `TestKeepSitesEntries`)

#### Scenario: Which States of KeepServer are keepable
- **WHEN** `KeepServer`, which the server alone renders, is rendered at `/keepserver?page=2`: a `State` at the top level, two made by Go functions (of the `.templ` file and of a `.go` file), a component's in a case of a type switch, two rows' `State`, a component's rendered for data by a function literal that captured `ctx` (`card`, in `templ.Raw`), the two a component written in Go (`keepFeed`) renders, a shard's own `State`, a component's at the top level, three crumbs (`keepCrumb`, which returns from a statement and renders itself again) and `keepLoop`, which loops through a `goto`, with its own `State` and its component's, rendered twice
- **THEN** member `k` lists the top level's keepable, the two Go-made ones unknown, the type switch case's unknown, the rows' unknown, the one `card` renders unknown, the two of `keepFeed` unknown though it is given no argument, none of the shard's, the component's at the top level keepable, the first crumb's keepable and the two after its `return` unknown, and `keepLoop`'s own and its component's two unknown (the marks in order: `k`, `--`, `-`, `--`, `-`, `--`, `k`, `k--`, `---`) (`internal/coherence/pages` `TestKeepServerEntries`)

#### Scenario: A fresh load of a list page's State
- **WHEN** a visitor at `/list` adds to the counter, types a note in a bound field, opens a panel of a component in another file, expands a row, follows the pager, goes back and forward, searches `e`, follows the pager of the search and goes back, and then loads `/list?page=1` as a document, in both navigation modes
- **THEN** after each navigation that changes `page` or `q` the counter, the note and the panel are as they were, the draft, seeded from `q`, and the one seeded from `q.Peek()` show `e` after the search and nothing before; a row opened on page 1 is not open on page 2; a `State` seeded from the page's parameter shows what a fresh load shows; after the document load all start from their seeds (`browser/e2e/freshload` `TestFreshLoad`, page `list`: its `check`)

#### Scenario: A note before a search, in a clicked-through page
- **WHEN** a visitor at `/docs` (`id` read in a statement; a note, odd `id`, declares its note `State` under an `if` before the search `State` at the top level, a list, even `id`, declares its pick `State` under an `if` after it) types a note, follows the link to the list, types a search, follows the link to a note, types a search and a note, and follows the link to another note, in both navigation modes
- **THEN** the note's text never lands in the search: after the link to the list the search is empty (its place moved) and no pick shows a text, after the link back to the note the note and the search are empty, and between two notes the search keeps its text and the note starts again (`browser/e2e/freshload` `TestFreshLoad`, page `docs`: its `check`, the steps `type a note`, `to the list`, `type a search`, `to the note`, `type a search and a note`, `to another note`)

#### Scenario: Rows whose State a Go function makes
- **WHEN** a visitor at `/shelf` (rows listed by `page`, each row binding a note `State` made by a Go function, the page kept on the server) types in row 2, follows the pager to 2 and back to 1
- **THEN** the text shows in row 2 after typing, and no row carries a note after either link, as a fresh load shows (`browser/e2e/freshload` `TestFreshLoad`, page `shelf`: its `check`, the steps `type in row 2`, `pager 2`, `pager 1`)

#### Scenario: A detail page: keeping stops at a pinned panel
- **WHEN** a visitor arrives by clicks at `/detail` (`id` read in a statement; a pinned document, odd `id`, shows a `Collapsible` panel, `Pin`, under an `if` before two other instances of it, `Details` and `History`, each with its own open `State`, and an editor given the document, with a draft), opens `Details`, types a draft, follows the link to document 2 (unpinned), opens `Details` and types a draft again, and follows the link to document 4, in both navigation modes
- **THEN** after the link to document 2 nothing is open and the draft is empty (keeping stops at the pinned panel, the first `State` that differs); after the link to document 4 `Details` is still open, `History` is closed and the draft is empty, the `Editor`, given the document, starting its draft again (`browser/e2e/freshload` `TestFreshLoad`, page `detail`: its `check`, the steps `open Details`, `type a draft`, `to document 2`, `open Details again`, `type a draft again`, `to document 4`)

## REMOVED Requirements

### Requirement: A navigation that changes a render key keeps the page's State
**Reason**: the requirement is written again whole by ADDED under the name "The page's State is kept across a navigation that changes a render key" (the tool refuses a MODIFIED block that drops a scenario, and a name in both ADDED and REMOVED): its scenario "Nothing is kept with the switch off" has no place in a tree without the switch, and a MODIFIED block may not drop a scenario.
**Migration**: the ADDED requirement of this change replaces it; "Render keys" and "A navigation that changes a render key shows the page" refer to it by its new name.
