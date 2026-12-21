## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: A prefetch asks for the address its click asks for
Once `pages.js` names the tree's pages, a link SHALL be fetched ahead, and its answer kept, at the address the server answers without a redirect: the form of its page's address that a view navigation asks for (a slash tree's path with its final slash, any other tree's path without it), also for a page without a view. The click SHALL ask for the same address and take that answer: a link and its click SHALL cost one request, never a redirect and then the page. An answer that is itself a redirect, which the server gives, SHALL be kept and followed by the click as before.

#### Scenario: A link without the slash in a slash tree
- **WHEN** a link to `/y`, whose route has a view, is marked `hover`, the pointer rests on it, and the visitor clicks
- **THEN** one `POST /y/` is sent, on the hover, and the click takes its answer, rendered by the browser at `/y/` (`browser/test/navigate.viewSlashPrefetch.test.mjs`: `a link without the slash marked hover is fetched once on hover, at the address with the slash; the click takes that answer`)

#### Scenario: A route without a view
- **WHEN** a link to `/a/b` of a slash tree, whose route has no view, is marked `hover`, the pointer rests on it, and the visitor clicks
- **THEN** one `GET /a/b/` is sent, and the click takes its answer: the server's page, at `/a/b/` (`browser/test/navigate.viewSlashPrefetch.test.mjs`: `a link without the slash whose route has no view: the hover fetches the address with the slash, the click takes that answer`)

#### Scenario: Outside a slash tree
- **WHEN** a link to `/x/` in a tree whose addresses end without a slash is marked `hover`, the pointer rests on it, and the visitor clicks
- **THEN** one `POST /x` is sent, and the click takes its answer, rendered by the browser at `/x` (`browser/test/navigate.viewSlashPrefetch.test.mjs`: `outside a slash tree a link with the slash is fetched on hover without it; the click takes that answer`)

#### Scenario: A redirect of the server
- **WHEN** a link to `/z/` is marked `hover`, the pointer rests on it, and the server answers `POST /z/` with a `204` that redirects to `/x/`, and the visitor clicks
- **THEN** the click takes that answer and follows it as a view navigation: `POST /z/` and `POST /x/`, rendered by the browser at `/x/` (`browser/test/navigate.viewSlashPrefetch.test.mjs`: `a redirect the server answers a prefetch with is followed by the click, as before`)

#### Scenario: A link already at its address
- **WHEN** a link to `/x/` of a slash tree is marked `hover` and fetched
- **THEN** the request is `POST /x/`, and the click takes its answer, rendered by the browser at `/x/` (`browser/test/navigate.viewSlashPrefetch.test.mjs`: `a link with the slash marked hover is fetched once on hover, its page data request; the click takes that answer`)

#### Scenario: A page the browser cannot tell the address of
- **WHEN** a press fetches a link to a file-like page (`/feed.xml`) of a slash tree, and the visitor clicks
- **THEN** the link is fetched as written, by `GET`, and the click takes that answer (`browser/test/navigate.viewSlashPrefetch.test.mjs`: `a press on a file-like page's link fetches it ahead: its route is no view navigation; the click takes that answer`)

### Requirement: Prefetch requests are marked
A request that fetches a page ahead SHALL carry `X-Templstack-Prefetch: 1`
beside `X-Templstack-Navigate: 1`, the page's `GET` and, for a page the browser
renders from a view, its page data request alike; a navigation's own request
SHALL NOT. Its answer SHALL be shown as the page, except a `204` without
`X-Templstack-Redirect`, the server's "not fetched ahead": the runtime SHALL
drop it without a report, and the click SHALL fetch the page, by the request
it would have sent without a prefetch.

#### Scenario: Hover, then a click elsewhere
- **WHEN** the pointer rests on a `hover` link to `/b` and the visitor then clicks a link to `/c`
- **THEN** the request for `/b` carries `X-Templstack-Prefetch: 1` and the one for `/c` does not

#### Scenario: Prefetch not fetched ahead
- **WHEN** a hover prefetch of `/b` is answered `204` without `X-Templstack-Redirect`, and the visitor then clicks the link to `/b`, before or after that answer
- **THEN** nothing is reported, `/b` is fetched again without `X-Templstack-Prefetch` and shown in place, and other links are still fetched ahead

#### Scenario: The data request is marked
- **WHEN** the pointer rests on a link marked `hover` to a page of a view
- **THEN** the `POST` that is sent carries `X-Templstack-Prefetch: 1` and `X-Templstack-Navigate: 1` (`browser/test/prefetch.view.test.mjs`: `hover on a link to a page of a view: one page data request ahead, no GET; the click takes it, rendered in the browser`)

### Requirement: A view's module loads after any server answer
A navigation in place to a route that has a view (`views` in `pages.js`), whose
module is not loaded, SHALL start the load of that module whatever way the
server's answer comes: a request sent for the navigation, and a navigation
made before the view navigation exists, a press or a click, whose load SHALL
start once the view navigation is made. The next navigation to that route
SHALL be rendered by the browser, in a slash tree of either form of its
address. A link to such a route fetched ahead, once the view navigation
exists, SHALL load the module and send the page data request after it, which
its click renders in the browser. A module that fails to load SHALL be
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
- **THEN** the first render is the server's and the view module is requested after `navigateView.js` is served, the second render is the browser's, and the page reports no error

#### Scenario: In Chrome, a pointer resting on a link
- **WHEN** the example tree of `browser/e2e/freshload` runs with `ui.ServerNavigation(false)`, a link marked `hover` to a page of a view is rested on by a real pointer, and then clicked
- **THEN** the server saw one `POST /wizard` marked as a prefetch and no `GET`, the click sent nothing more, and `templstack:navigate` reported `render` `browser` (`browser/e2e/freshload` `TestPrefetchSendsTheViewsRequest`)

## REMOVED Requirements

### Requirement: Presses on routes the browser renders from a view
**Reason**: A press, like every trigger, now sends the view's page data request ahead and its click takes the answer; "A prefetch sends what its click would send" says it for every trigger.
**Migration**: None. A press on such a link no longer waits for the click to send `POST`; one `POST` is sent on the press, and the click sends none.
