# Spec Delta

## Purpose

Lets a visitor move between pages of an application without the browser
loading a new document, while every link keeps working without JavaScript.

## ADDED Requirements

### Requirement: Links that navigate in place
A click on a same-origin `http` or `https` link whose path matches a page of
the application SHALL fetch the destination and replace the document's title
and body with the destination's, without a document load and with nothing
written on the link. The new page's bindings SHALL work as after a normal
load. The address bar SHALL show the destination and a history entry SHALL
be added.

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
`/_templstack/pages.js`, whose patterns and registration the `routing` capability
specifies (requirement "Page list for client navigation"). A link SHALL be
a page of the application when its path matches a pattern; a parameter
segment SHALL match any non-empty segment.

#### Scenario: Parameter value the server refuses
- **WHEN** `/posts/{}` is in the list and a visitor clicks a link to `/posts/abc` for a page with an integer parameter
- **THEN** the destination is fetched and the server's not-found page is shown in place

#### Scenario: Unknown path
- **WHEN** a visitor clicks a link to `/nothing-here`, which matches no pattern
- **THEN** the browser loads it as a document and shows the server's not-found page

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
the expression module and the page list. It SHALL be the same for every page
of one build and across restarts, and SHALL change when any of them changes.
A registration made after pages were served SHALL change it, so it always
names what the browser would load. The framework's script element SHALL carry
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

### Requirement: The page header
A response whose body is a page rendered by the framework SHALL carry
`X-Templstack-Page: BUILD`, whatever its status: a page (200), a page that used
`ui.NotFound` (404), and the error page (404 or 500). A page an
application renders itself through the framework, such as
`ui.Page(ui.NotFound(nil))`, SHALL carry it too. It SHALL be sent only for
`GET` and `HEAD`.

#### Scenario: Page and not-found page
- **WHEN** `GET /` renders with status 200 and a page renders `ui.NotFound(...)` with status 404
- **THEN** both responses carry `X-Templstack-Page` with the build value the script element announces

#### Scenario: Error page
- **WHEN** the error page renders for a path that names no page (404) and for a failed page (500)
- **THEN** both responses carry `X-Templstack-Page` with the build value the script element announces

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

### Requirement: What does not carry the page header
Nothing but a rendered page SHALL carry the header: not a plain answer
(the plain 404 of a tree without an error page, the plain 500 of a page that
fails without an error page or of an error page that fails), not
the framework's files and endpoints, not another handler's response.

#### Scenario: Another handler
- **WHEN** a path matched by a page pattern is served by another handler
- **THEN** its response carries no `X-Templstack-Page`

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
by a link, such as those of scripts, SHALL stay with the browser.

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
names. After parsing, every `noscript` element in the HTML namespace SHALL be
removed from the page, since with scripting on its content is never shown. An
SVG or MathML element of that name SHALL stay.

#### Scenario: noscript in the body
- **WHEN** a listed page has a `noscript` element in its body
- **THEN** it is not in the swapped body

#### Scenario: SVG element named noscript
- **WHEN** a listed page has an SVG element named `noscript`
- **THEN** it stays in the swapped body

#### Scenario: noscript in the head
- **WHEN** a listed page has `<noscript><img src="/pixel.gif"></noscript>` in its head and a visitor follows a link to it
- **THEN** the page is shown in place and `/pixel.gif` is not requested

### Requirement: Base target
A `<base target>` of the document SHALL count for a link without its own
`target`: a target other than `_self` means a normal load.

#### Scenario: Base target blank
- **WHEN** the page has `<base target="_blank">` and a visitor clicks a link to a listed page without a `target`
- **THEN** the browser handles it as a link with `target="_blank"`

### Requirement: Fallback to a document load
When the destination cannot be shown in place, the browser SHALL load it as a
normal document. This applies to a network failure, a response that is not
HTML, and a response that was redirected to another origin. A response with
an error status that is HTML SHALL be shown in place.

#### Scenario: Not HTML
- **WHEN** a link to a listed page answers with a file download
- **THEN** the browser handles it as a normal navigation

#### Scenario: Not-found page of a listed pattern
- **WHEN** a link matches a listed pattern and the server answers with an HTML 404 page
- **THEN** that page is shown in place and the address is the link's URL

### Requirement: History and scroll
Back and forward SHALL show the earlier page in place. A new navigation SHALL
scroll to the top, or to the element named by the URL's fragment. Going back
or forward SHALL restore the scroll position the page had when it was left.

#### Scenario: Back
- **WHEN** a visitor follows a link to a listed page and then goes back
- **THEN** the first page is shown again without a document load, at its earlier scroll position

### Requirement: Prefetch
Fetching ahead SHALL be off by default. The nearest element among a link and
its ancestors that carries `data-templstack-preload` SHALL decide: `hover` fetches
the destination when the pointer rests on the link for a short moment and on
touch start, and `off` turns it off below. Only links that would be followed
in place SHALL be fetched ahead. A fetched destination SHALL be used for a
click within 30 seconds, and nothing SHALL be fetched ahead when the visitor
asked to save data.

#### Scenario: Hover without the attribute
- **WHEN** the pointer rests on a link to a listed page with no `data-templstack-preload` on it or its ancestors
- **THEN** nothing is requested until the click

#### Scenario: Hover with preload
- **WHEN** the pointer rests on a link to a listed page inside `<nav data-templstack-preload="hover">` and the visitor then clicks it
- **THEN** the destination is requested once, before the click

#### Scenario: Turned off below
- **WHEN** that link carries `data-templstack-preload="off"`
- **THEN** nothing is requested until the click

### Requirement: Latest navigation wins
When a visitor starts a second navigation before the first has finished, the
first SHALL be abandoned and only the second destination SHALL be shown.

#### Scenario: Two quick clicks
- **WHEN** a visitor clicks one link to a listed page and immediately another
- **THEN** the page ends on the second destination

### Requirement: Link to the page already shown
A click on a link to a listed page whose URL equals the current URL and has no
fragment SHALL load that page again in place and replace the current history
entry instead of adding one.

#### Scenario: Same URL twice
- **WHEN** a visitor on `/about` clicks a link to a listed page to `/about` and then goes back
- **THEN** the page is loaded again in place, history holds one entry for `/about`, and going back shows the page visited before `/about`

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
A navigation SHALL copy the attributes of the destination's `html` element to
the current one and remove those the destination lacks, except attributes
starting with `data-ts-` and the runtime's own mark, which SHALL be neither
copied nor removed. Bindings on the `html` element SHALL NOT be supported.

#### Scenario: Language attribute
- **WHEN** a visitor navigates in place from a page with `<html lang="en">` to one with `<html lang="pt">`
- **THEN** the `html` element has `lang="pt"`

#### Scenario: Binding marker on the html element
- **WHEN** the destination's `html` element carries an attribute starting with `data-ts-`
- **THEN** that attribute is not copied to the current `html` element

### Requirement: Same behavior with and without the Navigation API
Every requirement of this capability SHALL hold in the same way whether the
browser offers navigation interception through the Navigation API or only
the History API. The runtime SHALL use the Navigation API where the browser
offers interception and the History API otherwise.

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
its own member `templstack` to a plain-object state, and write nothing into any
other state; applications SHALL NOT use that member.

#### Scenario: Plain-object state
- **WHEN** the application set the state `{ tab: 2 }` on an entry and the framework records its position there
- **THEN** the state is `{ tab: 2, templstack: ... }` and `tab` is unchanged

#### Scenario: State that cannot hold the member
- **WHEN** the application's state for an entry is a string or `null`
- **THEN** the framework leaves it as it is and treats the entry as the application's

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
A link inside a shadow root SHALL be left to the browser.

#### Scenario: Link in a shadow root
- **WHEN** a visitor clicks a link to a listed page inside a shadow root
- **THEN** the browser loads it as a document

### Requirement: Area and SVG links
`area` links and links inside SVG SHALL be followed in place like any other
link to a listed page.

#### Scenario: Image map
- **WHEN** a visitor clicks an `area` element whose `href` is a listed page
- **THEN** the page is shown in place

### Requirement: Redirects are never shown in place
The runtime SHALL fetch pages without following redirects, so a destination
that answers with any redirect SHALL load as a document, with or without a
hover first.

#### Scenario: Redirect to another listed page
- **WHEN** a link to `/old` is answered by a redirect to `/new` within the origin
- **THEN** the runtime does not follow it and `/old` loads as a document, which ends on `/new`

#### Scenario: Redirect after a hover
- **WHEN** a visitor hovers a link whose destination redirects and then clicks it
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
`{url, driver}` SHALL fire on the document.

#### Scenario: Request header
- **WHEN** a link is followed in place
- **THEN** the request carries `X-Templstack-Navigate: 1`

#### Scenario: Event after the swap
- **WHEN** a page was shown in place
- **THEN** `templstack:navigate` fired on the document with the page's URL and the name of the driver

### Requirement: Back and forward fetch again
Going back or forward SHALL fetch the page again, so state in the page starts
fresh.

#### Scenario: State after back
- **WHEN** a visitor raises a counter, follows a link and goes back
- **THEN** the counter shows the value the server rendered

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
A fetched-ahead destination that redirected SHALL be remembered as loading as
a document for the lifetime of fetched-ahead pages, so a hover followed by a
click costs one request by the runtime and the document load, not a second
request by the runtime.

#### Scenario: Hover then click on a redirecting link
- **WHEN** a visitor hovers a link whose destination redirects and then clicks it
- **THEN** the runtime made one request for it and the document load follows without another

### Requirement: Which meta and link elements count
A `meta` element SHALL be left out of the digest only when it has no
`http-equiv` and every `name`, `property` and `itemprop` it carries is
descriptive. A `link` SHALL count when its `rel` holds `stylesheet`, it has
`as="style"`, or it carries an event attribute. The render's token SHALL
never enter the digest, so a reactive attribute on a head element does not
change it. A head the scanner cannot read SHALL still give equal digests for
equal pages.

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
