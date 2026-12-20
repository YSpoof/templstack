## MODIFIED Requirements

### Requirement: Links to the page on screen
The runtime SHALL set `aria-current="page"` on every link of the page that the
rule "Which links are current" accepts: on the loaded page, on a page shown in
place, on a shard's new content, and on a link whose `href` a reactive
attribute changed. On a first load and on a body swap the walk SHALL hold its
marks back and mark every link of the document once at the end, in one pass,
once every key of the page is bound (the page's and the region's held render
keys, requirement "Render keys" of `url-state`), as a region swap and
`RefreshPage` mark them, the links inside a wholly kept element included on a
first load. A start that throws half way SHALL still end its hold on the
marks and mark the links of what is bound, in a `finally`, so that the
contexts copied from the page's (a shard's answer, a row, a block, a region)
mark theirs as they arrive; an error thrown by that marking is logged
(`templstack: the links of the page were not marked`) and the start's own
error surfaces. The links SHALL be marked again, once per change, wherever
the address changes without a page navigation: after a navigation that swaps
nothing, a change of URL state alone by a link, a GET form or `ui.Go`, back or
forward between entries of the page on screen, and a field or `Set` that
writes a `Query` signal to the address (after its debounce, once per write). A
link that stops being current SHALL lose the mark the runtime set. A document
in which the runtime binds nothing SHALL get no mark. The links the page on
screen shows SHALL be those a fresh load of its address marks, the
default-value link of a key read only in statements included ("Which links are
current"). One limit stands: the
application's own `history.pushState` and `replaceState` do not mark again; the
links are marked at the next navigation or shard render.

#### Scenario: Navigation bar after a navigation
- **WHEN** the page `/about` has links to `/` and `/about` and a visitor navigates in place to `/`
- **THEN** on the new page the link to `/` carries `aria-current="page"` and the link to `/about` does not

#### Scenario: A start that throws half way
- **WHEN** the walk of a first load throws on a marker after a shard bound its signal, then the shard's signal is set and its answer brings a link to the address on screen
- **THEN** the links already bound are marked current, the answer's link is marked too, and the start throws the walk's error (`browser/test/runtime.startThrows.test.mjs`: `a start whose walk throws on a marker: the links bound and a later shard answer's are marked`)

#### Scenario: A marking that fails after a failed start
- **WHEN** the walk of a first load throws and the search of the links in the marking throws as well
- **THEN** the start throws the walk's error and the marking's is logged once as `templstack: the links of the page were not marked` (`browser/test/runtime.startThrows.test.mjs`: `a start that throws, then fails to mark its links: the start's error is thrown, the marking's logged`)

#### Scenario: Shard content
- **WHEN** a shard rendered again holds a link to the page on screen
- **THEN** that link carries `aria-current="page"`

#### Scenario: Reactive href
- **WHEN** a reactive `href` of a link the runtime marked changes to another page
- **THEN** the link no longer carries `aria-current`

#### Scenario: A change of URL state alone
- **WHEN** the page `/a` declares the URL state `page` (an int, 1 at first) and holds links to `/a?page=1`, `/a?page=2` and `/a`, and a visitor follows the link to `/a?page=2`, then the link to `/a?page=1`, under the History driver and under the Navigation API driver
- **THEN** the links to `/a?page=1` and `/a` are marked at first; after the first click the links to `/a?page=2` and `/a` are marked and the one to `/a?page=1` is not; after the second, the first and the third again (`browser/test/current.query.test.mjs`: `history: a change of URL state alone marks the links for the new address`, `api: a change of URL state alone marks the links for the new address`)

#### Scenario: Marking again by call
- **WHEN** `markLinks` runs for a document whose address changed to `/items?page=3`, holding links to `/items?page=1` to `/items?page=5`
- **THEN** only the link to `/items?page=3` is marked (`browser/test/current.query.test.mjs`: `markLinks marks the links for the address on screen`)

#### Scenario: Back and forward within the page
- **WHEN** the page `/a` declares the URL state `page` (an int, 1 at first) and holds links `p1` to `/a?page=1` and `p2` to `/a?page=2`, a visitor follows `p2`, goes back, then forward, under the History driver and under the Navigation API driver
- **THEN** after back the address is `/a` and only `p1` is marked; after forward the address is `/a?page=2` and only `p2` is marked (`browser/test/current.query.test.mjs`: `history: back and forward over two URL states mark the links for each`, and `api: ...`)

#### Scenario: The marks against a fresh load
- **WHEN** a visitor arrives by clicks at `/filter` (`tag` read where the browser follows it) and follows its filter links, goes back and forward, and at `/list`, `/wizard` and `/mixed` (keys read in statements) follows the pager, the steps and the choices, goes back and forward, in both navigation modes
- **THEN** after each step the links marked current, those of the navigation bar and of the page region, are those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: steps `filter sweet`, `filter salty`, `back`, `forward`, `filter all` of `filter`, and every step of `list`, `wizard` and `mixed`, those that carried the default-value difference included)

#### Scenario: A field's write
- **WHEN** a field sets the `page` signal to 2 on `/a`
- **THEN** before its debounce ends the address is unchanged and the link to `/a?page=1` is marked; when it ends the address is `/a?page=2`, the link to `/a?page=2` is marked and the one to `/a?page=1` is not (`browser/test/current.query.test.mjs`: `history: a field's write of URL state marks the links for the address it wrote`, and `api: ...`)

#### Scenario: One pass per change
- **WHEN** a visitor follows a link that changes URL state alone
- **THEN** the body's links were queried once (`browser/test/current.query.test.mjs`: `history: a change of URL state by a link marks the links in one pass`, and `api: ...`)

