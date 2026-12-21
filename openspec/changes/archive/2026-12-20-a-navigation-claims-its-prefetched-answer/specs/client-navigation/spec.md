## MODIFIED Requirements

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
be dropped when the navigation ends, however it ends.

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

### Requirement: A view's module loads after any server answer
A navigation in place to a route that has a view (`views` in `pages.js`), whose
module is not loaded, SHALL start the load of that module whatever way the
server's answer comes: a request sent for the navigation, and a navigation
made before the view navigation exists, a press or a click, whose load SHALL
start once the view navigation is made. The next navigation to that route
SHALL be rendered by the browser, in a slash tree of either form of its
address. A link to such a route fetched ahead, once the view navigation
exists, SHALL load the module and send the page data request after it, which
its click renders in the browser: a real press renders the first navigation to
a route in the browser, as it fetches ahead. A click made by script
(`element.click()`), which is no press and fetches nothing ahead, SHALL be the
server's while the module is not loaded, and the browser's once it is. A module that fails to load SHALL be
imported once: the route stays the server's, and no navigation to it imports
the module again.

#### Scenario: A press and a click before the view navigation exists
- **WHEN** the view navigation is not made yet, a link to `/b`, a route with a view, is pressed and then clicked, and the view navigation is made afterwards
- **THEN** one `GET /b` is sent and the server renders it, the module of `/b`'s view is imported once the view navigation exists, and the next navigation to a page of the same route, `/a`, sends `POST /a` and is rendered by the browser (`browser/test/navigate.viewLoad.test.mjs`: `a press and its click before the view navigation exists: the server renders it and the view's module loads; the next navigation is the browser's`)

#### Scenario: A press before, the click after
- **WHEN** a link to `/b` is pressed before the view navigation is made, and clicked after it
- **THEN** `GET /b` is the only request for the click, it is rendered by the server, and the view's module is imported; the next navigation to a route with a view is `POST /a`, rendered by the browser (`browser/test/navigate.viewLoad.test.mjs`: `a press before the view navigation exists, the click after: the server renders it and the view's module loads; the next navigation is the browser's`)

#### Scenario: A page fetched ahead
- **WHEN** a link to `/b`, whose view module is not loaded, is marked `hover`, the pointer rests on it and the visitor clicks
- **THEN** the module of its view is imported and one `POST /b` is sent, and the click renders the page in the browser; the next navigation to a route with a view is rendered by the browser too (`browser/test/navigate.viewLoad.test.mjs`: `a link marked hover to a page whose view is not loaded: the hover loads the module and sends one page data request, the click renders it in the browser`)

#### Scenario: A slash tree, either address
- **WHEN** a link to `/x/` or to `/y` in a slash tree, marked `hover`, is clicked while its view module is not loaded
- **THEN** the module is imported and one `POST` of the tree's form of the address (`/x/` or `/y/`) is sent, rendered by the browser, and a click on `/z` sends `POST /z/` and is rendered by the browser (`browser/test/navigate.viewLoad.test.mjs`: `a slash tree: to/x/ marked hover, whose view is not loaded: the module loads, one page data request to /x/, rendered in the browser`, and `to/y`)

#### Scenario: A module that fails to load
- **WHEN** the view module of `/b` fails to load after a link to `/b` was fetched ahead, and the visitor then clicks it, navigates to `/a`, whose module is the same one, and back to `/b`
- **THEN** every navigation is the server's by `GET`, and the module was imported once (`browser/test/navigate.viewLoad.test.mjs`: `a view module that fails to load after a page fetched ahead: imported once, every navigation the server's`)

#### Scenario: In Chrome, a click before the view navigation exists
- **WHEN** the example `slash` serves `navigateView.js` late, a click on `/posts/` is made before it arrives, the page goes back to `/` and the click is made again
- **THEN** the first render is the server's and the view module is requested after `navigateView.js` is served, the second render is the browser's, and the page reports no error (`examples/slash` `TestSlashEarlyPressLoadsTheView`)

#### Scenario: In Chrome, a press renders the first navigation in the browser
- **WHEN** the example `universal`, with `ui.ServerNavigation(false)` and its view navigation made, has a link to the detail page pressed and released with a real mouse before the detail's view module is loaded, then the link back to the list
- **THEN** both navigations are rendered by the browser, the first included, the first with one `VIEW /items/6` request and the island's shard request, the second with one `VIEW /` (`examples/universal` `TestPagesTheBrowserRenders`); the first navigation to a page is the browser's too in `TestLeaveGuardOfABrowserRenderedPage`, in `examples/files` `TestFileURLsAfterBrowserNavigation` and in `internal/browsercases` `TestPageHooksOfABrowserRenderedPage`

#### Scenario: In Chrome, a click made by script
- **WHEN** the example `universal`, its view navigation made, has a link to the detail page clicked by `element.click()` while the detail's view module is not loaded, the module is then loaded, and the link back to the list and the link to the detail are clicked by script again
- **THEN** the first click is rendered by the server with one `NAVIGATE GET /items/6` and the island's shard request, which load the module, and after the module is loaded the click on the detail is rendered by the browser with one `VIEW /items/6` and the shard request (`examples/universal` `TestScriptClickIsTheServersUntilTheModuleLoads`; `internal/browsercases` `TestRawHTMLOfABrowserRenderedPage`)

#### Scenario: In Chrome, a pointer resting on a link
- **WHEN** the example tree of `browser/e2e/freshload` runs with `ui.ServerNavigation(false)`, a link marked `hover` to a page of a view is rested on by a real pointer, and then clicked
- **THEN** the server saw one `POST /wizard` marked as a prefetch and no `GET`, the click sent nothing more, and `templstack:navigate` reported `render` `browser` (`browser/e2e/freshload` `TestPrefetchSendsTheViewsRequest`)
