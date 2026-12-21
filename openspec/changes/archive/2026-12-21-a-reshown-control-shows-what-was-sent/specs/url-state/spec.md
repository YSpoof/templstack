## MODIFIED Requirements

### Requirement: Render keys
A key of URL state whose signal has a use the browser does not follow SHALL be
a render key. The generator SHALL decide it: the key of a `Query` or
`QueryFlag` call with a constant key, WHEREVER THE CALL IS WRITTEN, is a render
key unless EVERY use of its signal is one the browser follows. A call declared
by a `{{ }}` statement (`{{ page := Query(...) }}`, `{{ var page = Query(...)
}}`, or `{{ var page Signal[int] }}` then `{{ page = Query(...) }}`: an
assignment with `=` is traced as a declaration) is judged by the uses of its
variable; a call written where its signal is used is judged by that use, as a
declared one is. The browser follows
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
given to a component (by a variable or by the call written as the argument,
`@Pager(Query(ctx, "page", 1))`) that does not follow every use of its parameter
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
A key written where it is used SHALL be judged by that use: as the argument of
a component of the same package, by the callee's own uses of the parameter (read
only in markup: followed, no render key; read in a statement: a render key,
also through any chain of components that pass it on, as `step in
inlineSteps`); given to a component of another package, to a method template
or to a Go function that returns a component: a render key, `given to NAME,
which the generator does not read (a component of another package or module, a
method or a component value)`; as a field of a struct literal, as a helper's
argument, as the receiver of a `.Get()` in a statement or in a component's
argument, written in the content a component receives (`children`) and then
judged as any call there, or inside a function literal a statement calls: a
render key; declared or read inside a block that stops: a render key (a
`Query` declared in a block stops it). A bare `{{ Query(...) }}` statement,
whose signal nothing uses, SHALL be no use, and a key assigned with `=` and
never read in a way the browser does not follow SHALL be no render key. A
cycle of components
that pass a parameter to each other SHALL be resolved: a verdict reached while
a component of the cycle is still being judged SHALL NOT be kept as unfinished,
so that the key is judged again once the cycle is done, and the answer is the
same whichever component the key is given to first. The keys a page's view
declares with `true` SHALL be those the server's code of the page marks with
`RenderKey`, and those `templstack generate -explain` lists for its file, in
every route tree and fixture of the repository.
These limits stand: a
signal given to a component of another package is conservatively a render key;
`Set` or `Bind` of the signal of a key warns where the key is written and
where it is a signal parameter of a component, once for each render key given
to that parameter, through any chain of components (requirements "The generator
warns of a Set of a render key" and "The generator warns of a field bound to a
render key"); a `State` seeded from a key with `Get` (also through a `Derived`, or in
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

#### Scenario: A key written as a component's argument
- **WHEN** a page writes `@shows(Query(ctx, "inlineMarkup", ""))` whose callee reads the parameter only in markup, `@reads(Query(ctx, "inlineStatement", ""))` whose callee reads it in a statement, and `@chain1(Query(ctx, "chain", ""))` where `chain1` passes it to `chain2`, which passes it to `chain3`, which reads it in a statement
- **THEN** `inlineMarkup` is no render key, and `inlineStatement` and `chain` are, with the uses `s.Get() in reads, a read in a statement` and `s.Get() in chain3 in chain2 in chain1, a read in a statement` (`internal/templgen` `TestRenderKeyShapes`, the rows `inlineMarkup`, `inlineStatement`, `chain`)

#### Scenario: A key given to a component the generator does not read
- **WHEN** a page writes `@kit.SearchBox(Query(ctx, "otherPackage", ""))`, `@thing{}.Show(Query(ctx, "methodTemplate", ""))` and `@goShow(Query(ctx, "goFunction", ""))`, a component of another package, a method template and a Go function that returns a component
- **THEN** each key is a render key, with the use `given to kit.SearchBox, which the generator does not read`, `given to thing{}.Show, ...` and `given to goShow, ...` (`internal/templgen` `TestRenderKeyShapes`, the rows `otherPackage`, `methodTemplate`, `goFunction`)

#### Scenario: A key in a struct, a helper, a read and children
- **WHEN** a page writes `options{S: Query(ctx, "structField", "")}`, `length(Query(ctx, "helperArgument", ""))`, `@plain(Query(ctx, "getInArgument", "").Get())`, `@wrap() { @reads(Query(ctx, "children", "")) }` and `func() string { return Query(ctx, "funcLiteral", "").Get() }()` in a statement
- **THEN** each is a render key: `Query(ctx, "structField", ""), a read in a statement`, `Query(ctx, "helperArgument", ""), an argument of helper length`, `Query(ctx, "getInArgument", "").Get(), an argument of component plain`, `s.Get() in reads, a read in a statement` and `(func() string literal)(), a read in a statement` (`internal/templgen` `TestRenderKeyShapes`, the rows `structField`, `helperArgument`, `getInArgument`, `children`, `funcLiteral`)

#### Scenario: A key declared or read inside a block that stops
- **WHEN** a page declares `blockStops` with `Query` inside an `if` block that holds a `<script>`, and reads it there, and the page `QueryBlock` of the pageviews tree declares `q` in a block
- **THEN** the key is a render key with the use `a read in a block that stops`, listed for the page, the page's view stopping at the declaration (`internal/templgen` `TestRenderKeyShapes`, the row `blockStops`; `cmd/templstack` `TestExplain`, `testdata/explain.golden` `/queryblock`, and `TestExplainAll`, `testdata/explainall_json.golden`)

#### Scenario: A Query declared in a block that stops
- **WHEN** a page declares `{{ q := Query(ctx, "declaredInABlock", "") }}` inside an `if` block over a `State` and reads `q.Get()` there
- **THEN** the key is a render key with the use `a read in a block that stops`: a block that declares a `Query` stops, so the page's view has no translating form of it (`internal/templgen` `TestRenderKeyShapes`, the row `declaredInABlock`, which asserts that use)

#### Scenario: A key whose key is no constant
- **WHEN** a page writes `@shows(Query(ctx, key, ""))` where `key` is a parameter of the template
- **THEN** generation fails with `page.templ:6:20: the key of Query has to be a constant of type string, such as "q"`, as for a declared one (`internal/templgen` `TestRenderKeyInlineKeyConstant`)

#### Scenario: A key assigned with =, and a Query written alone
- **WHEN** a page writes `{{ var q Signal[string] }}` then `{{ q = Query(ctx, "assigned", "") }}` read in markup, the same with `assignedRead` read in a statement, and `{{ Query(ctx, "bare", "") }}`
- **THEN** `assigned` and `bare` are no render keys, and `assignedRead` is one with the use `q.Get(), a read in a statement` (`internal/templgen` `TestRenderKeyShapes`, the rows `assigned`, `assignedRead`, `bare`)

#### Scenario: A key given to two call sites, and to a cycle of components
- **WHEN** a page gives `Query(ctx, "twoCallSites", "")` to `readsTwice`, which a second call gives a `State`, and two pages give a key to `cycleA` and to `cycleB`, which pass their parameter to each other, `cycleA` also giving it to `cycleC`, which reads it in a statement
- **THEN** `twoCallSites`, `cycleFirst` and `cycleThroughB` are render keys, with the uses `s.Get() in readsTwice, a read in a statement`, `s.Get() in cycleC in cycleA, a read in a statement` and `s.Get() in cycleC in cycleA in cycleB, a read in a statement` (`internal/templgen` `TestRenderKeyShapes`, the rows `twoCallSites`, `cycleFirst`, `cycleThroughB`)

#### Scenario: Keys written where they are used
- **WHEN** the page `Inline` writes `@inlineSteps(Query(ctx, "step", 1), false)`, `@Shown(Query(ctx, "shownInline", 1))`, `Query(ctx, "read", 1).Get()` in a statement, `offset(Query(ctx, "helped", 1))`, `@kit.SearchBox(Query(ctx, "boxed", ""))`, `stepOptions{Step: Query(ctx, "fielded", 1)}` and `QueryFlag(ctx, "flagged").Get()` in a statement
- **THEN** the server's code writes `RenderKey` around `step`, `read`, `helped`, `boxed`, `fielded` and `flagged` in that order and not around `shownInline`, and each is listed with its call site and the use, `step` with `step in inlineSteps, a read in a statement` at the callee's read (`internal/templgen` `TestRenderKeyInline`, `testdata/renderkeys/inline.templ`)

#### Scenario: The server, the view and the list say the same
- **WHEN** every template file of the examples, `internal/integration`, the fixtures and the generator's fixtures is generated
- **THEN** the keys its generated code marks with `RenderKey` are the keys `-explain` lists for the file, and the keys a page's view declares with `true` are the keys the server marks for the page, no key unreported and none reported that the page does not render again for (`cmd/templstack` `TestRenderKeysAsListed`)

### Requirement: The generator warns of a Set of a render key
The generator SHALL warn, at each call of `Set` or `SetOptimistic` of the
signal of a render key in the template that writes it, and at each such call
of a signal PARAMETER of a component, once for each render key of the package
that is given to the parameter, directly or through any chain of components
that pass it on, in the order of the templates' names and then their source
(the warning is then that key's, READ being that key's own first use, as `step
in inlineSteps`, and it SHALL say where that key was given, `URL state "KEY"
(given at FILE:LINE:COL)`, FILE being the base name of the template file and
LINE:COL the position of the `Query` call that gives the key to the parameter,
for a chain of components the call that gives it to the first of the chain, so
that two keys given to one parameter, which warn at the same `Set`, are told
apart; a warning at a call that is no parameter SHALL carry no such mention, nor
a parameter given only `State`s any warning), `NAME.Set changes URL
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

#### Scenario: A Set of a parameter
- **WHEN** a page gives `Query(ctx, "step", 1)` to `inlineSteps`, which reads it in a statement and calls `step.Set(2)` in a handler
- **THEN** the warning at the call is `inline.templ:39:30: step.Set changes URL state "step" (given at inline.templ:22:15), which this page reads where the browser does not follow it (step in inlineSteps): the address changes but the page is not rendered again; link to the address instead (a link, a GET form or ui.Go render the page for it), or read step where the browser follows it` (`internal/templgen` `TestRenderKeys`, `TestRenderKeyInline`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: Two keys given to one parameter, and a chain
- **WHEN** a page gives `Query(ctx, "twoKeysA", "")` and `Query(ctx, "twoKeysB", "")` to `setsParam`, which reads its parameter in a statement and calls `s.Set("x")` in a handler, and another page gives `Query(ctx, "setChain", "")` to `setChain1`, which passes it to `setChain2`, which passes it to `setChain3`, which reads it in a statement and calls `s.Set("x")`
- **THEN** the `Set` of `setsParam` warns twice, `warns.templ:41:30: s.Set changes URL state "twoKeysA" (given at warns.templ:35:13), which this page reads where the browser does not follow it (s.Get() in setsParam)` and the same for `"twoKeysB"` `(given at warns.templ:36:13)`, and the `Set` of `setChain3` once, `warns.templ:59:30: s.Set changes URL state "setChain" (given at warns.templ:46:13), which this page reads where the browser does not follow it (s.Get() in setChain3 in setChain2 in setChain1)` (`internal/templgen` `TestRenderKeyParamWarnings`, `testdata/renderkeyshapes/warns.templ`)

#### Scenario: A parameter given only States
- **WHEN** a component `setsStates` reads a signal parameter in a statement, binds it with `Bind` and calls `Set` on it, and its two calls give it `State`s
- **THEN** no warning is written for it (`internal/templgen` `TestRenderKeyParamWarnings`, `testdata/renderkeyshapes/warns.templ`: `StatesOnly`, `setsStates`, no warning of that file at its lines)

### Requirement: The generator warns of a field bound to a render key
The generator SHALL warn, at each call of `Bind`, `BindAt`, `BindField` or
`BindGroup` whose signal is directly the signal of a render key (a bind of
another expression does not warn), or a signal parameter of a component, once
for each render key given to the parameter, directly or through any chain of
components that pass it on (as for `Set`, requirement "The generator warns of a
Set of a render key", the warning at a parameter saying where the key was given:
`URL state "KEY" (given at FILE:LINE:COL)`), `NAME is bound to a field, and URL state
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

#### Scenario: A Bind or a BindGroup of a parameter
- **WHEN** a page gives `Query(ctx, "bindParam", "")` to `bindsParam`, which reads its parameter in a statement and writes `<input { Bind(s)... }/>`, and `Query(ctx, "bindGroupParam", "")` to `groupsParam`, which writes `<input type="radio" { BindGroup(s, "a")... }/>`
- **THEN** each warns once at the call, `warns.templ:18:11: s is bound to a field, and URL state "bindParam" (given at warns.templ:13:14) is read where the browser does not follow it (s.Get() in bindsParam)` and `warns.templ:29:24: s is bound to a field, and URL state "bindGroupParam" (given at warns.templ:24:15) is read where the browser does not follow it (s.Get() in groupsParam)`, as far as the `):` that ends the use (`internal/templgen` `TestRenderKeyParamWarnings`, `testdata/renderkeyshapes/warns.templ`)

### Requirement: Query pairs are compared by key
When the runtime decides whether two addresses of one page differ only in URL
state (a link, a GET form, `ui.Go`, `ui.Replace`, back and forward), or name
the same page, it SHALL compare the pairs of the query that no `Query` of the
page declares as the server reads them: each pair decoded by the rule of "Text
forms of URL state" (`+` is a space, percent escapes in either case), the pairs
ordered by key, and the values of one key kept in their order. Another order
between keys SHALL be the same state, with nothing fetched; `?tag=a&tag=b`
SHALL differ from `?tag=b&tag=a`; `+` SHALL equal `%20` and `%2f` equal `%2F`;
`?a=` SHALL differ from no pair, and `?a` SHALL equal `?a=`; a pair that cannot
be decoded (a malformed escape, invalid UTF-8, a `;`) SHALL be compared as its
text. An undeclared pair that changed, and a render key that changed, SHALL
still be fetched. On a page that declares no key every destination SHALL still
be fetched. The address writer SHALL be unchanged.

An entry SHALL be its address's text, whatever two addresses name: what decides
the ENTRIES, whether a navigation in place pushes or replaces one under the
History driver, and the notes the runtime keeps for an application entry,
SHALL compare the address as written, without fragment and without the pairs
of the page's followed keys, the other pairs as text and in their order, and
not by key. So a link to the same pairs in another order SHALL add an entry
under both drivers: on a page with followed keys it fetches nothing, on a page
that declares no key it is fetched, as any destination of such a page; back and
forward between the two entries SHALL fetch nothing under both drivers; a link
whose text is identical to the address on screen SHALL replace the entry under
the History driver, as a normal load does, and be fetched on a page that
declares no key (the Navigation API driver keeps the type of the navigation);
and the History driver SHALL keep the scroll position of each entry by the
entry, two entries whose pairs differ only in order keeping their own.

#### Scenario: Another order, other escapes
- **WHEN** the shared table holds a move from `?tag=go&sort=new` to `?sort=new&tag=go`, from `?tag=go` to `?tag=%67o`, from `?u=a+b` to `?u=a%20b&page=2`, from `?u=%2f` to `?u=%2F&page=2`, and from `?tag=a&x=1&tag=b` to `?x=1&tag=a&page=2&tag=b`, with `page` declared
- **THEN** each is a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; `browser/testdata/urlstate.json`, the cases "other pairs in another order: the same pairs, nothing else changes", "other pairs compared decoded", "a space as + or as an escape", "escapes in either case", "the values of one key in their order, other keys between them")

#### Scenario: Values of one key in another order
- **WHEN** the table holds a move from `?tag=a&tag=b` to `?tag=b&tag=a&page=2`
- **THEN** it is not a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the case "the values of one key in another order")

#### Scenario: An empty value and a key without a value
- **WHEN** the table holds a move from `?u=` to `?page=2`, and from `?u` to `?u=&page=2`
- **THEN** the first is not a change of URL state alone, an empty value being no absent pair, and the second is one (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the cases "an empty value is not an absent pair", "a key without = has an empty value")

#### Scenario: A page without URL state
- **WHEN** the table holds a move from `?tag=go&sort=new` to `?sort=new&tag=go` on a page that declares no key
- **THEN** it is not a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the case "the same pairs on a page without URL state")

#### Scenario: Back and forward between the same pairs
- **WHEN** a link, back and forward move between `/a?a=1&utm=x&b=2` and `/a?b=2&utm=x&f=1&a=1`, and, after the address was written by a field, back moves to the entry whose pairs a link gave in another order, under both drivers
- **THEN** nothing is fetched, each entry keeps its own address, and the signals are those of the entry (`browser/test/navigate.pairOrder.test.mjs`: `history: a link and back and forward between the same pairs in another order fetch nothing`, `history: back to the same pairs in the order a link gave them, from the order a write gave them, fetches nothing`, and `api: ...`)

#### Scenario: A pair that changed is fetched
- **WHEN** a link changes the value of a render key while the pairs are in another order, or changes the value of a pair no key declares
- **THEN** the destination is fetched (`browser/test/navigate.pairOrder.test.mjs`: `history: a render key that changed in another order is fetched`, `history: a pair no key declares that changed is fetched`, and `api: ...`)

#### Scenario: An entry is its address's text, on a page with followed keys
- **WHEN** a page on `/a?x=1&y=2` with the followed keys `f` and `g` follows a link to `/a?y=2&x=1`, then goes back, under both drivers
- **THEN** the address is `/a?y=2&x=1` with two entries and nothing fetched, and after back it is `/a?x=1&y=2`, two entries and nothing fetched (`browser/test/navigate.pairOrder.test.mjs`: `history: with followed keys, a link to the same pairs in another order adds an entry and fetches nothing; back neither`, and `api: ...`)

#### Scenario: An entry is its address's text, on a page without a key
- **WHEN** a page on `/a?x=1&y=2` that declares no key follows a link to `/a?y=2&x=1`, then goes back and forward, under both drivers
- **THEN** the link is fetched once and adds an entry, and back and forward fetch nothing, the addresses being `/a?x=1&y=2` and `/a?y=2&x=1` (`browser/test/navigate.pairOrder.test.mjs`: `history: without keys, a link to the same pairs in another order is fetched and adds an entry; back and forward fetch nothing`, and `api: ...`)

#### Scenario: A link to the address on screen
- **WHEN** a page without keys on `/a?x=1&y=2` follows a link to `/a?x=1&y=2`, under the History driver
- **THEN** the link is fetched and the entry is replaced: one entry, the same address (`browser/test/navigate.pairOrder.test.mjs`: `history: a link to the address on screen as written is fetched and replaces the entry`)

#### Scenario: Scroll positions are per entry
- **WHEN** a page on `/a?x=1&y=2`, with followed keys or without, is scrolled to 100, follows a link to `/a?y=2&x=1`, is scrolled to 300, goes back and forward, under the History driver
- **THEN** back restores 100 and forward restores 300 (`browser/test/navigate.pairOrder.test.mjs`: `history: two entries whose pairs differ only in order keep their own scroll positions (followed keys)` and `(no key)`)
