## MODIFIED Requirements

### Requirement: A navigation that changes a render key keeps the page's State
A navigation that changes a render key and stays on the same page SHALL keep
the value of each `State` and `LiveState` of the page region that moves only
from that `State` to ITSELF in the render it shows: a region swap that is not a
refresh (`ui.RefreshPage` SHALL be as it was) between two addresses that are
equal once every `Query` key the page binds is left out and in which the value
of some such key differs, under both drivers, rendered by the server or by the
page's view. THE INVARIANT: a value moves only from a `State` to itself. Each
position of the region's list of `State` calls (member `k` of the server's
table, `$.seed` in a view) SHALL be judged alone, against the same position of
the list of the last render: the value at a position SHALL be kept only when the
old entry and the new entry there are both keepable (their keys a list, not
`null`), with the same identity, the same type and the same site, none of the
new entry's keys changed in the navigation, and the type is one the wire
carries (not `"?"`). Any other position SHALL start again from its seed, as a
fresh load shows it, and SHALL NOT affect another: a list of another length
voids no other position, a position beyond the end of the old list starts again,
and an unknown `State` neither gives its value to another `State` nor takes one.
A site SHALL name the place of the call in the program, written `HASH:N`: eight
hexadecimal digits of the FNV-1a hash of the package's import path and the name
of the template the call stands in, and the order N of the call among that
template's `State` calls, the same on the server and in the view; two packages
of the same name SHALL have different sites, and no two `State` of a package
SHALL share one.

A `State` or `LiveState` call SHALL be keepable only when the generator judges
ALL of these, and unknown otherwise (the server then leaves the call as it is,
member `k` lists it with `null` keys, and a view declares it `$.seed(..., null)`):

- its call stands directly in a template's body, with the template's own `ctx`: a `State` made by a Go function, of a `.templ` or a `.go` file (one call for every caller, at any place and in any loop), and one made in a function literal, SHALL never be kept;
- it is not under an `if`, `else`, `for`, `switch` or type switch of a template, nor under Go control flow of a `{{ }}` statement (an `if`, `for`, `switch`, `select` or function literal), at any depth of components, children or component values: the generated code of the server and of the view SHALL say so to the render around each such template structure that holds a `State`, a component call, the children or a component value (`templstackref.VaryIn` and `VaryOut` on the server, `b.vary(1)` and `b.vary(-1)` in a view), and a `State` made while that runs SHALL be unknown, whatever its seed;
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
SHALL say once per page, for the first keepable `State` that starts again
because another `State` stood at its position in the last render, `templstack:
the State ID of the page PATH starts again from its seed across a navigation
that changes a render key: its place moved, another State stood there in the
last render (a State declared under a condition before it came or went, or a
component value chosen by code declares another); declare the States under a
condition after the others`, ID being the identity of that `State`.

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
- **THEN** the `State` of the other component starts again, not the text in it, and the counter at the top level is kept; the console says it once in development, naming that `State` (`the State 0:3 of the page /a starts again`) (`browser/test/navigate.keepState.places.test.mjs`: `History: a component value chosen by code declares its State at another site: that State starts again, the counter is kept, said once in development`, `Navigation API: ...`, `a view: ...`)

#### Scenario: States that moved
- **WHEN** a link brings a `State` under a condition that comes before the others, and a later link takes it away, then a link goes to an address with the same `State` as at first
- **THEN** after each of the first two navigations the counter, whose position held another `State`, starts again (`0`), the console says it once for both with the note above, and after the third the values are kept again (`browser/test/navigate.keepState.test.mjs`: `History: when the region's States moved the moved ones start again, said once in development`, `Navigation API: ...`; `browser/test/navigate.keepState.view.test.mjs`: `a view's region whose States moved starts the moved ones again, said once in development`)

#### Scenario: A note under a condition never gives its text to a search
- **WHEN** the old list of a region's `State` is a note's (a note `State` under a condition, then a search at the top level) and the new one a list's (the search, then a `State` under a condition), and then the reverse
- **THEN** nothing is kept either way: the search starts again and the note's text lands nowhere (`browser/test/navigate.keepState.entries.test.mjs`: `a note under a condition before a search does not give its value to the search after a render key's change`)

#### Scenario: Each position is judged alone
- **WHEN** the old and the new list hold the same keepable `State` at two positions (one of them seeded from `q`), two keepable `State` of different sites at a third, and an unknown `State` at the last; then the list with the `q` `State`'s key changed by the navigation; then the list with the first `State`'s type changed
- **THEN** the first list keeps the first and the `q` `State`; the second keeps only the first (a seed that reads a changed key starts again); the third keeps only the `q` `State` (another type is another `State`); the `State` of another site and the unknown ones start again each time and no position affects another (`browser/test/navigate.keepState.entries.test.mjs`: `each position is judged alone: the same State keeps its value beside one that starts again`)

#### Scenario: A list of another length
- **WHEN** the old list holds a keepable `State`, an unknown one and a keepable one, the new list two keepable ones at the same positions, and then the reverse
- **THEN** only the first position keeps its value each time: the second differs, a position beyond the shorter list's end starts again, and the lists' length voids no other position (`browser/test/navigate.keepState.entries.test.mjs`: `a list of another length: positions beyond the shorter list are not kept, the others judged alone`)

#### Scenario: The note names the State whose place moved
- **WHEN** in development a keepable `State` stands at a position of the new list that held an unknown one, the same navigation is judged twice, and another navigation's unknown `State` has no old entry
- **THEN** the console says once, for the page, `the page /doc`, `State 0:1` and `place` in the message, and nothing for the unknown `State` (`browser/test/navigate.keepState.entries.test.mjs`: `development says once per page which State starts again because its place moved`)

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
- **WHEN** a template (`Places`) holds a `State` under an `if` with a component under its `else`, and a loop over plain markup; another (`Rows`) calls a component that declares a `State` in a `for`; another (`Kinds`) calls a component in a case of a type switch; two others (`Seeds`, `Helper`) have no such structure
- **THEN** the generated code of `Places`, `Rows` and `Kinds` says `templstackref.VaryIn(ctx)` before and `templstackref.VaryOut(ctx)` after the whole `if` with its `else`, the whole `for` and the whole type switch, once each, and none around the loop of plain markup; that of `Seeds` and `Helper` says neither; the view says `b.vary(1)` as often as `b.vary(-1)` and at least once (`internal/templgen` `TestVaryingStructures`, `testdata/statekeys`)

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
- **WHEN** `KeepSites` is rendered at `/keepsites?page=2` in development: two `State` at the top level; under an `if`, an `else if`, an `else`, a `for` (two rows) and a `switch` case a `State` of its own, a component's, a component value's and the children's; then the top level's children, a component value and a component
- **THEN** member `k` lists the first two keepable, each `State` made under a condition unknown, and the last three keepable (`kk`, then unknown ones, then `kkk`) (`internal/coherence/pages` `TestKeepSitesEntries`)

#### Scenario: Which States of KeepServer are keepable
- **WHEN** `KeepServer`, which the server alone renders, is rendered at `/keepserver?page=2`: a `State` at the top level, two made by Go functions (of the `.templ` file and of a `.go` file), a component's in a case of a type switch, two rows' `State`, a shard's own `State` and a component's at the top level
- **THEN** member `k` lists the top level's keepable, the two Go-made ones unknown, the type switch case's unknown, the rows' unknown, none of the shard's, and the last keepable (`internal/coherence/pages` `TestKeepServerEntries`)

#### Scenario: A fresh load of a list page's State
- **WHEN** a visitor at `/list` adds to the counter, types a note in a bound field, opens a panel of a component in another file, expands a row, follows the pager, goes back and forward, searches `e`, follows the pager of the search and goes back, and then loads `/list?page=1` as a document, in both navigation modes
- **THEN** after each navigation that changes `page` or `q` the counter, the note and the panel are as they were, the draft, seeded from `q`, and the one seeded from `q.Peek()` show `e` after the search and nothing before; a row opened on page 1 is not open on page 2; a `State` seeded from the page's parameter shows what a fresh load shows; after the document load all start from their seeds (`browser/e2e/freshload` `TestFreshLoad`, page `list`: its `check`)

#### Scenario: A note before a search, in a clicked-through page
- **WHEN** a visitor at `/docs` (`id` read in a statement; a note, odd `id`, declares its note `State` under an `if` before the search `State` at the top level, a list, even `id`, declares its pick `State` under an `if` after it) types a note, follows the link to the list, types a search, follows the link to a note, types a search and a note, and follows the link to another note, in both navigation modes
- **THEN** the note's text never lands in the search: after the link to the list the search is empty (its place moved) and no pick shows a text, after the link back to the note the note and the search are empty, and between two notes the search keeps its text and the note starts again (`browser/e2e/freshload` `TestFreshLoad`, page `docs`: its `check`, the steps `type a note`, `to the list`, `type a search`, `to the note`, `type a search and a note`, `to another note`)

#### Scenario: Rows whose State a Go function makes
- **WHEN** a visitor at `/shelf` (rows listed by `page`, each row binding a note `State` made by a Go function, the page kept on the server) types in row 2, follows the pager to 2 and back to 1
- **THEN** the text shows in row 2 after typing, and no row carries a note after either link, as a fresh load shows (`browser/e2e/freshload` `TestFreshLoad`, page `shelf`: its `check`, the steps `type in row 2`, `pager 2`, `pager 1`)
