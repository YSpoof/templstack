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
render key (requirement "Peek reads a value without following it"). The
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
navigation in place, so it resets what a fresh load resets: the page's
`State`, an open dialog, a half-typed field that is not bound and the focus;
a change of a key whose every use is followed keeps them. These limits stand: a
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
- **THEN** only `p2` is written with `templstackref.RenderKey` on the server and listed as a render key, with the use `p2.Get(), a read in a statement`; the `Set` of `p2` warns and those of `p1`, `p3` and `p4` do not (`internal/templgen` `TestRenderKeyPeek`, `TestRenderKeys`, `testdata/renderkeys/peek.templ`: `Peeked`, `renderkeys.golden`)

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

### Requirement: The generator warns of a Set of a render key
The generator SHALL warn, at each call of `Set` or `SetOptimistic` of the
signal of a render key in the template that declares it, `NAME.Set changes URL
state "KEY", which this page reads where the browser does not follow it (READ):
the address changes but the page is not rendered again; link to the address
instead (a link, a GET form or ui.Go render the page for it), or read NAME
where the browser follows it`, READ being the first use of the key the browser
does not follow (a read as `page.Get()`, a helper call, a block that stops, the
component the signal is given to). When that use is a signal given to a
component the generator does not read (a component of another package or
module, a method or a component value), the warning SHALL instead read
`NAME.Set changes URL state "KEY", which counts as read where the browser does
not follow it, NAME being given to COMPONENT, which the generator does not read
(a component of another package or module, a method or a component value): the
address changes but the page is not rendered again; give that component the
values it shows, read from NAME in this page, instead of the signal, or link to
the address (a link, a GET form or ui.Go render the page for it)`, COMPONENT
being the component as written. When that use is a read in the seed of a
`State` (directly, through a `Derived` or a helper, or in a component), READ
SHALL be that read (`v.Get()`, followed by `in COMPONENT` for a read in a component) and `, the seed of a State`, and the warning SHALL
end instead with `when an Effect keeps that State current, seed it with PEEK,
which the browser does not follow; or seed it with a constant and show a
Derived that chooses between the kept value and the live one`, PEEK being that
read written with `Peek` (`v.Peek()`). Generation SHALL still succeed. A `Set` of a
key whose every use is followed, a `Peek` being none, SHALL NOT warn.

#### Scenario: A handler sets a render key
- **WHEN** a page reads `page.Get()` in a statement and a text and a handler calls `page.Set(2)`
- **THEN** the warning at the call is `app.templ:52:30: page.Set changes URL state "page", which this page reads where the browser does not follow it (page.Get()): the address changes but the page is not rendered again; link to the address instead (a link, a GET form or ui.Go render the page for it), or read page where the browser follows it`, and the handler of a page that reads its key only where the browser follows it, `page.Set(page.Get() + 1)` in `Markup`, has none (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: A key given to a component the generator does not read
- **WHEN** a page declares `sq` as `Query(ctx, "sq", "")`, gives it to `kit.SearchBox` (a component of another package) and a handler calls `sq.Set("")`
- **THEN** the key is a render key and the warning at the call is `uses.templ:135:30: sq.Set changes URL state "sq", which counts as read where the browser does not follow it, sq being given to kit.SearchBox, which the generator does not read (a component of another package or module, a method or a component value): the address changes but the page is not rendered again; give that component the values it shows, read from sq in this page, instead of the signal, or link to the address (a link, a GET form or ui.Go render the page for it)` (`internal/templgen` `TestRenderKeys`, `TestRenderKeyUses`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/kit/kit.templ`)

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
- **THEN** the warning at the `Bind` is `peek.templ:54:11: q is bound to a field, and URL state "search" is read where the browser does not follow it (v.Get() in Results, the seed of a State): typing changes the address but the page is not rendered again, so that read keeps the old value; when an Effect keeps that State current, seed it with v.Peek(), which the browser does not follow; or seed it with a constant and show a Derived that chooses between the kept value and the live one` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/peek.templ`: `Search`)

#### Scenario: A field bound to a key given to a component the generator does not read
- **WHEN** a page binds a field to `tq`, `Query(ctx, "tq", "")`, and gives `tq` to `kit.SearchBox`, a component of another package
- **THEN** the warning at the `Bind` is `once.templ:29:11: tq is bound to a field, and URL state "tq" counts as read where the browser does not follow it, tq being given to kit.SearchBox, which the generator does not read (a component of another package or module, a method or a component value): typing changes the address but the page is not rendered again; give that component the values it shows, read from tq in this page, instead of the signal, or submit the field in a GET form (name="tq"), which renders the page again` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/once.templ`: `Typed`)

## ADDED Requirements

### Requirement: Peek reads a value without following it
`Peek()` on a `Signal` and on a `Computed` SHALL read the value `Get()` reads
and say that the read is not to be followed (capability `reactive-expressions`,
requirement "Signals"). The generator SHALL count a `Peek` as no use of the
signal: of a key of URL state, it is no use that makes a render key; of state, no
read that a declaration from state or a `Derived` follows. `Peek` SHALL stand
in a `{{ }}` statement outside every block (a `State`'s seed, a helper's
argument, the expression of a `Derived`) and in a function literal (a handler,
an `Effect`'s function). The generator SHALL refuse it, as an error at the
call, in markup (a text, an attribute, a condition, a component's argument, an
`Effect`'s watched value) and anywhere inside a block, with `CALL reads the
value without following it, which a {{ }} statement outside every block (a
State's seed, a value computed once) and a function literal (a handler, an
Effect's function) are for; in markup and inside a block, which the browser
renders again from what they read, read it with Get`, CALL being the call as
written (`n.Peek()`). A key that a page only peeks, in a `State`'s seed that an `Effect` over the key keeps
current, SHALL be no render key: a link, a back or a forward to another address
sets it without rendering the page again, and nothing shows a later change of a peeked value
unless an `Effect` or a handler writes it.

#### Scenario: Where a Peek is refused
- **WHEN** a template writes `n.Peek()` in a text, in an attribute, in the condition of an `if`, inside an `if` block in a statement, in a component's argument and in an `Effect`'s watched value, and also in a `State`'s seed, in an `Effect`'s function and in a handler
- **THEN** generation fails with the message above at each of the first six, and the last three are not reported (`internal/templgen` `TestErrors` case `peek`, `testdata/errors/peek/errors`)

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
get none.

#### Scenario: A note for a package with render keys
- **WHEN** `templstack generate a b` runs over a package `a` with a key read in a statement and a key that seeds a `State` with `Get`, in one template, and a package `b` whose key seeds a `State` with `Peek` and is followed by an `Effect`
- **THEN** the exit status is 0 and standard error holds the one line `a: note: 2 keys of URL state in 1 template are render keys: a link, a GET form or a history move that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one` (`cmd/templstack` `TestRenderKeysNote`)
