## MODIFIED Requirements

### Requirement: Link to the page already shown
A click on a link to a listed page whose URL equals the current URL as
written, with no fragment, SHALL load that page again in place and replace the
current history entry instead of adding one. A link to any other text SHALL
add an entry, also when it names the same state (its pairs in another order, a
URL-state key changed, a fragment added) and when a redirect brings it back to
the address on screen: an entry is its address's text (capability
`url-state`, requirement "Query pairs are compared by key").

#### Scenario: Same URL twice
- **WHEN** a visitor on `/about` clicks a link to a listed page to `/about` and then goes back
- **THEN** the page is loaded again in place, history holds one entry for `/about`, and going back shows the page visited before `/about`

#### Scenario: Another text of the same page
- **WHEN** a visitor on `/a?j=0&k=1` follows a link to `/a?k=1&j=0`, to `/a?j=0&k=2#sec`, or to `/r`, which redirects to `/a?j=0&k=1`
- **THEN** each adds a history entry, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: the rows `history: a link to the same pairs in another order adds an entry`, `history: a link to a changed followed key and a fragment adds an entry`, `history: a link to an address a redirect brings back to the one on screen adds an entry`, and `api: ...`)

### Requirement: A press makes room among visible prefetches
A press SHALL make room, as a touch start does: when `visible` prefetches take every slot, the oldest of them that no navigation uses SHALL be aborted, and a link without any preload value SHALL fetch on press.

#### Scenario: Two visible prefetches under way
- **WHEN** two `visible` prefetches are under way, and an unmarked link is pressed
- **THEN** the oldest `visible` prefetch is aborted and the pressed link is requested

#### Scenario: A press does not take the slot of a claimed prefetch
- **WHEN** two `visible` prefetches take every slot, a navigation claims the first, and an unmarked link is pressed
- **THEN** the pressed link is requested and nothing is aborted (`browser/test/prefetch.claimRoom.test.mjs`: `a press does not take the slot of a prefetch a navigation claimed`)

#### Scenario: A press makes room by aborting a prefetch whose claim was released
- **WHEN** two `visible` prefetches take every slot, a navigation claims the first and releases the claim without a take, and an unmarked link is pressed
- **THEN** the first prefetch is aborted and the pressed link is requested (`browser/test/prefetch.claimRoom.test.mjs`: `a press makes room by aborting a prefetch whose claim was released without a take`)

### Requirement: A prefetch sends what its click would send
For a link to a route the browser renders from a view (`views` in `pages.js`),
every trigger that fetches ahead (a resting pointer, a keyboard focus, a touch
start, the viewport and the press) SHALL send the request its click would send:
the view's page data request, a `POST` to the page's address (the form the
server answers without a redirect) marked `X-Templstack-Prefetch: 1` and
`X-Templstack-Navigate: 1`, and no `GET`. A view whose module is not loaded
SHALL be imported first, and the request SHALL be sent once the import ends. The
click SHALL take that answer, with no second request, and the page SHALL be
rendered by the browser. A link to a route without a view, or one whose view
failed, SHALL be fetched ahead as before, by the page's `GET`; so SHALL a link
fetched before the browser-render code is set up (the click's navigation is then
the server's, and loads the view's module). The cache of fetched pages SHALL
hold the data request's answer under the rules of every prefetch: one use, 30
seconds, 8 entries, emptied by a procedure call or a shard's request, when sent
and when answered, and when the tab is shown again. The answer SHALL be taken
only when the frame digest and the visitor tag it was asked with are those of
the page on screen when the click takes it; any other SHALL be dropped, without
a report and without marking the route as failed, and the click SHALL send the
data request again. A `204` without `X-Templstack-Redirect`, the server's "not
fetched ahead" (a flash waits), SHALL be dropped as well, and the click SHALL
send the data request again.

A prefetch SHALL decide nothing about its route. A data request sent ahead
that is refused (an answer that is no page of this build: a `429`, a `503`, a
`200` without the build in `X-Templstack-Page`) or that fails on the network
SHALL be dropped as a decline is, the route SHALL NOT be marked as failed, and
the click SHALL send its own request, which the view renders; a click's own
request answered the same way SHALL mark the route as failed, as before, and
send it to the server. When the view's module has loaded the prefetch SHALL
decide again whether the page on screen has a region and the route is still
that view's; otherwise it SHALL be dropped, and a click that waited for it SHALL
be a server navigation in place, never a document load.

A navigation that has a destination SHALL claim what was fetched ahead for that
destination (under its address and under the form the server answers without a
redirect) as it begins, and its fetch SHALL take the claimed answer: a procedure
call or a shard's request between the begin and the fetch, which forgets the
fetched pages (a leave handler's call: under the Navigation API the listeners'
work runs before the navigation's handler), SHALL NOT drop it, so a press and
its release with no gap send one request and the browser renders the page. A
claim SHALL be dropped when the page asked for leave work before the fetch
(`on.BeforeFetch`): the fetch then waits for the leave work, the pages fetched
before are forgotten, and the destination is requested again; and a claim SHALL
be dropped when the navigation ends, however it ends. A claim that is dropped
without its answer being taken SHALL free its prefetch: the prefetch is no
longer waited for, so the 30-second stall rule and a press making room for
another prefetch SHALL apply to it again, as to any prefetch no navigation
claims; while a navigation may still take it, it keeps its slot and its time.
A navigation that takes a claimed answer SHALL drop the claim held under the
page's other address form too.

A prefetch whose request waits for its view's module to load SHALL end at once
when its signal aborts (the stall rule, a press making room): it SHALL be
dropped as a decline is, so its slot is free, and once the module loads it
SHALL send nothing. A click that comes later SHALL send its own request: the
page data request if the module has loaded, else a server navigation in place.

#### Scenario: Every trigger sends the data request
- **WHEN** a link to a page of a view, marked `hover`, is rested on by the pointer, kept in focus by the keyboard for 80 ms, touched, or pressed by a mouse, or a link marked `visible` stays in the viewport for 200 ms, and the link is then clicked
- **THEN** one `POST` to the page is sent and no `GET`, marked `X-Templstack-Prefetch: 1` (with `priority: "low"` for the viewport), and the click sends nothing more and the page is rendered by the browser (`browser/test/prefetch.view.test.mjs`: `hover on a link to a page of a view: one page data request ahead, no GET; the click takes it, rendered in the browser`, and the same for `focus`, `touch`, `press` and `viewport`)

#### Scenario: A press, then the click
- **WHEN** a link to a route with a view is pressed by a mouse, and, in another test, by a pen on a link marked `hover` the pointer has not rested on, or on a link marked `visible` that is not in view, and the link is then clicked
- **THEN** the press sends `POST /a` and the click takes its answer: one request in all, and the browser renders the page (`browser/test/navigate.press.test.mjs`: `a press on a link whose route has a view sends the page data request ahead: the click takes it`, `a pen's press on a link marked hover whose route has a view, not hovered yet, sends the page data request ahead: the click takes it`; `browser/test/navigate.pressMore.test.mjs`: `a press on a link marked visible whose route has a view, not in view yet, sends the page data request ahead: the click takes it`)

#### Scenario: Hover or visible on a view route
- **WHEN** a link to a route with a view is marked `hover` (or `visible`), the pointer rests on it, and the visitor clicks
- **THEN** one `POST /a` is sent on the hover, and the click takes its answer, rendered by the browser (`browser/test/navigate.press.test.mjs`: `a link marked hover whose route has a view is fetched once on hover, and the click uses it`, and `visible`; `browser/test/navigate.viewFallback.test.mjs`: `a page fetched ahead (hover) is taken by the click: its page data request, rendered in the browser, no further request`)

#### Scenario: The module not loaded yet
- **WHEN** the pointer rests on a link marked `hover` to a route whose view module is not loaded, and the visitor clicks
- **THEN** the module is imported, then one `POST /b` is sent, and the click renders the page in the browser (`browser/test/prefetch.view.test.mjs`: `a hover before the view's module loaded: the module is imported, then the page data request ahead; the click takes it`)

#### Scenario: A route without a view
- **WHEN** the pointer rests on a link marked `hover` to a page without a view, and the visitor clicks
- **THEN** `GET /a/b` is sent on the hover as before, and the click takes it: the server renders the page (`browser/test/prefetch.view.test.mjs`: `a hover on a link to a page without a view fetches its page, as before; the click takes it`)

#### Scenario: Another frame than the one on screen
- **WHEN** a link to `/a` is fetched ahead, the visitor then follows a link to a page of another layout, and then one to `/a`
- **THEN** the answer asked for the first frame is dropped, `POST /a` is sent again with the frame on screen, the answer is the server's page for that frame, and the next navigation to `/b`, a route of the same view, is rendered by the browser: the route was not marked failed (`browser/test/prefetch.view.test.mjs`: `an answer asked for another frame than the one on screen is dropped: the click asks again, the route is not given up`)

#### Scenario: Another visitor than the one on screen
- **WHEN** a link to `/a` is fetched ahead, the visitor of the page on screen then changes (a navigation shows a page rendered for another visitor, a sign-in), and the link is clicked
- **THEN** the answer is dropped and `POST /a` is sent again with the visitor tag on screen (`browser/test/prefetch.view.test.mjs`: `an answer asked for another visitor than the one on screen is dropped: the click asks again`)

#### Scenario: The server declines
- **WHEN** the server answers the prefetch of a page of a view `204` without `X-Templstack-Redirect`, and the visitor clicks
- **THEN** nothing is reported, the click sends `POST /a` unmarked, and the browser renders the page (`browser/test/prefetch.view.test.mjs`: `a prefetch the server declines (204, a flash waits) is dropped: the click sends the page data request`)

#### Scenario: Used once
- **WHEN** a link to `/a` is fetched ahead and clicked, the visitor goes to `/b`, and clicks the link to `/a` again
- **THEN** `POST /a` is sent again, three requests in all, each navigation rendered by the browser (`browser/test/prefetch.view.test.mjs`: `an answer is used once: a second click to the page asks again`)

#### Scenario: Older than 30 seconds
- **WHEN** the click comes more than 30 seconds after the data request was fetched ahead
- **THEN** `POST /a` is sent again (`browser/test/prefetch.view.test.mjs`: `an answer older than 30 seconds is dropped: the click asks again`)

#### Scenario: A procedure call or the tab shown again
- **WHEN** the fetched pages are forgotten (`forgetPages`, as a procedure call or a shard's request does) or the tab is shown again between the prefetch and the click
- **THEN** the answer is dropped and the click sends `POST /a` again (`browser/test/prefetch.view.test.mjs`: `a procedure call after the prefetch drops its answer: the click asks again`, `the tab shown again drops the answer: the click asks again`)

#### Scenario: A press in a slash tree
- **WHEN** a link to `/x/` or to `/y` of a tree whose addresses end in a slash, both routes with a view, is pressed by a mouse and clicked
- **THEN** the press sends `POST /x/` or `POST /y/` marked as a prefetch, and the click takes its answer: the browser renders the page (`browser/test/navigate.viewSlashPrefetch.test.mjs`: `a press on to/x/, whose route has a view, sends the page data request to /x/ ahead: the click takes it`, and `to/y`)

#### Scenario: A refused prefetch
- **WHEN** a link to `/a`, a page of a view, is rested on by the pointer, the data request sent ahead is answered `429`, or `503`, or `200` without the build in `X-Templstack-Page`, and the link is clicked
- **THEN** the click sends its own `POST /a`, the browser renders the page, and the next navigation to `/b`, a route of the same view, is `POST /b` rendered by the browser: the route was not marked as failed (`browser/test/prefetch.viewRefused.test.mjs`: `a prefetch answered 429 marks nothing: the click sends the page data request, rendered in the browser`, and `503`, `200 without the build`)

#### Scenario: A refused click
- **WHEN** the click's own data request for `/a` is answered `429`, or `503`, or `200` without the build, and the visitor then follows a link to `/b`, a route of the same view
- **THEN** `/a` is requested again by `GET` and rendered by the server, and so is `/b`: the route went to the server for good (`browser/test/prefetch.viewRefused.test.mjs`: `a click answered 429 sends the route to the server, as before`, and `503`, `200 without the build`)

#### Scenario: The region gone while the module loads
- **WHEN** the pointer rests on a link to `/b` whose view's module is held while it loads, the visitor follows a link to `/c`, whose page has no region, then clicks the link to `/b`, which waits for the prefetch, and the module then loads
- **THEN** the prefetch is dropped and the click is a server navigation in place: `GET /c` and `GET /b`, both rendered by the server, and no document load (`browser/test/prefetch.viewRefused.test.mjs`: `the region gone while the view's module loads: nothing is fetched ahead, the click goes to the server in place`)

#### Scenario: A press and its click in one turn
- **WHEN** a link to `/a`, a page of a view, is pressed by a mouse and clicked in the same turn
- **THEN** one `POST /a` is sent in all and the browser renders the page (`browser/test/prefetch.viewPress.test.mjs`: `a press and its click in one turn on a page the browser renders: one page data request, rendered in the browser`)

#### Scenario: A press and its click while the module loads
- **WHEN** a link to `/b`, a page of a view whose module is not loaded, is pressed and clicked while the module is held
- **THEN** nothing is sent until the module loads, then one `POST /b` is sent and the browser renders the page (`browser/test/prefetch.viewPress.test.mjs`: `a press and its click while the view's module loads: one page data request once it loaded, rendered in the browser`)

#### Scenario: A leave handler that calls a procedure
- **WHEN** a page whose leave handler calls a procedure has a link to `/b` pressed and then clicked, under the History driver and under the Navigation API driver (the fake runs the listeners' work before the navigation's handler, as Chrome does), the page's request being answered before the call is answered or still unanswered at the click
- **THEN** one request for `/b` is sent in all, and its page is shown once the call is answered (`browser/test/prefetch.viewPress.test.mjs`: `history: a press, then its click on a page whose leave handler calls a procedure: one request for the page`, `..., unanswered at the click`, and `api: ...`)

#### Scenario: Leave work first drops the claim
- **WHEN** a link to `/b` is fetched ahead, and the page has leave work that runs before the fetch (`on.BeforeFetch`), whose save changes the page, and the link is clicked
- **THEN** the copy fetched ahead is not used: `/b` is requested without the prefetch mark once the save is answered, and the page shown is that copy (`browser/test/navigate.leavefirst.test.mjs`: `history: a prefetched copy is dropped and the destination requested again after the save`, and `api: ...`)

#### Scenario: In Chrome, a press and its release with no gap
- **WHEN** the page `/hooks` of the browser cases, whose view module for `/` is not loaded yet, has a link to `/` pressed and released with a real mouse, five times, each from a fresh document load
- **THEN** the server saw exactly one `POST /` marked `X-Templstack-Prefetch: 1` for the page, and the browser rendered it (`internal/browsercases` `TestPressAndReleaseTakeThePrefetch`)

#### Scenario: A claimed prefetch is not given up
- **WHEN** a link's prefetch, started by a press and not yet answered, is claimed by a navigation, and 30 seconds pass
- **THEN** its request is not aborted (`browser/test/prefetch.viewClaim.test.mjs`: `a prefetch claimed by a navigation is not given up after 30 seconds`)

#### Scenario: A released claim gives the prefetch back to the stall rule
- **WHEN** a link's prefetch, started by a press and not yet answered, is claimed by a navigation, the claim is released without a take (leave work first, the navigation's end), and 30 seconds pass
- **THEN** its request is aborted, as that of any prefetch nobody waits for (`browser/test/prefetch.viewClaim.test.mjs`: `a claim released without a take gives the prefetch back to the stall rule: given up after 30 seconds`)

#### Scenario: A prefetch given up while its view's module loads
- **WHEN** a link to `/b`, a page of a view whose module is held while it loads, is pressed, 30 seconds pass without an answer, the module then loads, and the link is clicked
- **THEN** nothing is sent when the module loads, and the click sends its own `POST /b`, rendered by the browser (`browser/test/prefetch.viewClaim.test.mjs`: `a prefetch given up while its view's module loads ends at once and sends nothing: the click sends its own request`)

#### Scenario: A claim finds the other address form
- **WHEN** the server answers a link to `/c` at `/c/`, a press fetches `/c/` ahead, a navigation to `/c` claims it, the fetched pages are forgotten, and the navigation takes the answer for `/c/`
- **THEN** the claim found the prefetch kept under the form the server answers, the take gets that answer after the forgetting and sends no request of its own, and the prefetch keeps its slot (`browser/test/prefetch.claimRoom.test.mjs`: `a claim finds the prefetch kept under the address the server answers; its take gets it after a forgetting and keeps its slot`)
