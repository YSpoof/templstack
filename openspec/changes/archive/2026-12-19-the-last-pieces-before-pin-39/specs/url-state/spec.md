## MODIFIED Requirements

### Requirement: Back and forward between URL states
Back or forward to an entry of the page on screen that differs from the
current URL only in the page's URL-state keys, none of them a render key
(requirement "Render keys"), SHALL set each such signal from the entry's URL
(its initial value when absent or invalid), restore the entry's scroll
position, and fetch nothing. An entry that differs in a render key SHALL be
shown as any navigation in place to the same page. A page on screen whose
render showed a flash has no URL-state keys for this and no entry that counts
as its own (requirement "A flash goes with the next navigation"): every entry
is fetched, one of the same address and one of another fragment included,
under both drivers.

#### Scenario: Back to the previous page number
- **WHEN** a visitor on `/posts?page=2`, reached by a link from `/posts`, goes back
- **THEN** `page` is 1, the shards that take it render again, and the page itself is not fetched

#### Scenario: Back over a render key
- **WHEN** a visitor on `/a`, whose key `page` is a render key, follows a link to `/a?page=2` and goes back, under the History driver and under the Navigation API driver
- **THEN** the address is `/a`, the page was requested for `/a?page=2` and again for `/a`, and the body is the one answered for `/a` (`browser/test/navigate.renderKeys.test.mjs`: `history: back over a render key change shows the earlier page again`, `api: back over a render key change shows the earlier page again`)

#### Scenario: Back from a flashed page to a state entry
- **WHEN** a visitor on `/a` follows a link to `/b`, then to `/b?tab=z` (URL state the page follows), submits a form whose redirect to `/b` sets a flash `Saved`, goes back and then forward, under both drivers
- **THEN** back fetches `/b?tab=z` and shows it without the flash, as a fresh load does, and forward shows `/b` without the flash (`browser/test/navigate.flashed.test.mjs`: `history: back from a flashed page to a state entry of the same page is fetched; forward again shows no flash`, and `api: ...`)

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
use of a value `Derived` from the key that is one of these, also through a
second `Derived`; a read inside a block that stops (a block the browser does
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
as a view's declaration does and the links the walk marks read its declared
default. The browser SHALL accept the words `flag` and `render` after a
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
field bound to a render key").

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
whether the server renders the navigation (the default) or the page's view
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
- **WHEN** a visitor arrives by clicks at `/list` (`page` and `q` read in a statement), follows the pager to 2 and to 3, goes back and forward, searches with a GET form and follows the pager of the search; at `/wizard` (`step` read in a statement) follows steps 2, 3, goes back, forward and follows step 1; and at `/mixed` (`v` read in a text and in a statement) follows `b`, `c`, goes back, forward and follows `a`, in both navigation modes
- **THEN** after each step the region text, the title, the current-link marks and the field values equal those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: `server` and `views`, pages `list`, `wizard` and `mixed`, steps `arrive again`, `pager 2`, `pager 3`, `back`, `forward`, `search e`, the GET form, `pager 2 of the search`, `back to the search`, `step 2`, `step 3`, `step 1`, `b`, `c`, `a`: all compared, the steps that carried the known difference included, which now agree)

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

### Requirement: The generator warns of a Set of a render key
The generator SHALL warn, at each call of `Set` or `SetOptimistic` of the
signal of a render key in the template that declares it, `NAME.Set changes URL
state "KEY", which this page reads where the browser does not follow it (READ):
the address changes but the page is not rendered again; link to the address
instead (a link, a GET form or ui.Go render the page for it), or read NAME
where the browser follows it`, READ being the first use of the key the browser
does not follow (a read as `page.Get()`, a helper call, a block that stops, the
component the signal is given to). Generation SHALL still succeed. A `Set` of
a key whose every use is followed SHALL NOT warn.

#### Scenario: A handler sets a render key
- **WHEN** a page reads `page.Get()` in a statement and a text and a handler calls `page.Set(2)`
- **THEN** the warning at the call is `app.templ:52:30: page.Set changes URL state "page", which this page reads where the browser does not follow it (page.Get()): the address changes but the page is not rendered again; link to the address instead (a link, a GET form or ui.Go render the page for it), or read page where the browser follows it`, and the handler of a page that reads its key only where the browser follows it, `page.Set(page.Get() + 1)` in `Markup`, has none (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

### Requirement: A flash goes with the next navigation
A page whose render got a flash from `ui.Flashed`, in a layout or in the page
(capability `flash-messages`, requirement "A page that showed a flash is
marked"), shows what a fresh load of any address shows no more, since the
flash is read once. While such a page is on screen no history entry SHALL
count as its own and it SHALL have no URL-state keys for the runtime: every
navigation from it SHALL be fetched, or, where the page's view renders
navigations (`ui.ServerNavigation(false)`), SHALL ask the server, and SHALL
replace what showed the flash: a link, a GET form, `ui.Go`, `ui.Replace`, back
and forward, also one whose destination differs from the address on screen
only in URL state, and a back or forward to an entry of the same address (one
a redirect made, or the application's `pushState`) or of another fragment of
it, under both drivers and in both navigation modes. The answer's frame
differs from the one on screen where a layout showed the flash, so the body,
and with it the layouts, are replaced and the flash is gone; a flash the page
region alone read is replaced with the page region. The mark SHALL count only
on the framework's script element, so a `data-templstack-flashed` written in
the page's own markup is ignored. The runtime SHALL read the mark again from
each page it shows, a document loaded with a flash included, so from a page
whose render got no flash a change of URL state alone SHALL fetch nothing, as
before. Two limits stand: a write of URL state without a navigation, by a
field bound to a `Query` signal or by `Set`, leaves the flash on screen, and so
does a click on a link to a fragment of the page, which moves within it.

#### Scenario: A link of URL state alone from a flashed page, History driver
- **WHEN** a visitor follows a link from `/a` to `/b`, whose layout shows the flash `Saved`, then a link to `/b?tab=z`, where `tab` is URL state the page follows, then a link to `/b`, under the History driver
- **THEN** after the first the flash shows; the second is fetched, swaps the body and the flash is gone; the third, from a page without a flash, is a change of URL state alone: nothing is fetched and the swap announced is `none` (`browser/test/navigate.flashed.test.mjs`: `history: the flash of the layout is gone after the next navigation, one of URL state alone`)

#### Scenario: A navigation of URL state alone from a flashed page, Navigation API driver
- **WHEN** the same steps run under the Navigation API driver
- **THEN** the same happens: the second is fetched and swaps the body, the flash is gone, and the third swaps nothing and fetches nothing (`browser/test/navigate.flashed.test.mjs`: `api: the flash of the layout is gone after the next navigation, one of URL state alone`)

#### Scenario: Navigations rendered by views
- **WHEN** the page `/b` showed a flash, its navigations are rendered by views, and the visitor follows a link to `/b?tab=z`
- **THEN** the server is asked for the page with the frame the page on screen carries, answers it as `server` with a body swap, and the flash is gone; the link back to `/b`, from the page without a flash, asks nothing and swaps nothing (`browser/test/navigate.flashed.test.mjs`: `views: the flash of the layout is gone after the next navigation, one of URL state alone: the server answers it, as the frames differ`)

#### Scenario: An entry of the same address
- **WHEN** a procedure's redirect to the address on screen shows a flash, and the visitor goes back; then the redirect shows a flash again, the application calls `history.pushState` to the same address, and the visitor goes back
- **THEN** each back fetches the address (`/b`) and shows it without the flash, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: from a flashed page every back and forward is fetched, to an entry of the same address too`, and `api: ...`)

#### Scenario: A back that changes the fragment alone
- **WHEN** a page `/b` is shown with a flash, the application pushes the entry `/b#x`, and the visitor goes back to `/b`
- **THEN** the page is fetched and shown without the flash, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: from a flashed page a back that changes the fragment alone is fetched too`, and `api: ...`)

#### Scenario: `ui.Go` and a GET form from a flashed page
- **WHEN** `/b` is on screen with the flash `Saved` and `ui.Go("/b?tab=y")` runs, then, after another flash, a GET form to `/b` submits `tab=w`
- **THEN** each is fetched, shown without the flash, and the address is `/b?tab=y` and `/b?tab=w`; the form's default is prevented, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: from a flashed page ui.Go and a GET form that change URL state alone are fetched`, and `api: ...`)

#### Scenario: A flash the page region read
- **WHEN** the flash is read in the page region alone and the visitor follows a link of URL state alone to `/b?tab=z`
- **THEN** the page region is replaced (`swap` `page`) and the flash is gone, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: a flash read in the page region alone is gone after the next navigation, one of URL state alone`, and `api: ...`)

#### Scenario: A document loaded with a flash
- **WHEN** the first document carries the mark and shows the flash, and `ui.Go("/a?tab=z")` runs
- **THEN** the destination is fetched and no flash shows, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: a document loaded with a flash fetches the first navigation from it, one of URL state alone`, and `api: ...`)

#### Scenario: A mark in the page's markup
- **WHEN** the layout holds a `data-templstack-flashed` on a `p` and on a script element that is not the framework's, and `ui.Go("/a?tab=z")` runs
- **THEN** it is a change of URL state alone: nothing is fetched and the swap is `none`, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: the mark in the page's own markup, not on the framework's script element, counts for nothing`, and `api: ...`)

#### Scenario: The flash of a mutation's redirect against a fresh load
- **WHEN** a visitor on `/edit` submits the form `save`, which sets the flash `Saved version 2` and redirects to `/edit?saved=1` (`saved` is a presence flag read in a block), then submits `touch` on that address, which redirects to the same address with the flash `Touched version 3`, and follows the link to `/edit`, in both navigation modes
- **THEN** after `save` and after `touch` one flash shows, the one set, and after the link, which differs from the address on screen in URL state alone, no flash shows and the region text, title, marks and field values equal those of a fresh load of `/edit` (`browser/e2e/freshload` `TestFreshLoad`: `server/edit` and `views/edit`, steps `save`, `touch, redirected to the same address`, `edit again`, and the page's `check`)

#### Scenario: Back to a flashed entry and over a flash
- **WHEN** after `edit again` the visitor on `/edit` goes back to the touched entry, follows the link to `/edit` again (URL state alone), submits `touch` once more, and goes back over that flash, in both navigation modes
- **THEN** the third `touch` shows one flash, `Touched version 4`; after going back, after the link and after the second back no flash shows, and each step equals a fresh load of its address (`browser/e2e/freshload` `TestFreshLoad`: `server/edit` and `views/edit`, steps `back to the touched entry`, `edit again, URL state alone`, `touch after the state entry`, `back over the flash`, and the page's `check`)

## ADDED Requirements

### Requirement: The generator warns of a field bound to a render key
The generator SHALL warn, at each call of `Bind`, `BindAt`, `BindField` or
`BindGroup` whose signal is directly the signal of a render key (a bind of
another expression does not warn), `NAME is bound to a field, and URL state
"KEY" is read where the browser does not follow it (READ): typing changes the
address but the page is not rendered again, so that read keeps the old value;
read NAME where the browser follows it, or submit the field in a GET form
(name="KEY"), which renders the page again`, READ being the first use of the
key the browser does not follow. Generation SHALL still succeed. A field bound
to a key whose every use is followed SHALL NOT warn.

#### Scenario: A field bound to a key read in a statement
- **WHEN** a page binds a field with `<input { Bind(q)... }/>` and reads `{{ term := q.Get() }}`, `q` being `Query(ctx, "bq", "")`
- **THEN** the warning at the `Bind` is `uses.templ:103:11: q is bound to a field, and URL state "bq" is read where the browser does not follow it (q.Get()): typing changes the address but the page is not rendered again, so that read keeps the old value; read q where the browser follows it, or submit the field in a GET form (name="bq"), which renders the page again` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)
