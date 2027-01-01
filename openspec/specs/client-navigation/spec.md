# client-navigation Specification

## Purpose

Lets a visitor move between pages of an application without the browser
loading a new document, while every link keeps working without JavaScript.

## Requirements

### Requirement: Links that navigate in place
A click on a same-origin `http` or `https` link whose path matches a page of
the application SHALL fetch the destination and replace the document's head
region (requirement "Head region follows the page") and body with the
destination's, without a document load and with nothing written on the link.
The new page's bindings SHALL work as after a normal load. The address bar
SHALL show the destination and a history entry SHALL be added.

#### Scenario: Plain link to a listed page
- **WHEN** a visitor clicks `<a href="/about">` and `/about` is in the page list
- **THEN** the page shows the content of `/about`, the address is `/about`, and no new document was loaded

#### Scenario: New page is interactive
- **WHEN** the destination holds a counter and the visitor clicks its button after navigating
- **THEN** the counter changes

#### Scenario: Link to a path not in the list
- **WHEN** a visitor clicks a same-origin link to `/files/report.pdf`, which matches no page pattern
- **THEN** the browser loads the destination as a new document

### Requirement: The page list
The browser SHALL learn the application's pages from the module
`/_templstack/pages.js` of the handler that served the page, whose patterns
and registration the `routing` capability specifies (requirement "Page list
for client navigation"). A link SHALL be a page of the application when its
path, without one trailing slash other than the root's, matches a pattern; a
parameter segment SHALL match any non-empty segment.

#### Scenario: Parameter value the server refuses
- **WHEN** `/posts/{}` is in the list and a visitor clicks a link to `/posts/abc` for a page with an integer parameter
- **THEN** the destination is fetched and the server's not-found page is shown in place

#### Scenario: Unknown path
- **WHEN** a visitor clicks a link to `/nothing-here`, which matches no pattern
- **THEN** the browser loads it as a document and shows the server's not-found page

#### Scenario: Page of another tree
- **WHEN** a page served by `lan.Handler()` links to `/admin`, a page of another tree, and the visitor hovers and clicks it
- **THEN** nothing is prefetched or fetched in place, and `/admin` loads as a document

#### Scenario: Other form of a page address
- **WHEN** `/about` is in the list and a visitor clicks a link to `/about/`, or a slash tree's page links to `/about`
- **THEN** the destination is fetched in place, the server's redirect to the tree's form is followed in place, and the address bar ends at that form

### Requirement: Program without a page list
A program that registered no page list, or a page without a build of its
own, SHALL have no in-place navigation: every link SHALL load as a document,
and back and forward SHALL be the browser's. A program without generated
routes that wants in-place navigation SHALL call `ui.RegisterPages` itself.

#### Scenario: No route list
- **WHEN** `/_templstack/pages.js` exports `null` and a visitor clicks a link to another page of the program
- **THEN** that page loads as a document and nothing was fetched in advance

#### Scenario: Back and forward without a list
- **WHEN** a visitor follows two links in a program without a page list and goes back
- **THEN** the browser loads the earlier page as a document

#### Scenario: Pages registered by hand
- **WHEN** a program without generated routes calls `ui.RegisterPages("/", "/about")` and a visitor clicks a link to `/about`
- **THEN** `/about` is shown in place

### Requirement: Only pages of the same build are swapped in
A fetched destination SHALL be swapped in place only when its response
carries the header `X-Templstack-Page` with the same build value that the current
page's script element carries in `data-templstack-build`. A response without the
header, or with another value, SHALL load as a document.

#### Scenario: Another handler on a listed path
- **WHEN** a link matches a listed pattern but the path is served by another handler that sends no `X-Templstack-Page`
- **THEN** the destination loads as a document

#### Scenario: Uploaded file copying the head
- **WHEN** a listed path answers with an HTML file that copies the page's head but has no `X-Templstack-Page` header
- **THEN** the destination loads as a document

#### Scenario: New deploy
- **WHEN** the response carries `X-Templstack-Page` with another build value than the page's `data-templstack-build`
- **THEN** the destination loads as a document

### Requirement: The build value
BUILD SHALL be 24 hexadecimal characters of a hash over the runtime modules,
every expression module and page list the program serves, each tree's too,
and a SHA-256 of the running executable. It SHALL be the same for every page
of one build, whichever tree's handler served it, and across restarts, and
SHALL change when any of them changes. A registration made after pages were
served SHALL change it. The framework's script element SHALL carry
`data-templstack-build="BUILD"`.

#### Scenario: Restart of the same build
- **WHEN** the same program is restarted and a visitor on an open page follows a link
- **THEN** the build values match and the destination is shown in place

#### Scenario: Changed expression table
- **WHEN** a template change alters the expression table and the program is rebuilt
- **THEN** its pages carry a different build value

#### Scenario: Late registration
- **WHEN** `ui.RegisterPages` is called after pages were served
- **THEN** the pages rendered afterwards carry a different build value

#### Scenario: Page moved between trees
- **WHEN** a page moves from one route tree to another of the same program and the program is rebuilt, the executable's digest being unavailable
- **THEN** its pages carry a different build value

#### Scenario: Two handlers of one program
- **WHEN** the handlers of two trees of one program serve pages
- **THEN** the pages of both carry the same build value

### Requirement: The page header
A response whose body is a page rendered by the framework SHALL carry
`X-Templstack-Page: BUILD`, whatever its status: a page (200), a page that used
`ui.NotFound` (404), and the error page (404, 500, or the status `ui.Fail`
chose). A page an
application renders itself through the framework, such as
`ui.Page(ui.NotFound(nil))`, SHALL carry it too. It SHALL be sent only for
`GET` and `HEAD`.

#### Scenario: Page and not-found page
- **WHEN** `GET /` renders with status 200 and a page renders `ui.NotFound(...)` with status 404
- **THEN** both responses carry `X-Templstack-Page` with the build value the script element announces

#### Scenario: Error page
- **WHEN** the error page renders for a path that names no page (404) and for a failed page (500)
- **THEN** both responses carry `X-Templstack-Page` with the build value the script element announces

#### Scenario: Error page of a chosen status
- **WHEN** the error page renders for a page that rendered `@ui.Fail(403)`
- **THEN** the response carries `X-Templstack-Page` with the build value the script element announces

#### Scenario: HEAD request
- **WHEN** `HEAD /` is requested
- **THEN** the response carries the header

#### Scenario: Other methods
- **WHEN** a page is requested with `POST`
- **THEN** the response carries no `X-Templstack-Page`

#### Scenario: Not-found page rendered by the application
- **WHEN** an application serves `ui.Page(ui.NotFound(nil))` for unknown paths
- **THEN** that 404 is rendered through the framework and carries `X-Templstack-Page`

#### Scenario: Plain 404 of a tree without an error page
- **WHEN** a route tree without any error page receives a path that names no page
- **THEN** the plain 404 carries no `X-Templstack-Page`

#### Scenario: Plain error answer
- **WHEN** a page's render fails and no error page is declared, or the error page itself fails, and the response is the plain 500
- **THEN** the response carries no `X-Templstack-Page`

#### Scenario: Framework files
- **WHEN** `/_templstack/runtime.js` or a procedure endpoint answers
- **THEN** the response carries no `X-Templstack-Page`

#### Scenario: Redirect fetched for navigation in place
- **WHEN** a page that renders `@ui.Redirect("/login")` is requested with `X-Templstack-Navigate: 1`
- **THEN** the 204 answer carries `X-Templstack-Page` with the build value

#### Scenario: Redirect of a document load
- **WHEN** the same page is requested without `X-Templstack-Navigate`
- **THEN** the 303 answer carries no `X-Templstack-Page`

### Requirement: What does not carry the page header
Nothing but a rendered page and the 204 redirect answer of a page fetched
for navigation in place SHALL carry the header: not a plain answer (the plain
404 of a tree without an error page, the plain 500 of a page that fails
without an error page or of an error page that fails), not the 303 or 308
answer of a page that redirected on a document load, not a refused
redirect's 500, not the framework's files and endpoints (their redirect
answers included), not another handler's response.

#### Scenario: Another handler
- **WHEN** a path matched by a page pattern is served by another handler
- **THEN** its response carries no `X-Templstack-Page`

#### Scenario: Procedure redirect
- **WHEN** a procedure calls `cx.Redirect("/account")`
- **THEN** its 204 answer carries no `X-Templstack-Page`

### Requirement: Header and build agree
The header and the `data-templstack-build` of one response SHALL be equal, the
build being computed once per render.

#### Scenario: Registration during a render
- **WHEN** `ui.RegisterPages` is called while a page renders
- **THEN** that response's header and its script element's `data-templstack-build` are still equal

### Requirement: Until the page list is loaded
Until the page list has loaded, links SHALL load as documents. A failed load
of the list SHALL be reported in the console once, and links SHALL then load
as documents.

#### Scenario: List fails to load
- **WHEN** the request for `/_templstack/pages.js` fails and the visitor clicks two links
- **THEN** both load as documents and the failure is reported once

### Requirement: Excluding links
`data-templstack-reload` on a link or any of its ancestors, with any value, SHALL
mean a normal load. No value turns in-place navigation back on, so content
placed as data cannot undo an author's exclusion.

#### Scenario: Link inside an excluded navigation
- **WHEN** a visitor clicks a link to a listed page inside `<nav data-templstack-reload>`
- **THEN** the destination loads as a document

#### Scenario: Value off below
- **WHEN** that link carries `data-templstack-reload="off"`
- **THEN** the destination still loads as a document

### Requirement: Ordinary browser behavior is kept
A click SHALL be left to the browser when a modifier key is held, when it is
not the primary button, when the link has a `download` attribute, a `target`
other than `_self` or a `rel` containing `external`, when the event was
already cancelled, when the URL has another origin or scheme, or when it
differs from the current one only in its fragment. Navigations not started
by a link or a GET form, such as those of scripts, SHALL stay with the
browser.

#### Scenario: Open in a new tab
- **WHEN** a visitor clicks a link to a listed page with the control key held
- **THEN** the runtime does nothing and the browser opens a new tab

#### Scenario: External relation
- **WHEN** a visitor clicks `<a href="/about" rel="external">`
- **THEN** the destination loads as a document

#### Scenario: Navigation by a script
- **WHEN** a script sets `location.href` to a listed page
- **THEN** the browser loads it as a document

### Requirement: Fetched pages without noscript
`noscript` regions of the head SHALL be removed from the text of a fetched
page before it is parsed, so a `noscript` with content that does not belong
in a head neither breaks the navigation nor makes the browser request what it
names.

#### Scenario: noscript in the head
- **WHEN** a listed page has `<noscript><img src="/pixel.gif"></noscript>` in its head and a visitor follows a link to it
- **THEN** the page is shown in place and `/pixel.gif` is not requested

### Requirement: Pages with noscript outside the head load as documents
A fetched page whose text still holds a `noscript` start tag (in its body, or
in its head after the removal stopped) SHALL load as a document: a parser
with scripting off reads the content as markup, and an end tag there can
close an ancestor and carry what follows out of the `noscript`, into the
live document.

#### Scenario: noscript in the body
- **WHEN** a listed page has `<div><noscript></div><img src=x onerror="..."></noscript></div>` in its body and a visitor follows a link to it
- **THEN** the page loads as a document, the image is not in the document and its handler does not run

#### Scenario: SVG element named noscript
- **WHEN** a listed page has an SVG element named `noscript`
- **THEN** the page loads as a document

### Requirement: Base target
A `<base target>` of the document SHALL count for a link without its own
`target`: a target other than `_self` means a normal load.

#### Scenario: Base target blank
- **WHEN** the page has `<base target="_blank">` and a visitor clicks a link to a listed page without a `target`
- **THEN** the browser handles it as a link with `target="_blank"`

### Requirement: Fallback to a document load
When the destination cannot be shown in place, the browser SHALL load it as a
normal document. This applies to a network failure, a response that is not
HTML, and a response that was redirected to another origin. The framework's
redirect answer (204 with `X-Templstack-Redirect` and the page's own build in
`X-Templstack-Page`) is not a response that is not HTML: it is followed as
"Redirect answers shown in place" says. A response with an error status that
is HTML SHALL be shown in place.

#### Scenario: Not HTML
- **WHEN** a link to a listed page answers with a file download
- **THEN** the browser handles it as a normal navigation

#### Scenario: Not-found page of a listed pattern
- **WHEN** a link matches a listed pattern and the server answers with an HTML 404 page
- **THEN** that page is shown in place and the address is the link's URL

#### Scenario: Framework redirect answer
- **WHEN** a link to a listed page answers with 204, `X-Templstack-Redirect: /login` and the page's build in `X-Templstack-Page`
- **THEN** no document is loaded for the link and `/login` is handled by the one function of every navigation

### Requirement: History and scroll
Back and forward SHALL show the earlier page in place. A new navigation that
shows a page in place SHALL scroll to the top, or to the element named by the
URL's fragment, unless the link or form asks to keep the scroll position with
`data-templstack-noscroll`. Going back or forward SHALL restore the scroll
position the page had when it was left.

#### Scenario: Back
- **WHEN** a visitor follows a link to a listed page and then goes back
- **THEN** the first page is shown again without a document load, at its earlier scroll position

#### Scenario: Kept position
- **WHEN** a visitor scrolled down follows a link to a listed page that carries `data-templstack-noscroll`
- **THEN** the destination is shown at the same scroll position

### Requirement: Prefetch
Fetching ahead SHALL be off by default, except on press (see "Prefetch on press"). The nearest element among a link and its ancestors that carries `data-templstack-preload` SHALL decide: `hover` fetches on a resting pointer, a press, a touch start or a keyboard focus; `visible` also once the link is in the viewport; `off` turns every prefetch off below for good, the press's included; any other value fetches on press only. A fetched destination SHALL be used for a click within 30 seconds. A link inside an open shadow tree SHALL be found for hover, press, touch and focus prefetch as for a click (the first link of the event's composed path), and its ancestors SHALL be read across the shadow root to its host; the scan of visible links does not look inside shadow trees.

#### Scenario: Hover without the attribute
- **WHEN** the pointer rests on a link to a listed page with no `data-templstack-preload` on it or its ancestors
- **THEN** nothing is requested until the click

#### Scenario: Hover with preload
- **WHEN** the pointer rests on a link to a listed page inside `<nav data-templstack-preload="hover">` and the visitor then clicks it
- **THEN** the destination is requested once, before the click

#### Scenario: Turned off below
- **WHEN** that link carries `data-templstack-preload="off"`
- **THEN** nothing is requested until the click

#### Scenario: Unknown value
- **WHEN** a link carries `data-templstack-preload="eager"`
- **THEN** nothing is requested on hover, touch or focus, and a press requests the destination

#### Scenario: Hover over a shadow link
- **WHEN** the pointer rests on a link inside an open shadow root whose host is inside an element with `data-templstack-preload="hover"`
- **THEN** the destination is requested once (`browser/test/navigate.shadowLink.test.mjs`: `a hover over a shadow link fetches it ahead, preload on a light-DOM ancestor`)

#### Scenario: Hover over slotted content of a shadow link
- **WHEN** the pointer rests on a light-DOM element slotted into a shadow link, with `hover` preload on the body
- **THEN** the shadow link's destination is requested once (`browser/test/navigate.shadowLink.test.mjs`: `a hover over slotted content of a shadow link fetches the shadow link ahead`)

#### Scenario: Visible links are not watched inside a shadow tree
- **WHEN** the body carries `data-templstack-preload="visible"`, a link of a host's light DOM and three links inside the host's open shadow tree are on the page, and then a press on the first shadow link, a resting pointer on the second and a touch start on the third happen, each as an event whose composed path begins at the link
- **THEN** the intersection observer watches the light-DOM link and none of the shadow links, and the destinations of the three shadow links are requested, one each, in that order (`browser/test/navigate.shadowLink.test.mjs`: `a link inside a shadow tree is not watched for visible; a press, a hover and a touch fetch it`)

### Requirement: Latest navigation wins
When a visitor starts a second navigation before the first has finished, the
first SHALL be abandoned and only the second destination SHALL be shown.

#### Scenario: Two quick clicks
- **WHEN** a visitor clicks one link to a listed page and immediately another
- **THEN** the page ends on the second destination

### Requirement: Link to the page already shown
A click on a link to a listed page whose URL equals the current URL as
written, with no fragment, SHALL load that page again in place and replace the
current history entry instead of adding one, whether the runtime or the
application (its own `history.pushState` or `replaceState` on the page on
screen) made that entry, under both drivers. A link to any other text SHALL
add an entry, also when it names the same state (its pairs in another order, a
URL-state key changed, a fragment added) and when a redirect brings it back to
the address on screen: an entry is its address's text (capability
`url-state`, requirement "Query pairs are compared by key"). While a back or
forward has reached its entry and its page is not on screen yet, the address
on screen is not that entry's: a link to it adds an entry, under both drivers
(requirement "A link during a pending back or forward adds its entry").

#### Scenario: Same URL twice
- **WHEN** a visitor on `/about` clicks a link to a listed page to `/about` and then goes back
- **THEN** the page is loaded again in place, history holds one entry for `/about`, and going back shows the page visited before `/about`

#### Scenario: Another text of the same page
- **WHEN** a visitor on `/a?j=0&k=1` follows a link to `/a?k=1&j=0`, to `/a?j=0&k=2#sec`, or to `/r`, which redirects to `/a?j=0&k=1`
- **THEN** each adds a history entry, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: the rows `history: a link to the same pairs in another order adds an entry`, `history: a link to a changed followed key and a fragment adds an entry`, `history: a link to an address a redirect brings back to the one on screen adds an entry`, and `api: ...`)

#### Scenario: A link with an empty href
- **WHEN** a visitor on `/a?j=0&k=1` follows a link with `href=""`
- **THEN** it is taken over, fetched, and replaces the current entry: one entry, the same address, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an empty href (the address on screen) replaces the entry`, and `api: ...`)

#### Scenario: A link with an empty href on an address with a fragment
- **WHEN** a visitor on `/a?j=0&k=1#x` follows a link with `href=""`, which is the address without its fragment
- **THEN** the runtime does not take it over, nothing is fetched and no entry is added by it: the browser loads it, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: at an address with a fragment, a link with an empty href is the browser's`, and `api: ...`)

#### Scenario: A link with an href of a question mark
- **WHEN** a visitor on `/a?j=0&k=1` follows a link with `href="?"`, which is `/a?`, another text than `/a`
- **THEN** it is taken over and adds an entry, the address is `/a?` and, the same state being on screen, nothing is fetched, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an href of ? (an empty query, another text) adds an entry`, and `api: ...`)

#### Scenario: The application's own entry
- **WHEN** the application calls `history.pushState` to `/a?app=1` on the page on `/a?j=0&k=1` and the visitor follows a link to exactly `/a?app=1`
- **THEN** the link is taken over and fetched once, the address is `/a?app=1` and the entry the application pushed is replaced: two entries, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the application's own current entry replaces it`, and `api: ...`)

### Requirement: Fragment links within a page
A link that differs from the current URL only in its fragment, or that has a
fragment and points to the current page, SHALL be left to the browser. Back
and forward between such entries of the page on screen SHALL scroll to the
position the entry had, or to the element its fragment names, without loading
anything.

#### Scenario: Back from a fragment
- **WHEN** a visitor clicks a link to `#details` on the page shown and then goes back
- **THEN** the page scrolls to where it was before the click and nothing is requested

#### Scenario: Forward to a fragment
- **WHEN** the visitor then goes forward
- **THEN** the page scrolls to the element `details` and nothing is requested

### Requirement: Attributes of the html element
A navigation SHALL copy the attributes of the destination's `html` element
that differ to the current one and remove those the destination lacks,
except attributes starting with `data-ts-` or `on` and the runtime's own
marks, `data-templstack`, `data-templstack-pending`, `data-templstack-busy`,
`data-templstack-live`, `data-templstack-session` and
`data-templstack-navigation`, which SHALL be neither copied nor removed with
them. Bindings on the `html` element SHALL NOT
be supported.

#### Scenario: Language attribute
- **WHEN** a visitor navigates in place from a page with `<html lang="en">` to one with `<html lang="pt">`
- **THEN** the `html` element has `lang="pt"`

#### Scenario: Binding marker on the html element
- **WHEN** the destination's `html` element carries an attribute starting with `data-ts-`
- **THEN** that attribute is not copied to the current `html` element

#### Scenario: Pending mark during the swap
- **WHEN** a slow navigation set `data-templstack-pending` on the `html` element and the destination's `html` element lacks it
- **THEN** the swap leaves it, and the runtime removes it once the destination is shown

#### Scenario: Unchanged attributes
- **WHEN** both pages have `<html class="dark" onkeydown="k()">` and differ in `lang`
- **THEN** of the pages' attributes the swap writes `lang` only, beside the runtime's `data-templstack-navigation`

#### Scenario: The session mark during the swap
- **WHEN** the current `html` element has `data-templstack-session="gone"` and the destination's lacks it, or only the destination's has it
- **THEN** the swap neither removes it from the one nor copies it to the other (`browser/test/sessionGone.test.mjs`: `the swap of a navigation neither removes nor copies the mark`)

### Requirement: Same behavior with and without the Navigation API
Every requirement of this capability SHALL hold in the same way whether the
browser offers navigation interception through the Navigation API or only
the History API. The runtime SHALL use the Navigation API where the browser
offers interception and the History API otherwise. The exception is a click
whose propagation a listener of the page stops: what follows it differs, as
"Who cancels a GET form or a replacing link" says.

#### Scenario: Browser with the Navigation API
- **WHEN** a browser that offers navigation interception follows a link to a listed page to `/about`, then goes back, then follows a fragment link and goes back again
- **THEN** each step shows the same pages, addresses and scroll positions as in a browser without the Navigation API, and no new document is loaded

#### Scenario: Browser without the Navigation API
- **WHEN** a browser without `window.navigation` follows the same steps
- **THEN** each step shows the same pages, addresses and scroll positions, and no new document is loaded

#### Scenario: Failure under either API
- **WHEN** a link to a listed page points to a response that is not HTML, in a browser with and in one without the Navigation API
- **THEN** both browsers load the destination as a normal document

### Requirement: Every history entry belongs to a page
Every history entry SHALL belong to the page it was made on. On back or
forward, an entry of the page on screen that the application made SHALL be
left alone, an entry the framework made SHALL be shown in place, and any
other entry SHALL load its destination as a document.

#### Scenario: Application entry of the page on screen
- **WHEN** the application calls `history.pushState` on the page shown and the visitor goes back and forward across that entry
- **THEN** the framework does nothing for it and the application's own handling runs

#### Scenario: Entry made by the framework
- **WHEN** a visitor follows a link in place and goes back
- **THEN** the earlier page is shown in place

#### Scenario: Application entry made on another page
- **WHEN** the visitor goes back to an entry the application made on a different page than the one on screen
- **THEN** its destination loads as a document, so address and page stay together

#### Scenario: Entry that bypassed the framework
- **WHEN** a script made an entry without the framework's wrapper and the visitor goes back to it
- **THEN** its destination loads as a document

### Requirement: History state is not destroyed
The framework SHALL NOT destroy history state it did not write. It SHALL add
its own member `templstack` to a plain-object state and keep the application's
members through its later writes, and write nothing into any other state;
applications SHALL NOT use that member. A navigation that replaces the current
entry SHALL write the framework's mark alone, so the entry's state, the
application's members included, is gone, as after a load of the address: a link
or a GET form to exactly the address of the current entry, whether the runtime
or the application made it, and `data-templstack-replace` and `ui.Replace`.

#### Scenario: Plain-object state
- **WHEN** the application set the state `{ tab: 2 }` on an entry and the framework records its position there
- **THEN** the state is `{ tab: 2, templstack: ... }` and `tab` is unchanged

#### Scenario: State that cannot hold the member
- **WHEN** the application's state for an entry is a string or `null`
- **THEN** the framework leaves it as it is and treats the entry as the application's

#### Scenario: A link to the current entry's address drops its state
- **WHEN** the entry on screen is one the application pushed with the state `{ app: 1 }` or `"app"`, one the runtime made that the application gave the members `{ app: 1 }`, or one the application made of the runtime's entry with `replaceState(null, "")`, and a link to exactly its address is followed, under the History driver
- **THEN** the entry's state is the framework's mark alone, `{ templstack: { key, index } }`, with none of the application's members, and the number of entries is the same (`browser/test/navigate.sameEntry.test.mjs`: `history: the entry the application pushed with an object state, replaced by a link, keeps none of its state and its place`, `...the application pushed with a string state...`, `...the runtime's, with the application's members...`, `...the application made in place, its state cleared...`)

### Requirement: Scroll per entry
Scroll positions SHALL be kept per entry, the application's entries
included. The framework SHALL take over scroll restoration as soon as it is
able to navigate in place, that is when it has its build and the page list,
not at the first navigation. After a reload of the document it SHALL restore
the position from its own state. Without a build or a list, the browser's own
restoration SHALL be left alone.

#### Scenario: Two entries of one page
- **WHEN** the visitor scrolls on an entry the framework made, then on an application entry of the same page, and goes back and forward between them
- **THEN** each entry returns to its own position

#### Scenario: Reload of the document
- **WHEN** the visitor scrolls and reloads the document
- **THEN** the framework restores the position from its own state

#### Scenario: Without a build or a list
- **WHEN** the page has no build of its own or the program registered no page list, and the page is reloaded
- **THEN** the browser's own scroll restoration applies

### Requirement: Both drivers keep entries alike
The Navigation API driver and the History API driver SHALL treat every entry
alike for the same sequence of steps, and what is remembered per entry SHALL
be bounded, by the same bound for both: 200 entries, the oldest dropped.

#### Scenario: Same sequence, both drivers
- **WHEN** the same sequence of in-place navigations, application entries and back and forward steps runs under each driver
- **THEN** both show the same pages and positions

#### Scenario: Many application entries
- **WHEN** the application makes more than 200 entries and the visitor goes back to the oldest
- **THEN** the oldest were forgotten and that entry loads as a document, under either driver

### Requirement: Links inside shadow roots
A link inside an open shadow tree SHALL be followed in place like any link to
a listed page, under both drivers. The link of a click SHALL be the first
`a[href]` or `area[href]` element of the event's composed path: a shadow link
that wraps slotted content is found when its slotted light-DOM child is
clicked, a light-DOM link slotted into a host is found, and an inner shadow
link inside an outer light-DOM link wins, as in the browser. The attributes of
the link's ancestors (`data-templstack-reload`, `data-templstack-replace`,
`data-templstack-noscroll`, the preload setting) SHALL be read on the link's
own parent chain, crossing a shadow root to its host: an ancestor outside the
shadow tree counts; for a light-DOM link slotted into a host its light-DOM
ancestors count and the shadow elements around the slot do not. Under the
Navigation API driver the click's own link SHALL be trusted before the
navigate event's `sourceElement` (which may be the shadow host), an
intercepted navigation SHALL go to the navigate event's destination, and a
navigate event that is not the click's (no source element where the browser
gives one, or another destination) SHALL NOT use up the recorded click. A link
inside a closed shadow tree SHALL be left to the browser, a document load,
except under the Navigation API driver when the navigate event names that
link, not its host, as its source. Known limit: a click on a link inside a
closed shadow tree whose host sits inside a link of the page cannot be told
from a click on that outer link, so the outer link's address is followed in
place, under the History driver for any such outer link and under the
Navigation API driver only when the outer link has `data-templstack-replace`
or leads to the address of the entry a pending back or forward reached.

#### Scenario: Link in a shadow root
- **WHEN** a visitor clicks a link to a listed page inside an open shadow root
- **THEN** the page is shown in place and the entry is added, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: a link in an open shadow tree is followed in place`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: Attributes outside the shadow tree
- **WHEN** a visitor clicks such a link that carries `data-templstack-replace`, or whose host has a light-DOM ancestor carrying it, or two shadow trees deep with it around the outer host
- **THEN** the entry is replaced, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: data-templstack-replace on the link replaces`, `history: data-templstack-replace on a light-DOM ancestor of the host replaces`, `history: a link two shadow trees deep, data-templstack-replace around the outer host: replaced`, and the `api: ...` and `apiNoPrecommit: ...` rows)

#### Scenario: Reload outside the shadow tree
- **WHEN** a visitor clicks such a link whose host has a light-DOM ancestor with `data-templstack-reload`, or clicks it with a modifier key held
- **THEN** the browser loads it as a document, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: data-templstack-reload on a light-DOM ancestor of the host loads a document`, `history: a modified click is the browser's`, and the `api: ...` and `apiNoPrecommit: ...` rows)

#### Scenario: Shadow link inside a light-DOM link
- **WHEN** a visitor clicks a link inside an open shadow root whose host is inside a light-DOM link to another page, with or without `data-templstack-replace` on the outer link
- **THEN** the inner link's page is shown in place, the outer link's address is not followed, and the outer link's attributes count, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: inside a light-DOM link around the host, the inner link wins`, `history: open root inside a light-DOM link with data-templstack-replace: the inner link replaces`, and the `api: ...` and `apiNoPrecommit: ...` rows)

#### Scenario: Slotted content of a shadow link
- **WHEN** a visitor clicks a light-DOM element slotted into a shadow link
- **THEN** the shadow link is followed in place, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: slotted content of a shadow link: the shadow link is followed in place`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: Light-DOM link slotted into a host
- **WHEN** a visitor clicks a light-DOM link slotted into a shadow host, and a shadow element around the slot carries `data-templstack-replace`
- **THEN** the link is followed in place and adds an entry: only its light-DOM ancestors' attributes count, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: a light-DOM link slotted into a host is followed in place, its own ancestors' attributes counted`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: Link detached by its handler
- **WHEN** a click handler of a link in the page removes the link and the click goes on
- **THEN** the link is followed in place and nothing is reported as a failure, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: a link its handler detached is followed in place, nothing thrown`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: Link in a closed shadow root
- **WHEN** a visitor clicks a link to a listed page inside a closed shadow root, which the click shows as its host
- **THEN** the browser loads it as a document under the History driver and under the Navigation API driver when the navigate event's source is the host; it is shown in place under the Navigation API when the navigate event names the inner link as source (`browser/test/navigate.shadowLink.test.mjs`: `history: a link in a closed shadow tree`, `api: a link in a closed shadow tree, sourceElement the host`, `api: a link in a closed shadow tree, sourceElement the inner link`, and the `apiNoPrecommit: ...` rows)

#### Scenario: Closed shadow root inside a link, Navigation API
- **WHEN** a visitor clicks a link inside a closed shadow root whose host is inside a light-DOM link, and the navigate event names the inner link's address
- **THEN** the navigation is shown in place at the navigate event's destination, not the outer link's address, whether its source element is the host or the inner link (`browser/test/navigate.shadowLink.test.mjs`: `api: closed root inside a light-DOM link, sourceElement the host: the destination the browser names, not the outer href`, `api: closed root inside a light-DOM link, sourceElement the inner link: ...`, and `apiNoPrecommit: ...`)

#### Scenario: Source element is the host
- **WHEN** under the Navigation API driver the navigate event of a click on an open shadow link names the host as its source element, with or without a light-DOM link around the host
- **THEN** the click's own link decides and the inner link is followed in place (`browser/test/navigate.shadowLink.test.mjs`: `api: a shadow link, sourceElement the host: the inner link is followed in place`, `api: a shadow link inside a light-DOM link around the host, sourceElement the host: the inner link is followed in place`, and `apiNoPrecommit: ...`)

#### Scenario: Pending back to the same address
- **WHEN** a back has reached the entry of `/a` and its page is not on screen yet, and a visitor clicks an open shadow link to `/a`
- **THEN** an entry is added after it, under the Navigation API driver (`browser/test/navigate.shadowLink.test.mjs`: `api: a shadow link to the address of the entry a pending back reached adds an entry after it`, and `apiNoPrecommit: ...`)

#### Scenario: Navigate event that is not the click's
- **WHEN** under the Navigation API driver the application's window click listener calls `replaceState` before the click's own navigate event, which has a source element or none
- **THEN** the click's link is still followed in place by its navigation (`browser/test/navigate.shadowLink.test.mjs`: `api: a replaceState in a window click listener leaves the click's link to its navigation, sourceElement the host`, `api: ..., no sourceElement`, and `apiNoPrecommit: ...`)

#### Scenario: Click event without a composed path
- **WHEN** a click event that has no composed path comes from a shadow host
- **THEN** no link is found and the browser loads it, under the History driver (`browser/test/navigate.shadowLink.test.mjs`: `history: a click without composedPath on the host is the browser's`)

### Requirement: Area and SVG links
`area` links and links inside SVG SHALL be followed in place like any other
link to a listed page.

#### Scenario: Image map
- **WHEN** a visitor clicks an `area` element whose `href` is a listed page
- **THEN** the page is shown in place

### Requirement: Redirects are never shown in place
The runtime SHALL fetch pages without following HTTP redirects (status 3xx),
so a destination that answers with an HTTP redirect SHALL load as a document,
with or without a hover first. The framework's redirect answer to a page
fetched for navigation in place (204 with `X-Templstack-Redirect`) is not an
HTTP redirect: the runtime follows it as "Redirect answers shown in place"
says.

#### Scenario: Redirect to another listed page
- **WHEN** a link to `/old` is answered by another handler's HTTP redirect to `/new` within the origin
- **THEN** the runtime does not follow it and `/old` loads as a document, which ends on `/new`

#### Scenario: Redirect after a hover
- **WHEN** a visitor hovers a link whose destination answers with an HTTP redirect and then clicks it
- **THEN** it loads as a document, as without the hover

### Requirement: Unclosed noscript in a fetched head
A fetched page whose head holds a `noscript` that is never closed SHALL make
its link load as a document.

#### Scenario: Unclosed noscript
- **WHEN** a listed page's head has `<noscript>` without a closing tag
- **THEN** the link loads as a document

### Requirement: Page without a build attribute
A page whose script element has no `data-templstack-build` SHALL make the runtime
log one console message, and its links SHALL load as documents.

#### Scenario: No build attribute
- **WHEN** a page loads the runtime without `data-templstack-build` and the visitor clicks two links
- **THEN** one message is logged and both links load as documents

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

### Requirement: Back and forward fetch again
Going back or forward to an entry of another page SHALL fetch the page
again, so state in the page starts fresh. An entry of the page on screen
that differs only in the page's URL-state keys, none of them a render key
(capability `url-state`), SHALL NOT be fetched: its URL state is set from the
entry's URL. An entry that differs in a render key SHALL be fetched, and so
SHALL every entry when the render of the page on screen got a flash, one of
the same address (made by a redirect or by the application's `pushState`) and
one of another fragment of it included (capability `url-state`, requirement
"A flash goes with the next navigation").

#### Scenario: State after back
- **WHEN** a visitor raises a counter, follows a link and goes back
- **THEN** the counter shows the value the server rendered

#### Scenario: Back within URL state
- **WHEN** a visitor on `/posts?page=2`, reached by a link from `/posts` that declares `page`, goes back
- **THEN** nothing is fetched and `page` is 1

#### Scenario: Back over a render key
- **WHEN** a visitor on `/a?page=2`, reached by a link from `/a`, where `page` is a render key, goes back
- **THEN** `/a` is fetched and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: back over a render key change shows the earlier page again`, and `api: ...`)

#### Scenario: Back from a flashed page to its own address
- **WHEN** a visitor on `/b` submits a form whose procedure redirects to `/b` with a flash, so that two entries hold `/b`, and goes back
- **THEN** `/b` is fetched and shown without the flash, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: from a flashed page every back and forward is fetched, to an entry of the same address too`, and `api: ...`)

### Requirement: Fragment entries of application URLs
A fragment entry of a URL the application made on the page on screen SHALL be
that page's own: going back or forward to it SHALL NOT reload, under both
drivers.

#### Scenario: Application fragment entry
- **WHEN** the application pushes `/about#a` on the page `/about` and the visitor goes back and forward across it
- **THEN** no document is loaded and the page stays

### Requirement: The application clearing its state
When the application sets its history state to nothing on an entry the
framework made, the application SHALL read nothing back; the framework keeps
its mark elsewhere.

#### Scenario: State set to null
- **WHEN** the application calls `history.replaceState(null, "")` on an entry the framework made
- **THEN** `history.state` is `null` and the entry is still the framework's when reached by back or forward

### Requirement: What is remembered per entry is bounded
What the framework remembers per entry, scroll positions included, SHALL be
bounded.

#### Scenario: Many entries
- **WHEN** a visitor makes far more entries than the bound and scrolls on each
- **THEN** the memory held for them stays bounded and the oldest positions are dropped

### Requirement: The server writes a digest of the head
The server SHALL compute a digest of the head it rendered, covering what
affects rendering and behavior: everything in the head except `title`,
`meta`, `link` elements that are not stylesheets, and the per-render
attributes of the framework's own script element. It SHALL write the digest
on the framework's script element as `data-templstack-head`.

#### Scenario: Digest on the script element
- **WHEN** a page is rendered
- **THEN** its script element carries `data-templstack-head`

#### Scenario: Titles do not matter
- **WHEN** two pages of one layout differ only in their `title`
- **THEN** their digests are equal

### Requirement: What the digest counts
The digest SHALL never depend on the text of a `title`, whatever characters it
holds, and computing it SHALL never fail a page. `meta` elements that change
behavior (every `http-equiv`, and names such as `referrer`, `viewport`,
`color-scheme`, `theme-color`) SHALL count; descriptive ones (`description`,
`keywords`, `author`, `generator`, `robots`, `og:`, `twitter:`, `article:`)
SHALL NOT. The value of a `nonce` attribute SHALL NOT count.

#### Scenario: Title with odd characters
- **WHEN** a page's `title` holds non-ASCII or invalid text
- **THEN** the page renders and its digest equals that of the same page with another title

#### Scenario: Content-Security-Policy meta
- **WHEN** two pages differ only in a `Content-Security-Policy` `meta` element
- **THEN** their digests differ

#### Scenario: Nonces
- **WHEN** one page is rendered twice with different `nonce` attribute values
- **THEN** the digests are equal

### Requirement: A page is shown in place only with equal digests
The browser SHALL show a fetched page in place only when its own page's
digest and the fetched page's digest are both present and equal, and
otherwise load the document. The browser SHALL NOT inspect the head, so
scripts or styles that other code or browser extensions add to the live head
never change the outcome.

#### Scenario: Two pages of one layout
- **WHEN** two pages of one layout with different titles are linked
- **THEN** the destination is shown in place

#### Scenario: Page with its own inline style
- **WHEN** the destination is a `bare` page with its own inline style in the head
- **THEN** the link loads as a document

#### Scenario: Style added by a script
- **WHEN** a script adds a `style` element to the live head and the visitor follows a link to a page of the same layout
- **THEN** the destination is still shown in place

#### Scenario: Response without a digest
- **WHEN** the fetched page's script element has no `data-templstack-head`
- **THEN** the link loads as a document

### Requirement: Redirecting destinations are remembered
A fetched-ahead destination that answered with an HTTP redirect SHALL be
remembered as loading as a document for the lifetime of fetched-ahead pages,
so a hover followed by a click costs one request by the runtime and the
document load, not a second request by the runtime. A fetched-ahead
destination that answered with the framework's redirect answer SHALL be kept
as "Prefetch keeps a redirect answer" says.

#### Scenario: Hover then click on a redirecting link
- **WHEN** a visitor hovers a link whose destination answers with an HTTP redirect and then clicks it
- **THEN** the runtime made one request for it and the document load follows without another

### Requirement: Which meta and link elements count
A `meta` element SHALL be left out of the digest only when it has no
`http-equiv` and every `name`, `property` and `itemprop` it carries is
descriptive. A `link` SHALL count when its `rel` holds `stylesheet`, it has
`as="style"`, or it carries an event attribute. The render's token SHALL
never enter the digest, so a reactive attribute on a head element does not
change it. An `=` where an attribute's name starts SHALL be read as the
name's first character, as the HTML parser reads it, so that what follows it in
the tag counts as written. The head scan and `ui.Head` SHALL end a comment
where the HTML parser ends it, at `<!-->`, `<!--->`, `-->` or `--!>`, and raw
text only at its own element's end tag. A head the scanner cannot read SHALL still give
equal digests for equal pages.

#### Scenario: Meta with a behavior name among descriptive ones
- **WHEN** a `meta` carries `name="description"` and `itemprop="referrer"`
- **THEN** it counts, since not every name is descriptive

#### Scenario: Preloaded style link
- **WHEN** two pages differ only in a `link rel="preload" as="style"`
- **THEN** their digests differ

#### Scenario: Reactive attribute in the head
- **WHEN** a head element carries a reactive attribute and the page is rendered twice, with different tokens
- **THEN** the digests are equal

#### Scenario: Head the scanner cannot read
- **WHEN** the same page with a malformed head is rendered twice
- **THEN** the digests are equal

#### Scenario: An equals sign before a name
- **WHEN** a head gains `<link = rel="stylesheet" href="/c.css">`, or a `meta` with `= http-equiv="refresh"` beside `name="description"`
- **THEN** its digest differs from the digest without it (`ui` `TestHeadDigestTable`, `a stylesheet after a stray equals sign`, `a refresh after a stray equals sign`)

#### Scenario: Attributes as a browser reads them
- **WHEN** a tag holds `>` in a quoted value, or an `=` or a quote where an attribute's name starts
- **THEN** the head scan ends the tag and reads its attributes as the HTML parser does (`ui` `TestScanTag`)

#### Scenario: Names that start with an equals sign
- **WHEN** a head gains `<link =rel="stylesheet">`, or a `meta` with `=http-equiv="refresh"` beside `name="description"`
- **THEN** its digest is that of the head without it (`ui` `TestHeadDigestTable`, `a link with an =rel`, `a meta with an =http-equiv`)

#### Scenario: Where a comment ends
- **WHEN** a stylesheet link follows `<!-->`, `<!--->` or a comment ended by `--!>`, and a head gains only such comments
- **THEN** the link counts and the comments alone do not (`ui` `TestHeadDigestTable`, `a stylesheet after <!-->`, `a stylesheet after <!--->`, `a stylesheet after --!>`, `a comment ended by --!>`, `empty comments`)

#### Scenario: Where raw text ends
- **WHEN** a `style` holds `</stylex>` before its end tag and a stylesheet link follows, or a `title` holds `</titles>` or ends with a quoted `>` in its end tag before what reads like a link
- **THEN** the link after the `style` counts and the text of the `title` does not (`ui` `TestHeadDigestTable`, `a title with a longer end tag`, `a title's end tag with a quote`)

#### Scenario: ui.Head ends them alike
- **WHEN** `ui.Head` gets a stylesheet or a `style` after `<!-->` or a comment ended by `--!>`, or a `title` that holds only `</titles>`
- **THEN** it refuses the first two as content that counts toward the head digest and the last as an unclosed `<title>` (`ui` `TestPageHeadRefused`)

### Requirement: Rest patterns in the page list
A pattern ending in `/{...}` SHALL match its prefix and every path below it:
`/files/{...}` matches `/files`, `/files/a` and `/files/a/b`. The other
pattern forms SHALL match as before.

#### Scenario: Deep path under a rest pattern
- **WHEN** `/files/{...}` is in the list and a visitor clicks a link to `/files/a/b`
- **THEN** the destination is fetched and shown in place

#### Scenario: Prefix itself
- **WHEN** a visitor clicks a link to `/files`
- **THEN** the destination is fetched and shown in place

#### Scenario: Neighbouring path
- **WHEN** a visitor clicks a link to `/filesx`
- **THEN** it loads as a document

### Requirement: Entries that are never pages
A path that matches an entry of the page list starting with `!` SHALL NOT be a
page: a link to it loads as a document and is not requested in advance, even
when a page pattern also covers it.

#### Scenario: Handler under a rest page
- **WHEN** the list holds `/files/{...}` and `!/files/export`, and a visitor clicks a link to `/files/export`
- **THEN** it loads as a document and nothing was requested in place first

### Requirement: The most specific entry decides
Among all entries of the page list that match a path, page entries and `!`
entries, the most specific SHALL decide, as the standard mux does: a literal
segment beats `{}`, which beats `{...}`. With equal patterns the `!` entry
SHALL win.

#### Scenario: Rest page, endpoint and page
- **WHEN** the list holds the rest page `/{...}`, the endpoint `!/api/{}` and the page `/api/docs`
- **THEN** a link to `/api/docs` is a page and a link to `/api/x` is not

#### Scenario: Equal patterns
- **WHEN** the list holds both `/files/export` and `!/files/export`
- **THEN** a link to `/files/export` is not a page

### Requirement: Redirect answers shown in place
A page fetched for navigation in place whose answer is 204 with
`X-Templstack-Redirect` SHALL be followed only when the answer also carries
`X-Templstack-Page` equal to the page's own build value. The destination SHALL
then be handled by the one function of "One function for every navigation".
An answer with the header but without the build value, or with another one,
SHALL load the original URL as a document.

#### Scenario: Link to a page that redirects
- **WHEN** a visitor clicks a link to `/private`, which redirects to `/login`, a listed page
- **THEN** `/login` is shown in place, the address is `/login`, and no document was loaded

#### Scenario: Header without the build value
- **WHEN** a fetched answer carries `X-Templstack-Redirect` but no `X-Templstack-Page`
- **THEN** the link's URL loads as a document and the redirect is not followed

#### Scenario: Another build
- **WHEN** the answer carries `X-Templstack-Page` with another build value
- **THEN** the link's URL loads as a document

### Requirement: A framework redirect answer is not an HTTP redirect
The 204 answer with `X-Templstack-Redirect` SHALL NOT count as an HTTP
redirect or as a response that is not HTML: the requirements "Redirects are
never shown in place" and "Fallback to a document load" concern other answers.

#### Scenario: HTTP redirect still not followed
- **WHEN** a link to a listed path answers with a 302 from another handler
- **THEN** the destination loads as a document

#### Scenario: Not HTML, no header
- **WHEN** a link to a listed path answers with a 204 without `X-Templstack-Redirect`
- **THEN** the destination loads as a document

### Requirement: One function for every navigation
Links, redirect answers and `ui.Go` SHALL share one function, `go(dest,
{replace})`. A same-origin path that is a page of the page list, with the
same build and head digest, SHALL be shown in place. Anything else SHALL load
as a document: a path that is not a page, another head digest, a build
mismatch, a network error. An absolute `http` or `https` URL SHALL be loaded
with `location.assign`. Any other scheme SHALL be refused with one console
error and no navigation.

#### Scenario: Destination is not a page
- **WHEN** a redirect points to `/files/report.pdf`, which matches no page pattern
- **THEN** it loads as a document

#### Scenario: Other head digest
- **WHEN** a redirect points to a page whose head digest differs from the current page's
- **THEN** it loads as a document

#### Scenario: External URL
- **WHEN** a redirect points to `https://pay.example/checkout`
- **THEN** the browser calls `location.assign` with it

#### Scenario: Script scheme
- **WHEN** `ui.Go` is handed `javascript:alert(1)` at run time
- **THEN** nothing navigates and one console error is logged

### Requirement: A redirect answer is never dropped
Before the navigation module is installed, and for good when it fails to
load, `go` SHALL load every destination as a document, with the same
destination check, the leave guard's question for `ui.Go` and none for a
redirect. A redirect answer of a form, a procedure or a shard SHALL end on its
destination, in place or as a document, but for one that "What only another tab's news makes a tab ask never navigates it"
(capability `live-shards`) does not follow; under the Navigation API with
precommit handlers one aborted before its address was committed, for a
navigation the visitor then refused at a leave guard, is not made again ("A
navigation the runtime cancels takes no one's place"). An aborted navigation the runtime
started SHALL leave no promise unhandled. `data-templstack="ready"` SHALL be
set only after the module was installed or failed.

#### Scenario: Form submitted before the page is ready
- **WHEN** a form whose function redirects to `/done` is submitted in place while the navigation module is still loading
- **THEN** `/done` loads as a document, the function ran once, and nothing is reported in the console

#### Scenario: Navigation module fails to load
- **WHEN** the navigation module fails to load and a procedure answers with a redirect to `/account`
- **THEN** `/account` loads as a document

#### Scenario: Destination without the runtime
- **WHEN** a form's redirect in place goes to a listed page that has no `@ui.Scripts()`
- **THEN** the page loads as a document and no unhandled rejection reaches the console

#### Scenario: A redirect that is not followed
- **WHEN** a live shard asked again for another tab's sign-out is answered with a redirect
- **THEN** it ends on no destination (`browser/test/sessionNews.redirect.test.mjs`: `a live shard asked again for another tab's sign-out does not take the page to the login`)

### Requirement: The browser checks destinations again
Before it navigates, the browser SHALL check every destination from a
redirect header or from `ui.Go` against the form rule of the destination rule
("Destination rule" of page-rendering), and SHALL refuse a destination of an
accepted form that it cannot parse as a URL. The JavaScript check SHALL give
the verdict that the Go check gives for every case of
`browser/testdata/redirects.json`.

#### Scenario: Port above 65535
- **WHEN** an answer's `X-Templstack-Redirect` holds `https://pay.example:99999/`
- **THEN** the browser refuses it with one console error and stays on the page

#### Scenario: Shared table
- **WHEN** the browser's check runs over `browser/testdata/redirects.json`
- **THEN** it gives the table's verdict for every entry

#### Scenario: Forged header
- **WHEN** an answer's `X-Templstack-Redirect` holds `//evil.example`
- **THEN** the browser refuses it with one console error and stays on the page

### Requirement: History of a redirect
A redirect met by a link click SHALL use the one pending history entry, as an
HTTP redirect would: the entry added is the destination's and the redirecting
URL never appears. A redirect from a procedure and `ui.Go` SHALL push an
entry, under both drivers, also when its destination is the address on screen
or differs from it only in URL state: only a link or a form to the page on
screen reuses the current entry. A redirect from a shard and `ui.Replace`
SHALL replace the current one; `ui.Back` SHALL go back one entry. Scroll and
focus SHALL be as for any new navigation.

#### Scenario: Link that redirects
- **WHEN** a visitor on `/` clicks a link to `/private`, which redirects to `/login`, and then goes back
- **THEN** history held `/` and `/login` only, and back shows `/`

#### Scenario: Procedure redirect pushes
- **WHEN** a procedure called from `/login` redirects to `/account` and the visitor goes back
- **THEN** `/login` is shown

#### Scenario: Procedure redirect that changes URL state alone pushes
- **WHEN** a visitor follows `/a`, `/b`, `/b?tab=z` and a procedure called there redirects to `/b`, under the History driver and under the Navigation API driver
- **THEN** history holds `/a`, `/b`, `/b?tab=z` and `/b` (`browser/test/navigate.flashed.test.mjs`: `history: a procedure's redirect to an address that differs only in URL state pushes an entry`, and `api: ...`)

#### Scenario: Procedure redirect to the address on screen pushes
- **WHEN** a procedure called on `/b` redirects to `/b`
- **THEN** two entries hold `/b`, under both drivers (`browser/test/navigate.flashed.test.mjs`: `history: from a flashed page every back and forward is fetched, to an entry of the same address too`, and `api: ...`)

#### Scenario: Shard redirect replaces
- **WHEN** a shard on `/inbox` redirects to `/login` and the visitor goes back
- **THEN** the page before `/inbox` is shown

#### Scenario: Replace from a handler
- **WHEN** a handler runs `ui.Replace("/done")` on `/form` and the visitor goes back
- **THEN** the page before `/form` is shown

### Requirement: Redirects on traversal and under both drivers
A redirect met on back or forward SHALL show the destination in place and
replace that entry. Both drivers SHALL behave alike for every redirect, but
for the one exception of "A refused redirect after a committed push".

#### Scenario: Both drivers
- **WHEN** the same steps run in a browser with and in one without the Navigation API
- **THEN** each step shows the same page, address and history

#### Scenario: Redirect on back
- **WHEN** the visitor goes back to an entry whose page now redirects to `/login`
- **THEN** `/login` is shown in place and that entry holds `/login`

### Requirement: A refused redirect after a committed push
On the Navigation API driver without a precommit handler, a link whose
redirect destination is refused has already committed its push, which the
API cannot remove. The driver SHALL give that entry the current page's
address and, once the navigation is done, go back to the entry the visitor
was on, so the current entry, page and address match the History driver; the
refused entry SHALL stay as the one forward entry.

#### Scenario: Refused redirect without a precommit handler
- **WHEN** on the Navigation API driver without a precommit handler a visitor on `/a` clicks a link whose answer redirects to `//evil.example`
- **THEN** `/a` stays on screen, the current entry is the one of `/a` the visitor was on, and one forward entry holds `/a`

### Requirement: Redirect chains are capped
A navigation that meets redirect answers SHALL follow at most 10 of them in
place; after the tenth the last destination SHALL load as a document.

#### Scenario: Loop of redirects
- **WHEN** two pages redirect to each other
- **THEN** after 10 hops the destination loads as a document and the server's own limits apply from there

### Requirement: Prefetch keeps a redirect answer
A prefetched destination whose answer is a redirect SHALL keep that answer in
the prefetch cache for 30 seconds, for one use, and SHALL NOT fetch the
redirect's destination itself. A click SHALL follow the kept answer without
a second request for the original URL.

#### Scenario: Hover, then click
- **WHEN** a visitor hovers a link whose destination redirects and then clicks it
- **THEN** the runtime requested the link once and the click follows the kept redirect

#### Scenario: Destination not prefetched
- **WHEN** the prefetched answer redirects to `/login`
- **THEN** `/login` is not requested before the click

#### Scenario: Used once
- **WHEN** the visitor clicks the link a second time within 30 seconds
- **THEN** the runtime requests it again

### Requirement: Redirects without JavaScript
A page redirect SHALL work without JavaScript, as a plain HTTP 303 or 308 to
a document load. Procedure and shard redirects SHALL need JavaScript, as the
calls themselves do.

#### Scenario: Link without JavaScript
- **WHEN** JavaScript is disabled and a visitor follows a link to a page that redirects
- **THEN** the browser follows the 303 and shows the destination

### Requirement: Chosen statuses shown in place
A link followed in place to a page that failed with `ui.Fail` SHALL follow the
same rule as any other answer: the error page, which carries the page header,
SHALL be shown in place with the link's URL in the address and a new history
entry, under both drivers; a plain answer, which carries none, SHALL load as a
document.

#### Scenario: Forbidden page with an error page
- **WHEN** a visitor follows a link to a listed page that renders `@ui.Fail(403)` and an error page renders
- **THEN** the error page is shown in place, the address is the link's URL, and no document was loaded

#### Scenario: Forbidden page without an error page
- **WHEN** the same link is followed in a program without error pages
- **THEN** the destination loads as a document and shows the plain 403

### Requirement: Head region follows the page
When the live head and the destination's head each hold one well-formed head
region, a navigation in place SHALL replace the live region, markers
included, with the destination's, and change nothing else in the head. A
region is well formed when it has exactly one start and one end marker, in
that order, both direct children of `head` and carrying the token of their
own page: the page on screen's, or the token the destination announced.

#### Scenario: Title and description follow
- **WHEN** a visitor follows a link from a post titled `First` with description `A` to a post titled `Second` with description `B`, both inside one layout
- **THEN** the page is shown in place, `document.title` is `Second`, and the head holds one description `meta`, `B`

#### Scenario: Back restores
- **WHEN** the visitor then goes back
- **THEN** `document.title` is `First` and the description is `A`

#### Scenario: Destination without a description
- **WHEN** the destination's region holds a `title` and no description
- **THEN** after the swap the head holds no description `meta`

#### Scenario: Elements added by scripts stay
- **WHEN** a script added a `meta` element to the live head outside the region and the visitor follows a link in place
- **THEN** that `meta` element is still in the head

### Requirement: Title copied without a region
When either head lacks a well-formed head region, a navigation in place SHALL
set the document's title to the destination's and leave the head alone.

#### Scenario: Forged region in the destination
- **WHEN** the destination's head holds a region whose markers carry a token other than the one it announced
- **THEN** the live region stays and the document's title becomes the destination's

#### Scenario: No region
- **WHEN** neither page holds a region and their titles differ
- **THEN** the document's title becomes the destination's and the rest of the head is unchanged

#### Scenario: Region left out of the head by the parser
- **WHEN** the destination's layout writes a `div` in its head before the region, so the parser puts the region in the body
- **THEN** the document's title becomes the destination's and the live region stays

### Requirement: Head marker in the shared table
The kind of the head region's marker comment SHALL be written in the shared
protocol table, and the server's and the browser's values SHALL be checked
against it.

#### Scenario: Marker kinds agree
- **WHEN** the shared tests of the server and of the browser run
- **THEN** both read the head marker kind from the table and fail when their own constant differs

### Requirement: Link mark during a navigation
When a link is followed in place, the runtime SHALL set the attribute
`data-templstack-pending` with an empty value on that `a` or `area` element at
once, and SHALL keep it until the destination is shown or the navigation
fails, is replaced by a newer one, or turns into a document load.

#### Scenario: Slow destination
- **WHEN** a visitor clicks a link to a listed page that answers after one second
- **THEN** the link carries `data-templstack-pending` from the click until the destination is shown

#### Scenario: Second click
- **WHEN** a visitor clicks one link to a listed page and, before it is shown, another
- **THEN** the first link no longer carries the mark and the second one does

### Requirement: Document mark during a navigation
While a navigation in place is under way, the runtime SHALL set
`data-templstack-pending` with an empty value on the `html` element, but only
once the navigation has lasted 200 ms. Back and forward shown in place SHALL
count as navigations; prefetches and moves between entries of the page on
screen SHALL NOT.

#### Scenario: Slow navigation
- **WHEN** a navigation in place lasts one second
- **THEN** the `html` element carries the mark from 200 ms until the destination is shown

#### Scenario: Fast navigation
- **WHEN** a navigation in place ends after 50 ms
- **THEN** the `html` element never carried the mark

#### Scenario: Back shown in place
- **WHEN** a visitor goes back to a page of the application that takes one second to fetch
- **THEN** the `html` element carries the mark after 200 ms and no link carries one

#### Scenario: Hover prefetch
- **WHEN** a destination is fetched ahead on hover
- **THEN** no mark is set

### Requirement: Marks are removed when a navigation ends
The runtime SHALL remove its pending marks after the destination is shown and
before `templstack:navigate` fires, before it starts a document load for any
reason, when the visitor stops a navigation, and when a page is restored from
the back-forward cache. A newer navigation SHALL keep the document's timer or
mark.

#### Scenario: Shown in place
- **WHEN** the destination is shown and `templstack:navigate` fires
- **THEN** the listener finds no `data-templstack-pending` on the `html` element

#### Scenario: Fallback to a document load
- **WHEN** a link to a listed page answers with a file download
- **THEN** both marks are removed before the browser loads the destination

#### Scenario: Return from the back-forward cache
- **WHEN** a navigation fell back to a document load and the visitor goes back to the page restored from the back-forward cache
- **THEN** neither the link nor the `html` element carries the mark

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

### Requirement: Which links are current
A link SHALL be current when it is an `a` or `area` with `href`, of the
page's origin and of scheme `http` or `https`, with no `#` in its URL, and
its path, compared segment by segment with each segment percent-decoded and
one trailing empty segment dropped, is the path on screen (exact) or a
prefix of it (prefix), and its query agrees. A link without a query SHALL be
current by its path, whatever the query of the address. A link with a query
SHALL be current only when the address holds every pair of it, compared
decoded (`a+b` is `a%20b`), in any order, among other pairs, each value of a
repeated key included; prefix mode SHALL make the same check. A pair of a
URL-state key (`Query`) the page declares SHALL also be held where the page
reads the same value from the address as from the link, a value it reads as
its default being the default (the key absent, which is where the runtime
leaves a key at its default, or `?page=01`, `?page=` and `?page=abc` for an
int `page` of 1 at first, which the page reads as 1); a presence flag
(`QueryFlag`) is compared as written, and a declared key SHALL count for every link of the
document, a layout's header link before the page region included (the links are
marked once every key of the page is bound). The table `browser/testdata/current.json` SHALL pin the
rule. A key the page reads only in `{{ }}` statements (a render key,
capability `url-state`) SHALL be known to the marking of a page the server
rendered as to that of a page a view rendered: the server's signal table holds
it, so on the bare address after a fresh load the link with the key's default
value (`?page=1`, `?step=1`) is current, and the page on screen after a
navigation marks the same links as a fresh load of its address.

#### Scenario: Exact
- **WHEN** the page on screen is `/posts?page=2` and a link points to `/posts`
- **THEN** the link is current

#### Scenario: Fragment
- **WHEN** the page on screen is `/about` and a link points to `/about#team`
- **THEN** the link is not current

#### Scenario: Prefix by segments
- **WHEN** the page on screen is `/posts/7` and links to `/posts` and `/post` ask for prefix matching
- **THEN** the link to `/posts` is current and the link to `/post` is not

#### Scenario: Encoded path
- **WHEN** the page on screen is `/caf%C3%A9` and a link points to `/café`
- **THEN** the link is current

#### Scenario: Trailing slash
- **WHEN** the page on screen is `/posts/` and a link points to `/posts`, or the page is `/posts` and the link `/posts/`
- **THEN** the link is current

#### Scenario: Prefix in a slash tree
- **WHEN** the page on screen is `/posts/1/` and a link to `/posts/` asks for prefix matching
- **THEN** the link is current

#### Scenario: A link without a query
- **WHEN** the page on screen is `/items?page=2&sort=new` and links point to `/items`, `/items/` and `/other`
- **THEN** the first two are current and the third is not (`browser/test/current.query.test.mjs`: `a link without a query is current by its path, whatever the address's query`)

#### Scenario: A pair the address lacks
- **WHEN** a link points to `/posts?page=3` and the page on screen is `/posts`, or `/posts?page=2`; or the page is `/posts?page=3`
- **THEN** the link is not current on the first two and current on the third (`browser/test/current.test.mjs`: `links are current as the shared table says`, from `browser/testdata/current.json`)

#### Scenario: Every pair, any order, each value
- **WHEN** links point to `/list?tag=go&sort=new`, `/list?tag=a&tag=b` and `/list?q=a+b`, and the page on screen is `/list?tag=go`, `/list?sort=new&page=2&tag=go`, `/list?tag=b&x=1&tag=a`, `/list?tag=a` or `/list?q=a%20b`
- **THEN** on the five addresses, in that order, the links current are none, the first, the second, none and the third (`browser/test/current.query.test.mjs`: `every pair of the link is on the address, in any order, each value of a repeated key`; the table `current.json` has the same cases)

#### Scenario: Wizard steps
- **WHEN** links point to `/signup?step=1`, `/signup?step=2` and `/signup?step=3`, and the page on screen is `/signup?step=2`, or `/signup`
- **THEN** only the link to step 2 is current on the first address and none on the second (`browser/test/current.query.test.mjs`: `wizard steps: only the step on the address`)

#### Scenario: A pager and a declared default
- **WHEN** a page declares the URL state `page` (an int, 1 at first) and holds a link to `/items` and the pager `/items?page=1` to `/items?page=5`, and the page on screen is `/items`, `/items?page=2` or `/items?page=3`
- **THEN** the link to `/items` and the pager's link for the page on screen are current at each address, the first page's link on the bare address (`browser/test/current.query.test.mjs`: `a pager marks one link on every page, the first page's on the bare address`)

#### Scenario: A value the page reads as its default
- **WHEN** a page declares `page` (an int, 1 at first), holds the pager `/items?page=1` and `/items?page=2`, and the page on screen is `/items?page=01`, `/items?page=` or `/items?page=abc`
- **THEN** on each address the link to `/items?page=1` is current and the one to `/items?page=2` is not (`browser/test/current.query.test.mjs`: `a pager marks one link on every page, the first page's on the bare address`)

#### Scenario: A pager with a search term
- **WHEN** a page declares `page` (an int, 1 at first) and `q` (a string, empty at first), the pager's links are `/items?q=TERM&page=N` for N from 1 to 5, and the page on screen is `/items` and `/items?page=4` (TERM empty), `/items?page=2&q=go+fast` (TERM `go%20fast`) or `/items?q=go` (TERM `go`)
- **THEN** one pager link is current at each address: page 1's, page 4's, page 2's and page 1's, in that order (`browser/test/current.query.test.mjs`: `a pager marks one link on every page, the first page's on the bare address`)

#### Scenario: No declared key, no default
- **WHEN** the page declares no URL state, holds the pager `/items?page=1` to `/items?page=5` and the page on screen is `/items`
- **THEN** no pager link is current (`browser/test/current.query.test.mjs`: `a pager marks one link on every page, the first page's on the bare address`)

#### Scenario: A declared key at another value
- **WHEN** the page declares `page` (an int, 1 at first), holds a link to `/list?page=1` and the page on screen is `/list?page=2`
- **THEN** the link is not current: the key is there, and its value is not the link's (`browser/test/current.query.test.mjs`: `every pair of the link is on the address, in any order, each value of a repeated key`)

#### Scenario: Prefix mode with a query
- **WHEN** `<nav data-templstack-current="prefix">` holds links to `/items` and `/items?page=2`, a link `/items/7?page=2` stands inside `<footer data-templstack-current="off">`, and two exact links point to `/items/7?page=2` and `/items/7`, and the page on screen is `/items/7?page=2`, then `/items/7`
- **THEN** on the first address the two section links, the two exact links are current and the footer's is not; on the second the link to `/items` and the one to `/items/7` are current and the ones with the query are not (`browser/test/current.query.test.mjs`: `off, the modes and a link with a query in prefix mode`; the table `current.json` has the section cases)

#### Scenario: The default-value link of a key read in statements
- **WHEN** a page the server rendered holds a render key `page` that no markup reads in its signal table, holds links to `/items?page=1` and `/items?page=2`, and is loaded at the bare `/items`
- **THEN** the link to `?page=1` is current (`browser/test/urlState.tableKeys.test.mjs`: `a render key only the signal table holds is bound before the walk: the default-value link is current on the bare address`)

#### Scenario: The default-value link of a key read in statements (limit)
- **WHEN** `/list` reads `page` and `q`, and `/wizard` reads `step`, only in statements and hold the links `?page=1` and `?step=1`, and the page is shown at the bare address by a navigation in place (arriving again from `/`, a search, back to the search), and the address is then loaded fresh in another tab
- **THEN** the same links are current in both, those of the navigation bar before the page region (`/list?page=1`, `/wizard?step=1`) included: after each step the marks equal those of a fresh load, none of the 113 steps skipped (`browser/e2e/freshload` `TestFreshLoad`: `arrive again` of `list` and `wizard`, `search e` and `back to the search` of `list`, with the layout's links `toListFirst` and `toWizardFirst`)

#### Scenario: A header link before the region
- **WHEN** a layout's header link and a link in the page region point to `/a?page=1`, the page region's key `page` (default 1) is a render key the signal table carries (no marker reads it, or a marker of the region reads it), and `/a` is loaded fresh, or shown by a body swap from `/c`, a region swap from `/b`, or a refresh in place
- **THEN** both links are marked current in each case (`browser/test/navigate.regionKeyMark.test.mjs`: `a render key no marker reads: a fresh load of /a marks the header's and the region's /a?page=1`, `a key a marker of the region reads: ...`, and `a render key no marker reads: a swap (body) from /c to /a marks them as a fresh load`, `... a swap (page) from /b to /a ...`, `... a refresh in place of /a marks them as a fresh load`, and the same three of `a key a marker of the region reads`)

### Requirement: Choosing how links match
The nearest `data-templstack-current` among a link and its ancestors SHALL
decide: `exact` or no attribute for exact matching, `prefix` for prefix
matching, `off` for no mark. `off` on the link or any ancestor SHALL win over
any value below it, and any other value SHALL count as `off`.

#### Scenario: Section link
- **WHEN** `<nav data-templstack-current="prefix">` holds a link to `/posts` and the page on screen is `/posts/7`
- **THEN** the link carries `aria-current="page"`

#### Scenario: Turned off above
- **WHEN** `<footer data-templstack-current="off">` holds a link with `data-templstack-current="prefix"` to the page on screen
- **THEN** the link carries no mark

#### Scenario: Unknown value
- **WHEN** a link to the page on screen carries `data-templstack-current="yes"`
- **THEN** the link carries no mark

### Requirement: The application's attributes are left alone
The runtime SHALL NOT set, change or remove `aria-current` or
`data-templstack-pending` on an element that carried the attribute before the
runtime set it, and SHALL remove only marks it set itself while they still
hold the value it wrote. An `aria-current` the template writes, of any value
(`false` too), SHALL be the application's on a page the server rendered and on
one the browser rendered, whenever a shard renders again on the server or a
block in the browser: the render's own attribute stays whatever the link
points at; a render that writes none gives the link back to the runtime, which
marks it when it is current and clears the application's old mark; and a mark
the runtime set SHALL NOT be taken for the application's. A reactive
`aria-current` binding SHALL make the attribute the application's from its
first run, also when it gives the value of the runtime's mark already on the
link, so a later marking pass, a change of URL state alone for one, never
clears it; once the binding drops the attribute the runtime's rule SHALL apply
to the link again at its next pass.

#### Scenario: Server-rendered aria-current
- **WHEN** the application renders `<a href="/" aria-current="step">` on `/`
- **THEN** the attribute stays `step`

#### Scenario: Application's pending attribute
- **WHEN** the application renders `data-templstack-pending` on a link and the visitor follows another link in place
- **THEN** the first link keeps its attribute after the navigation ends

#### Scenario: Value changed by the application
- **WHEN** the application sets `aria-current="false"` on a link the runtime marked, and the link stops being current
- **THEN** the attribute stays `false`

#### Scenario: A shard renders the link again
- **WHEN** a shard on the page `/a` renders one link, in turn, as: to `/a` with `aria-current="false"`; to `/a` with none; to `/a` with `false`; to `/a` with none; to `/b` with `page`; to `/b` with none; to `/a` with none; to `/b` with none
- **THEN** after each render the attribute is, in turn: `false`, `page`, `false`, `page`, `page`, none, `page`, none (`browser/test/current.test.mjs`: `the author's aria-current wins across a shard's renders on the server`)

#### Scenario: A block renders the link again in the browser
- **WHEN** a block rendered by the browser on the page `/a` writes the same eight links, with the same `aria-current` or none
- **THEN** after each render the attribute is the same eight values (`browser/test/current.test.mjs`: `the author's aria-current wins across a block's renders in the browser`)

#### Scenario: A bound aria-current across changes of URL state
- **WHEN** the page `/a` declares `page` (an int, 1 at first) and holds a link to `/a?page=1` with an `aria-current` binding, which drops the attribute at first, and the binding then gives `page` while the visitor follows the link to `/a?page=2`, `false` while the visitor follows the link to `/a?page=1`, drops the attribute while the visitor follows `/a?page=2`, and keeps it dropped while the visitor follows `/a?page=1`, under the History driver and under the Navigation API driver
- **THEN** the attribute on that link is, after the five steps (the page as loaded, then the four links), `page` (the runtime's mark, the binding dropping it), `page` (the binding's, though the link is not current), `false` (the binding's, the link current), none (dropped by the binding, the link not current) and `page` (the runtime's rule, the link current) (`browser/test/current.query.test.mjs`: `history: a bound aria-current stays the author's through changes of URL state`, `api: a bound aria-current stays the author's through changes of URL state`)

### Requirement: Marks belong to the browser
The server SHALL write none of the marks, so the HTML and the head digest of a
page SHALL be the same as without them. The runtime SHALL write them only on
the `html` element and on links. Without JavaScript nothing SHALL be marked.
Both drivers SHALL set and remove them alike.

#### Scenario: Without JavaScript
- **WHEN** a page is loaded with JavaScript disabled
- **THEN** no element carries `data-templstack-pending` or an `aria-current` the application did not write

#### Scenario: Both drivers
- **WHEN** the same slow navigation, fast navigation, fallback and back step run under the Navigation API driver and the History driver
- **THEN** the marks appear and disappear at the same points under both

### Requirement: When fetched pages are forgotten
The runtime SHALL forget every page it fetched ahead or kept when a procedure
call or a shard's render again is sent and again when it is answered (not a
deferred shard's load, as "Requests that empty the cache of fetched pages"
says), when the
document becomes visible again, and at once at each news of a session change
it takes from another tab (capability `live-shards`, "What a tab does with
another tab's news"), so that a page fetched before a sign-in or
sign-out is never shown after it.

#### Scenario: Sign-in by procedure
- **WHEN** a visitor hovers a link to `/account`, then signs in through a procedure, then clicks the link
- **THEN** `/account` is requested again after the sign-in

#### Scenario: Sign-out in another tab
- **WHEN** a tab holds a fetched page, the visitor signs out in another tab and returns to the first
- **THEN** a click on that link requests the page again

#### Scenario: News from another tab
- **WHEN** a tab that holds fetched pages takes news of a session change, visible and untouched
- **THEN** it drops them at once (`browser/test/sessionNews.test.mjs`: `each news taken drops the pages fetched ahead at once, however the asks are spaced`)

### Requirement: Requests that empty the cache of fetched pages
A procedure call and a shard's render again SHALL empty the cache of fetched
pages when sent and when answered, since they may change what the server
renders. A deferred shard's load SHALL NOT empty it.

#### Scenario: Prefetched page kept across a deferred load
- **WHEN** a link's destination was prefetched and the current page then loads a deferred shard
- **THEN** a click on the link within 30 seconds uses the prefetched page

#### Scenario: Procedure call
- **WHEN** a link's destination was prefetched and a procedure call is then sent
- **THEN** a click on the link fetches the destination again

### Requirement: Prefetch on keyboard focus
A link whose preload value is `hover` or `visible` SHALL be fetched ahead when
it has kept a focus given by the keyboard for 80 ms. A focus given by a
pointer SHALL NOT start a prefetch.

#### Scenario: Tabbing to a link
- **WHEN** a visitor tabs to a link to a listed page inside `<nav data-templstack-preload="hover">` and stays on it
- **THEN** the destination is requested once, before any click

#### Scenario: Tabbing past
- **WHEN** the visitor tabs past the link within 50 ms
- **THEN** nothing is requested

### Requirement: Prefetch of visible links
A link whose preload value is `visible` SHALL also be fetched ahead once it
has been in the viewport for 200 ms, at most once per page shown, with low
request priority where the browser supports it. Links of a shard's new
content SHALL be watched as well, and SHALL stop being watched when that
content is released.

#### Scenario: Results list
- **WHEN** a page shows three links to listed pages inside `<ul data-templstack-preload="visible">` in the viewport
- **THEN** after 200 ms the three destinations are requested, without any pointer or focus

#### Scenario: Scrolled past
- **WHEN** a `visible` link stays in the viewport for 100 ms while the visitor scrolls
- **THEN** it is not requested

### Requirement: Prefetch limits
At most 2 prefetches SHALL be under way at once; a prefetch started by a
pointer, a touch or a focus SHALL go before waiting `visible` ones. At most 8
`visible` prefetches SHALL be made per page shown. Waiting prefetches SHALL
be dropped when a navigation starts. A fetched destination SHALL be kept for
30 seconds and one use, 8 at most.

#### Scenario: Long list
- **WHEN** twenty `visible` links to listed pages are in the viewport
- **THEN** 8 are requested, never more than 2 at the same time

#### Scenario: Hover during visible prefetches
- **WHEN** two `visible` prefetches are under way and more wait, and the pointer rests on a `hover` link
- **THEN** that link is requested next, before the waiting `visible` ones

### Requirement: Prefetch on slow connections
When the visitor asked to save data, nothing SHALL be fetched ahead. When the
browser reports the connection as `slow-2g` or `2g`, `visible` SHALL act as
`hover`.

#### Scenario: 2G connection
- **WHEN** the browser reports `2g` and `visible` links are in the viewport
- **THEN** nothing is requested until the pointer, a touch or a focus selects one

### Requirement: Links never prefetched
A link SHALL be fetched ahead only when it would be followed in place when the trigger arms and still when it fires. A link to exactly the URL on screen, a link that changes only URL state, a link that downloads, one with a `target`, one with `data-templstack-reload` and one to another origin SHALL NOT be fetched ahead.

#### Scenario: Link to the page on screen
- **WHEN** the pointer rests on a `hover` link to the URL on screen
- **THEN** nothing is requested

#### Scenario: Excluded after arming
- **WHEN** a `visible` link gains `data-templstack-reload` within its 200 ms
- **THEN** it is not requested

#### Scenario: Links the browser handles
- **WHEN** `visible` links that download, open in `_blank` or lead to another origin are in the viewport
- **THEN** none is requested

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

### Requirement: Leave guard on document unloads
While at least one leave guard of the page on screen is true, a document
unload (leaving the site, a reload, closing the tab, a link that loads a
document) SHALL be met with the browser's own confirmation through
`beforeunload`. While no guard is true, the runtime SHALL have no
`beforeunload` listener on the window.

#### Scenario: Leaving the site with unsaved input
- **WHEN** a guard's condition is true and the visitor follows a link to another origin
- **THEN** the browser asks whether to leave, and the page stays when the visitor says no

#### Scenario: No guard true
- **WHEN** every guard's condition is false
- **THEN** the window has no `beforeunload` listener of the runtime

### Requirement: Leave guard on navigations in place
While at least one leave guard is true, a navigation that would show another
page in place, started by a link, a GET form, `ui.Go` or `ui.Replace`, SHALL
first ask with `window.confirm` and the message of the first true guard in
document order, before anything is fetched or the address changes. When the
visitor refuses, the page, the address and the history SHALL stay as they
were, except that the page the address shows SHALL be loaded where the browser
aborted a navigation under way for the refused one and the address had already
moved to a page that is not on screen ("A navigation the runtime cancels takes
no one's place"). Under the History driver the refusal aborts nothing, and a
back or forward still pending shows its page. The condition SHALL be read when the navigation starts, so a handler
that clears it before `ui.Go` is not asked.

#### Scenario: Refused
- **WHEN** a guard with the message `Discard your changes?` is true and the visitor clicks a link to a listed page and refuses
- **THEN** nothing is requested, the address and the history are unchanged, and the page keeps its input

#### Scenario: Accepted
- **WHEN** the visitor accepts instead
- **THEN** the destination is shown in place and no second confirmation appears

#### Scenario: Cleared before going
- **WHEN** a handler runs `dirty.Set(false)` and then `ui.Go("/posts")` while the guard reads `dirty`
- **THEN** no confirmation appears

#### Scenario: Two guards
- **WHEN** two guards are true with the messages `A` and `B`, `A` first in the document
- **THEN** one confirmation with `A` appears

### Requirement: Leave guard on back and forward
While a guard is true, a back or forward that the driver shows or loads,
`ui.Back` included, SHALL ask every true leave guard, the layouts' too, before
anything is fetched or loaded, where the browser lets the runtime cancel it:
under the Navigation API when the `navigate` event is cancelable. That holds
for one shown in place, for one to an entry the driver does not know, which
loads as a document, and, from a page that showed a flash, for one to a
fragment of the address on screen, which replaces the page. Where it cannot be
cancelled (under the History API, where the address has already changed, or
when the browser made the event not cancelable) the runtime SHALL NOT ask and
the traversal SHALL go through.

#### Scenario: Back with the Navigation API
- **WHEN** a guard is true, the browser offers a cancelable `navigate` event for a back to a page shown in place, and the visitor refuses
- **THEN** the page and the address stay

#### Scenario: Back without the Navigation API
- **WHEN** a guard is true in a browser without `window.navigation` and the visitor goes back to a page shown in place
- **THEN** no confirmation appears and the earlier page is shown

#### Scenario: An unknown entry of the page's URL state
- **WHEN** a guard is true, a cancelable back leads to an entry the driver does not know whose address differs in a URL-state key alone, and the visitor refuses
- **THEN** the guard asked, the navigation is cancelled and nothing loads (`browser/test/navigate.guard.test.mjs`: `api: a back to an unknown entry of the page's URL state loads a document: asked when cancelable`)

#### Scenario: A fragment's entry from a flashed page
- **WHEN** the page on screen showed a flash, a layout's guard is true, a cancelable forward leads to an entry of a fragment of its address, known to the driver or not, and the visitor refuses
- **THEN** the guard asked once, nothing is fetched or loaded and the flash stays (`browser/test/navigate.flashed.test.mjs`: `api: from a flashed page a cancelable forward to the entry of a fragment asks the leave guard; kept, nothing is fetched or loaded`, and the same to `an unknown entry of a fragment`)

### Requirement: What the leave guard never asks
The runtime SHALL NOT ask for a redirect of a procedure, a shard or a form
post, also when it loads a document, nor for a document load it starts
because the address already changed. After the visitor accepted a navigation,
its fallback to a document load SHALL NOT ask again. A navigation that keeps
the page on screen (a link or `ui.Go` to a fragment of it, or a back or forward
within it) SHALL NOT be asked; one to the same URL without its fragment loads a
document and SHALL be. A back or forward from a page that showed a flash
replaces the page, also one to a fragment of its address, and is asked ("Leave
guard on back and forward").

#### Scenario: Procedure redirect
- **WHEN** a guard is true and a procedure call answers with a redirect
- **THEN** the destination is shown without any confirmation

#### Scenario: Shard redirect to a document
- **WHEN** a guard is true and a shard answers with a redirect to a path that is not a page
- **THEN** the destination loads as a document without the browser asking

#### Scenario: Accepted navigation falls back
- **WHEN** the visitor accepted a navigation whose destination answers with a file
- **THEN** the document loads without the browser asking again

#### Scenario: Fragment removed
- **WHEN** a guard is true on `/form#x` and a handler goes to `/form`
- **THEN** the visitor is asked, as for any document load; going to `/form#y` asks nothing

### Requirement: Replacing links
A link or GET form followed in place that carries `data-templstack-replace`,
or has an ancestor that carries it, with any value, SHALL replace the current
history entry instead of adding one; when it falls back to a document load,
that load SHALL replace the entry too. No value SHALL turn it off again below.

#### Scenario: Tab bar
- **WHEN** a visitor on `/a` clicks a link to the listed page `/b` inside `<nav data-templstack-replace>` and then goes back
- **THEN** the page visited before `/a` is shown

### Requirement: Links that keep the scroll position
A link or GET form followed in place that carries `data-templstack-noscroll`,
or has an ancestor that carries it, with any value, SHALL show the
destination at the current scroll position instead of the top or its
fragment. Going back to the entry it left SHALL restore that entry's own
position.

#### Scenario: Pager
- **WHEN** the visitor has scrolled 600 pixels down and clicks `<a href="/posts?page=2" data-templstack-noscroll>`
- **THEN** the destination is shown 600 pixels down, as far as its height allows

### Requirement: GET forms followed in place
A GET form submission that "Forms left to the browser" does not exclude, and
whose action URL a link would be followed in place to, SHALL be followed in
place to the action URL with its query replaced by the form's fields
(`application/x-www-form-urlencoded`, a file as its name, the fragment kept).
It SHALL add an entry, or replace the current one for the current URL.

#### Scenario: Search box
- **WHEN** a visitor submits `<form action="/search"><input name="q" value="a b"></form>` and `/search` is a listed page
- **THEN** `/search?q=a+b` is shown in place and the address is `/search?q=a+b`

#### Scenario: Submitter's own action
- **WHEN** the form is submitted with `<button formaction="/find">` and `/find` is a listed page
- **THEN** `/find?q=a+b` is shown in place

### Requirement: Who cancels a GET form or a replacing link
A GET form submission or a click on a link with `data-templstack-replace`
SHALL be taken in place only after the handlers of the element, its
ancestors and the document have run, and SHALL be left alone when one of
them cancelled it. A cancel by a window-level listener registered after the
runtime SHALL NOT be required to be seen.

A listener that stops a click from propagating cancels nothing, and under both
drivers it keeps the click from the runtime's window listener. Under the
Navigation API the runtime SHALL still follow in place a link with
`data-templstack-replace`, or a link to the address of the entry a back or
forward reached while another entry's page is still shown, with the history
behaviour the link calls for: it SHALL cancel the browser's navigation from its
`navigate` event and start its own, a replace or a push, whose own `navigate`
event asks the leave guard. That holds where a listener of the document stops
the click, and also where one of the link itself does when the event has
`sourceElement`. Without `sourceElement` (Chrome before 135) a click stopped on
the link itself leaves the navigation to the browser as it makes it. Without the
Navigation API a stopped click is left to the browser, which loads the document.

#### Scenario: Handler cancels the search
- **WHEN** a document-level submit handler the page registered after the runtime calls `preventDefault()` on the search form's submission
- **THEN** nothing is requested and the address stays

#### Scenario: A replacing link whose click the document stops
- **WHEN** under the Navigation API a listener of the document stops the propagation of the click of a link with `data-templstack-replace`, with and without precommit handlers
- **THEN** the destination is shown in place, it replaces the current entry and no document is loaded (`browser/test/stoppedEventsMore.test.mjs`: `api: a replacing link whose click a listener of the document stops replaces the entry, in place`, and `api: without precommit: ...`; `internal/browsercases` `TestReplacingLinkStoppedOnTheDocument`: `replacing`)

#### Scenario: A replacing link whose click the link itself stops
- **WHEN** a listener of the link itself stops it and the `navigate` event has `sourceElement`, with and without precommit handlers
- **THEN** the destination is shown in place and replaces the current entry (`stoppedEventsMore.test.mjs`: `api: a replacing link whose click a listener of the element stops replaces the entry, in place`, and `api: without precommit: ...`)

#### Scenario: A plain link whose click the document stops
- **WHEN** under the Navigation API a listener of the document stops the click of a plain link to a listed page
- **THEN** the destination is shown in place (`stoppedEventsMore.test.mjs`: `api: a link whose click a document listener stops is followed in place`)

#### Scenario: A stopped click and a leave guard
- **WHEN** a guard is true, the click of a replacing link is stopped on the document, the visitor refuses, then clicks again and accepts
- **THEN** each click asks once; after the refusal nothing is requested and the address stays, after the acceptance the destination replaces the entry (`stoppedEventsMore.test.mjs`: `api: a replacing link whose stopped click a leave guard refuses asks once and stays`)

#### Scenario: No sourceElement, stopped on the document
- **WHEN** the `navigate` event has no `sourceElement` and a listener of the document stops the click of a replacing link
- **THEN** the destination is shown in place and replaces the entry (`stoppedEventsMore.test.mjs`: `api: without sourceElement a replacing link whose click a document listener stops replaces the entry`)

#### Scenario: No sourceElement, stopped on the link
- **WHEN** the `navigate` event has no `sourceElement` and a listener of the link itself stops the click of a link, plain or replacing
- **THEN** the navigation is left to the browser and nothing is requested in place (`stoppedEventsMore.test.mjs`: `api: without sourceElement a link whose click a listener of its own stops is left to the browser`, and the same with `a replacing link`)

#### Scenario: A stopped click without the Navigation API
- **WHEN** without the Navigation API a listener of the document stops the click of a link, plain or with `data-templstack-replace`
- **THEN** the runtime does not follow it and the browser loads the document, adding an entry, also for the replacing link (`stoppedEventsMore.test.mjs`: `history: a link whose click a document listener stops is left to the browser`; `TestReplacingLinkStoppedOnTheDocument`: `replacing`, on the History driver)

### Requirement: Pending mark on GET forms
While a GET form submission followed in place is under way, the form element
SHALL carry `data-templstack-pending` as a followed link does, never changing
a value the application wrote.

#### Scenario: Pending form
- **WHEN** the search form is submitted and the destination has not answered yet
- **THEN** the form carries `data-templstack-pending`, and loses it once `/search?q=a+b` is shown

### Requirement: Forms left to the browser
A form submission SHALL be left to the browser when its method is POST or
`dialog` (a POST form that `f.Attrs()` marked is sent as "Enhanced
submission" of the `forms` capability says), its target is another browsing context, it or an ancestor carries
`data-templstack-reload`, the submit event was cancelled or dispatched by a
script (not trusted), or its action is not
a listed page of this origin.

#### Scenario: Post form
- **WHEN** a visitor submits `<form method="post" action="/search">` without the runtime's form marker
- **THEN** the browser submits it as a document

#### Scenario: Excluded form
- **WHEN** a GET form to a listed page sits inside `<div data-templstack-reload>`
- **THEN** the browser loads the result as a document

### Requirement: Form submissions forget fetched pages
The runtime SHALL forget every page it fetched ahead when a form submission
in place is sent and again when it is answered, as for a procedure call.

#### Scenario: Sign-in by form
- **WHEN** a visitor hovers a link to `/account`, then signs in through an enhanced form, then clicks the link
- **THEN** `/account` is requested again after the sign-in

### Requirement: Kept elements across a navigation in place
When a navigation shows a destination in place, an element of the body on
screen marked with `Keep()` (the whole form) SHALL stay the same node, with
its subtree, when the destination has the matching element. The node SHALL
take the place of the destination's element, which SHALL be dropped without
ever being connected to the document.

#### Scenario: Player in the layout
- **WHEN** every page's layout renders `<audio id="radio" { Keep()... }>` and the visitor, while it plays, follows a link to another page shown in place
- **THEN** the audio element on the destination is the same node and is still playing

#### Scenario: Element at another place
- **WHEN** the page on screen has `<aside id="panel" { Keep()... }>` beside its content and the destination renders the same element below its content
- **THEN** the same node is shown below the destination's content, with the text the visitor typed in it

#### Scenario: Destination without the element
- **WHEN** the destination has no element with key `panel`
- **THEN** the panel is gone after the navigation, as without the attribute

#### Scenario: Destination drops the attribute
- **WHEN** the destination's element with key `panel` is not marked with `Keep()`
- **THEN** the destination's element is shown and the old one is gone

### Requirement: Which navigations keep elements
Keeping SHALL apply to every swap in place: links, back and forward,
`ui.Go`, `ui.Replace`, the redirect answers the framework follows in place
(against the final destination) and HTML error pages shown in place.

#### Scenario: Back and forward
- **WHEN** the visitor goes back in place to a page that carries the kept element
- **THEN** the kept element is the same node, with the state it has now rather than the state it had when that entry was left

#### Scenario: Redirect answer
- **WHEN** a procedure answers with a redirect to a page shown in place that carries the kept element
- **THEN** the kept element is the same node on that page

### Requirement: How a kept element is matched
A pair SHALL be made for a key (`data-templstack-key`, else `id`; an empty
key names nothing) only when each body has exactly one element with that key, both are outermost elements
marked with `Keep()` (not inside another such element), and
both have the same local name and namespace. Only the bodies SHALL be
searched.

#### Scenario: Other element name
- **WHEN** the page on screen has `<div id="w" { Keep()... }>` and the destination has `<section id="w" { Keep()... }>`
- **THEN** the destination's section is shown and the div is gone

#### Scenario: Empty key
- **WHEN** both bodies have `<div id="w" data-templstack-key="" { Keep()... }>`
- **THEN** nothing is kept and the destination's element is shown

#### Scenario: Nested kept elements
- **WHEN** a kept element with key `a` contains a kept element with key `b`, and the destination has a kept `a` too
- **THEN** `a` is kept with `b` inside it, and `b` is not matched on its own

### Requirement: Only marks with their render's token count
An element SHALL count as marked only when its `data-templstack-keep` was
verified: on the page on screen, against the page's token when it was bound;
on the destination, against the token the destination announces. A mark
without that token SHALL be ignored on either side, and reported in
development mode.

#### Scenario: Planted element on the page left
- **WHEN** the page on screen shows user HTML `<aside id="player" data-templstack-keep>` and not the site's player, and the destination renders the site's `<aside id="player" { Keep()... }>`
- **THEN** the destination's own player is shown and the planted element is gone with the old body

#### Scenario: Planted element on the destination
- **WHEN** the destination's element with the key of the kept panel carries a `data-templstack-keep` without the destination's token
- **THEN** the panel is not kept and the destination's element is shown

### Requirement: Keys that repeat keep nothing
Every element that carries a key SHALL count when deciding whether the key
repeats in a body, marked or not; a key that repeats in either body SHALL
keep nothing. `data-templstack-keep` on the `body` or `html` element SHALL
keep nothing.

#### Scenario: Key repeated by data
- **WHEN** the destination has the site's `<div id="chat" { Keep()... }>` and a comment in it also carries `id="chat"`
- **THEN** nothing is kept for `chat` and the destination's own element is shown

### Requirement: Kept elements move with moveBefore
The runtime SHALL move a kept element with `moveBefore` where the browser has
it, and with `insertBefore` within the same task where it does not. Either
way the node, its attributes, children, properties, listeners, the values of
its form controls and the playback of its media elements SHALL be kept.

#### Scenario: Frame with moveBefore
- **WHEN** a kept element holds an `iframe` whose input the visitor filled, in a browser with `moveBefore`, and the visitor follows a link in place to a page with the same kept element
- **THEN** the frame's document is the same, with the input's value

### Requirement: Kept elements in browsers without moveBefore
Where the browser lacks `moveBefore`, a frame inside a kept element reloads,
and focus, animations and open popovers inside it are reset, while the rest
is kept. In development mode the runtime SHALL report once per document a
kept element holding an `iframe`, `object` or `embed` that was moved without
`moveBefore`.

#### Scenario: Frame without moveBefore
- **WHEN** a kept element with a filled frame is carried to the next page in a browser without `moveBefore`, in development mode
- **THEN** the kept element and its other content are kept, the frame shows its document loaded anew, and the console says once that the frame reloaded because the browser has no `moveBefore`

### Requirement: Kept attributes across a navigation in place
When the destination's element with a key lists attribute names in
`Keep(...)`, and the body on screen has exactly one element with
that key, of the same name and namespace, marked with `Keep` and verified, each listed attribute SHALL take
that element's value, or be removed where it lacks it, before the
destination is bound. The list SHALL be the destination's.

#### Scenario: Menu stays open
- **WHEN** a script set `class="open"` on `<nav id="menu" class="closed" { Keep("class")... }>` and the visitor follows a link to a page with the same `nav`
- **THEN** the destination's menu has `class="open"`, shows the destination's links and is bound as usual

#### Scenario: Unmarked element on the page left
- **WHEN** the page on screen's element with the key `menu` is not marked with `Keep` (or carries a `data-templstack-keep` without its page's token)
- **THEN** the destination's menu keeps its own attributes

### Requirement: Names the list form keeps across a navigation
Only the names the list form keeps in a shard SHALL be copied across a
navigation: `class`, `hidden`, `open`, `aria-*` but `aria-current`, `data-*`
but every name starting with `data-ts` or `data-templstack`. Any other listed name SHALL be
ignored.

#### Scenario: A name the list form does not keep
- **WHEN** the destination's element lists `class href` and the page on screen's element has another `href`
- **THEN** the destination's element takes the class from the page on screen and keeps its own `href`

### Requirement: Nothing inside a kept element is bound after a navigation
After a navigation in place the runtime SHALL bind no marker on or inside a
moved kept element, SHALL mark no link inside it as current and SHALL not
watch a link inside it for a visible prefetch; triggers, element references
and shards inside it SHALL do nothing. A link inside it SHALL still be
followed in place, and the pending mark set on it SHALL be removed when the
navigation ends.

#### Scenario: Procedure button inside a kept element
- **WHEN** a kept element contains a button with an event handler that calls a procedure, and the visitor navigates in place to a page with the same kept element
- **THEN** a click on the button calls nothing, and in development mode the console has said that bindings inside a kept element are not bound

### Requirement: Navigations that keep nothing
Nothing SHALL be kept when the destination loads as a document: another head
digest or build, a destination that is not a page, a download, an HTTP
redirect, a network failure, or a refused redirect destination. A reload
SHALL keep nothing. A navigation superseded before its swap SHALL move
nothing.

#### Scenario: Destination with another head
- **WHEN** the visitor follows a link to a page whose head digest differs, while a kept player plays
- **THEN** the destination loads as a document and the player is gone with the old document

#### Scenario: Two quick clicks
- **WHEN** the visitor follows a link and, before it is shown, a second link to a page with the same kept element
- **THEN** the kept element is moved once, into the second destination

### Requirement: Focus and scroll with kept elements
After a navigation in place no element inside a kept element SHALL keep
focus, under both drivers: focus SHALL be reset as for any navigation (by the
browser under the Navigation API; under the History driver the runtime blurs
a focused element inside a kept element). The
page's scroll rules SHALL not change. The kept element's own `scrollTop` and
`scrollLeft` SHALL be the values it had before the navigation.

#### Scenario: Focused field in a kept panel
- **WHEN** a field inside a kept element has focus and a `ui.Go` shows another page with the same kept element in place
- **THEN** the field keeps its value but not focus, with and without the Navigation API

#### Scenario: Scrolled list
- **WHEN** a kept element that is a scroll container was scrolled to 300 pixels and the visitor follows a link in place to a page with the same kept element
- **THEN** its `scrollTop` is 300 after the navigation, in browsers with and without `moveBefore`

### Requirement: A failed move does not break the page
Matching, list copies and placeholders SHALL be done in the parsed
destination before the page on screen changes. A kept element whose move
fails SHALL be left out, and the destination's own element SHALL be shown at
its place; when that fails too, the place SHALL stay empty. No placeholder
SHALL stay, the other kept elements SHALL still be carried, and the
destination SHALL be bound. The old body SHALL be removed whatever fails
after the new body was inserted.

#### Scenario: Move throws
- **WHEN** moving a kept element throws during the swap
- **THEN** the destination is shown with its own element at that place, the document has one body, and the destination is bound

#### Scenario: Move and fallback throw
- **WHEN** moving one kept element throws and showing the destination's own element there throws too
- **THEN** that place is empty, the other kept elements are carried, and the destination is bound

### Requirement: Refused keeping is reported in development
In development mode the runtime SHALL report with `console.error`, once per
navigation for each reason and naming the key where there is one: a kept
element without a key or with an empty one, a key that repeats in either
body, a pair of different element names or namespaces, the attribute on
`body` or `html`, and a name the destination's list holds that the list form
does not keep. In production these SHALL be silent.

#### Scenario: Kept element without a key
- **WHEN** a page in development mode has `<div { Keep()... }>` without `id` or `data-templstack-key` and the visitor navigates in place
- **THEN** the console says that a kept element without a key is not kept, and the destination's content is shown

### Requirement: View transitions are opted in
A navigation in place SHALL run inside a view transition only when the page
being left asks for it with `data-templstack-transition`, any value but
`off`: on the link or form that started it or an ancestor, the `html` element
included, or, for a navigation without one (back, forward, `ui.Go`,
`ui.Replace`, `ui.Back`, a redirect), on the `html` element. `off` on the
element or any ancestor SHALL win. The attributes are read when the page is
swapped: a link or form no longer in the document by then SHALL count with
the attributes left on it and above it, and the `html` element SHALL decide
the rest, as for a navigation without one. For a link or form in a shadow
tree the attributes above its host SHALL count as its ancestors' do.

A link or a GET form that changes a render key of the page on screen
(requirement "Render keys" of `url-state`) is such a navigation, so the
attribute on `html` animates it. The render after a write of a render key, a
`Set` of its signal or a field bound to it (requirement "A write of a render
key renders the page again" of `url-state`), and the swap of
`ui.RefreshPage()` SHALL run without a view transition. A redirect answer is
no such render: that of a refresh, and that of a write's render when it leads
to another path, goes to its destination as a navigation, animated as any
other.

#### Scenario: Whole page
- **WHEN** the page has `<html data-templstack-transition>` and the visitor follows a link to a listed page in a browser with view transitions
- **THEN** the swap runs inside a view transition

#### Scenario: Without the attribute
- **WHEN** no element carries the attribute
- **THEN** no view transition is started

#### Scenario: Turned off on a link
- **WHEN** the `html` element carries the attribute and the link carries `data-templstack-transition="off"`
- **THEN** that navigation starts no view transition

#### Scenario: A link its handler took out of the document
- **WHEN** the `html` element carries the attribute and the link followed stands in no document when the page is swapped
- **THEN** the swap runs inside a view transition

#### Scenario: A removed link that says off, or an html that does
- **WHEN** the link followed stands in no document and carries `data-templstack-transition="off"`, or the `html` element does
- **THEN** that navigation starts no view transition

#### Scenario: A removed link that asks for one
- **WHEN** the link followed stands in no document and carries the attribute, and the `html` element carries none
- **THEN** the swap runs inside a view transition

#### Scenario: Off around a shadow host
- **WHEN** the `html` element carries the attribute, the link followed stands in a shadow tree, and an element around its host carries `data-templstack-transition="off"`
- **THEN** that navigation starts no view transition

#### Scenario: A link in a shadow tree under a marked html
- **WHEN** the `html` element carries the attribute and the link followed stands in a shadow tree with no `off` on it, its host or their ancestors
- **THEN** the swap runs inside a view transition

### Requirement: Transition types
A view transition of a navigation SHALL carry the type `back` for a back
traversal (`ui.Back` included) and `forward` for any other navigation, under
both drivers, where the browser supports types.

A view transition of a navigation that finally shows the path of the page on
screen SHALL carry the type `same` beside `forward` or `back`, under both
drivers: by a link, a GET form, `ui.Go`, back, forward or a redirect, where
the path finally shown counts. Paths SHALL be compared by their segments
percent-decoded, a final slash left out; the query and the fragment do not
count. A `%2F` inside a segment is no separator, letters keep their case, and
a segment whose escapes do not decode compares as written. A navigation to another path SHALL carry `forward` or `back` alone,
and a shard's transition SHALL never carry `same`. `same` SHALL NOT change
whether a transition runs: "View transitions are opted in" decides, and a
browser without types runs the transition untyped.

#### Scenario: Back
- **WHEN** a visitor goes back to a page shown in place on a page that opted in
- **THEN** `:active-view-transition-type(back)` matches during the transition, with and without the Navigation API

#### Scenario: A link to the path on screen
- **WHEN** a page at `/a` that opted in follows a link to `/a?page=2`, then one to `/b`, then one to `/b?page=2#x`, under both drivers
- **THEN** the types are `forward` and `same`, then `forward` alone, then `forward` and `same`

#### Scenario: A GET form
- **WHEN** a visitor on `/a` submits a GET form with a field to `/a`, then one to `/c`, under both drivers
- **THEN** the types are `forward` and `same`, then `forward` alone

#### Scenario: Back and forward
- **WHEN** a visitor on `/a` follows a link to `/a?page=2`, goes back and forward, follows a link to `/b`, and goes back and forward, under both drivers
- **THEN** the back within `/a` is typed `back` and `same` and the forward within it `forward` and `same`, while the back and forward between `/a` and `/b` are typed `back` and `forward` alone

#### Scenario: The path finally shown
- **WHEN** a visitor on `/a` runs `ui.Go("/a?page=2")`, follows a link to `/save`, whose answer redirects to `/a?saved=1`, then a link to `/b`, whose answer redirects to `/c`, under both drivers
- **THEN** the first two transitions are typed `forward` and `same`, and the third `forward` alone

#### Scenario: A final slash and another escaping
- **WHEN** a visitor on `/a` follows links to `/a/?page=2`, `/a?page=3`, `/x@` and `/x%40?page=2`, under both drivers
- **THEN** only the transition to `/x@` lacks `same`

#### Scenario: A style for the path shown
- **WHEN** a page that opted in, in Chrome, follows a link to another query of its path and goes back, with and without the Navigation API, and, with it, under a content security policy without a nonce, with and without Trusted Types
- **THEN** a same-origin stylesheet's rule under `:active-view-transition-type(same)` applies during both transitions, and during neither a navigation to another path nor the back from it

#### Scenario: A shard
- **WHEN** a shard that opted in renders again
- **THEN** its transition's one type is `shard`

#### Scenario: A browser without types
- **WHEN** a transition that would carry `forward` and `same` starts in a browser that takes the update function alone
- **THEN** the transition runs untyped

#### Scenario: A held navigation superseded
- **WHEN** a visitor on `/a` follows a link to `/b` and, while its transition's update waits, runs `ui.Go("/a?x=1")`, under both drivers
- **THEN** the second transition is typed `forward` and `same`, compared with `/a`, still on screen

#### Scenario: A traversal of two entries
- **WHEN** a visitor on `/a` follows links to `/b` then `/a?page=2`, goes back two entries and forward two, under both drivers
- **THEN** the two are typed `back` and `same` and `forward` and `same`; after links to `/a?page=2` then `/b` instead, `back` and `forward` alone

#### Scenario: Paths that only look alike
- **WHEN** a visitor follows links from `/x/y` to `/x%2Fy`, from `/x%2Fy` to `/x/y`, from `/m%zz` to `/m%FF`, from `/` to `/a` and from `/a` to `/A`, under both drivers
- **THEN** each transition is typed `forward` alone

#### Scenario: One path under another query
- **WHEN** a visitor follows links from `/x%2Fy` to `/x%2Fy?page=2`, from `/m%zz` to `/m%zz?page=2`, from `/m%FF` to `/m%FF?page=2` and from `/` to `/?q=x`, under both drivers
- **THEN** each transition is typed `forward` and `same`

#### Scenario: A fragment of the document loaded
- **WHEN** a document loaded at `/a#top` first navigates, by a link to `/a?page=2` or to `/b`, under both drivers
- **THEN** the transition to `/a?page=2` is typed `forward` and `same`, the one to `/b` `forward` alone

### Requirement: When no view transition starts
The swap SHALL run without a view transition when the browser lacks the API,
the visitor prefers reduced motion, the document is hidden, the browser
already animated the traversal, the navigation keeps the page on screen, or
it loads a document. It SHALL also run without one when the navigation ends
on the path of the page on screen (it would carry the type `same`) and the
element followed or an ancestor, the `html` element included, carries
`data-templstack-transition="paths"` (any case, outer spaces ignored): the
page is swapped at once, and `document.startViewTransition` is not called.
`paths` SHALL turn the transition on for any other navigation as any value
but `off` does, and around a shard it is a value as any other.

#### Scenario: Browser without the API
- **WHEN** a page that opted in runs in a browser without `document.startViewTransition`
- **THEN** the navigation shows the destination as without the attribute

#### Scenario: Reduced motion
- **WHEN** the visitor prefers reduced motion
- **THEN** no view transition is started

#### Scenario: Paths on html, a pager
- **WHEN** the page has `<html data-templstack-transition="paths">` and the visitor follows a link to another address of the path on screen, or goes back to one
- **THEN** the page is swapped without `document.startViewTransition`

#### Scenario: Paths on html, another path
- **WHEN** the page has `<html data-templstack-transition="paths">` and the visitor follows a link to a page of another path
- **THEN** the swap runs inside a view transition of the type `forward`

#### Scenario: Paths around a shard
- **WHEN** an element around a shard carries `data-templstack-transition="paths"` and the shard's content changes
- **THEN** the update runs inside a view transition of the type `shard`

### Requirement: The new state is complete when captured
Inside the transition's update the runtime SHALL show the destination, bind
it and scroll as without a transition, so the captured new state holds the
final page and position. An update whose navigation was superseded SHALL
change nothing.

#### Scenario: Fragment destination
- **WHEN** a page that opted in follows a link to `/doc#part` in place
- **THEN** the new state is captured scrolled to `part`

#### Scenario: Two quick clicks
- **WHEN** a visitor clicks two links quickly on a page that opted in
- **THEN** the page ends on the second destination and the first transition's animation is skipped

### Requirement: A transition the browser does not start in time is abandoned
When the browser has not called a view transition's update 500 ms after the
transition started, the runtime SHALL call `skipTransition()`; when the
update still has not run 100 ms later, the runtime SHALL run it itself, once.
This applies to navigations and shard updates alike.

#### Scenario: No frame rendered
- **WHEN** a page that opted in navigates in place in headless Chrome under a virtual time budget, which renders no frame
- **THEN** the destination is shown without a transition, its address and page agree, and the pending marks end

#### Scenario: A late update call
- **WHEN** the browser calls an abandoned transition's update after the runtime ran it
- **THEN** nothing changes a second time

### Requirement: A navigation with a view transition ends when the page is shown
A navigation SHALL count as done when the transition's update ran, not when
its animation ends: `templstack:navigate` fires, the focus is reset and the
next navigation may start as without a transition.

#### Scenario: Event during the animation
- **WHEN** a page that opted in navigates in place with a one-second animation
- **THEN** `templstack:navigate` fires before the animation ends

### Requirement: Leave guard and URL state
A navigation that changes only the page's URL state (add-url-state) SHALL
NOT be asked by the leave guard: the document stays.

#### Scenario: Pager under a guard
- **WHEN** a leave guard is true and the visitor follows a link that changes only a declared URL-state key
- **THEN** no confirmation appears

### Requirement: Leave event before a page is left in place
Before a navigation in place replaces the page, the runtime SHALL dispatch
`templstack:leave` on the document, a `CustomEvent` that does not bubble and
cannot be cancelled, with `detail.url` the destination's URL. It SHALL fire
after the leave guards let the navigation go and before the swap, once per
leave, for links, GET forms, `ui.Go`, `ui.Replace`, redirects of procedures,
shards and forms, and back and forward, under both drivers.

#### Scenario: Link to another page
- **WHEN** a visitor clicks a link to another page of the application shown in place
- **THEN** `templstack:leave` fires with the link's URL while the old page's elements are still in the document, and `templstack:navigate` fires after the swap

#### Scenario: Back
- **WHEN** a visitor goes back to an entry of another page shown in place
- **THEN** `templstack:leave` fires once before that page is shown

#### Scenario: Guard kept the page
- **WHEN** a leave guard asks and the visitor chooses to stay
- **THEN** `templstack:leave` does not fire

### Requirement: Navigations without a leave event
The runtime SHALL NOT dispatch `templstack:leave` for a prefetch, for a move
that keeps the page on screen (a fragment link, a change of URL state alone,
back or forward between entries of the page on screen, a refresh of the
page), nor when the document itself goes away: a link or destination left to
the browser, a reload, closing the window. Those are covered by the browser's
`pagehide`.

#### Scenario: URL state only
- **WHEN** a link changes only a URL-state key of the page on screen
- **THEN** `templstack:leave` does not fire

#### Scenario: Reload link
- **WHEN** a visitor follows a link with `data-templstack-reload`
- **THEN** `templstack:leave` does not fire

#### Scenario: Page refreshed
- **WHEN** `ui.RefreshPage()` runs
- **THEN** `templstack:leave` does not fire

### Requirement: Leave handlers hold the swap
Unless the page left opted in to leave work first, the destination's fetch
SHALL start at once, in parallel with the page's leave handlers. The swap
SHALL wait until every leave handler has finished, or until 2 seconds have
passed since the leave began, and SHALL then go on whatever their outcome. A
navigation that is stopped or replaced SHALL stop waiting at once. The
pending marks SHALL cover the wait. Without a leave handler nothing waits.

#### Scenario: Fast handler
- **WHEN** a page's leave handler calls a procedure that answers after 300 ms and the destination answers after 50 ms
- **THEN** the destination is shown once the call has answered, not before

#### Scenario: Slow handler
- **WHEN** a page's leave handler calls a procedure that answers after 10 seconds
- **THEN** the destination is shown about 2 seconds after the click, and the call still reaches the server

#### Scenario: Stop during the wait
- **WHEN** the visitor stops a navigation whose destination has been fetched while a leave handler still runs
- **THEN** the navigation ends at once, not when the handler finishes or the limit passes

#### Scenario: Pending mark
- **WHEN** the wait lasts one second
- **THEN** the `html` element carries `data-templstack-pending` from 200 ms until the destination is shown

### Requirement: Leave on back and forward
Back and forward shown in place SHALL dispatch the leave event and run the
leave handlers with the same wait, under both drivers: the address already
shows the destination while the old page stays on screen until the swap.

#### Scenario: Back with a leave handler
- **WHEN** a visitor goes back from a page whose leave handler calls a procedure
- **THEN** the server gets the call before the earlier page is shown

### Requirement: One leave per page left
A second navigation started while a leave is waiting SHALL replace the
destination and SHALL NOT dispatch the event or run the handlers again. A
navigation that ends with the page still on screen (stopped, a refused
redirect destination, a document load that keeps the document) SHALL end
the leave: the next navigation is a new leave.

#### Scenario: Second click during the wait
- **WHEN** a visitor clicks a second link while a leave handler of the page is still running
- **THEN** the second destination is shown, and the event fired and the handler ran once

### Requirement: Leave when the destination loads as a document
When the destination of a navigation in place turns out not to be shown in
place (a network failure, another build or head, not HTML), the leave event
SHALL have fired once already, before the fetch; the document load SHALL
wait for the leave handlers as the swap does, with the same limit.

#### Scenario: Destination of another build
- **WHEN** a page with a leave handler is left by a link whose destination answers with another build
- **THEN** `templstack:leave` fires once, the handler runs, and the destination loads as a document after the handler finished

### Requirement: Refreshing the page in place
`ui.RefreshPage()` in an event handler, a trigger or the function of an
Effect, and an answer that carries `X-Templstack-Refresh-Page: 1`, SHALL make
the runtime fetch the current URL again, with the request and checks of a
navigation in place, and swap the page as a navigation swaps it: the head
region, the attributes of the html element, the body, the kept elements, the
bindings started anew.

#### Scenario: Language switched in place
- **WHEN** a handler stores another language and calls `ui.RefreshPage()`
- **THEN** the page's texts, `<html lang>` and its title come from one fetch of the current URL

### Requirement: A refresh keeps the entry and the position
A refresh SHALL add no history entry, change neither the address nor the
scroll position, not ask the leave guard, and start no view transition. A
scroll position of the document's scrolling element that moved during the
swap SHALL be put back before `templstack:navigate` fires, at once, also
under `scroll-behavior: smooth`.

#### Scenario: No guard, no scroll
- **WHEN** a leave guard is true and the page is scrolled when `ui.RefreshPage()` runs
- **THEN** the visitor is not asked, `history.length` is unchanged and the page keeps its scroll position

#### Scenario: Focus in the page left
- **WHEN** the page is scrolled to 150, a field of the old page is focused, and the browser lays out the page while the swap removes the old body
- **THEN** `scrollY` is 150 when `templstack:navigate` fires and after

#### Scenario: Smooth scroll behavior
- **WHEN** the page's CSS sets `scroll-behavior: smooth` and the swap moved the scroll
- **THEN** the scroll is put back with `behavior: "instant"`, or with two numbers where the engine refuses that option, and `templstack:navigate` fires

### Requirement: A refresh never takes a fetched page
A refresh SHALL never take its page from the cache of fetched pages, and
SHALL empty that cache.

#### Scenario: Prefetched page bypassed
- **WHEN** the current URL was fetched ahead and `ui.RefreshPage()` runs
- **THEN** a new request is sent, and a later link to a prefetched page fetches it again

### Requirement: Where the refresh call is allowed
The translator SHALL refuse `ui.RefreshPage()` where it refuses `ui.Go`;
on the server it SHALL panic.

#### Scenario: Refused outside a handler
- **WHEN** a reactive text calls `ui.RefreshPage()`
- **THEN** the generator fails with "navigating outside a handler"

### Requirement: What a refresh keeps
A refresh SHALL carry only the value of a two-way binding (`Bind`,
`BindField`, `BindAt`, `BindGroup`, a bound `details`) on an element with a
non-empty `id`, when the value differs from the one the old page's server
render gave that binding; a radio group is carried through its checked
radio's `id`. Writes that `Lazy` or `Debounce` fields hold back SHALL be made
before the fetch and again before the values are read.

What was entered, opened or focused is the visitor's. A page takes it from the
page it replaces only when its visitor tag
(`data-templstack-visitor` on the runtime's script element; two pages without
one have the same) is the one the page replaced is of by now, the one that page
sends: adopted from an answer (capability `browser-runtime`, "A page adopts a
new tag only along its own") or else the one it was rendered with; or when the
page replaced is still no one's (what was typed while signed out goes into the
page of the one who signed in). A page a shared
cache may keep (tag `?`) counts as a visitor of its own. A page whose tag cannot
be read, its own script elements disagreeing, takes nothing. A page that does
not take it SHALL get none of what this requirement and the ones on focus,
dialogs and popovers carry: a refresh into it SHALL keep the scroll position
alone, no value is read from the page replaced, and a move written on that page
and not yet started is dropped. What the address and the browser's storage hold
it shows as any load of that address would. The same rule holds for the refresh a
gone session asks for, and for the render after a write of a render key
(capability `url-state`, "What a render after a write keeps"). A page that holds
another visitor's content (capability `browser-runtime`, "A page with another
visitor's content sends no act") gives nothing to any page, one of its own tag
too.

#### Scenario: Typed text kept
- **WHEN** the visitor typed "hello" into a field with an id bound to a signal whose server value was "" and the page is refreshed
- **THEN** the new field of that id shows "hello", and a text the visitor did not change shows the server's new value

#### Scenario: Lazy field
- **WHEN** a field bound with `Lazy` holds text typed while the page was fetched
- **THEN** the text is written before the values are read, and kept

#### Scenario: Handler state
- **WHEN** a handler set a signal that no control binds and the page is refreshed
- **THEN** the new page shows the server's value

#### Scenario: The same visitor
- **WHEN** a page with a bound textarea, checkbox, select and `Lazy` field, an open modal dialog with a focused field and a scrolled window is refreshed, typed into the `Lazy` field while the page is fetched, and the answer is of the same visitor tag, of no tag on both sides, or of a visitor where the page replaced named none
- **THEN** the values, the open modal dialog, the focus and the scroll position are kept (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: the same visitor: kept`, `refresh: an application without sessions, no tag on either page: kept`, `refresh: typed while signed out, then signed in: kept`)

#### Scenario: Another visitor's page
- **WHEN** that page is refreshed and the answer is of another visitor's tag, or names no visitor after one that did
- **THEN** the server's values show, no dialog is open, the field of the dialog has no focus and the scroll position is kept (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: another visitor's page shows the server's values`, `refresh: signed out meanwhile: the server's values`)

#### Scenario: Pages a shared cache may keep
- **WHEN** the refresh goes from a `?` page to a `?` page, from a page that names no visitor to a `?` page, from a `?` page to a visitor's, or from a visitor's page to a `?` page
- **THEN** the first two keep what was entered and the last two the scroll position alone (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: pages a shared cache may keep: kept`, `refresh: from a page that names no one to one a shared cache may keep: kept`, `refresh: from a page a shared cache may keep to a visitor's: the server's values`, `refresh: from a visitor's page to one a shared cache may keep: the server's values`)

#### Scenario: A tag that cannot be read
- **WHEN** the refresh's answer has a tag that cannot be read, the page replaced having the same or naming no visitor
- **THEN** the server's values show and the scroll position is kept (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: a tag that cannot be read, on both pages: the server's values`, `refresh: from a page that names no one to one whose tag cannot be read: the server's values`)

#### Scenario: A session gone
- **WHEN** a gone session's refresh is answered with a page of the same visitor, or of another
- **THEN** the first keeps what was entered and the second the scroll position alone (`browser/test/navigate.refreshVisitor.test.mjs`: `a session gone: its refresh, answered with a page of alice, follows the same rule`, `a session gone: its refresh, answered with a page of bob, follows the same rule`)

#### Scenario: The visitor the page is of by now
- **WHEN** a page of no one that became alice's by an answer is refreshed into bob's, hers or no one's, alice's page with a renewed session into hers, or alice's page where bob's session started in place into bob's
- **THEN** only a page of the tag it sends by then takes what was entered (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: a page of no one that became alice's, to bob's: the server's values`, `refresh: a page of no one that became alice's, to hers: kept`, `refresh: a page of no one that became alice's, to one of no one: the server's values`, `refresh: a page of alice's whose session was renewed, to hers: kept`, `refresh: a page of alice's where bob's session started in place, to bob's: the server's values`; `browser/e2e/visitor` `TestVisitorTypedAfterASignInThatStays`)

#### Scenario: A locked page
- **WHEN** a page that got another visitor's content is refreshed, into a page of its own tag or of another
- **THEN** it takes nothing (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: a locked page of alice's, to hers: the server's values`, `refresh: a locked page of alice's, to bob's: the server's values`)

### Requirement: Where a kept value lands
A carried value SHALL be written, through that binding's own write path, into
the new page's only two-way binding on an element with the same `id`, if it is
of the same kind and value type, the new server render gave it the same value
as the old one, and the control is neither disabled nor read-only (for a
select: has an option of the value); otherwise the server's value SHALL stay.
An `id` on more than one two-way binding of either page SHALL carry nothing.

#### Scenario: List that lost a row
- **WHEN** rows A, B and C have boxes with ids from their keys, the visitor ticks B, the server removes A and the page is refreshed
- **THEN** B's box is ticked and C's is not

#### Scenario: Server changed the value
- **WHEN** the visitor edited a field and the new server render gives it another value than the old one did
- **THEN** the field shows the server's new value

#### Scenario: Repeated id
- **WHEN** three rows render a box with the same written id `done`, the visitor ticks one and the page is refreshed
- **THEN** no box is ticked, every other control with an id of its own is carried, and development mode reports the id once

#### Scenario: Locked control
- **WHEN** the new page renders the control of a carried value disabled or read-only
- **THEN** the control keeps the server's value

#### Scenario: Select without the option
- **WHEN** the visitor chose an option the new page's select no longer has
- **THEN** the select keeps the server's value

#### Scenario: Equal base after a save
- **WHEN** a procedure saved a field the visitor typed into, the server renders it empty as before, and the page is refreshed
- **THEN** the typed text stays: the handler sets the field's signal to clear it

#### Scenario: Another kind of control
- **WHEN** the new page's element with the id is bound to a value of another type or by another kind of binding
- **THEN** nothing is written into it

### Requirement: A shard's echo stays the visitor's
A shard's new render that gives a signal the value its request sent SHALL NOT
make that value the server's: a refresh still carries it.

#### Scenario: Echoed value
- **WHEN** the visitor typed "abc" in a shard's bound field, the shard's request sent it and the answer rendered "abc", and the page is refreshed with "" for the field as before
- **THEN** the field shows "abc"

### Requirement: What a refresh does not keep
A control without an `id` or without a binding, an optimistic value, state
set by handlers other than an open dialog or popover, and a deferred or lazy
shard not loaded when the refresh ends SHALL NOT be carried. Into a page that
does not take what was entered (requirement "What a refresh keeps"), nothing
but the scroll position SHALL be carried.

#### Scenario: Control without an id
- **WHEN** the visitor typed into a bound control without an id and the page is refreshed
- **THEN** the control shows the server's value

#### Scenario: Nothing for another visitor
- **WHEN** text was entered, a modal dialog is open and a field in it has the focus, and the refresh is answered with another visitor's page
- **THEN** the new page shows the server's values, with no dialog open and no focus in it (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: another visitor's page shows the server's values`)

### Requirement: Focus after a refresh
Focus and selection SHALL return to the element with the same `id`, after
open dialogs are opened again, also when that element has the focus
already; an element without an `id` is not found again. In a page that does not
take what was entered (requirement "What a refresh keeps"), neither focus nor
selection SHALL be put anywhere by the refresh.

#### Scenario: Focused field
- **WHEN** the visitor's cursor is in a field with an id and the page is refreshed
- **THEN** the new field of that id is focused with the same selection

#### Scenario: Focused field without an id
- **WHEN** the focused control has no id and the page is refreshed
- **THEN** the focus does not move to its new counterpart

#### Scenario: Field in a reopened dialog
- **WHEN** the visitor selected text in a field with an id inside an open modal dialog with an id and the page is refreshed
- **THEN** the dialog is open and modal again, and the field has the focus, the text and the selection

#### Scenario: Another visitor's page
- **WHEN** a field with an id inside an open dialog has the focus and the refresh is answered with another visitor's page
- **THEN** the new field of that id does not get the focus (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: another visitor's page shows the server's values`)

### Requirement: When a refresh cannot stay in place
A refresh whose answer cannot be shown in place (another head digest, a
`noscript` outside the head, another build, not a page) or whose fetch fails
SHALL reload the document after the leave guard's question; a visitor who
stays SHALL end the refresh with the page as it is. A failure once the new
body is in SHALL reload without the question. Before the runtime
navigates in place, a refresh SHALL be that reload. A framework redirect
answer SHALL be followed as a replace, nothing carried.

#### Scenario: Head changed
- **WHEN** the refreshed page has another head digest and a leave guard is true
- **THEN** the visitor is asked; staying keeps the page and ends the refresh, leaving reloads the document

#### Scenario: Failure after the swap
- **WHEN** binding the new page throws once its body is in and a leave guard is true
- **THEN** the document reloads without the question

#### Scenario: Redirect answer
- **WHEN** the refresh is answered with a redirect answer to `/login`
- **THEN** `/login` replaces the current entry

### Requirement: Refreshes in a row are slowed
After five refreshes in a row, each starting within one second of the end of
the one before, further refreshes SHALL run at most once a second, the ones
asked for meanwhile making one, and the runtime SHALL report it once in the
console: "more than five page refreshes in a row; slowed to one per second". A pause longer than a second SHALL start the count again.

#### Scenario: A page that refreshes itself
- **WHEN** a mounted handler calls a procedure that answers with `cx.RefreshPage` on every page
- **THEN** after five refreshes the page refreshes once a second and the console says so once

### Requirement: Refreshes and navigations under way
A refresh started while a navigation in place is under way SHALL do
nothing; a navigation that starts while a refresh is under way SHALL abort
it; of two refreshes the later one SHALL win.

#### Scenario: Two refreshes
- **WHEN** `ui.RefreshPage()` runs twice before the first answer arrives
- **THEN** the first request is aborted and the page is swapped once

### Requirement: Open dialogs and popovers after a refresh
At the swap a refresh SHALL note each open `<dialog>`, modal or not, and each
shown popover whose non-empty `id` no other element has. After the new page
is bound, it SHALL open the new page's only element with that `id` and the
same tag the same way (`showModal`, `show`, `showPopover`), in document
order; a refused call SHALL leave it closed. It SHALL NOT open one the new
render carries `hidden` (its state was reset: open, it would sit in the top
layer with nothing on screen), nor one the new page's own code opened. In a page
that does not take what was entered (requirement "What a refresh keeps"), the
refresh SHALL open none.

#### Scenario: Modal dialog kept
- **WHEN** a modal dialog with a unique id is open and the page is refreshed
- **THEN** the new page's dialog with that id matches `:modal`

#### Scenario: Popover and non-modal dialog kept
- **WHEN** a popover and a dialog opened with `show()` are shown, each with a unique id, and the page is refreshed
- **THEN** the new popover matches `:popover-open` and the new dialog is open, not modal

#### Scenario: Not found again
- **WHEN** an open dialog has no id, or its id repeats, or the new page lacks the id, gives it to another tag, or drops the popover attribute
- **THEN** nothing is opened for it and the refresh goes on

#### Scenario: Rendered hidden
- **WHEN** a popover and a modal dialog are open and the new page renders both with `hidden`, a third popover without it, and opens a fourth itself
- **THEN** the hidden popover and dialog stay closed, the third opens again and the fourth stays open as the page opened it (`browser` `carryView.test.mjs`, "a dialog or popover whose new render is hidden is not opened again"; in Chrome `browser/e2e` `refreshhidden_e2e_test.go`)

#### Scenario: Another visitor's page
- **WHEN** a modal dialog with a unique id is open and the refresh is answered with another visitor's page
- **THEN** the new page's dialog with that id is not opened (`browser/test/navigate.refreshVisitor.test.mjs`: `refresh: another visitor's page shows the server's values`)

### Requirement: Dialogs not rendered or kept
A dialog or popover the new page does not render (under a hidden element,
or in a closed `<details>`) SHALL stay closed. A kept modal dialog that is
open but no longer modal after the swap SHALL be made modal again.

#### Scenario: Not rendered
- **WHEN** a modal dialog was open and the new page renders the dialog of its id under a `hidden` element or in a closed `<details>`
- **THEN** the dialog stays closed and the page is not inert

#### Scenario: Kept modal dialog moved without moveBefore
- **WHEN** a modal dialog inside a `Keep()` element is open, and the browser moves the kept element by removing and inserting it
- **THEN** after the refresh the same dialog matches `:modal`

### Requirement: A dialog the new page opened
An element the new page's own code opened, in an `on.Mount` handler or an
effect, SHALL be left as that code left it.

#### Scenario: Opened by a mount handler
- **WHEN** the new page's mount handler opens the dialog that was modal on the old page
- **THEN** the dialog is opened once, as the handler opened it

### Requirement: The state at the swap decides
A dialog or popover closed when the refresh's page is swapped in SHALL end
closed. A handler's code that follows the call whose answer asks for the
refresh runs before that swap.

#### Scenario: Save and close
- **WHEN** a handler runs `save.Call(x); dialog.Close()` and `save` calls `cx.RefreshPage()`
- **THEN** the dialog is closed before the swap and closed after it

#### Scenario: Form in a dialog that stays
- **WHEN** a form inside an open modal dialog is submitted in place and its function calls `cx.Stay()` and `cx.RefreshPage()`
- **THEN** the dialog is open and modal again after the refresh

#### Scenario: Closed by the answer's event
- **WHEN** that function also calls `cx.Emit("note:saved")` and the page closes the dialog in a handler of `note:saved`
- **THEN** the handler runs before the swap and the dialog is closed after it

### Requirement: Only a refresh opens dialogs again
A navigation in place SHALL NOT open the dialogs or popovers of the page it
leaves. An unbound `<details>` SHALL NOT be carried.

#### Scenario: Navigation with an open dialog
- **WHEN** a dialog is open and a link to another page is followed in place
- **THEN** no dialog of the destination is opened by the runtime

### Requirement: Leave event before the fetch
For a navigation in place, `templstack:leave` SHALL fire before the
destination's fetch is requested. A page that does not opt in to leave work
first SHALL have its destination requested, or its copy fetched ahead
taken, in the same task as without any leave handler, and its leave
handlers SHALL start a microtask after the navigation started, once the
code that navigated has returned.

#### Scenario: No opt-in
- **WHEN** a page with a leave handler without `on.BeforeFetch` and no held event is left by a link
- **THEN** the event fires and the destination's fetch is requested in the click's task, and the handler starts after both

#### Scenario: Prefetched copy without opt-in
- **WHEN** a link fetched ahead is clicked on a page whose leave handler without `on.BeforeFetch` calls a procedure
- **THEN** the click shows the copy fetched ahead, and the page is not requested again

#### Scenario: Navigating handler
- **WHEN** a click handler runs `ui.Go("/x")` then `n.Set(9)` on a page whose leave handler without `on.BeforeFetch` saves `n`
- **THEN** the leave handler saves 9

### Requirement: Leave work before the fetch
When the page left in place has a bound `on.Leave` handler with
`on.BeforeFetch`, or a listener held `templstack:leave`, the runtime SHALL
fetch the destination only after those handlers and every held promise have
settled, fulfilled or rejected, or 2 seconds have passed since the leave
began. Leave handlers without the option SHALL still start with the event,
and the swap SHALL still wait for them.

#### Scenario: Draft saved before the destination renders
- **WHEN** a page whose `on.Leave` handler with `on.BeforeFetch` saves a draft through a procedure is left by a link to a page that renders the draft
- **THEN** the destination is requested after the procedure call answered, and shows the draft

#### Scenario: Failing save
- **WHEN** the call of an `on.BeforeFetch` leave handler fails
- **THEN** the destination is fetched once the call failed

#### Scenario: Slow save
- **WHEN** the call of an `on.BeforeFetch` leave handler answers after 10 seconds
- **THEN** the destination is requested 2 seconds after the leave began

#### Scenario: Back and forward
- **WHEN** a visitor goes back or forward in place from a page with an `on.BeforeFetch` leave handler
- **THEN** the entry's page is requested after the handler's call answered

### Requirement: Holding the leave event
The detail of `templstack:leave` SHALL carry `hold(promise)`, callable by any
listener during the dispatch, any number of times. A value that is not
thenable SHALL be ignored. A call after the dispatch SHALL do nothing and
SHALL be reported once per document in development mode.

#### Scenario: Script saves before the fetch
- **WHEN** a listener of `templstack:leave` calls `event.detail.hold(fetch("/draft", { method: "POST", keepalive: true }))`
- **THEN** the destination is requested after that request answered

#### Scenario: Late hold
- **WHEN** a listener keeps the detail and calls `hold` after the dispatch
- **THEN** nothing waits, and development mode reports it once

### Requirement: No earlier copy after leave work first
A navigation that waited for leave work first SHALL forget every page
fetched ahead before the wait ended, the destination's and any other, so
that neither it, its redirect destinations, nor a later navigation shows a
copy that may predate the save: each is requested again.

#### Scenario: Hovered link
- **WHEN** the visitor rests the pointer on a link long enough for a prefetch, then clicks it on a page with an `on.BeforeFetch` leave handler
- **THEN** the destination is requested again after the handler's call answered, and the prefetched copy is not shown

#### Scenario: Another link fetched ahead
- **WHEN** links to B and C were fetched ahead on A, the visitor leaves A for B with leave work first, then follows C from B within 30 seconds
- **THEN** C is requested again

### Requirement: Leave work first when the navigation does not go
The leave guard SHALL be asked before any leave work: a visitor who stays
causes no leave event, no leave handler and no fetch. A navigation stopped or
replaced while it waits for leave work first SHALL fetch nothing for itself;
the leave work already started SHALL NOT be undone, and a replacing
navigation SHALL wait for the same leave work without starting it again.

#### Scenario: Navigation from the leave
- **WHEN** a `templstack:leave` listener or a leave handler on a page without `on.BeforeFetch` starts a navigation
- **THEN** that navigation waits for the leave handlers to start and requests its destination afresh

#### Scenario: Visitor stays
- **WHEN** a leave guard asks and the visitor stays on a page with an `on.BeforeFetch` leave handler
- **THEN** the handler does not run and nothing is fetched

#### Scenario: Second click during the wait
- **WHEN** the visitor clicks a second link while an `on.BeforeFetch` handler's call is under way
- **THEN** the first destination is never requested, and the second is requested once the call answered

#### Scenario: Pending mark during the wait
- **WHEN** a link is clicked on a page whose `on.BeforeFetch` handler's call takes one second
- **THEN** the link carries `data-templstack-pending` from the click, and the `html` element from 200 ms

### Requirement: Leave work first is for navigations in place
Leave work first SHALL apply to navigations in place only: links, GET forms,
`ui.Go`, `ui.Replace`, redirects followed in place, and back and forward
shown in place. A document load (a link outside the page list, a reload,
closing the window) SHALL keep the browser's `pagehide` and wait for
nothing, and `ui.RefreshPage()` SHALL run no leave work.

#### Scenario: Reload
- **WHEN** the visitor reloads a page with an `on.BeforeFetch` leave handler
- **THEN** the handler does not run and the browser loads the page at once

#### Scenario: Refresh of the page
- **WHEN** `ui.RefreshPage()` runs on a page with an `on.BeforeFetch` leave handler
- **THEN** the handler does not run and the page is fetched at once

### Requirement: Inline handlers of the html element
A destination whose `html` element has other inline event handler
attributes (names starting with `on`, in no namespace, or their values) than
the current one SHALL load as a document, decided before anything of the
current page changes: writing a handler is a Trusted Types sink.

#### Scenario: Other handler on the html element
- **WHEN** the destination has `<html onkeydown="k(2)">`, and the current page `<html onkeydown="k(1)">`, `<html>`, or the reverse
- **THEN** the destination loads as a document and the current page is not changed first

#### Scenario: Same handler on the html element
- **WHEN** both pages have `<html onkeydown="k()">`
- **THEN** the destination is shown in place

### Requirement: A navigation within a frame keeps the layouts
A navigation in place whose destination passes the head check, holds
exactly one well-formed page region and announces the frame digest of the
page on screen SHALL replace only the page region, keep the kept elements
inside it as a body swap does, and bind only the new region, after the old
region's bindings are released. The head region and the html attributes
SHALL be swapped as before. Anything else SHALL swap the body as before.

#### Scenario: Layout state survives
- **WHEN** the visitor raises a counter of the layout, opens a `<details>` of it, types in its search box and follows a link to a page of the same layout
- **THEN** the counter, the open state and the text stay, and the page region shows the destination

#### Scenario: Another frame
- **WHEN** the destination's layout renders differently (another layout chain, another nav item)
- **THEN** the body is replaced and the layout starts from the server's values

### Requirement: What a region swap keeps
On a region swap the layouts' nodes, owners, signals, handlers, refs,
timers, intervals, streams, live shards, open dialogs and popovers, media,
scroll positions beside the region and focus SHALL stay, and `on.Mount` of
their elements SHALL NOT run again.

#### Scenario: Layout mount
- **WHEN** a layout element has `on.Mount` and the visitor navigates within the frame
- **THEN** the mount handler ran once, at the first load

#### Scenario: Layout stream across other live names
- **WHEN** a layout reads a restarting stream and the two pages' regions listen to different server events
- **THEN** the stream keeps its run, no live connection or attach is made, and the state stays `open`

### Requirement: Every page replacement takes the frame rule
The region rule SHALL hold for links, `ui.Go`, `ui.Replace`, redirects of
procedures and forms, GET forms, back and forward, prefetched and cached
pages and a refresh of the page, inside a view transition when the page
opted in, after the code modules loaded and the head and build checks
passed.

#### Scenario: Refresh of the page
- **WHEN** a procedure answers with a refresh of the page and the layout renders the same
- **THEN** only the region is replaced

#### Scenario: Back
- **WHEN** the visitor goes back to a page of the same frame
- **THEN** only the region is replaced

### Requirement: Leave guards of the layouts
While a page region is on screen, an in-place navigation SHALL first ask
the guards inside the region. A layout's guard SHALL be asked once the
answer shows a body swap or the navigation falls back to a document load,
not for a redirect; a back or forward, and a `ui.Go` or `ui.Replace` that
loads a document, SHALL ask every guard up front. A visitor who refuses SHALL
keep the page, except as "A navigation the runtime cancels takes no one's
place" and "A navigation that ends during a pending back or forward" say of a
navigation under way that was aborted for the refused one. A refused question
SHALL leave no layout's question pending for a later navigation, and a
redirect, or a back or forward that is not asked, that replaces a navigation
under way SHALL ask no layout's guard.

#### Scenario: Layout guard on a page swap
- **WHEN** a guard of a layout is true and the visitor follows a link to a page of the same frame
- **THEN** no confirmation appears and the layout stays

#### Scenario: Layout guard on a body swap
- **WHEN** a guard of a layout is true and the destination has another frame
- **THEN** the confirmation appears once the answer arrived, and a refusal keeps the page

#### Scenario: Layout guard before a document load
- **WHEN** a guard of a layout is true and the destination answers with an HTTP redirect, another head, another build or a network failure
- **THEN** the confirmation appears; accepted, the layout's leave work runs before the document loads

#### Scenario: Back or forward with a layout guard
- **WHEN** a guard of a layout is true and the visitor goes back under the Navigation API
- **THEN** the confirmation appears before anything is fetched

#### Scenario: A redirect after a refused question
- **WHEN** a layout's guard is true, the visitor refuses the page's question at a link, and a redirect then leads to a page of another frame
- **THEN** only the page's question was asked and the redirect's page is shown (`browser/test/navigate.regionBounds.test.mjs`: `a redirect after a refused question asks no layout's guard`)

#### Scenario: A redirect or a back that replaces a link still loading
- **WHEN** a layout's guard is true, a link is still loading, and a redirect, or a back under the History driver, takes its place
- **THEN** no question is asked, the redirect's or the back's page is shown and no document loads (`navigate.regionBounds.test.mjs`: `a redirect that replaces a link still loading asks no layout's guard`, `a back that replaces a link still loading asks no layout's guard`)

### Requirement: Current marks of kept layouts
After a region swap, the links of the kept layouts SHALL be marked or
unmarked `aria-current="page"` for the new address, by the rule of the
current marks, without binding the layouts again.

#### Scenario: Nav link marked
- **WHEN** the visitor goes from `/a` to `/b` in place within one frame
- **THEN** the layout's link to `/b` carries `aria-current="page"` and the one to `/a` no longer does

### Requirement: Leave work of the layouts
A leave handler declared inside the page region SHALL run on every
navigation in place that replaces the region. A leave handler declared in a
layout SHALL run only when the layout is replaced: on a body swap, after the
answer shows it, holding the swap as leave handlers do; never on a region
swap. The `templstack:leave` event SHALL fire as before.

#### Scenario: Region swap
- **WHEN** a page's and a layout's `on.Leave` are bound and the visitor follows a link within the frame
- **THEN** the page's handler runs and the layout's does not

#### Scenario: Body swap
- **WHEN** the destination has another frame
- **THEN** both run before the body is replaced

### Requirement: A handler's run belongs to its part of the page
A handler's run started in the page region SHALL end with the region when a
navigation replaces it; one started in a layout SHALL go on across region
swaps and end when the layout is replaced.

#### Scenario: Run across a region swap
- **WHEN** a click handler of the layout and one of the region await a call and the visitor navigates within the frame
- **THEN** the layout's handler goes on after its call answers, the region's does not

### Requirement: A layout's shards catch up
On a region swap, a layout's shard instance whose content was replaced
since its frame was rendered, or whose request is under way, SHALL take the
destination's rendered content without a request, the request under way
cancelled, or ask again at once for its placeholder. A live instance SHALL
ask again only for another generation or a failed last request, unless on a
page that names no visitor its content was replaced since: then it SHALL
ask again. An untouched instance SHALL be left alone.

#### Scenario: Deferred menu after a sign-out
- **WHEN** a layout's deferred menu loaded signed in and a form in the page signs out and redirects within the frame
- **THEN** the menu asks again and shows the signed-out content

#### Scenario: Shard untouched
- **WHEN** a layout's shard was not replaced since its frame and the visitor navigates within the frame
- **THEN** nothing is requested and its nodes stay

#### Scenario: Request in flight, destination rendered
- **WHEN** a layout shard's request is under way and the destination holds the instance rendered
- **THEN** the destination's content is shown, the older answer never lands, and nothing more is requested

#### Scenario: Request in flight, destination's placeholder
- **WHEN** a deferred layout shard is still loading and the visitor navigates within the frame
- **THEN** the older request is aborted and exactly one new one is sent

#### Scenario: Request fails after a page swap
- **WHEN** the request a layout shard sends after a page swap fails
- **THEN** the destination's placeholder replaces the old content

#### Scenario: Live shard refreshed by a frame
- **WHEN** a layout live shard took a refresh frame's generation and content, and the destination names that generation
- **THEN** nothing is requested

#### Scenario: Live shard that missed a frame
- **WHEN** the destination names another generation than the one a layout live shard holds
- **THEN** it asks once, in place, and holds the destination's generation

#### Scenario: Live shard with other arguments
- **WHEN** the destination holds a layout live shard's instance with other arguments
- **THEN** the body is replaced

#### Scenario: Live shard refreshed on a page that names no visitor
- **WHEN** on a page that names no visitor a layout live shard was refreshed after a sign-in, and a sign-out redirects in place to a page of the frame on screen
- **THEN** it asks again and shows the signed-out content

#### Scenario: Live names and a kept live shard
- **WHEN** a region swap changes the live connection's names and a kept layout live shard's destination names another generation
- **THEN** one names update lists the destination's generation and the shard asks once

### Requirement: No page swap for another visitor
A destination SHALL replace the page region alone, and keep the kept elements,
only where it was rendered for the person the page on screen is of by now: its
visitor tag is the one that page sends, adopted from an answer or else the one
it was rendered with, or, while the page still takes tags, one it held before,
as after a renewal of the same person's session (capability `browser-runtime`,
"A page adopts a new tag only along its own"). Any other destination SHALL
replace the body. So SHALL, its layouts and kept elements too, every page shown
in place, a refresh's too and whatever its tag and frame, while the page on
screen holds another visitor's content (capability `browser-runtime`, "A page
with another visitor's content sends no act"), or was rendered for no one and
has taken a tag since, as it may show what no one sees. A view navigation from
a page in either of these two states SHALL name no frame, so that the whole
page is the answer.

#### Scenario: Signed in as someone else
- **WHEN** the destination announces another visitor tag and the same frame digest
- **THEN** the body is replaced

#### Scenario: A page with another visitor's content
- **WHEN** a layout's part of the page got another visitor's content, and the visitor follows a link to a page of the same frame and tag, or refreshes the page
- **THEN** the body is replaced in place, the mark is gone and the page acts again (`browser/test/visitor.mixed.test.mjs`: `a navigation replaces a page with another visitor's content whole, its layouts too, and the page acts again`, `a refresh replaces a page with another visitor's content whole, its layouts too, and the page acts again`; `browser/test/visitor.mixedView.test.mjs`: `a view navigation from a page with another visitor's content names no frame and replaces the page whole`; `browser/e2e/visitor` `TestVisitorLockedPageReplacedWhole`)

#### Scenario: A renewed session
- **WHEN** a page whose session was renewed goes to a page of the new tag, or to one rendered for the old tag that was on its way
- **THEN** the layouts and kept elements stay (`browser/test/visitor.now.test.mjs`: `after a renewal the next page keeps the layouts, and the kept elements where it has others`, `a page on its way when the session was renewed is the same person's: the layouts stay, and the page sends the new tag`; `browser/test/visitor.mixedView.test.mjs`: `a view navigation from a page whose session was renewed names the new tag and keeps its layouts`)

#### Scenario: A page that takes no tag any more
- **WHEN** a renewed page whose act then started another session goes to a page
- **THEN** its layouts stay for the tag it sends alone (`browser/test/visitor.now.test.mjs`: `a page that takes no tag any more keeps its layouts for the tag it sends alone`)

#### Scenario: A page of no one that became a visitor's
- **WHEN** someone signed in on a page of no one that stayed, and the next page is theirs or no one's
- **THEN** it replaces the body, and later pages of theirs keep the layouts (`browser/test/visitor.now.test.mjs`: `a page of no one that became ann's: her next page brings its own layouts`, `a page of no one that became ann's, then a page of no one with the same layouts: nothing of hers stays, nor goes into bob's`, `a page of no one that became ann's, then a page of no one with other layouts: nothing of hers stays, nor goes into bob's`; `browser/test/visitor.mixedView.test.mjs`: `a view navigation from a page of no one that became ann's names her, and no frame`)

### Requirement: A layout's URL state follows the address
After a region swap, a layout's URL-state signals SHALL take the values of
the new address, their initial values where it holds none.

#### Scenario: Parameter gone
- **WHEN** the layout's `tab` is `y` and the visitor follows a link to `/b` within the frame
- **THEN** `tab` is its initial value and the address stays `/b`

### Requirement: A region in a table is none
A region whose comments stand directly in a `table`, `thead`, `tbody`,
`tfoot`, `tr`, `colgroup` or `select` SHALL count as no region.

#### Scenario: Layout places children in a table
- **WHEN** the parser moved a page's paragraphs out of a region placed in a table
- **THEN** the navigation replaces the body

### Requirement: Style across a page swap
A page swap SHALL leave a layout's `Style` element its marker, of the first
page's token, and its binding; the new region's `Style` elements SHALL bind
with the navigation answer's token; a layout's shard brought in line with
the new page SHALL take the style of a kept `Style` element through the
style object, its marker being of that page's token.

#### Scenario: Strict policy, layout and region
- **WHEN** under `style-src 'self'` a page swap keeps a layout paragraph with a `Style` binding and shows a region paragraph with one
- **THEN** both are shown with their declarations and each follows its own signal

### Requirement: A layout's live shards stay out of the frame
For a page that names its visitor, the frame digest SHALL take a live shard
outside the page region by its start comment without its `live=GEN` word
and its end comment; its content and the state only its content captures
SHALL NOT count.

#### Scenario: Invalidated between two renders
- **WHEN** two renders of a page differ only in a layout live shard's generation, content and inner state
- **THEN** their frame digests are equal

#### Scenario: Other arguments
- **WHEN** a layout live shard's arguments differ, or a layout state passed to it starts from another value
- **THEN** the frame digests differ

#### Scenario: A shard of no live
- **WHEN** a layout shard that is not live renders other content
- **THEN** the frame digests differ

### Requirement: The region's scroll containers
The elements around the page region, up to the `body`, whose computed
`overflow-y` or `overflow-x` is `auto`, `scroll` or `overlay` SHALL scroll
on a region swap as the window does: to the top forward, back to their
position on back and forward, kept with `data-templstack-noscroll` and on a
refresh.

#### Scenario: Forward
- **WHEN** the layout's `<main>` with `overflow-y: auto` around the region is scrolled to 300 and a link swaps the region
- **THEN** it is at 0, and a list beside the region keeps its position

#### Scenario: Back
- **WHEN** the visitor goes back to the entry left with `<main>` at 300
- **THEN** it is at 300

#### Scenario: Kept position
- **WHEN** the link carries `data-templstack-noscroll`
- **THEN** `<main>` stays where it was

#### Scenario: Fragment
- **WHEN** the link names a fragment in the destination
- **THEN** its target is scrolled into view inside `<main>`

#### Scenario: URL state alone
- **WHEN** a link or a traversal changes only URL state, under either driver
- **THEN** no scroll container moves

### Requirement: Live state stays out of the frame
In the frame of a page that names its visitor, a signal made with
`LiveState` SHALL count by identity and type, and each span the browser
renders from it SHALL count by its marker alone. A `LiveState` the server
`Set` during the render SHALL count whole, its value too. A span or block
body rendered from then on that captures any signal the server `Set`, or that
captures a form whose outcome the page shows, directly or through a derived
value, SHALL count in full (requirement "Where a layout's URL state still
counts").

#### Scenario: Only the live value differs
- **WHEN** two renders differ only in a layout live state's value, shown as text, attribute, class toggle, style value, binding, block body or rewritten derived value
- **THEN** their frame digests are equal

#### Scenario: Another capture differs
- **WHEN** another value the same expression or block captures differs
- **THEN** the frame digests differ

#### Scenario: Read where the browser does not follow it
- **WHEN** the live value is rendered as plain text, a shard's argument or a derived value not rewritten
- **THEN** the frame digests differ

#### Scenario: Placed twice
- **WHEN** a layout places one component twice over the same live state, so each marker is written twice, and two renders differ only in its value
- **THEN** their frame digests are equal

#### Scenario: Counts differ
- **WHEN** the frame holds a marker over live state more times than places rendered it, such as one attribute value spread on two elements
- **THEN** no copy is left out and the frame digests differ

#### Scenario: Kept value
- **WHEN** a page swap keeps a layout whose live state the destination starts from another value
- **THEN** the signal keeps the browser's value and its bindings do not run

#### Scenario: The new region reads a kept layout signal
- **WHEN** a marker of the new page region (text, attribute, block) captures a layout signal, not URL state, whose browser value differs from the one the destination declares
- **THEN** it shows the browser's value at once

#### Scenario: Live state inside a shard
- **WHEN** a layout's shard that is not live declares live state, and two renders differ only in its value
- **THEN** their frame digests differ

#### Scenario: A block's rows
- **WHEN** a layout's block over live state renders rows with markers over it
- **THEN** the render notes one cut, whatever the number of rows

#### Scenario: Set on the server
- **WHEN** a marker captures live state the server `Set`, or a layout sets a `State` it has shown and then renders a span over it and live state
- **THEN** the span is not left out, and two renders that differ in the value set have different frame digests

#### Scenario: A block over a set signal
- **WHEN** a layout sets a `State` it has shown and then renders a block whose captures are it and live state, from another value in each of two renders
- **THEN** their frame digests differ

#### Scenario: A block over a form's outcome
- **WHEN** a layout's block captures live state and a form and shows the submitted value, and two answers with the form's outcome give back different values
- **THEN** their frame digests differ

#### Scenario: A live state's entry after a Set
- **WHEN** the server sets live state before or after its first capture, on a page that names its visitor
- **THEN** its frame entry holds its value

### Requirement: Values leave the frame for a named visitor
The frame digest SHALL leave out live shards' content, live state's values
and live resources' values only for a page that names its visitor. The value
of URL state, the address's and not one visitor's, SHALL be left out for a
page of no named visitor too, in a marker's span and in its entry; URL state
alone SHALL leave no block's body out, for any visitor (requirement "URL
state the browser follows stays out of the frame"). What
may be one visitor's beside it, in the same marker or block too, SHALL still
count for such a page.

#### Scenario: No visitor named
- **WHEN** two pages that name no visitor differ in a layout live shard's content or live state's value
- **THEN** their frame digests differ

#### Scenario: Deferred live shard of no named visitor
- **WHEN** a page swap to a page of no named visitor keeps a loaded deferred live shard
- **THEN** it asks again

#### Scenario: URL state beside what is one visitor's
- **WHEN** a layout shows URL state beside, or in one marker or block with, live state, a live resource or a live shard's content, and two renders differ in the address alone, and then in the live value alone
- **THEN** the address never makes the frame digests differ, and the live value makes them differ only on a page that names no visitor

### Requirement: Development names the differing part
In development mode the page SHALL announce its frame's parts, and a body
swap for another frame of the same visitor SHALL name the first part that
differs on the console.

#### Scenario: Differing frame
- **WHEN** a navigation in development mode replaces the body for a frame that differs at a text marker
- **THEN** the console names that marker

#### Scenario: Production
- **WHEN** a page renders in production
- **THEN** it announces no frame parts

### Requirement: Navigations the browser renders
When `pages.js` names views, a navigation in place to a page of a named
view whose module is loaded SHALL send the view navigation and render a
frame document's region with the view; anything else SHALL go through the
server, in the same navigation.

#### Scenario: Rendered in the browser
- **WHEN** the module is loaded and the server answers the frame document
- **THEN** one request is sent and the view's region is shown

#### Scenario: Failures mark the route
- **WHEN** the request is refused by no page of this build, the module does not load, the view throws or reads a set it did not list
- **THEN** that navigation is made by `GET`, and the route's next ones go to the server at once

#### Scenario: Transient misses do not
- **WHEN** a read was refreshed while the request was under way, or the request met a network error
- **THEN** that navigation alone is made by `GET`, which a service worker may answer, and the route stays the browser's

#### Scenario: A page fetched ahead
- **WHEN** a hover prefetched the destination
- **THEN** the click takes it, with no further request

#### Scenario: Nothing in server navigation
- **WHEN** `pages.js` names no view
- **THEN** no view module nor `navigateView.js` is loaded

#### Scenario: The development check
- **WHEN** the first view navigation to a route is shown in development
- **THEN** its region is compared with the server's render of the URL, and the first difference reported

### Requirement: Prefetch on press
When the primary button (button 0) of a mouse or a pen goes down, without a modifier key (meta, control, shift, alt), on a link followed in place, its destination SHALL be fetched ahead at once, without a mark on the link, as any prefetch (header `X-Templstack-Prefetch: 1`, one use, 30 seconds). The click that follows on release SHALL use that page and send no second request. A press that does not become a click SHALL leave one page fetched ahead, which a later click within 30 seconds uses; a press on a link whose page is fetched or under way SHALL start no other request.

#### Scenario: A press, then the click
- **WHEN** the visitor presses the mouse on a link to `/b`, a listed page, and the click follows
- **THEN** one request for `/b` carries `X-Templstack-Prefetch: 1`, and the click shows `/b` in place with no second request

#### Scenario: A pen
- **WHEN** a pen presses the link
- **THEN** `/b` is requested

#### Scenario: No click
- **WHEN** a press is followed by another press on the link, and later by a click
- **THEN** one request is sent in all, and the click uses its page

#### Scenario: Already fetched on hover
- **WHEN** a link marked `hover` was fetched ahead by the pointer, and the press and the click follow
- **THEN** no second request is sent

### Requirement: What a press never fetches
A press SHALL NOT fetch ahead: with a modifier key, with a button other than the primary, from a touch (a touch fetches only for a link marked `hover` or `visible`, on its touch start), for a link that is not followed in place (another origin, a `download`, a `target`, `data-templstack-reload`, a route outside the page list), for a link to the URL on screen, for a link with `data-templstack-preload="off"` on it or an ancestor, and when the visitor asked to save data.

#### Scenario: Presses that fetch nothing
- **WHEN** the link to `/b` is pressed with control, meta, shift or alt held, with button 1 or 2, or by touch, and links to a page of another route tree, to another origin, with `download`, with `target="_blank"` and to the page on screen are pressed
- **THEN** nothing is requested

#### Scenario: Off and reload
- **WHEN** a press is on a link with `data-templstack-preload="off"`, on one with `data-templstack-reload`, and on one under a `body` with `data-templstack-preload="off"`
- **THEN** nothing is requested

#### Scenario: Save data
- **WHEN** the browser reports `saveData` and a link is pressed
- **THEN** nothing is requested

#### Scenario: A touch
- **WHEN** a touch starts on an unmarked link, and then on a link marked `hover`
- **THEN** the first requests nothing and the second is requested

### Requirement: A page fetched on press is a prefetch
A page fetched on press SHALL be a prefetch in every respect: whatever empties the fetched pages (see "When fetched pages are forgotten") between the press and the click SHALL empty it, so the click fetches the page again, without `X-Templstack-Prefetch`; a `204` without `X-Templstack-Redirect` as its answer SHALL be dropped, and the click SHALL fetch the page, with nothing loaded as a document and nothing reported.

#### Scenario: A mutation between press and click
- **WHEN** a press fetches `/b`, the fetched pages are then forgotten (`forgetPages`, as a procedure call does), and the visitor clicks
- **THEN** two requests are sent, the first with `X-Templstack-Prefetch: 1` and the second without, and `/b` is shown in place

#### Scenario: The server declines
- **WHEN** the answer to the press's prefetch is `204` without `X-Templstack-Redirect`, and the visitor clicks
- **THEN** the click fetches the page, `/b` is requested twice, the second without the header, and no document load happens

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

### Requirement: The triggers of each preload value
The triggers that fetch a link SHALL be: for `hover`, a resting pointer, a press, a touch start and a keyboard focus; for `visible`, those and the viewport (on a connection the browser reports as `slow-2g` or `2g`, those without the viewport); for `off`, none; for any other value, empty or no value, the press only; and none whatever the value when the visitor asked to save data.

#### Scenario: The table
- **WHEN** each row of the shared table `browser/testdata/preload.json` is resolved
- **THEN** the triggers are the row's: for example `[press]` for `eager`, `""` and no value, `[pointer, press, touch, focus]` for `hover`, and none for a visitor who asked to save data

#### Scenario: The press by default
- **WHEN** the link is followed in place and its preload is unset or `eager`
- **THEN** the link is fetched ahead on press

### Requirement: View navigations in a slash tree
When `pages.js` says the tree's addresses end in a slash (`export const
slash = true;`, after `views`), a navigation in place to a page of a named
view SHALL be made as in any tree: one page data request, a `POST` to the
page's address with its final slash, rendered by the browser; back and
forward the same; the fallbacks unchanged. The address bar and the history
SHALL keep the slash address.

#### Scenario: A link with the final slash
- **WHEN** the view module is loaded and the visitor clicks a link to `/x/`
- **THEN** one `POST /x/` is sent, the browser renders the page, and the address is `/x/`

#### Scenario: A link without the final slash
- **WHEN** the visitor clicks a link to `/y`
- **THEN** one `POST /y/` is sent, the browser renders the page, and the address bar and the history hold `/y/`, never `/y`

#### Scenario: Back and forward
- **WHEN** the visitor goes from `/x/` to `/y`, back and forward
- **THEN** each of the four navigations is one `POST` to the slash address, rendered by the browser, and the pages shown are `/x/`, `/y/`, `/x/`, `/y/`

#### Scenario: The module not loaded yet
- **WHEN** the visitor clicks a link to `/y` before the view's module is loaded
- **THEN** one `GET /y/` is sent, which the server renders, and the next navigation to a loaded route is the browser's

#### Scenario: A network error
- **WHEN** the page data request of a navigation to `/y` fails with a network error
- **THEN** that navigation alone is made by `GET /y`, its redirect to `/y/` is followed in place, no document is loaded, and the route stays the browser's

#### Scenario: A read the answer does not carry
- **WHEN** the answer to a page data request to `/y` lacks a read the view listed
- **THEN** the navigation is made by `GET`, followed to `/y/` in place, and the route's next navigations go to the server

#### Scenario: In a browser
- **WHEN** the visitor follows links between a slash tree's pages, with and without the final slash, and goes back
- **THEN** each navigation is the browser's one page data request to the slash address, and the pages look as the server's navigation shows them

### Requirement: The address of a view navigation
The browser SHALL tell the address the server answers for a page's path
before it sends a view navigation: in a slash tree the path with its final
slash, the root's aside; in any other tree the path without it. A path in the
other form SHALL NOT be requested: the navigation SHALL be sent to the
tree's form at once, in one request, and end there. A page of a slash tree
whose last segment is a name with a dot, that is not a parameter, has no form
the browser can tell, and its navigation SHALL be the server's. The
server's own answer to a request for the other form, the redirect, SHALL be
unchanged.

#### Scenario: Outside a slash tree
- **WHEN** a link to `/x/` is clicked in a tree whose addresses end without a slash
- **THEN** one `POST /x` is sent, rendered by the browser, and the address is `/x`

#### Scenario: A file's address
- **WHEN** the address is asked for `/feed.xml` and `/feed.xml/` of the page `/feed.xml` of a slash tree
- **THEN** the browser tells none, and for `/posts/7` of `/posts/{}` it tells `/posts/7/`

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

### Requirement: Kept elements inside a view's Component islands
A server navigation finds an element kept with `Keep()` inside a `Component`
shard's content in the page it receives, because the server writes the content
into its page. A navigation the browser renders writes each `Component` island
empty and loads its content after the swap: before anything on screen changes,
the kept elements of the page left that the view's own markup does not carry
SHALL be held, out of the document and with their scroll offsets, until every
`Component` island the view wrote has had its first load: loaded, failed, too
large, or disposed. An island's first answer SHALL run the keep step over its
content, as the swap of a navigation does: a held element for which the content
has exactly one element of its key, both outermost and kept with the answer's
token, SHALL be the same node, in the content's element's place, with its
scroll offsets written back. A held element no island took SHALL be dropped
once the last island settled, as a server navigation drops the kept elements its
destination does not hold. `Defer` and `Lazy` islands SHALL hold nothing: an
element kept in their content is not kept by any navigation. After the first
load of the islands, a refresh of any island is no navigation and SHALL keep
nothing of the page left.

#### Scenario: A Component island's first answer
- **WHEN** a server page holds `#notes`, kept, with a typed value, a state of its own and a scroll offset, inside a shard, and a link leads to a page whose view places that shard with `Component`, which answers with `#notes` kept
- **THEN** the island is empty until its answer, and after it `#notes` is the page left's node, with its expando property, the typed value and the scroll offset (`browser` `navigate.viewKeep.test.mjs`, "a kept element in a Component island's first answer")

#### Scenario: Two Component islands
- **WHEN** the view places two `Component` islands and the second one, loaded later, answers with the kept element
- **THEN** the element waits for the second island and is the page left's node there (`browser` `navigate.viewKeep.test.mjs`, "of two Component islands")

#### Scenario: A failed island releases what it held
- **WHEN** one of two islands answers 500 and the other answers with `#notes`
- **THEN** `#notes` is the page left's node, `#other`, which no island took, is dropped once both settled, and a refresh that brings an `#other` shows the answer's own (`browser` `navigate.viewKeep.test.mjs`, "an island whose load fails releases what it held")

#### Scenario: A later refresh keeps nothing
- **WHEN** after the first answer a refresh of the island answers with `#notes` and `#other`
- **THEN** `#notes` stays the node it was, and `#other` is the answer's own element (`browser` `navigate.viewKeep.test.mjs`, "a later refresh is no navigation")

#### Scenario: Defer and Lazy islands
- **WHEN** the view places a `Component`, a `Defer` and a `Lazy` island, and the last two answer with kept `#other` and `#third`
- **THEN** both are the answers' own elements and `#notes`, in the `Component` island, is the page left's node (`browser` `navigate.viewKeep.test.mjs`, "Defer and Lazy islands hold nothing")

### Requirement: A kept element stays with its visitor
The elements marked to be kept (`Keep()`) that a navigation in place pairs with
the destination's SHALL be paired only where the destination
was rendered for the person the page left is of by now, as "No page swap for
another visitor" says.
When the destination is a page of another visitor (a sign-out or a
sign-in shown in place), the destination's own element SHALL be shown and the
node rendered for the visitor before SHALL NOT be carried into it, as the
layouts' state and the snapshots are dropped there.

#### Scenario: Another visitor
- **WHEN** a page with a kept `<aside id="panel">` is navigated in place to two pages of the same visitor and then to a page of another visitor, each with its own panel
- **THEN** the panel is the same node after the first two, and the destination's own panel after the third (`browser` `navigate.keepVisitor.test.mjs`: `a kept element stays with its visitor: a page of another visitor shows its own`)

#### Scenario: A renewal is the same person's
- **WHEN** a page whose session was renewed goes to a page with other layouts and the same kept element
- **THEN** the element is the same node, and a page of someone else shows its own (`browser/test/visitor.now.test.mjs`: `after a renewal the next page keeps the layouts, and the kept elements where it has others`)

### Requirement: A change of URL state alone ends a navigation under way
A navigation that changes only URL state (a link, a form with `GET`, `ui.Go`, a
traversal), started while a navigation in place to another page still waits for
its answer, SHALL abort that navigation's request and end its marks, in the
History driver as the Navigation API driver does, so the page it would answer
with SHALL NOT replace the one the visitor chose to stay on and no pending mark
SHALL remain. Such a change SHALL cancel no prefetch: the links in view SHALL
stay armed and be fetched ahead.

#### Scenario: A page asked for, then a URL-state link
- **WHEN** a link to another page is clicked, its answer is delayed, a link that changes only the `page` parameter is clicked, and the first answer arrives
- **THEN** the first request is aborted, its page is not shown, the address is `/a?page=2`, the signal reads `2`, the page stays and no pending mark is left, in both drivers (`browser` `navigate.urlstate.test.mjs`: `history: ...` and `api: a change of URL state alone ends a navigation under way: its page, answered later, is not shown`)

#### Scenario: Links in view stay armed
- **WHEN** a link in a list marked to preload when visible is in view, a link that changes only URL state is clicked before the delay ends, and the delay ends
- **THEN** the link in view is fetched ahead (`navigate.urlstate.test.mjs`: `history: a change of URL state alone leaves the links in view armed: they are fetched ahead`)

### Requirement: A link with credentials in its address is the browser's
A link whose address holds a user or a password (`https://user@site/page`,
`https://user:secret@site/a?page=2`) SHALL be left to the browser: the runtime
SHALL NOT take its click over, also when only URL state would change, since
`history.pushState` refuses such an address, and it SHALL be loaded as a
document at once.

#### Scenario: A link with credentials
- **WHEN** a link to `https://user:secret@site.test/a?page=2` and one to `https://user@site.test/b` are clicked
- **THEN** the click is not cancelled, no request is made, and the address and the history are as they were (`browser` `navigate.urlstate.test.mjs`: `history: a link with credentials in its address is left to the browser, also one that would change only URL state`)

### Requirement: A link whose address is no URL is never fetched
A link whose address is no URL (`http://[`) SHALL be no link to fetch: the
prefetch SHALL skip it, and it SHALL stop neither the other links of a batch nor
the end of a navigation (the pending marks are cleared and a fallback document
load starts as for any destination).

#### Scenario: A malformed link beside others
- **WHEN** a list marked to preload when visible holds `<a href="http://[">` and two ordinary links, all in view, the events that arm a link fire for the bad one, and a link to a page that is no page of the runtime is clicked
- **THEN** the two ordinary links are fetched, nothing is fetched for the bad one, the destination loads as a document and the document has no pending mark (`browser` `prefetch.test.mjs`: `a link whose address is no URL is never fetched and breaks nothing: the others are, and a navigation still ends`)

### Requirement: A redirect the rule refuses is the server's navigation
A view navigation in a slash tree to the other form of a page's address SHALL
build the redirect in the browser only when the form rule of redirect
destinations accepts the destination. When it refuses (a backslash in the
query, more than 4096 bytes), the browser SHALL NOT build the redirect: it SHALL
go to the server, whose answer is an HTTP redirect, and the address SHALL load as
a document. The server's route handler SHALL answer a navigation in place with
the HTTP redirect, not the redirect answer (`204` with `X-Templstack-Redirect`),
when the destination is one the form rule refuses; for an accepted form it SHALL
answer the redirect answer to a navigation in place and the HTTP redirect to a
document load, and no redirect of the handler SHALL name another host.

#### Scenario: A refused destination in the browser
- **WHEN** a link to `/y?q=a\b` or to `/y?q=` followed by 5000 characters is clicked in a slash tree, the server answering a GET of `/y` with a redirect to `/y/` and the same query
- **THEN** only `GET /y` is sent and the address loads as a document (`browser` `navigate.viewSlashRefused.test.mjs`)

#### Scenario: An accepted destination in the browser
- **WHEN** a link to `/y?q=a` is clicked in the same tree
- **THEN** the redirect is built in the browser, one page data request `POST /y/` is sent, the render is the browser's and no document is loaded (`navigate.viewSlashRefused.test.mjs`)

#### Scenario: The server's answer
- **WHEN** `GET /posts/` is redirected to `/posts?q=a\b` or to a query of 5000 bytes, as a navigation in place
- **THEN** the answer is `308` with a `Location` and no `X-Templstack-Redirect`; to `/posts?q=a%5Cb` it is `204` with the header and no `Location`, and as a document load every form is `308` with a `Location` (`ui` `TestRouteRedirectOfARefusedFormIsAnHTTPRedirect`, `TestRouteRedirectOfAnAcceptedFormIsUnchanged`)

#### Scenario: Hostile addresses stay on this host
- **WHEN** a slash tree's handler is asked for `//evil.example/`, `/\evil.example/`, `/%2f%2fevil.example/`, `/pub?q=a\b`, a query of 5000 bytes or a query with a carriage return and line feed, as a navigation or a document
- **THEN** no destination names another host, and a query keeps the page's address with the slash (`ui/uitest` `TestSlashTreeRedirectStaysOnThisHost`)

### Requirement: An update of a reactive URL attribute is sanitised as a first render
A reactive URL attribute that the server writes through templ is sanitised by
the framework's rule and then by templ's (`templ.URL`): a value with a colon
before any slash and no scheme of templ's (`1http:x`, `:x`, `?q=a:b`, `#a:b`,
`12:30/details`, `java script:x`), or with leading spaces, SHALL be
`about:invalid#TemplFailedSanitizationURL`; `/a?q=a:b` and `HTTPS://x` SHALL stay;
`ftp://host/file` and `javascript:x` SHALL be `#`. An update of the binding in
the browser SHALL write what a first render writes, and what a block's render
(`b.attr`, `b.attrValue`) writes, for every value, for `href`, `src`,
`data-src`, `xlink:href`, `xmlns:x` and `iconurl`; `ping`, which only the
framework's rule treats as a URL, keeps its value. An attribute's name SHALL be
lowered as the server does (`strings.ToLower`: `İcon` is `icon` to it), the
block's render and the update agreeing; templ lowers ASCII letters only, so a
name that is a URL attribute by Go's rule alone (`İcon`, `bacKground` with a Kelvin
sign) gets the framework's rule (`javascript:x` is `#`) and not templ's (`1http:x`
is kept).

#### Scenario: Values and names
- **WHEN** a signal bound to `href`, `SrC`, `data-src`, `xlink:href`, `xmlns:x` or `iconurl` is set to each value above
- **THEN** the attribute holds what the table above says, and for `ping` it holds `1http:x` (`browser` `runtime.attribute.test.mjs`: `an update of a URL attribute is sanitized as templ sanitizes the server's`)

#### Scenario: Equal to a block's render
- **WHEN** the signal of an `href` is set to `1http:x`, `?q=a:b`, `/x`, `mailto:a@b`, `javascript:x`, `ftp://h`, `a b:c` and `""`
- **THEN** `b.attrValue("href", true, value)` writes the attribute the update wrote (`runtime.attribute.test.mjs`: `a block's render and an update write a URL attribute alike`)

#### Scenario: A name lowered by Go's rule
- **WHEN** a signal bound to `İcon`, `cİte`, `data-actİon` or `x:profİle` is set to `javascript:x`, then to `1http:x`
- **THEN** the first writes `#` in the update and in the block's render, and the second is left as it is; `bacKground` with a Kelvin sign keeps `1http:x` and gets `#` for `javascript:x` (`runtime.attribute.test.mjs`: `an update of a URL attribute is sanitized as templ sanitizes the server's`, `the URL rule lowers an attribute's name as the server does`)

### Requirement: A redirect answer to a view navigation is followed in place
The runtime SHALL follow the redirect answer of a view navigation (a directory
chain's, or a resource's `cx.Redirect`) as one more navigation of the
destination, in place: a view navigation when the destination's route has a
view, a `GET` of it when it has none, each hop its own request, and never the
old page's reads sent to the new address. The address bar SHALL end on the
destination. At most `maxRedirects` (10) redirects SHALL be followed, after
which the last destination loads as a document while the page on screen stays
meanwhile. A destination of another origin SHALL load as a document with
nothing more sent, and one the form rule refuses (a backslash, a scheme-relative
address) SHALL end the navigation: the page stays, nothing loads, nothing is
sent after. A read that chose a status (`cx.Fail(403)`, `cx.Fail(410)`) SHALL
show the server's page of the `GET` navigation in place, with the route kept
for the browser.

#### Scenario: A hop
- **WHEN** a click's view navigation to `/a` is answered with a redirect to `/login?next=%2Fa`
- **THEN** `POST /login?next=%2Fa` is sent with the login page's own reads, the browser renders it, the address is the destination and no document loads (`browser` `navigate.viewRedirect.test.mjs`: `a redirect answer to a view navigation is followed in place…`)

#### Scenario: A destination without a view, and a chain of hops
- **WHEN** `/a` redirects to `/x/y`, a route with no view, and when `/a` redirects to `/c` and `/c` to `/x/y`
- **THEN** a `GET /x/y` follows with the navigate header and no data header, and every hop is its own request (`browser` `navigate.viewRedirect.test.mjs`: `a redirect to a page whose route has no view…`, `a redirect met after another one is followed too…`)

#### Scenario: Two pages that redirect to each other
- **WHEN** `/a` and `/b` redirect to each other
- **THEN** 11 requests are sent, each reading for its own page, and the destination of the last loads as a document (`browser` `navigate.viewRedirect.test.mjs`: `redirects that bounce between two view pages…`)

#### Scenario: Another origin and a refused destination
- **WHEN** the answer redirects to `https://other.example/x`, and to `//evil.example/x`, `/login?next=a\b` and `/a\b`
- **THEN** the first loads as a document and the others end the navigation with the page on screen (`browser` `navigate.viewRedirect.test.mjs`: `a destination of another origin…`, `a destination the form rule refuses…`)

#### Scenario: A chosen status
- **WHEN** a view navigation is answered with the page of a `cx.Fail(403)` or `cx.Fail(410)`
- **THEN** the page is shown in place, the address is the page's, a later click renders in the browser (`browser` `navigate.viewRedirect.test.mjs`: `a read that chose a status…`)

### Requirement: A mutation's redirect always fetches its destination
A redirect that answers a mutation (a form's submission, a procedure's or a
shard's call, a refused request) SHALL never be a change of URL state alone:
the runtime SHALL fetch its destination and show it, also when the destination
differs from the address on screen only in URL state, which a link would set
without a fetch, under both drivers. The destination SHALL be fetched once,
the flash set in the redirect answer being read by that render, and a redirect
to exactly the address on screen SHALL read that page again. The redirect SHALL
be asked no leave guard, as for any redirect, and the History driver SHALL
navigate to it without the check of "a change of URL state alone", the
Navigation API driver marking its navigation as a redirect, which the check
skips. The page shown SHALL be what a fresh load of the destination shows in its
region text, title, current-link marks and field values, in both navigation
modes, with the flash set in the answer shown once.

#### Scenario: A redirect that differs in URL state only
- **WHEN** a form's submission, and a procedure's call, on `/a?redirect=%2F`, whose `redirect` key is URL state the page follows, are answered with a redirect to `/a`, under the History driver and under the Navigation API driver
- **THEN** the destination `/a` is requested once and shown, and the address is `/a` (`browser/test/navigate.redirectState.test.mjs`: `history, form: a redirect that changes only URL state fetches the destination once and shows it`, and `history, procedure`, `api, form`, `api, procedure`)

#### Scenario: A redirect to the address on screen
- **WHEN** the same form and procedure are answered with a redirect to `/a?redirect=%2F`
- **THEN** that address is requested once and its page shown (`browser/test/navigate.redirectState.test.mjs`: `history, form: a redirect to the address on screen reads the page again`, and `history, procedure`, `api, form`, `api, procedure`)

#### Scenario: A form's redirect against a fresh load
- **WHEN** a visitor on `/edit` submits the form `save`, answered with a redirect to `/edit?saved=1` (a destination that differs from the address on screen in URL state alone), then submits `touch` there, answered with a redirect to that same address, in both navigation modes
- **THEN** after each the destination was fetched and shown, with the flash set once, and the region text, title, current-link marks and field values equal those of a fresh load of the address (`browser/e2e/freshload` `TestFreshLoad`: `server/edit` and `views/edit`, steps `save` and `touch, redirected to the same address`, and the page's `check`)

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
without its answer being taken SHALL give its prefetch up at once: the claim
took the answer out of the cache of fetched pages, so nothing can take it
again, and the prefetch, if still under way, SHALL be aborted, which frees its
slot and starts a waiting prefetch. A claim a navigation took is not dropped:
a page only claimed by a navigation that ended, and taken by the next one, is
not aborted. While a navigation may still take a claimed answer it keeps its
slot and its time (a press does not make room by it). A navigation that takes a
claimed answer SHALL drop the claim held under the page's other address form
too.

A navigation SHALL take what was fetched ahead for its destination from the
fetched pages or the claim, and a prefetch it took SHALL live as long as that
navigation waits for it. When the navigation's signal aborts (a newer
navigation, Stop, a back), the prefetch still under way SHALL be aborted, which
frees its slot at once and starts a waiting prefetch; a navigation whose signal
is already aborted when it takes SHALL abort it at once. The cache's lifetime
(30 seconds) SHALL NOT abort a prefetch a navigation took while that navigation
waits. A navigation aborts only what it took: the prefetch the next navigation
took stays. A prefetch the server declined (`204` without
`X-Templstack-Redirect`, or a prefetch given up) is no answer, and the click
fetches; when the navigation ended, nothing SHALL be fetched for it.

A prefetch whose request waits for its view's module to load SHALL end at once
when its signal aborts (the stall rule, a press making room, a navigation's
end): it SHALL be dropped as a decline is, so its slot is free, and once the
module loads it SHALL send nothing. A click that comes later SHALL send its own request: the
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
- **WHEN** a link's prefetch, started by a press and not yet answered, is claimed by a navigation and the claim is released without a take (leave work first, the navigation's end)
- **THEN** its request is aborted, at the release and so no later than the stall rule would have (`browser/test/prefetch.viewClaim.test.mjs`: `a claim released without a take gives the prefetch back to the stall rule: given up after 30 seconds`, which finds it aborted after 30 seconds)

#### Scenario: A released claim frees its slot at once
- **WHEN** two `visible` prefetches take every slot, a navigation claims the first, an unmarked link is pressed and waits, and the claim is released without a take
- **THEN** the first prefetch is aborted at once and the pressed link is requested (`browser/test/prefetch.takenHang.test.mjs`: `a claim released without a take is aborted at once: nothing can take it, and the waiting prefetch starts`)

#### Scenario: A claim released after the cache's lifetime
- **WHEN** two `visible` prefetches take every slot, a navigation claims the first, 30 seconds pass, and the claim is released without a take
- **THEN** only the second prefetch was aborted at the 30 seconds, the first is aborted at the release (`browser/test/prefetch.takenHang.test.mjs`: `a claimed prefetch released after the cache's lifetime gives its slot up`)

#### Scenario: A taken prefetch that never answers
- **WHEN** two `visible` prefetches take every slot, a navigation takes the first, an unmarked link is pressed and waits, and the navigation's signal aborts (superseded, stopped)
- **THEN** the first prefetch is aborted, which frees its slot, and the pressed link is requested; before the abort nothing was aborted (`browser/test/prefetch.takenHang.test.mjs`: `a taken prefetch that never answers is aborted when its navigation is superseded, and the waiting prefetch starts`)

#### Scenario: Navigations that took every slot ended
- **WHEN** two navigations took the two prefetches under way, the first is superseded and the second stopped, and a link marked `visible` is rested on by the pointer
- **THEN** both prefetches are aborted and the link is requested (`browser/test/prefetch.takenHang.test.mjs`: `once the navigations that took every slot ended, a hover still fetches`)

#### Scenario: A navigation that ended before its take
- **WHEN** a navigation whose signal is already aborted takes the prefetch of its destination under way
- **THEN** the prefetch is aborted at once and the navigation fetches nothing (`browser/test/prefetch.takenHang.test.mjs`: `a navigation that already ended takes nothing it would keep running`)

#### Scenario: A taken prefetch is not given up at the cache's lifetime
- **WHEN** a navigation took a prefetch that has not answered, 30 seconds pass, and the navigation then aborts
- **THEN** nothing is aborted at the 30 seconds, and the prefetch is aborted when the navigation aborts (`browser/test/prefetch.takenHang.test.mjs`: `a taken prefetch is not aborted at the cache's lifetime while its navigation waits`)

#### Scenario: A declined prefetch of a navigation that ended
- **WHEN** a navigation took a prefetch, its signal aborts, and the prefetch ends as a declined one
- **THEN** the navigation fetches nothing (`browser/test/prefetch.takenHang.test.mjs`: `a taken prefetch given up as declined once its navigation ended is not fetched again`)

#### Scenario: A navigation aborts only what it took
- **WHEN** a navigation took the prefetch of `/c`, a next one took that of `/d`, and the first navigation's signal aborts
- **THEN** only `/c` is aborted, and nothing is fetched (`browser/test/prefetch.takenHang.test.mjs`: `a navigation that ends aborts only the prefetch it took: the next navigation's stays`)

#### Scenario: A claim of a navigation that ended, taken by the next
- **WHEN** a navigation claimed the prefetch of `/c` and ended before taking it, a next navigation takes it, and the prefetch answers
- **THEN** the next navigation gets that answer, and nothing was aborted nor fetched (`browser/test/prefetch.takenHang.test.mjs`: `a prefetch only claimed by a navigation that ended stays for the next one, which gets its answer`)

#### Scenario: A prefetch given up while its view's module loads
- **WHEN** a link to `/b`, a page of a view whose module is held while it loads, is pressed, 30 seconds pass without an answer, the module then loads, and the link is clicked
- **THEN** nothing is sent when the module loads, and the click sends its own `POST /b`, rendered by the browser (`browser/test/prefetch.viewClaim.test.mjs`: `a prefetch given up while its view's module loads ends at once and sends nothing: the click sends its own request`)

#### Scenario: A claim finds the other address form
- **WHEN** the server answers a link to `/c` at `/c/`, a press fetches `/c/` ahead, a navigation to `/c` claims it, the fetched pages are forgotten, and the navigation takes the answer for `/c/`
- **THEN** the claim found the prefetch kept under the form the server answers, the take gets that answer after the forgetting and sends no request of its own, and the prefetch keeps its slot (`browser/test/prefetch.claimRoom.test.mjs`: `a claim finds the prefetch kept under the address the server answers; its take gets it after a forgetting and keeps its slot`)

### Requirement: A navigation in place has a time limit
A navigation in place whose destination is not ready 30 seconds after its
preparation began (once the leave work asked first is done) SHALL load, as a document, the address its preparation had reached, by `GET`.
The destination's preparation is its answer, a prefetched answer the navigation
took, its view module and the code modules it names. The address reached is
the destination of the last redirect the preparation followed, else the address
asked for: a one-time address that redirected is not asked again. A form's or a
procedure's `POST` that led to the destination SHALL NOT be sent again. A back
or forward SHALL load the entry reached without adding an entry, a navigation
that replaces (`data-templstack-replace`) SHALL replace the entry, and the
leave handlers' own wait SHALL stay as it is. A newer navigation SHALL end the
wait at once, Stop and a back too, and the wait SHALL leave no timer and no
listener behind once the preparation settled or was abandoned. The
History driver SHALL abort the preparation it gave up, so that a late answer
swaps nothing and renders nothing. A page restored from the back-forward cache
SHALL drop the limits still pending.

#### Scenario: A code module that never loads
- **WHEN** a link to `/b`, whose code module never loads, is followed
- **THEN** nothing loads before 30 s; at 30 s `/b` loads as a document (`assign`), `/b` was fetched once and not again in place and the pending marks are removed, under both drivers and for the Navigation API driver with and without precommit (`browser/test/navigate.limit.test.mjs`: `history: a destination whose code module never loads loads as a document after the limit`, `api: ...`, `api without precommit: ...`)

#### Scenario: A preparation that settles in time
- **WHEN** the module loads 1 ms before the limit
- **THEN** `/b` is shown in place, no timer is left and nothing loads when the limit would have passed (`browser/test/navigate.limit.test.mjs`: `history: a preparation that settles before the limit swaps in place and leaves no timer`)

#### Scenario: A newer navigation
- **WHEN** a second link is followed while the first destination's module still loads
- **THEN** the second is shown at once, the first leaves no timer and nothing loads at 30 s, under both drivers (`browser/test/navigate.limit.test.mjs`: `history: a second click during the wait wins at once; the first leaves no timer`, `api: a second navigation during the wait wins at once; the first leaves no timer`, `api without precommit: ...`)

#### Scenario: The listener goes
- **WHEN** a preparation settles within the limit under the History driver
- **THEN** the abort listener the limit put on the navigation's signal is removed (`browser/test/navigate.limit.test.mjs`: `history: the limit's abort listener goes once the preparation settles`)

#### Scenario: A redirect followed in place
- **WHEN** a link to `/r`, answered with a redirect to `/b`, is followed and the code module of `/b` never loads
- **THEN** `/b` loads as a document and `/r` was fetched once, under both drivers (`browser/test/navigate.limit.test.mjs`: `history: a redirect followed in place to a destination that hangs loads the redirect's destination as a document`, `api: ...`, `api without precommit: ...`)

#### Scenario: A form's redirect
- **WHEN** a form submitted in place is answered with a redirect to `/b` whose page never answers, or whose module never loads
- **THEN** `/b` loads as a document by `GET` and the form's `POST` was sent once, under both drivers (`browser/test/navigate.limit.test.mjs`: `history: a form's redirect whose destination never answers loads the destination as a document, never a second POST`, `api: a form's redirect whose destination hangs loads the destination as a document, never a second POST`, `api without precommit: ...`)

#### Scenario: A replacing navigation
- **WHEN** a link with `data-templstack-replace` to a destination that hangs is followed
- **THEN** the document load replaces the current entry (`replace`), under both drivers (`browser/test/navigate.limit.test.mjs`: `history: a replacing link whose destination hangs replaces the entry with the document load`, `api: a replacing navigation whose destination hangs replaces the entry with the document load`, `api without precommit: ...`)

#### Scenario: A back to an entry that hangs
- **WHEN** back or forward goes to an entry whose page never loads its code
- **THEN** after 30 s the entry loads as a document and no entry is added: under the History driver by a `replace` of its address, under the Navigation API driver by a reload (`browser/test/navigate.limit.test.mjs`: `history: a back to an entry whose page never loads its code loads that entry as a document after the limit`, `api: a back to an entry whose page never loads its code reloads that entry after the limit`, `api without precommit: ...`)

#### Scenario: A prefetched page whose view never loads
- **WHEN** a link to `/b`, a page whose view the browser renders, was fetched ahead by a press, its view module never loads, and the link is clicked
- **THEN** after 30 s `/b` loads as a document and nothing was fetched in place; a second click before that is shown at once and leaves no timer (`browser/test/navigate.limit.test.mjs`: `a taken prefetch whose view module never loads: the destination loads as a document after the limit`, `a taken prefetch whose view module never loads: a second click wins at once and the first leaves no timer`)

#### Scenario: A late answer
- **WHEN** the request of a view navigation is still unanswered at the limit and the document load starts, then the answer comes, under the History driver
- **THEN** the abandoned request was aborted, nothing is rendered and nothing is swapped (`browser/test/navigate.limit.test.mjs`: `history: after the limit's document load, a late answer of the view's request renders nothing`)

#### Scenario: The back-forward cache
- **WHEN** a page whose preparation is pending is restored from the back-forward cache (`pageshow` with `persisted`)
- **THEN** its limit timer is dropped and nothing loads later (`browser/test/navigate.limit.test.mjs`: `history: a page restored from the back-forward cache drops the limit of a pending preparation`)

#### Scenario: A held answer in a real browser
- **WHEN** headless Chrome follows a link on `/a` to `/b` by a click, under each driver, the server holds the runtime's fetch of `/b` without an answer and answers a document request for `/b`, and the visitor goes back after the document of `/b` loaded
- **THEN** 1 s after the fetch reached the server the address is still `/a`, its document is the same one, it carries the pending mark and the console has no error or warning; `/b` loads as a document no sooner than 29 s after the click, the server sees the held request cancelled, and it has had one fetch and one document request for `/b`; the console has the one warning `templstack: loading the page instead Error: ORIGIN/b was not ready within 30000 ms`, with no error and no unhandled rejection; and Back returns to `/a`, the page left, from the back-forward cache (`browser/e2e` `TestNavigationLimitLoadsDocumentInTheBrowser`: `api`, `history`)

### Requirement: A navigation names the head on screen
Every page request of a navigation in place, a fetch ahead included, SHALL carry `X-Templstack-Head` with the head digest of the page on screen
(`data-templstack-head`), beside `X-Templstack-Navigate: 1`, and none when the
page on screen has no digest.

#### Scenario: The header of a link and of a prefetch
- **WHEN** a link is followed in place and another is fetched ahead, from a page whose head digest is `head1`
- **THEN** the prefetch's headers are `X-Templstack-Navigate: 1`, `X-Templstack-Prefetch: 1` and `X-Templstack-Head: head1`, and the click's are `X-Templstack-Navigate: 1` and `X-Templstack-Head: head1` (`browser/test/prefetch.test.mjs`: `a prefetch carries X-Templstack-Prefetch besides X-Templstack-Navigate and the head on screen`)

#### Scenario: The fetch of a link
- **WHEN** a link is followed under either driver
- **THEN** the first request carries `X-Templstack-Head: head1` (`browser/test/navigate.documentAnswer.test.mjs`: `history: a link whose page loads as a document ...` and `api: ...`)

### Requirement: The server's short answer loads the address as a document
An answer of `204 No Content` to a navigation in place with this build in
`X-Templstack-Page` and no `X-Templstack-Redirect`, to a request that is no
prefetch, SHALL be read as "this destination loads as a document": the runtime
SHALL load the address as a document, as it does for a page of another head,
under both drivers, for a link's address, for the destination a link's
redirect met and for the destination of a procedure's redirect. When a
redirect's destination loads as a document the runtime SHALL load the
destination, not the address that redirected. A 204 without
`X-Templstack-Page` or with another build SHALL load the address as a
document as before. A prefetch given a 204 without a redirect SHALL drop it as
declined ("A page with a flash waiting is not fetched ahead", capability
`flash-messages`). A test sees the answer as the runtime does: `uitest`'s
`NavigateFrom` and `ViewNavigate` name the head on screen and
`Answer.LoadsDocument()` reports it (capability `test-helpers`).

#### Scenario: A link to a page the server answers short
- **WHEN** a link to `/x`, answered 204 with this build and no redirect, and a link to a page of another head are followed, under each driver
- **THEN** each loads its own address as a document (`browser/test/navigate.documentAnswer.test.mjs`: `history: a link whose page loads as a document loads it, as a page of another head; the fetch names the head on screen` and `api: ...`)

#### Scenario: A 204 without the build or of another build
- **WHEN** a link is answered 204 without `X-Templstack-Page`, or with another build in it
- **THEN** the address loads as a document after one request, under each driver (`browser/test/navigate.documentAnswer.test.mjs`: `history: a 204 without the build, or of another build, to a click loads the address as a document, as before` and `api: ...`)

#### Scenario: A redirect to a page that loads as a document
- **WHEN** a link to `/r` is answered by a redirect to `/x`, which the server answers short, and another to a page of another head
- **THEN** the destination loads as a document, `/x` and not `/r`, after the requests `/r` and `/x` (`browser/test/navigate.documentAnswer.test.mjs`: `history: a link whose redirect meets a page that loads as a document loads that page, not the link` and `api: ...`)

#### Scenario: A procedure's redirect
- **WHEN** a procedure's answer redirects to `/x`, which the server answers short, and another procedure's to a page of another head
- **THEN** each loads its destination as a document, the same way (`browser/test/navigate.documentAnswer.test.mjs`: `history: a procedure's redirect to a page that loads as a document loads it, as one to a page of another head` and `api: ...`)

#### Scenario: What a test sees
- **WHEN** a test navigates in place from a page of one head to a page of another with `NavigateFrom`
- **THEN** `LoadsDocument()` is true, with no redirect, no body and the build in `X-Templstack-Page` (`ui/uitest` `TestNavigateFromOtherHead`)

### Requirement: A link during a pending back or forward adds its entry
Under the Navigation API driver the browser makes the entry of a back or
forward current when it commits the traversal, before the page of that entry is
shown in place, so for a while the address is the entry's and the page on
screen is another entry's. The driver SHALL keep the key of the entry whose
page is on screen, and the key of the entry the last back or forward shown in
place reached, until another entry is current. While the current entry is the
one a back or forward reached and its page is not on screen yet, a link, or a
GET form, followed in place to that entry's address SHALL add an entry after it,
as the History driver does (capability `url-state`, requirement "Query pairs are
compared by key"): the driver starts the navigation itself as a push, and the
browser's own, which would replace the entry reached, is cancelled. The leave
guard SHALL be asked once, by the back or forward, not again by that link. It
SHALL be so too where a listener of the page stops the propagation of that
link's click, as far as "Who cancels a GET form or a replacing link" says. A
navigation the application asked to replace (`ui.Replace`, a link with
`data-templstack-replace`) SHALL still replace. A push still loading whose entry
the browser already committed (no precommit handlers) is not an entry a back
or forward reached: the same link followed again, or a GET form to its address,
is the same entry, and one entry is added. Once the page of the entry the
traversal reached is on screen, or the entry is one a URL-state-only change
made (its entry is the one on screen at once), a link to its address SHALL
replace the entry, as before. A page that failed to bind is on screen all the
same, and a push stopped before it committed leaves the page on screen the
current entry's.

#### Scenario: The traversal is pending
- **WHEN** the page on `/a?q=1` follows a link to `/b?q=1`, goes back, and the page of `/a?q=1` is still being fetched, with and without precommit handlers
- **THEN** the entries are `/a?q=1`, `/b?q=1` with the first current, the body is still `/b`'s and the request of the traversal is not aborted (`browser/test/navigate.apiPendingTraversal.test.mjs`: `the traversal is pending: the entry it reached is current, the page left is on screen`, and `without precommit: ...`)

#### Scenario: A link to the address of the entry reached
- **WHEN** a back (or a forward) reached the entry at `/a?q=1` (or `/b?q=1`) and a link to that address is followed while its page is pending, with and without precommit handlers
- **THEN** the traversal's request is aborted, one entry is added after the entry reached (`/a?q=1`, `/a?q=1` for the back, `/a?q=1`, `/b?q=1`, `/b?q=1` for the forward) and is current, the body shows that page and no document is loaded (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a link to the address of the entry a pending back reached adds an entry after it`, `forward: a link to the address of the entry a pending forward reached adds an entry after it`, and `without precommit: ...`)

#### Scenario: A link to the entry reached, its click stopped
- **WHEN** a back reached an entry, its page is pending, and a listener of the document or of the link itself stops the click of a link to that address, with and without precommit handlers
- **THEN** one entry is added after the entry reached, it is current, the body shows that page and no document is loaded (`browser/test/stoppedEventsMore.test.mjs`: `api: a link to the entry a pending back reached, its click stopped on the document, adds an entry after it`, `... stopped on the element ...`, and `api: without precommit: ...`; `internal/browsercases` `TestReplacingLinkStoppedOnTheDocument`: `reached`, on the document)

#### Scenario: A GET form to the address of the entry reached
- **WHEN** a GET form whose action and field make the address of the entry a pending back or forward reached is submitted, with and without precommit handlers
- **THEN** one entry is added after the entry reached, it is current, the body shows that page and no document is loaded (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a GET form to the address of the entry a pending back reached adds an entry after it`, `forward: ...`, and `without precommit: ...`)

#### Scenario: A link to another page
- **WHEN** a link to `/c` is followed while a back to `/a?q=1` is pending, with and without precommit handlers
- **THEN** the entries are `/a?q=1`, `/c` with the last current and `/c` is shown (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a link to another page during a pending back adds its entry after the entry reached`, and `without precommit: ...`)

#### Scenario: A link to the address on screen
- **WHEN** a link to the address of the page still on screen, `/b?q=1`, is followed while a back to `/a?q=1` is pending, with and without precommit handlers
- **THEN** the entries are `/a?q=1`, `/b?q=1` with the last current, `/b` is shown and no document is loaded (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a link to the address on screen during a pending back adds its entry after the entry reached`, and `without precommit: ...`)

#### Scenario: The guard is asked once
- **WHEN** a page with a leave guard is left by a back, and, while that back is pending, a link to the address of the entry it reached is taken over, with and without precommit handlers
- **THEN** the guard was asked once, by the back, and the entries are `/a?q=1`, `/a?q=1` (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: the guard is asked once, by the back, when the link to the entry reached is taken over`, and `without precommit: ...`)

#### Scenario: A replace the application asked for
- **WHEN** `ui.Replace` to the address of the entry a pending back reached, or a link with `data-templstack-replace` to it, is followed, with and without precommit handlers
- **THEN** the entry is replaced: entries `/a?q=1`, `/b?q=1` with the first current, and `/a` is shown (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: ui.Replace to the entry reached during a pending back replaces it`, `back: a link with data-templstack-replace to the entry reached during a pending back replaces it`, and `without precommit: ...`)

#### Scenario: Once the page of the entry reached is shown
- **WHEN** after a link to `/c` during a pending back, the back to `/a?q=1` is done and its page shown, and a link to `/a?q=1` is followed, with and without precommit handlers
- **THEN** the entry of `/a?q=1` is replaced: entries `/a?q=1`, `/c` with the first current (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: once the page of the entry reached is shown, a link to its address replaces it`, and `without precommit: ...`)

#### Scenario: Both drivers side by side
- **WHEN** a page on `/a?q=1` follows links to `/b?q=1` and `/c?q=1`, goes back twice with the page of `/a` pending, and a link or GET form to `/a?q=1` is followed, under the History driver, the Navigation API driver and the same without precommit handlers
- **THEN** the entries are `/a?q=1`, `/a?q=1` with the last current under all three, and `/a` is shown (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: a second back pending: a link or form to A's address gives [["/a?q=1","/a?q=1"],1]`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: The back done
- **WHEN** a page on `/a?q=1` follows a link to `/b?q=1`, goes back, the page of `/a` is shown, and a link to `/a?q=1` is followed, under the three columns
- **THEN** the entry is replaced: entries `/a?q=1`, `/b?q=1` with the first current (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: the back done: a link or form to A's address gives [["/a?q=1","/b?q=1"],0]`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: A push still loading, then a link to the entry reached
- **WHEN** a page on `/a?q=1` follows a link to `/b?q=1`, goes back to `/a?q=1` with its page pending, follows a link to `/c?q=1` whose page is still loading, and a link, or a GET form, to `/a?q=1` is followed
- **THEN** with the History driver and with the Navigation API driver with precommit handlers the entries are `/a?q=1`, `/a?q=1` with the last current; without precommit handlers the push to `/c?q=1` has committed and the entries are `/a?q=1`, `/c?q=1`, `/a?q=1` with the last current (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: back to A, then a link to C still loading: a link or form to A's address gives [["/a?q=1","/a?q=1"],1]`, `api: ...` the same, `apiNoPrecommit: ...` with `["/a?q=1","/c?q=1","/a?q=1"]` and 2, and the same rows with `(GET form)`)

#### Scenario: A push still loading
- **WHEN** a link to `/c?q=1` is followed and its page is still loading, and the same link, or a GET form to `/c?q=1`, is followed again, under the History driver, the Navigation API driver and the same without precommit handlers
- **THEN** the entries are `/a?q=1`, `/c?q=1` with the last current, one entry for the link followed twice, and `/c` is shown (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: a link to C still loading, then the same link again: [A, C]`, `...then a GET form to its address...`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: A change of URL state alone
- **WHEN** a link changes URL state alone and the same link is followed again, or a back goes to an entry made by URL state alone and a link to its address is followed, under all three columns
- **THEN** the entry is replaced: entries `/a?j=2`, `/a?j=1`, with the last current after the repeated link and the first after the back, and no document is loaded (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: a link that changes URL state alone, then the same link: ...`, `history: a back to an entry of URL state alone, then a link to its address: ...`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: A push stopped before it committed
- **WHEN** a link to `/c?q=1` is followed under the Navigation API driver with precommit handlers, stopped while its page loads, and a link to `/a?q=1`, the address on screen, is followed
- **THEN** the entry is replaced: one entry `/a?q=1` (`browser/test/navigate.apiPendingTraversal.test.mjs`: `api: a push stopped in its precommit handler, then a link to the address on screen: [A]`)

#### Scenario: A page that failed to bind
- **WHEN** the page of `/a?q=1` failed to bind once its body went in, after a back to it, and a link to `/a?q=1` is followed, under the Navigation API driver
- **THEN** the entry is replaced: entries `/a?q=1`, `/b?q=1` with the first current (`browser/test/navigate.apiPendingTraversal.test.mjs`: `api: after a back whose page failed to bind, a link to its address replaces the entry`)

### Requirement: A page refresh has a time limit
The fetch and the parse of the page of a refresh in place (`cx.RefreshPage`,
`ui.RefreshPage()`: its answer, its view and the code modules it names) SHALL
take at most the limit of a navigation in place, 30 seconds ("A navigation in
place has a time limit"). Past it the page SHALL load as a document, after the
leave guard's question, as the destination of a navigation does and as a
failed fetch of the refresh does, and no `templstack:error` SHALL be sent. A
page fetched and parsed within the limit SHALL be shown and leave no timer. A
refresh that a later refresh or a navigation aborts SHALL end silently, with
its timer cleared, and no timer or listener SHALL outlive a refresh.

#### Scenario: A fetch that hangs
- **WHEN** a refresh's fetch has no answer
- **THEN** nothing loads at 29.999 seconds, with one timer live; at 30 seconds the document loads with the guard's question (`ask`) and no timer is left (`browser` `navigateRefresh.limit.test.mjs`: `a refresh whose fetch hangs loads the page as a document at navigation's limit`)

#### Scenario: A parse that hangs
- **WHEN** the page is fetched and its parse (its code, its view) never ends
- **THEN** at 30 seconds the document loads with the guard's question, and nothing was shown (`browser` `navigateRefresh.limit.test.mjs`: `a refresh whose parse hangs (its code, its view) loads as a document too`)

#### Scenario: Just before the limit
- **WHEN** the page is fetched and parsed 100 ms before the limit
- **THEN** it is shown once, no timer is left, and nothing loads when the limit would have passed (`browser` `navigateRefresh.limit.test.mjs`: `a page fetched and parsed just before the limit is shown and leaves no timer`)

#### Scenario: Aborted by a later one
- **WHEN** a refresh is aborted by a later refresh or a navigation
- **THEN** its timer is cleared, and nothing loads and no warning is written when its limit passes (`browser` `navigateRefresh.limit.test.mjs`: `a refresh aborted by a later one or a navigation is silent at its limit`)

### Requirement: The runtime asks for a page document with Accept: text/html
The runtime's requests for a page document, its navigation in place, its
prefetch, its refresh and the development check of a navigation made by a
view, SHALL send `Accept: text/html` with `X-Templstack-Navigate: 1`, so that
a server answers a missing or failed page with its error page, as "An error
answer follows Accept" of `routing` says of a request that asks for HTML. A
data request of the runtime (a procedure call, a shard, a stream, a form
submission, a view navigation's page data request) SHALL send no `Accept`.

#### Scenario: A navigation in place
- **WHEN** a marked link is followed under the Navigation API
- **THEN** its request carries `X-Templstack-Navigate: 1` and `Accept: text/html` (`browser/test/navigate.api.test.mjs`: `a navigation from a marked link is shown in place`)

#### Scenario: A refresh
- **WHEN** the page is refreshed, under each driver
- **THEN** its request carries `X-Templstack-Navigate: 1` and `Accept: text/html` (`browser/test/navigate.refresh.test.mjs`: `a refresh adds no entry, asks no guard, fires no leave and says refresh`)

#### Scenario: A prefetch and the click that takes it
- **WHEN** a link is prefetched and then clicked
- **THEN** the prefetch's headers are `Accept: text/html`, `X-Templstack-Navigate: 1`, `X-Templstack-Prefetch: 1` and `X-Templstack-Head`, and the click's the same without the prefetch (`browser/test/prefetch.test.mjs`: `a prefetch carries X-Templstack-Prefetch besides X-Templstack-Navigate and the head on screen`)

#### Scenario: The development check
- **WHEN** the check of a page a view rendered fetches the page as a prefetch
- **THEN** its headers are exactly `Accept: text/html`, `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1` (`browser/test/navigate.viewCheck.test.mjs`: `after the first view navigation to a route: once idle, one GET of the URL as a prefetch, one report of the first difference`)

#### Scenario: A missing path followed in place
- **WHEN** a visitor on `/` follows a link to `/absent/path`, a path the page list covers by a rest pattern and no page serves, under the server's navigation and under the views' (`ui.ServerNavigation`)
- **THEN** the server saw one `GET` of `/absent/path` with `Accept: text/html` and `X-Templstack-Navigate: 1`, answered 404 with `Vary` naming `Accept` and `Cache-Control: no-store`; the error page is shown in place, the document is not reloaded (a marker on `window` and the layout's own mark are kept), `templstack:navigate` reports the URL and the status 404, and nothing is logged as an error (`browser/e2e` `TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`)

#### Scenario: The page's own fetch of a missing path
- **WHEN** the page, after that, fetches `/absent/other` with the browser's default `Accept` (`*/*`) and then with `Accept: text/html`
- **THEN** the first answers 404 as `text/plain; charset=utf-8` with `Cache-Control: no-store`, `Vary: Accept` and the body `404 page not found`, the server saw no `X-Templstack-Navigate`; the second answers 404 with the error page as `text/html`, `Vary` naming `Accept` and `Cache-Control: no-store`; neither changes what is on screen (`TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`)

#### Scenario: Back to the page
- **WHEN** the visitor goes back from the missing path
- **THEN** the home page is shown in place, with the marker and the layout's mark kept (`TestMissingPageInPlaceByAccept`: `server/inPlace`, `views/inPlace`)

#### Scenario: A document load of a missing path
- **WHEN** a tab loads `/absent/doc` as its first document, as a typed address does
- **THEN** the server saw a `GET` whose `Sec-Fetch-Dest` is `document` and whose `Accept` names `text/html`, with no `X-Templstack-Navigate`, answered 404 with `Vary` naming `Accept` and `Cache-Control: no-store`; the error page is shown, no marker nor layout mark is there (a fresh document), and nothing is logged as an error (`TestMissingPageInPlaceByAccept`: `server/document`, `views/document`)

### Requirement: URL state the browser follows stays out of the frame
In the frame of a page, the value of URL state (`rx.Query`, `rx.QueryFlag`,
a handle's `Use`) declared outside the page region SHALL NOT count where the
browser follows it: each span a marker renders from it (a reactive text, an
attribute's value, a class toggle, a style property, an input binding's value
or checked, a rewritten derived value) SHALL count by its marker alone, as
after a region swap the browser sets the signal to the value of the
destination's address and renders the marker again. So a link, a form or a
write that changes such a key keeps the layouts, and the page region alone
is replaced. This SHALL hold for a page that names its visitor and for one
that does not, as the value is the address's; live state, live shards and
live resources beside it SHALL stay out of the frame only for a page that
names its visitor. The table entry of such URL state SHALL count as its
identity, its type and its whole binding (key, initial value and the words
`flag`, `shared` and `render`), without its value. URL state among a block's
captures SHALL NOT leave the block's body out, for any visitor, as the body
may show what is no capture of the block, such as data of the visitor that
changed: the body and the `State` declared in it SHALL count, and the body is
replaced when what it renders differs. The body and its `State` SHALL be left
out only when live state or a live resource is among the block's captures, on
a page that names its visitor. A marker of the other kinds inside a counted
body (a reactive text, an attribute, class, style, input binding or rewritten
derived value) SHALL still be left out as outside a block. A snapshot SHALL count by its initial
value, which the server renders.

#### Scenario: Only the address differs
- **WHEN** two renders of a layout differ only in the address's query, and the layout shows its URL state as a text, an attribute, a class toggle, a style value, an input's value, a checkbox's checked, a rewritten derived value or through a handle's `Use`, on a page that names its visitor and on one that does not
- **THEN** their frame digests are equal

#### Scenario: Something else beside it differs
- **WHEN** the address is the same and another value beside the URL state differs: written text, another capture, the marker's expression, a static attribute, class or style property
- **THEN** the frame digests differ

#### Scenario: A derived value not rewritten
- **WHEN** a marker captures a derived value over URL state that the generator did not rewrite
- **THEN** its span is not left out

#### Scenario: A block on URL state counts
- **WHEN** a layout's block over URL state calls a component at one address and renders nothing at another, the component showing a resource read in plain Go, a plain read of the request or a `State` seeded from the request, on a page that names its visitor and on one that does not
- **THEN** the open and the closed block's frame digests differ, and so do those of the open block before and after the data it shows changed; with the block closed, they are equal at addresses that differ and whatever that data is

#### Scenario: A block on live state and URL state
- **WHEN** a layout's block captures live state and URL state and renders a component at one address only
- **THEN** the two addresses share the frame digest on a page that names its visitor, and not on one that names none

#### Scenario: A marker in a counted block
- **WHEN** a layout's block over URL state renders a reactive text of it, and two addresses differ only in the value that text shows, on a page that names its visitor or none
- **THEN** their frame digests are equal, and both differ from the closed block's

#### Scenario: The entry
- **WHEN** a layout's marker captures URL state, on a page that names its visitor or none
- **THEN** its frame entry is its identity, type and binding without the value

#### Scenario: Another binding
- **WHEN** two layouts show the same text over signals that differ in the key, the initial value, the word `flag`, `shared` or `render`, or one is a `State` or a snapshot
- **THEN** their frame digests differ

#### Scenario: A snapshot
- **WHEN** a layout shows a snapshot and two renders differ in the address, and then in the snapshot's initial value
- **THEN** the address leaves the frame digest as it is and the initial value changes it

#### Scenario: The page sets a shared key
- **WHEN** a layout and its page use one handle, the layout binds an input to it and the page sets it on the server
- **THEN** two addresses that differ in the key share the frame digest

#### Scenario: A navigation between two keys
- **WHEN** a navigation in place goes between two addresses that differ only in the key of a layout's bound input
- **THEN** a server navigation's page announces the frame digest of the page on screen, and a view navigation gets the frame document, not the page whole

### Requirement: Where a layout's URL state still counts
The frame digest SHALL count a layout's URL state where the browser does not
follow it: a plain Go read, a shard's argument (with its whole entry), a
resource read with it, the selected option of a bound `<select>`, the text of
a bound `<textarea>`, and, beside a span left out, every other byte, the
marker's expression and its other captures, whatever live state, URL state or
live resource is captured with them. A signal the server `Set` during
the render (URL state, live state or a `State`) SHALL count whole, its value
in its entry, and every span or block body rendered from then on that
captures it, directly or through a derived value, SHALL count in full, also one whose marker or
derived value was made before the `Set`, as the span may show a value the
table does not hold. A span written before the `Set` SHALL stay left out. A
span or block body that captures a form, directly or through a derived value,
SHALL count while the page shows that form instance's outcome, as the values
the form gives back are in no capture and no entry the frame counts.

#### Scenario: A plain Go read
- **WHEN** a layout writes its URL state as plain text, or captures a value read from it, and two addresses differ in the key
- **THEN** the frame digests differ, on a page that names its visitor and on one that does not

#### Scenario: A shard's or a resource's argument
- **WHEN** a layout's shard takes URL state, or a layout reads a resource with its value, and two addresses differ in the key
- **THEN** the frame digests differ

#### Scenario: A select and a textarea
- **WHEN** a layout binds a `<select>` or a `<textarea>` to URL state and two addresses differ in the key
- **THEN** the frame digests differ

#### Scenario: Set on the server
- **WHEN** a layout sets its URL state on the server, before its marker, after it, at one of the two addresses only, or to the value it holds
- **THEN** the two addresses' frame digests differ

#### Scenario: A capture set beside a followed value
- **WHEN** a layout sets a `State` it has shown, to another value in each of two renders, and then renders a text, an attribute, a style value or a class toggle over it and over URL state or live state, on a page that names its visitor or none
- **THEN** their frame digests differ

#### Scenario: Made before the Set
- **WHEN** a derived value or a marker's component is made over a `State` and URL state or live state, the layout then sets the `State`, and the span is rendered, from another value of the `State` in each of two renders
- **THEN** their frame digests differ

#### Scenario: A signal set on the server is followed no more
- **WHEN** a marker captures a `State`, URL state or live state the server `Set`, directly or through a derived value, beside or in place of URL state
- **THEN** its span is not left out, while a marker over URL state that was not set still is

#### Scenario: A form's values
- **WHEN** a span over URL state or live state also captures a form and shows its submitted value, and two answers with the form's outcome give back different values
- **THEN** their frame digests differ, and without an outcome two addresses share one

#### Scenario: Another form instance
- **WHEN** the render shows a form instance's outcome and a marker captures that instance, directly or through a derived value, or another instance
- **THEN** the span is left out only for the other instance

#### Scenario: The body is replaced
- **WHEN** a navigation in place goes between two addresses that differ in a key the layout reads in plain Go
- **THEN** a server navigation's page announces another frame digest, and a view navigation gets no frame document

### Requirement: A kept layout follows a key it shows through markers
A change of a key that a layout shows only through markers the browser
follows SHALL keep the layouts, whether a link, a back or forward, a GET form
or a write of the key brings it: the page region alone SHALL be replaced,
and the kept layout SHALL show the value of the address reached. Text the
visitor typed into the layout's bound field ahead of the answer SHALL stay.
A key the layout's frame counts (requirement "Where a layout's URL state
still counts") replaces the body. A `ui.Form` in a layout without `ui.Action`
writes the current address into its `action`, so its layout renders otherwise
at another address and a navigation under that layout that changes the
address, the query alone too, replaces the body.

#### Scenario: A link
- **WHEN** a layout shows `q` as a text and in a bound box, and the visitor follows links to the same page with another `q`, to another page of the layout with a third and to an address without it
- **THEN** each swap is `page`, the layout's text, box and `State` are the same, and the layout's text and box and the page's text show the address reached (`browser/test/navigate.layoutKey.test.mjs`: `after a link the kept layout's text and box show the destination's value`)

#### Scenario: Back to a kept layout
- **WHEN** the visitor follows such a link and goes back
- **THEN** the region alone is replaced both times and the kept layout shows the entry's value (`browser/test/navigate.layoutKey.test.mjs`: `back shows the entry's value in the kept layout`)

#### Scenario: A write by the layout's box
- **WHEN** the visitor types into the layout's box bound to a render key of the page
- **THEN** the page is asked for once, the region alone is replaced, and the box stays the same with its text and caret (`browser/test/navigate.layoutKey.test.mjs`: `a write by the layout's box renders the page alone, the box as it was`)

#### Scenario: Typed ahead of the answer
- **WHEN** the visitor types more into that box while the render's request is under way
- **THEN** the text and the caret stay after the swap, and the page is rendered next for the whole text (`browser/test/navigate.layoutKey.test.mjs`: `text typed into the layout's box ahead of the render survives it and is rendered next`)

#### Scenario: The page's view renders the write
- **WHEN** the page's view renders the write
- **THEN** its data is asked for and no page, and the layout, its box and its caret stay alike (`browser/test/navigate.layoutKey.test.mjs`: `where the page's view renders the write, no page is asked for and the layout stays alike`)

#### Scenario: The followed key and the read one in a browser
- **WHEN** in Chrome, under both drivers and both navigation modes, the visitor types into a layout's box whose key the layout shows through markers alone, and into one whose key the layout reads in a `{{ }}` statement too
- **THEN** for the first the swap is `page` and the box element, its text, caret and focus and the layout's `State` stay; for the second the swap is `body`, rendered by the server, the layout's `State` starts again and the box keeps its text, caret and focus (`internal/browsercases` `TestLayoutBoxWritesARenderKey`)

#### Scenario: The example's filter
- **WHEN** in Chrome the visitor types into the filter box of the layout of `examples/page_modes`, whose key the report page reads in a statement
- **THEN** each render's swap is `page`, the box is the same element, the page's counter is kept, and where views navigate no page is asked for (`examples/page_modes` `TestTypingRendersTheReportAgain`, the `filter` cases)

### Requirement: The frame leaves out the address in a form's action
The frame digest SHALL leave out the value of the `action` attribute that
`f.Attrs()` writes for a form without `ui.Action`, which holds the request's
path and query, or on an address too long for a submission `_long=1` in their
place (forms, "A form on an address too long for a submission"), and the
form's name and key alone, on a page that names its visitor and on one that
does not. That the form has the attribute, its other attributes, its fields,
its content, its name and its key SHALL count. An `action` written any other
way SHALL count as it is.

#### Scenario: Two addresses share the frame
- **WHEN** a layout holds such a form (one form, an instance, one form twice, two forms, a form in a block, or a form with `ui.Action`) and the page is rendered at `/x`, `/y/z`, `/x?q=a&b=%22`, `/x?_form=old` and `//x`, with and without a named visitor
- **THEN** the frame digests are equal (`ui` `TestFrameDigestLeavesAFormsAddressOut`)

#### Scenario: The rest of the form counts
- **WHEN** two renders at one address differ in the form's name, key, method, a field's name, a hidden value, having an `action`, or in the form having `ui.Action`
- **THEN** their frame digests differ, with and without a named visitor (`ui` `TestFrameDigestCountsTheRestOfAForm`)

#### Scenario: An action written by hand
- **WHEN** a layout writes by hand a form beside a `ui.Form`, and two renders differ only in the hand-written `action`
- **THEN** their frame digests differ (`ui` `TestFrameDigestCountsAWrittenAction`)

#### Scenario: A layout with a form stays
- **WHEN** headless Chrome goes, under a layout that holds forms without `ui.Action` and a counter raised to 1, to another path, to another query, back and forward, by the server's render and by the page's view, under each driver
- **THEN** each swap replaces the page region alone and the counter is still 1 (`internal/browsercases` `TestLayoutFormFollowsTheAddress`: `apiServer`, `apiView`, `historyServer`, `historyView`)

### Requirement: A navigation marks html while it swaps the page
While a navigation in place swaps the page, the runtime SHALL hold
`data-templstack-navigation` on the `html` element, with or without a view
transition and with no opt-in, under both drivers. It SHALL set it before the
new content goes in, in a view transition inside its update, after the old
state was captured, and hold it while the new page is bound. Its value SHALL
be `back` for a back traversal and `forward` for any other navigation, with
`same` beside it, space separated, when the destination has the path of the
page on screen, compared as "Transition types" says.

The runtime SHALL remove it when the swap's view transition has finished or
was skipped. Without one, also where the browser refuses it or animated the
traversal itself, it SHALL remove it two animation frames after the swap, or 200 ms after the swap where they have not come by then, the new
content styled with it first. A swap that fails SHALL remove it too. The removal for an older navigation SHALL NOT
remove the value of a newer one.

Nothing but a navigation in place that reaches its swap SHALL set it: not a
move to a fragment, a write of URL state or of a render key,
`ui.RefreshPage()`, a shard's update, a document load, a navigation that
changes only URL state the browser follows, nor a navigation cancelled or
superseded before its swap. `ui.Go` and a redirect answer that navigates SHALL
set it. A refresh or a shard's update that lands while it is held is styled
with it, being under the same `html` element.

The attribute is the runtime's: a swap SHALL neither copy it from the
destination's `html` element nor remove it with the other attributes. One
that the served document carries SHALL stay until the first navigation, which
writes its own value over it and removes it.

#### Scenario: Every swap, from its first change
- **WHEN** a visitor follows a link to another path, goes back, follows a link to another query of the path and goes back, on pages with no transition attribute or with it empty, `paths` or `off`, under both drivers
- **THEN** at each change of the document and while the new page binds, the attribute is `forward`, `back`, `forward same` and `back same` in turn

#### Scenario: ui.Go and a redirect
- **WHEN** a page calls `ui.Go` with another query of its path, then follows a link whose answer redirects to the path on screen
- **THEN** each of the two sets `forward same`

#### Scenario: CSS without a view transition
- **WHEN** a page that opted in to no view transition, in Chrome, styles a card's entry by `@starting-style` except under `html[data-templstack-navigation~="back"]`, and the visitor follows a link, goes back, and does the same within one path, with and without the Navigation API
- **THEN** the rule matches as the new content is inserted, the card enters on the forward moves and not on the back ones, and the attribute is gone a few frames later

#### Scenario: Removed after two frames
- **WHEN** a swap ran without a view transition
- **THEN** the attribute is there after one animation frame and gone after the second

#### Scenario: No frame comes
- **WHEN** no animation frame is rendered after a swap without a view transition
- **THEN** the attribute is there 199 ms after it and removed at 200 ms, the new content styled while it was there

#### Scenario: In a view transition
- **WHEN** the swap runs in a view transition that has not finished, frames having been rendered and a second gone by
- **THEN** the attribute is not set before the swap, stays until the transition finishes, and is then removed

#### Scenario: A transition the browser never starts
- **WHEN** the browser never calls the transition's update and the runtime swaps the page without it
- **THEN** the attribute is removed 200 ms after that swap where no frame comes

#### Scenario: An older navigation ends after a newer one
- **WHEN** a second navigation swaps the page before the frames of the first one's swap, or before the first one's view transition finished
- **THEN** the end of the first leaves the second one's value, which its own end removes

#### Scenario: Superseded before the swap
- **WHEN** a navigation's swap still waits in its view transition and `ui.Go` supersedes it
- **THEN** the attribute is set for the newer navigation alone

#### Scenario: A fragment and a refresh
- **WHEN** a visitor moves to a fragment of the page and the page is then rendered again by `ui.RefreshPage`
- **THEN** the attribute is never set

#### Scenario: URL state and a render key
- **WHEN** a visitor writes URL state and then types into a field bound to a render key, which renders the page again
- **THEN** the attribute is never set

#### Scenario: A document and pages that carry the attribute
- **WHEN** the served document and every fetched page have the attribute on `html` with a value of their own, and the visitor follows a link and the page is rendered again before the frames came
- **THEN** the served one stays until the navigation, both swaps hold `forward`, no page's value is copied, and after the frames the attribute is gone

#### Scenario: A swap that fails
- **WHEN** binding the new page of a back traversal throws, with and without a view transition
- **THEN** `back` is set, and removed with the transition or after the frames

#### Scenario: A transition the browser refuses
- **WHEN** the browser refuses both forms of `startViewTransition`
- **THEN** the page is swapped under `forward`, which is gone after two animation frames

#### Scenario: A skipped transition
- **WHEN** a navigation's view transition is skipped, before its update or during the animation
- **THEN** the attribute is removed

#### Scenario: A traversal the browser animated
- **WHEN** a visitor swipes back on a page that opted in and the browser animated the traversal itself
- **THEN** no view transition is started, the swap holds `back`, and it is gone after two animation frames

#### Scenario: The page region alone
- **WHEN** a navigation replaces the page region and leaves the layouts
- **THEN** the attribute is `forward` and is removed

#### Scenario: A move of a render key
- **WHEN** a render key's signal is `Set` in the visitor's handler, then by a script, and each moves the page to the address with the key written
- **THEN** the attribute is never set

#### Scenario: URL state the browser follows
- **WHEN** a visitor follows a link that changes only URL state the browser follows, and goes back
- **THEN** the page shows each state without a request and the attribute is never set

#### Scenario: Kept by the leave guard
- **WHEN** the leave guard asks about a link and the visitor stays
- **THEN** nothing is requested and the attribute is never set

#### Scenario: A shard's update
- **WHEN** a shard renders again, with and without `data-templstack-transition` around it
- **THEN** the attribute is never set

### Requirement: A navigation the page cancelled is left alone
Under the Navigation API, a navigation that a `navigate` listener of the page,
added before the runtime's, cancelled SHALL be left alone on every path: the
runtime SHALL NOT intercept it or start one of its own in its place, SHALL begin
nothing for it (no pending mark, request, question, change of URL state or
document load), a back or forward included, and SHALL NOT count it as a newer
navigation. A navigation under way that the browser aborted for it SHALL be
treated as one the visitor stopped.

#### Scenario: A cancelled link
- **WHEN** the page's `navigate` listener cancels the navigation of a link, plain or with `data-templstack-replace`, whose click the document also stops
- **THEN** it is not intercepted, no pending mark is set, nothing is requested and the history is unchanged (`browser/test/stoppedEventsMore.test.mjs`: `api: a link whose navigation the page's own navigate listener cancelled is not followed`, and `api: a replacing link ...`)

#### Scenario: A cancelled back
- **WHEN** the page's `navigate` listener cancels a back to an entry of the page on screen whose URL state differs, or to an entry that would load as a document
- **THEN** it is not intercepted, and the history, the page, its URL state, the requests and the loads are unchanged (`stoppedEventsMore.test.mjs`: `api: a back to an entry of the page on screen the page's own navigate listener cancelled is left alone`, and `api: a back to an entry that loads as a document ...`)

#### Scenario: A cancelled navigation after a pending back
- **WHEN** a back is pending and the page's `navigate` listener cancels the navigation of a link clicked meanwhile
- **THEN** the page the address shows is loaded, as after Stop (`stoppedEventsMore.test.mjs`: `api: a pending back that a navigation the page cancelled aborted loads the page the address shows, as after Stop`)

### Requirement: A navigation the runtime cancels takes no one's place
Under the Navigation API, a navigation the runtime itself cancels, because the
visitor refused a leave guard's question or because it starts its own in its
place, SHALL NOT count as a newer navigation. When the browser aborted a
navigation under way for one so cancelled at a refused question, the runtime
SHALL load the page the address shows if the address had already moved to a page
that is not on screen, as after Stop, and SHALL load nothing if the address had
not moved. A link that ends later, also at a layout's guard, is in "A navigation
that ends during a pending back or forward".

The navigation the runtime starts in place of the browser's own SHALL count, as
SHALL every navigation that neither a listener of the page nor the runtime
cancelled, one left to the browser included.

Limit: a `navigate` listener of the page that cancels after the runtime's
listener ran leaves the page and the address and ends the pending mark, though
the leave guard has asked. Such a late cancel still counts, so a navigation
under way that the browser aborted for it is not loaded: after a back or
forward, the address and the page differ until the next navigation or a reload.

#### Scenario: A link refused during a pending back
- **WHEN** a back the browser did not let be cancelled waits for its page, a leave guard is true, and the visitor follows a link and refuses, with and without precommit handlers
- **THEN** the guard asked once, the entries and the current one are as the back left them, and the page the address shows is loaded (`browser/test/stoppedEventsMore.test.mjs`: `api: a pending back that a link the leave guard refused aborted loads the page the address shows`, and `api: without precommit: ...`)

#### Scenario: A replacing link refused during a pending back
- **WHEN** the same back is pending and the visitor refuses at a link with `data-templstack-replace` whose click the document stops, so the runtime cancels the browser's navigation and starts its own, with and without precommit handlers
- **THEN** the guard asked once, the history is unchanged and the page the address shows is loaded (`stoppedEventsMore.test.mjs`: `api: a pending back that a replacing link whose click was stopped the leave guard refused aborted loads the page the address shows`, and `api: without precommit: ...`)

#### Scenario: A forward refused during a pending back
- **WHEN** the same back is pending and the visitor refuses a forward to an entry that loads as a document, with and without precommit handlers
- **THEN** the guard asked once, the history is unchanged and the page the address shows is loaded (`stoppedEventsMore.test.mjs`: `api: a pending back that a forward that loads a document the leave guard refused aborted loads the page the address shows`, and `api: without precommit: ...`)

#### Scenario: A link refused during a redirect whose address has not moved
- **WHEN** with precommit handlers a redirect's navigation to another page waits for its page, a leave guard is true, and the visitor follows a link and refuses
- **THEN** the page and the address stay, nothing is loaded and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a pending redirect that a link the leave guard refused aborted leaves the page and its address`)

#### Scenario: A link refused during a redirect whose address has moved
- **WHEN** without precommit handlers a redirect's navigation has moved the address and waits for its page, a leave guard is true, and the visitor follows a link and refuses
- **THEN** the redirect's destination, which the address shows, is loaded and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: without precommit: a pending redirect that a link the leave guard refused aborted loads the page the address shows`)

#### Scenario: The runtime's own navigation takes the place
- **WHEN** a back is pending without precommit handlers, a link to the address of the entry it reached, its click stopped on the document, is started again by the runtime, and the visitor then stops that navigation
- **THEN** nothing is loaded when it takes the back's place, one entry is added, and after the stop the page the address shows is loaded (`stoppedEventsMore.test.mjs`: `api: a link started again during a pending back takes its place; stopped, the page the address shows loads`)

#### Scenario: A navigation left to the browser takes the place
- **WHEN** a back is pending and the visitor follows a link that loads as a document
- **THEN** the runtime loads nothing itself (`browser/test/navigate.api.test.mjs`: `a back or forward a newer navigation supersedes while its page is fetched loads nothing`, the `documentLink` case)

### Requirement: A navigation that ends during a pending back or forward
Under the Navigation API with precommit handlers, when a navigation in place
ends before it commits, because the visitor stopped it, its redirect's
destination was refused or the visitor refused a layout's leave guard, and no
newer navigation took its place, the runtime SHALL load the page the address
shows if the current entry is one a back or forward reached whose page is not on
screen, and SHALL otherwise load nothing and keep the page and its address.

A refusal at a leave guard refuses only the navigation it was asked for. A back
or forward that was not asked, because the browser did not let it be cancelled
or no guard was true yet, goes on: the runtime SHALL NOT ask again for the load
of its page, and the input the guard protects is lost.

Limit: under the Navigation API without precommit handlers, when a link that
replaces the entry aborted a pending back or forward and is then refused, by a
layout's leave guard or because its redirect's destination is refused, the
runtime SHALL restore the entry's address and SHALL NOT load its page: the
address and the page on screen differ until the next navigation or a reload.

Limit: under the History driver, a link that the page's own leave guard refuses
while a back or forward is pending SHALL NOT abort it, and the page of the entry
reached SHALL be shown. When a layout's leave guard refuses the link, or its
redirect's destination is refused, after the link aborted the pending back or
forward, the runtime SHALL load nothing: the address and the page on screen
differ until the next navigation or a reload.

#### Scenario: A link stopped during a pending back
- **WHEN** with precommit handlers a back the browser did not let be cancelled waits for its page, a link is followed and the visitor stops it before it commits
- **THEN** the page the address shows is loaded once, the history is as before the link and no pending mark is left (`browser/test/stoppedEventsMore.test.mjs`: `api: a pending back aborted by a link that the visitor stops before it commits loads the page the address shows`)

#### Scenario: A link redirected to a refused destination during a pending back
- **WHEN** with precommit handlers a back the browser did not let be cancelled waits for its page, a link is followed and it is redirected to a refused destination
- **THEN** the page the address shows is loaded once, the history is as before the link and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a pending back aborted by a link that is redirected to a refused destination before it commits loads the page the address shows`)

#### Scenario: A link a layout's guard refuses during a pending back
- **WHEN** with precommit handlers a back the browser did not let be cancelled waits for its page, a link is followed and the visitor refuses the question of a layout's guard
- **THEN** the guard asked once and the page the address shows is loaded once, the history is as before the link and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a pending back aborted by a link that a layout's guard refuses before it commits loads the page the address shows`)

#### Scenario: A link stopped with nothing pending
- **WHEN** with precommit handlers and no back or forward pending, a link is followed and the visitor stops it before it commits
- **THEN** nothing is loaded, the page and its address stay and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a link alone that the visitor stops before it commits loads nothing`)

#### Scenario: A link redirected to a refused destination with nothing pending
- **WHEN** with precommit handlers and no back or forward pending, a link is followed and it is redirected to a refused destination
- **THEN** nothing is loaded, the page and its address stay and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a link alone that is redirected to a refused destination before it commits loads nothing`)

#### Scenario: A link a layout's guard refuses with nothing pending
- **WHEN** with precommit handlers and no back or forward pending, a link is followed and the visitor refuses the question of a layout's guard
- **THEN** the guard asked once, nothing is loaded, the page and its address stay and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a link alone that a layout's guard refuses before it commits loads nothing`)

#### Scenario: Limit, a replacing link redirected to a refused destination without precommit handlers
- **WHEN** without precommit handlers a back waits for its page, a replacing link is followed and is redirected to a refused destination
- **THEN** the entry has its address again, nothing is loaded or requested anew and the page left stays on screen (`stoppedEventsMore.test.mjs`: `api: without precommit: limit: a pending back aborted by a replacing link that is redirected to a refused destination is not loaded: the address is its, the page the one left`)

#### Scenario: Limit, a replacing link a layout's guard refuses without precommit handlers
- **WHEN** without precommit handlers a back waits for its page, a replacing link is followed and the visitor refuses the question of a layout's guard
- **THEN** the guard asked once, the entry has its address again, nothing is loaded or requested anew and the page left stays on screen (`stoppedEventsMore.test.mjs`: `api: without precommit: limit: a pending back aborted by a replacing link that a layout's guard refuses is not loaded: the address is its, the page the one left`)

#### Scenario: The page's guard refuses a link under the History driver
- **WHEN** under the History driver a back is pending and the visitor refuses the question of the page's own guard at a link
- **THEN** the back's request is not aborted, its page is shown at its address and nothing is loaded as a document (`browser/test/navigate.regionBounds.test.mjs`: `history: a link followed during a pending back that the page's guard refuses lets the back show its page`)

#### Scenario: Limit, a layout's guard refuses a link under the History driver
- **WHEN** under the History driver a back is pending and the visitor refuses the question of a layout's guard, asked once a link's answer is there
- **THEN** the back's request was aborted, the address is the back's, the page left stays on screen and nothing is loaded (`navigate.regionBounds.test.mjs`: `history: a link followed during a pending back that a layout's guard refuses, limit: leaves the back's address over the page left`)

#### Scenario: Limit, a refused redirect of a link under the History driver
- **WHEN** under the History driver a back is pending and a link is redirected to a refused destination
- **THEN** the back's request was aborted, the address is the back's, the page left stays on screen and nothing is loaded (`navigate.regionBounds.test.mjs`: `history: a link followed during a pending back that is redirected to a refused destination, limit: leaves the back's address over the page left`)

### Requirement: A destination that declares a shadow root loads as a document
When what a navigation in place would place declares a shadow root
(`<template shadowrootmode>`), in its body or in its page region when that
alone is placed, the destination SHALL load as a document: only a document's
own parser attaches one. This SHALL hold whether the server or the page's view
rendered the destination, and for a page refresh. A view whose render declares
one SHALL fail as one that did not render, and the server's navigation of the
same address SHALL load the document. A shadow root declared in layouts that
stay on screen SHALL change nothing. An `ssr=false` page, a load of which shows
the browser's render and no other, SHALL be exempt: its boot, its view and the
server's whole page SHALL show it.

#### Scenario: In the page region
- **WHEN** a link's destination declares a shadow root in its page region
- **THEN** the destination loads as a document and nothing is swapped (`browser/test/navigate.regionBounds.test.mjs`: `a destination that declares a shadow root in its page region: loads as a document`)

#### Scenario: In layouts that replace those on screen
- **WHEN** the destination has another frame and its layouts declare a shadow root
- **THEN** the destination loads as a document (`navigate.regionBounds.test.mjs`: `a destination that declares a shadow root in layouts that replace those on screen: loads as a document`)

#### Scenario: In the layouts that stay
- **WHEN** the layouts on screen declare a shadow root and a link leads to a page of the same frame
- **THEN** the page region is shown in place (`navigate.regionBounds.test.mjs`: `a destination that declares a shadow root in the layouts that stay: is shown in place`)

#### Scenario: A view's render
- **WHEN** the view of a link's destination renders a shadow root, and so does the server's page
- **THEN** the server's navigation of the address is made once and the destination loads as a document (`browser/test/navigate.viewFallback.test.mjs`: `a view whose render declares a shadow root: the server navigation, which loads the document, once`)

#### Scenario: An ssr=false page
- **WHEN** an `ssr=false` page whose view declares a shadow root is loaded and a link then leads to another such page
- **THEN** the boot shows the first and the view shows the second, with no document load (`browser/test/bootView.shadow.test.mjs`: `an ssr=false page whose view declares a shadow root is shown by its boot, and by a link to it`)

#### Scenario: The server's whole page of an ssr=false page
- **WHEN** a link to an `ssr=false` page is answered by the server's whole page, which declares a shadow root
- **THEN** the page is shown in place (`bootView.shadow.test.mjs`: `the server's whole page of an ssr=false page that declares a shadow root is shown in place too`)

### Requirement: A document load the runtime starts asks every leave guard
While a leave guard is true, a `ui.Go` or `ui.Replace` that loads a document
SHALL first ask with `window.confirm`, asking every guard, the layouts'
included. That SHALL hold whatever the address, also for the address on screen
without its fragment on a page with URL state, where nothing but the fragment
differs. A redirect SHALL NOT be asked, and a move to a fragment of the page on
screen loads nothing and SHALL NOT be asked.

#### Scenario: The fragment dropped on a page with URL state
- **WHEN** a guard is true on `/form#x`, a page with URL state, a handler goes to `/form` and the visitor refuses, under both drivers
- **THEN** the guard asked once and nothing loads (`browser/test/navigate.guard.test.mjs`: `history: go from a fragment to the same URL without it asks on a page with URL state too`, and `api: ...`)

#### Scenario: A layout's guard before the go's document load
- **WHEN** a guard of a layout is true on `/a#x`, a handler goes to `/a` and the visitor refuses
- **THEN** the layout's question was asked and nothing loads (`browser/test/navigate.regionBounds.test.mjs`: `go from a fragment to the same URL without it asks the layout's guard before the document load`)

### Requirement: A navigation that never began leaves the next one asked
When the visitor accepted a leave guard's question for a `ui.Go` or
`ui.Replace` whose navigation a `navigate` listener of the page cancelled
before the runtime began it, or for a back or forward to an entry that loads a
document which such a listener cancelled after the runtime's, the next
navigation SHALL be asked again, also when the listener that cancelled wrote
the history itself. A navigation in place under way SHALL keep the answer.

#### Scenario: A go the page cancels
- **WHEN** a guard is true, a handler's `ui.Go` is accepted and a listener of the page cancels its navigation, and the visitor then follows a link
- **THEN** the guard asks again (`browser/test/navigate.guard.test.mjs`: `api: after a go whose navigation the page cancelled, the next navigation is asked`)

#### Scenario: An accepted back the page cancels
- **WHEN** a guard is true, the visitor accepts a back to an entry that loads a document, a later listener cancels it, and the visitor follows a link
- **THEN** the guard asks again (`navigate.guard.test.mjs`: `api: after an accepted back to an unknown entry that the page cancelled, the next navigation is asked`)

#### Scenario: A back cancelled and answered with a history write
- **WHEN** the listener that cancels the accepted back also calls `history.replaceState`, and the visitor follows a link
- **THEN** the guard asks again (`navigate.guard.test.mjs`: `api: after an accepted back that the page cancelled and answered with replaceState, the next navigation is asked`)
