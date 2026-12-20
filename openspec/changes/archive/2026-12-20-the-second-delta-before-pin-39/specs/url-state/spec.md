## MODIFIED Requirements

### Requirement: Pending writes and navigation
A write of URL state not yet made SHALL be made at once when the runtime
starts a navigation and when the page is hidden, and SHALL be dropped when
back or forward changes the current entry first, with the change of URL state
held back while writes were paused for a navigation under way, which was for
the entry left (`dropWrites`). A waiting write (`Bind(s, Debounce(d))`,
`Lazy`) of a field SHALL be held by the focused field alone (a field that
lost the focus got `change`, which made it). On a back or forward (a
traversal) that write SHALL be made first, in this order: the effects of the
state left run once with the typed text, the write of URL state they cause is
dropped, so that neither the entry left nor the entry reached is written to
(no `replaceState` touches either, no write comes late), then the entry
reached is shown as it was, its field included; forward alike. This holds for
a traversal within the page (URL state alone), to another page shown in
place, from a page that showed a flash, and, under the Navigation API driver,
for an entry the runtime loads as a document and for a traversal to another
document (the `navigate` event fires before the page goes); under the History
driver an entry the runtime loads as a document gets it too, while a back or
forward to another document gives the page no event, so no write is made. A
field bound to a `Query` signal itself SHALL do the same. A link, a GET form,
`ui.Go` and `ui.Replace` SHALL make the write when the navigation begins, as
before. A traversal the leave guard refuses (Navigation API driver only) SHALL
make no write at the refusal: the page stays, and the write lands after its
own wait, on the entry still shown. While a traversal makes the focused
field's waiting write, the traversal SHALL win: a navigation the effects of the
state left start (`ui.Go`, to another page or to a state-only address) SHALL do
nothing and return false (no flush, no address write, no navigation), so that
the entry reached is shown, not rewritten, and the effect ran once with the
typed text; under the Navigation API driver the handlers of the traversal SHALL
return without showing the entry when a newer navigation took over while they
awaited the write, and a second back by the visitor meanwhile SHALL end on the
entry it reaches. Limits: a procedure an effect calls with
the typed text is an ordinary call, which the browser may cancel when the page
goes (only a leave handler's lasting call outlives it); an unrelated URL-state
write still waiting for the entry left is dropped by the Navigation API driver
on a back to another document, while without the Navigation API `pagehide`
writes it into the entry left (a `replaceState` inside a traversal's `navigate`
handler would abort the traversal).

#### Scenario: Link right after typing
- **WHEN** the visitor types into the field bound to `q` and clicks a link to another page within 300 ms, then goes back
- **THEN** the entry gone back to holds the typed value and shows it

#### Scenario: A link with typed text waiting
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, types `x` into a field bound with a waiting write, and follows a link to `/b`
- **THEN** the effects of the page left see `an` and `anx`, `/b` is shown and no address is written, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: a link with typed text waiting: the effects see it before the page leaves; nothing is written`, and `api: ...`)

#### Scenario: Back with typed text waiting
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, types `x` into the focused field bound with `Debounce(300)` or `Lazy`, whose effect on the text saves it and sets `q` and `page`, and goes back before the wait ends
- **THEN** the effect saw `an`, `anx` and `` once each in that order, the address is `/a`, the field shows nothing, the request made for the typed text was aborted, neither entry was written and nothing is saved late, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history, debounce:300: back with typed text waiting shows the entry reached as it was; the typed text reaches the effects first`, `history, lazy: ...`, `api, debounce:300: ...`, `api, lazy: ...`)

#### Scenario: Forward with typed text waiting
- **WHEN** the visitor goes back to `/a`, types `x` and goes forward to `/a?q=an&page=2`
- **THEN** the effects saw `x` once, the entry reached is shown with its field `an`, and neither entry was written, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history: forward with typed text waiting shows the entry reached as it was`, and `api: ...`)

#### Scenario: A field bound to the key itself
- **WHEN** the field is bound to the `Query` signal `q` and the visitor types `x` and goes back
- **THEN** the effects saw the typed text once, the address is `/a`, `q` is empty and neither entry was written, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history: back with typed text waiting in a field bound to URL state itself`, and `api: ...`)

#### Scenario: Forward to another page
- **WHEN** the visitor goes back from `/b` to `/a`, types `x` and goes forward, and, in another run, `/b?tab=` was the entry (a URL state the writer would write as `/b`)
- **THEN** the effect saw `x` once, `/b` is shown, no entry is written and `/b?tab=` keeps its address, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: forward to another page with typed text waiting: the page left's effect sees it once; nothing is written`, `history: forward to another page's entry with its URL state written out: the entry keeps its address`, and `api: ...`)

#### Scenario: Back from a flashed page
- **WHEN** a page `/a` shows a flash, the visitor types `x` and goes back
- **THEN** the effect saw `x`, the page was fetched and is shown as it was without the flash and no entry was written, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: back from a flashed page with typed text waiting: fetched, shown as it was; nothing is written`, and `api: ...`)

#### Scenario: A traversal to a document
- **WHEN** a visitor types `x` and goes forward to an entry the runtime does not know (loaded as a document)
- **THEN** the effects saw `x` once before the load and nothing is written, under both drivers; under the Navigation API driver a traversal to another origin's document does the same (`browser/test/navigate.waitingWriteDocument.test.mjs`: `history: forward to an entry loaded as a document with typed text waiting: the effects see it before the load`, `api: ...`, `api: back to another document with typed text waiting: the effects see it before the page leaves`)

#### Scenario: A traversal the leave guard refuses
- **WHEN** a visitor types `x` and goes forward under the Navigation API driver and the leave guard's question is answered no
- **THEN** nothing is saved at the refusal and the page stays on `/a`; 300 ms later the effects saw `x` and the signal is set, and 3 seconds later the address is `/a?q=x` on the entry still shown (`browser/test/navigate.waitingWritePages.test.mjs`: `api: a forward the leave guard refuses keeps the page and its waiting write, which lands after its delay`)

#### Scenario: A navigation the effects of the state left start
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, types `x` into the focused field, whose effect on text ending in `x` calls `ui.Go` to `/b` (in another run to `/a?q=zz`), and goes back before the wait ends
- **THEN** the `Go` returned false once, the effect saw `an` and `anx` and `` once each, the address is `/a`, the field shows nothing and `/a` is shown, no entry was written and no entry was added, and under the Navigation API driver no `replaceState` ran, under both drivers (`browser/test/navigate.waitingWriteGo.test.mjs`: `history: back while an effect of the typed text calls ui.Go to /b: the Go is not started; the entry reached is shown`, `history: ... to /a?q=zz: ...`, and `api: ...`)

#### Scenario: A second back while the first makes the write
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, then to `/a?q=b&page=3`, types `x` and goes back twice at once (a second back while the first makes the write)
- **THEN** the effects saw `bx` once, the address is `/a` with its field empty and nothing pending, the entries are those of before and none was written, under both drivers (`browser/test/navigate.waitingWriteGo.test.mjs`: `history: a second back while the first makes the waiting write: the entry it reaches is shown`, and `api: ...`)

#### Scenario: A change held back while writes are paused
- **WHEN** writes are paused for a navigation, a URL-state signal changes, back or forward drops the waiting writes, and writes resume
- **THEN** nothing is written to the address (`browser/test/runtime.urlstate.test.mjs`: `dropWrites forgets a change held back while writes are paused`)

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
render and counts; a use of a value `Derived` from the key that is one
of these, also through a second `Derived`; a read inside a block that stops (a block the browser does
not render again, which only the server renders); and a title computed from
such a value, which is one more use of it. The generator SHALL write a render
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
warn; a statement of a layout read with a reused frame is not rendered again;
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

#### Scenario: A key of the region the runtime skips
- **WHEN** a page the server rendered carries the entry `["0:1","i","1",["q","page","1","render"]]` in its signal table, its page region's comments stand in a table, so that the runtime skips the region, and the layout's header holds a link to `/a?page=1` before it
- **THEN** the key is bound with the page's context, `page` is 1, and the header link is marked current; a navigation away swaps the body and binds the key anew, with no console error that it is bound to another signal (`browser/test/navigate.skippedRegionKey.test.mjs`: `a skipped region's render key is bound with the page, and the link holding its default is marked`, `a navigation from a page whose region was skipped swaps the body and binds the key anew`)
