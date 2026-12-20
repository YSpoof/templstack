## MODIFIED Requirements

### Requirement: Navigation request and event
The runtime's page requests SHALL carry the header `X-Templstack-Navigate: 1`.
After a page was shown in place, the event `templstack:navigate` with
`{url, driver, swap, render, status}` SHALL fire on the document, `swap` being
`"page"` when only the page region was replaced, `"body"` when the body was
and `"none"` when only URL state changed; `render` being `"browser"`,
`"server"` or `"none"`. `status` SHALL be the HTTP status of the answer the
page on screen came from: the response's status for a fetched navigation (an
error page shown in place reports its 404 or 500; a redirect, its final
answer's), 200 for a page rendered by its view, the status of the page it
changes for a change of URL state alone, the answer's status again for back or
forward, which fetch again, and for the first page, loaded as a document, the
`responseStatus` of Navigation Timing, or 200 where the browser gives none.
Only a page shown puts a status anew: a back or forward within URL state (which
shows no page and fires no event), a navigation that failed and one a newer
navigation or a change of URL state alone aborted SHALL leave the status of the
page on screen, which the next event reports.
After a refresh of the page the detail SHALL carry one more member,
`refresh: true`.

#### Scenario: Request header
- **WHEN** a link is followed in place
- **THEN** the request carries `X-Templstack-Navigate: 1`

#### Scenario: Event after the swap
- **WHEN** a page was shown in place
- **THEN** `templstack:navigate` fired on the document with the page's URL, the name of the driver, the kind of swap and the status of the answer (`browser/test/navigate.api.test.mjs`: `a navigation from a marked link is shown in place`)

#### Scenario: Event after a change of URL state
- **WHEN** a link changes only the page's URL state, after a region swap
- **THEN** `templstack:navigate` fired with `swap` `"none"`

#### Scenario: Event after a refresh
- **WHEN** the page was refreshed in place
- **THEN** `templstack:navigate` fired with the page's URL, the driver, the kind of swap, the status and `refresh: true` (`browser/test/navigate.refresh.test.mjs`: `history: a refresh adds no entry, asks no guard, fires no leave and says refresh`, and `api: ...`)

#### Scenario: Who rendered
- **WHEN** a page's view rendered the region in the browser
- **THEN** `render` is `"browser"`; after a server's page it is `"server"`

#### Scenario: An error page shown in place
- **WHEN** a visitor follows links in place to a page that answers 404, to one that answers 500, to one that answers 200, and to a path the framework redirects to the 404 page, under the History driver and under the Navigation API driver
- **THEN** the events report `status` 404, 500, 200 and 404, each with `swap` `"body"` (`browser/test/navigate.status.test.mjs`: `history: a page shown in place reports the status of its answer, a redirect its final one's`, and `api: ...`)

#### Scenario: Back to an error page
- **WHEN** a visitor goes back to an entry whose page answered 404, from the page after it
- **THEN** the page is fetched again and `templstack:navigate` reports `status` 404 (`browser/test/navigate.status.test.mjs`: `history: back to an error page reports the status of its answer again`, and `api: ...`)

#### Scenario: A change of URL state keeps the status
- **WHEN** a visitor changes URL state alone of a page that answered 200, follows a link to a page that answers 404, and changes URL state alone of that page
- **THEN** the events report `status` 200 with `swap` `"none"`, 404 with `swap` `"body"`, and 404 with `swap` `"none"` (`browser/test/navigate.status.test.mjs`: `history: a change of URL state alone keeps the status of the page it changes`, and `api: ...`)

#### Scenario: The status after a back within URL state
- **WHEN** a visitor on `/missing`, a page that answered 404 and declares `page`, follows `/missing?page=2`, goes back to `/missing`, and follows `/missing?page=3`
- **THEN** the back fires no event, and the events report `swap` `"none"` with `status` 404 for `?page=2` and for `?page=3`; if the visitor follows `/b` after the back instead, the event reports `"body"` with `status` 200, its own (`browser/test/pins.statusAfterBack.test.mjs`: `history: after a back within URL state the next event reports the status of the page`, `history: a page shown after a back within URL state reports its own status`, and `api: ...`)

#### Scenario: A navigation that failed
- **WHEN** the navigation to `/offline` from `/missing` fails without an answer and the visitor then follows `/missing?page=2`
- **THEN** the page `/offline` is loaded as a document, and the next event reports `swap` `"none"` with `status` 404 (`browser/test/pins.statusAfterBack.test.mjs`: `history: a navigation that failed leaves the status of the page on screen`, and `api: ...`)

#### Scenario: A navigation that was aborted
- **WHEN** a navigation to `/broken`, which never answers, is aborted by a navigation to `/b`, and then `/b?page=2` is followed; or is aborted by a change of URL state alone to `/missing?page=2`
- **THEN** the events report `"body"` with `status` 200 for `/b` and `"none"` with 200 for `/b?page=2`; or `"none"` with 404 for `/missing?page=2` (`browser/test/pins.statusAfterBack.test.mjs`: `history: a navigation aborted by a newer one leaves the status; the newer reports its own`, `history: a navigation aborted by a change of URL state alone leaves the status of the page on screen`, and `api: ...`)

#### Scenario: The loaded page's status
- **WHEN** the page was loaded as a document that answered 404, the browser reports `responseStatus` 404, and a link changes URL state alone
- **THEN** `templstack:navigate` reports `status` 404 (`browser/test/navigate.status.test.mjs`: `history: a change of URL state alone on a loaded error page reports the document's status`)

#### Scenario: The browser gives no status
- **WHEN** the page was loaded as a document in a window whose `performance` gives no navigation entry, and a link changes URL state alone
- **THEN** `templstack:navigate` reports `status` 200 (`browser/test/navigate.status.test.mjs`: the first event of `history: a change of URL state alone keeps the status of the page it changes`)

#### Scenario: A page its view rendered
- **WHEN** a page's view renders the page in the browser, and the next link goes to a page the server answers with 404
- **THEN** the events report `render` `"browser"` with `status` 200, then `render` `"server"` with `status` 404 (`browser/test/navigate.status.test.mjs`: `a page its view rendered in the browser reports 200; an error page the server answered its status`)

### Requirement: Links to the page on screen
The runtime SHALL set `aria-current="page"` on every link of the page that the
rule "Which links are current" accepts: on the loaded page, on a page shown in
place, on a shard's new content, and on a link whose `href` a reactive
attribute changed. On a first load and on a body swap the walk SHALL hold its
marks back and mark every link of the document once at the end, in one pass,
once every key of the page is bound (the page's and the region's held render
keys, requirement "Render keys" of `url-state`), as a region swap and
`RefreshPage` mark them. The links inside a wholly kept element (`Keep()`)
SHALL be marked too, on a first load and after a body swap, a region swap and a
refresh in place alike. A start that throws half way SHALL still end its hold on the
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

#### Scenario: A link inside a kept element
- **WHEN** a layout holds a wholly kept element with a link to `/a`, and `/a` is loaded, then left by a body swap to `/c` and a region swap to `/b` and reached again by each, and `/a` is refreshed in place
- **THEN** the link is marked after the first load, loses the mark away from `/a`, is marked again after the swap back, the element being the same one, and is marked after the refresh (`browser/test/pins.keptLinkMarked.test.mjs`: `a link inside a kept element is marked after a fresh load of its page`, `... is unmarked away from its page and marked back after a body swap`, `... after a page swap`, `... is marked after a refresh in place of its page`)

#### Scenario: A handler's Set of a followed key
- **WHEN** the page `/a` declares the URL state `page`, followed, holds links to `/a?page=1` and `/a?page=2`, and a handler calls `page.Set(2)`, then one calls `page.Set(1)`, under both drivers
- **THEN** the links are not marked anew before the address is written; once its debounce ended the address is `/a?page=2` and the link to `/a?page=2` is marked, the other not; after the second write the address is `/a` and the link to `/a?page=1` is marked (`browser/test/pins.handlerSetMarks.test.mjs`: `history: a handler's Set of a followed key marks the links for the address once it is written`, and `api: ...`)

#### Scenario: The application's own pushState and replaceState
- **WHEN** the application calls `history.pushState`, or `history.replaceState`, to `/a?page=2` on a page that declares `page` and holds links to `/a?page=1` to `/a?page=3`, and a visitor then follows the link to `/a?page=3`, under both drivers
- **THEN** the address is `/a?page=2` and the marks are those of before (only the link to `/a?page=1`); after the visitor's navigation only the link to `/a?page=3` is marked (`browser/test/pins.appHistoryMarks.test.mjs`: `history: the application's pushState of ?page=2 leaves the marks of before; ...`, `... replaceState ...`, and `api: ...`)
