## MODIFIED Requirements

### Requirement: Back and forward between URL states
Back or forward to an entry of the page on screen that differs from the
current URL only in the page's URL-state keys, none of them a render key
(requirement "Render keys"), SHALL set each such signal from the entry's URL
(its initial value when absent or invalid), restore the entry's scroll
position, and fetch nothing. An entry that differs in a render key SHALL be
shown as any navigation in place to the same page. A page on screen whose
render showed a flash has no URL-state keys for this (requirement "A flash
goes with the next navigation"): every entry is fetched.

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
`templstack:navigate`. Any other destination SHALL be navigated as before,
and so SHALL every destination from a page on screen whose render showed a
flash (requirement "A flash goes with the next navigation").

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
shown. From a page on screen whose render showed a flash they SHALL fetch the
destination (requirement "A flash goes with the next navigation").

#### Scenario: Next page from a handler
- **WHEN** a handler on `/posts` runs `ui.Go("/posts?page=2")` and `/posts` declares `page`, which it reads only where the browser follows it
- **THEN** `page` is 2, a history entry was added and no request for the page was made (`browser/test/navigate.urlstate.test.mjs`: `history: ui.Go to a URL-state change sets the signal without a fetch`, and `api: ...`)

### Requirement: URL-state changes keep the document
A navigation that changes only URL state SHALL set no pending mark and SHALL
NOT ask the leave guard: the document and its unsaved input stay, and so does
the page's local state, a counter or a field no address holds. What the page
then shows SHALL be what a fresh load of the address it ends at shows in its
region text, title, current-link marks and field values, local state apart.

#### Scenario: Guarded page
- **WHEN** a leave guard is true and the visitor follows a pager link that changes only `page`
- **THEN** no confirmation appears and the signals are set

#### Scenario: Local state and a fresh load
- **WHEN** a visitor arrives by clicks at `/filter`, which reads `tag` only where the browser follows it (a text, an attribute, a block), raises a local counter twice, types `kept` into a local field, follows the filter links `?tag=sweet`, `?tag=salty`, goes back, forward, and follows `?tag=all`, in both navigation modes (`ui.ServerNavigation`)
- **THEN** after each step the counter reads 2 and the field `kept`, and the page's region text, title, current-link marks and field values equal those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: `server/filter` and `views/filter`, steps `more twice`, `filter sweet`, `filter salty`, `back`, `forward`, `filter all`, and the page's `check`)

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
does (`ui.ServerNavigation(false)`), also after back and forward; one
difference stands (requirement "Which links are current" in capability
`client-navigation`: the default-value link of a key read only in
statements).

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
- **THEN** after each step the region text, the title, the current-link marks and the field values equal those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: `server` and `views`, pages `list`, `wizard` and `mixed`, steps `pager 2`, `pager 3`, `back`, `forward`, `pager 2 of the search`, `step 2`, `step 3`, `step 1`, `b`, `c`, `a`; the step `search e`, the GET form, is run too and is skipped, with the difference reported, where it meets the one known difference)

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

### Requirement: A flash goes with the next navigation
A page whose render got a flash from `ui.Flashed`, in a layout or in the page
(capability `flash-messages`, requirement "A page that showed a flash is
marked"), shows what a fresh load of any address shows no more, since the
flash is read once. While such a page is on screen it SHALL have no URL-state
keys for the runtime: every navigation from it SHALL be fetched, or, where
the page's view renders navigations (`ui.ServerNavigation(false)`), SHALL ask
the server, and SHALL replace the body: a link, a GET form, `ui.Go`,
`ui.Replace`, back and forward, also one whose destination differs from the
address on screen only in URL state, under both drivers and in both
navigation modes. The answer's frame differs from the one on screen where a
layout showed the flash, so the layouts are replaced and the flash is gone. The runtime SHALL
read the mark again from each page it shows, so from a page whose render got
no flash a change of URL state alone SHALL fetch nothing, as before. A write
of URL state without a navigation, by a field bound to a `Query` signal or by
`Set`, SHALL leave the flash on screen: one limit stands.

#### Scenario: A link of URL state alone from a flashed page, History driver
- **WHEN** the layout of the page `/b` shows the flash `Saved`, and the visitor follows a link to `/b?tab=z`, where `tab` is URL state the page follows, then goes back to `/b`, then follows the link to `/b?tab=z` again
- **THEN** the first link is fetched and shown with a body swap and the flash is gone; going back fetches nothing, the flash stays gone, and the last link, from a page without a flash, is a change of URL state alone, which fetches nothing and announces `swap` `none` (`browser/test/navigate.flashed.test.mjs`: `history: the flash of the layout is gone after the next navigation, one of URL state alone`)

#### Scenario: A navigation of URL state alone from a flashed page, Navigation API driver
- **WHEN** the same page is on screen under the Navigation API driver and `go` is called for `/b?tab=z`, and then for `/b`
- **THEN** the first is fetched and swaps the body, the flash is gone, and the second, from a page without a flash, swaps nothing and fetches nothing (`browser/test/navigate.flashed.test.mjs`: `api: the flash of the layout is gone after the next navigation, one of URL state alone`)

#### Scenario: Navigations rendered by views
- **WHEN** the page `/b` showed a flash, its navigations are rendered by views, and the visitor follows a link to `/b?tab=z`
- **THEN** the server is asked for the page with the frame the page on screen carries, answers it as `server` with a body swap, and the flash is gone; the link back to `/b`, from the page without a flash, asks nothing and swaps nothing (`browser/test/navigate.flashed.test.mjs`: `views: the flash of the layout is gone after the next navigation, one of URL state alone: the server answers it, as the frames differ`)

#### Scenario: The flash of a mutation's redirect against a fresh load
- **WHEN** a visitor on `/edit` submits the form `save`, which sets the flash `Saved version 2` and redirects to `/edit?saved=1` (`saved` is a presence flag read in a block), then submits `touch` on that address, which redirects to the same address with the flash `Touched version 3`, and follows the link to `/edit`, in both navigation modes
- **THEN** after `save` and after `touch` one flash shows, the one set, and after the link, which differs from the address on screen in URL state alone, no flash shows and the region text, title, marks and field values equal those of a fresh load of `/edit` (`browser/e2e/freshload` `TestFreshLoad`: `server/edit` and `views/edit`, steps `save`, `touch, redirected to the same address`, `edit again`, and the page's `check`)
