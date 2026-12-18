## ADDED Requirements

### Requirement: The page mode words
`//templstack:page` SHALL take, besides at most one layout word (`root` or
`bare`), at most one page mode: `ssr=false` or `csr=false`, in any order
among the words. The words `ssr=true` and `csr=true` SHALL be refused with
`remove ssr=true: it is the default` (or `csr=true`); a word written twice
with `W is written twice: write it once`; both modes with `ssr=false with
csr=false: nothing would render the page; write one of them at most`; any
other word, and a second layout word, with `//templstack:page takes no word
or one of root, bare: //templstack:page root renders inside the root layout
only, //templstack:page bare with no layout above; and ssr=false or csr=false
for its mode`. `//templstack:layout` SHALL refuse a mode word with its own
message, `//templstack:layout takes no word or one of root, bare: ...`. The
generated handler SHALL list the marked routes in `TreeSpec.Modes` by
pattern, both of a page with an optional or rest parameter, with its tail and
without, and a tree without a marked page SHALL list none. Errors SHALL be
reported at the directive.

#### Scenario: A mode that is the default
- **WHEN** a page is marked `//templstack:page ssr=true` or `//templstack:page csr=true bare`
- **THEN** generation fails with `remove ssr=true: it is the default`, or `remove csr=true: it is the default`

#### Scenario: Both modes
- **WHEN** a page is marked `//templstack:page ssr=false csr=false`
- **THEN** generation fails with `ssr=false with csr=false: nothing would render the page; write one of them at most`

#### Scenario: A word twice
- **WHEN** a page is marked `//templstack:page csr=false csr=false`
- **THEN** generation fails with `csr=false is written twice: write it once`

#### Scenario: A word that is none
- **WHEN** a page is marked `//templstack:page ssr=no` or `//templstack:page root bare`
- **THEN** generation fails with the message that lists root, bare, ssr=false and csr=false

#### Scenario: A mode on a layout
- **WHEN** a layout is marked `//templstack:layout csr=false`
- **THEN** generation fails with `//templstack:layout takes no word or one of root, bare: ...`

#### Scenario: Marked routes
- **WHEN** the pages `bare ssr=false` with an optional section, `csr=false` and `ssr=false` are generated
- **THEN** `TreeSpec.Modes` lists `SSROff` for `/docs` and `/docs/{section}` and `CSROff` for the csr=false patterns, as the golden has them, and the handler calls `CheckModes(templstackTree)` first

### Requirement: A csr=false page is rendered on the server alone
A route marked `csr=false` SHALL render with no script element, no preload
link, no head or frame attribute, no signal table and no region comments, on
a document load and on a navigation, keeping the markup of its layouts and
page and its status. A navigation to it SHALL be answered without a head
attribute, so that the runtime loads it as a document, with the headers of a
page. The page SHALL have no view: it is not in the views `pages.js` names
even when the tree lists one and views are on, and its page data request SHALL
be answered 404 with `Cache-Control: no-store`, nothing of the page or of any
resource running, and no view navigation SHALL be taken. An error page a
`csr=false` page falls back to SHALL keep the runtime. A form's failed
submission to the route SHALL answer 422 with the full document, with no
runtime.

#### Scenario: No runtime
- **WHEN** a `csr=false` page in a layout is requested, as a document and as a navigation
- **THEN** the answer is 200 and holds none of `<script`, `modulepreload`, `data-templstack-`, `<!--ts=`, `<!--ts& `, `<!--/ts& `, and keeps the layout's stylesheet and navigation, the page's markup and `</html>`; the same page of another mode holds all of them

#### Scenario: A navigation to it
- **WHEN** the runtime's navigation requests a `csr=false` page
- **THEN** the answer carries no `data-templstack-head` and no frame digest, and the page header and `Vary: X-Templstack-Navigate`

#### Scenario: An error page
- **WHEN** a `csr=false` page fails and the application's error page answers
- **THEN** the answer is 500 with the error page and its `<script`

#### Scenario: No view
- **WHEN** a tree lists a view for a `csr=false` route and views are on
- **THEN** `pages.js` does not name it and the route's mode is `csr=false` and its view none; its page data request is answered 404, no-store, and no resource runs

#### Scenario: A failed form
- **WHEN** a form of a `csr=false` page fails validation
- **THEN** the answer is 422 with the page's error and no `<script`

### Requirement: An ssr=false page's document load
A `GET` or `HEAD` without `X-Templstack-Navigate` to a route marked `ssr=false`
that has a view the browser renders SHALL answer with the layouts and the
page region's comments with nothing inside, the page component never running,
the head carrying the `modulepreload` link of the page's view module, the
frame digest, the head digest and the status of the default page, a `HEAD`
as a `GET`. The link of a guarded view SHALL be written only for a request that
passed the whole chain of the view's group. A navigation, a prefetch, a view
navigation and a form post SHALL be answered with the page whole, the page
running once and no preload link written. A route with no registered view, or
whose view navigates through the server, SHALL be rendered whole.

#### Scenario: A document load
- **WHEN** an `ssr=false` page in a layout is requested with a view registered
- **THEN** the region holds nothing, the layout's markup and `<script type="module"` stand, the page's markup is absent, the page ran no time, the view's preload link is in the head, and the frame digest and the head digest equal those of the default page

#### Scenario: HEAD
- **WHEN** the same page is requested with `HEAD`
- **THEN** the answer equals the `GET`'s apart from its body, and the page ran no time

#### Scenario: A navigation
- **WHEN** the runtime's navigation requests the page
- **THEN** the answer equals the default page's navigation, the page ran once, and no `modulepreload` is in it

#### Scenario: No view to fill the region
- **WHEN** the route has no registered view, an unknown one, or a view that navigates through the server
- **THEN** the page is rendered whole, with its markup, and the page ran once

#### Scenario: A guarded view
- **WHEN** the view is behind a middleware chain, for a request that did not pass it and one that did
- **THEN** the preload link of the view is absent for the first and present for the second

#### Scenario: A failed form
- **WHEN** a form of an `ssr=false` page fails validation
- **THEN** the answer is 422 with the page rendered whole, its error shown, and a script element

### Requirement: Pages the browser renders at a document load
`pages.js` SHALL export `csr`, after `views`, the patterns of the tree's
`ssr=false` pages, sorted, and SHALL name the view of each such page and serve
its view module, its page data request and its view navigation also with
`ui.ServerNavigation(true)`; with `ui.ServerNavigation(false)` it names every
page's view as before, and `csr` stays the `ssr=false` pages. A tree without
an `ssr=false` page SHALL have the `pages.js`, the view modules and the build
value it had, with the default and with views on, and no `csr`. The page data
request and the view navigation of a marked route SHALL be answered with the
checks of every other, the endpoint's items with the page's chain once, and
a request to a route that is not marked, with the default, as before (405).

#### Scenario: pages.js lists the csr pages
- **WHEN** a tree has the pages `/legal` (`csr=false`), `/plain` and `/tool` (`ssr=false`)
- **THEN** with the default, `pages.js` ends `export const views = {"/tool":"VIEW"};` and `export const csr = ["/tool"];`; with `ServerNavigation(false)` it names `/plain` too

#### Scenario: No ssr=false page
- **WHEN** a tree has no `ssr=false` page
- **THEN** `pages.js` is byte for byte what it was, with the default and with views on, and holds no `csr`

#### Scenario: The browser renders
- **WHEN** the browser's renders are asked for `/tool`, `/plain` and `/legal` with the default
- **THEN** only `/tool` is rendered by the browser; `/plain` is with `ServerNavigation(false)`

#### Scenario: The page data request of a marked route
- **WHEN** the browser posts a page data request for `/posts/3` of an `ssr=false` route with the default
- **THEN** the answer is 200 with the items of the endpoints, no-store, the page ran no time and its chain ran once; the same route not marked is answered 405

#### Scenario: Its checks
- **WHEN** the request lacks the request header, is cross-site, of another build, not JSON, empty, names an unknown resource or a procedure, or one behind a chain the page's does not start with
- **THEN** it is answered 403, 403, 412, 415, 400, 400, 400, 400, and no resource runs; the page's middleware answers its own refusal; a resource behind the page's chain with its own chain is read behind both

#### Scenario: A view navigation to the page
- **WHEN** the browser posts a view navigation with the frame digest on screen to the marked route
- **THEN** the answer is 200 with `X-Templstack-View: 1` and the page's layouts around a region; the same route not marked is answered 405

### Requirement: CheckModes at start-up
The route handler SHALL call `CheckModes` once at start-up, after every
package registered its views, when its tree has an `ssr=false` page. It SHALL
panic, naming the route and the tree, with `ui: route PATTERN of tree PATH is
ssr=false, but WHY: nothing would fill its page region`, WHY being `it has no
registered view`, `its view navigates through the server: its reads are not
known before it renders`, `the tree's addresses end in a slash, which the
browser cannot tell from the server's`, or `int is narrower than 64 bits here,
so the browser cannot read its parameters`. A `csr=false` route needs none.
Registering a tree SHALL panic for a mode that is neither `csr=false` nor
`ssr=false`, and for a mode of a route that is no page of the tree.

#### Scenario: Pages the browser can render
- **WHEN** `CheckModes` runs over a tree with an `ssr=false` page that has a view, and one with a `csr=false` page that has none
- **THEN** it does not panic

#### Scenario: No view
- **WHEN** the `ssr=false` page's view is not registered
- **THEN** it panics naming `route /tool`, the tree, `ssr=false` and `no registered view`

#### Scenario: A view that navigates through the server
- **WHEN** the view's reads are not known before rendering
- **THEN** it panics naming `route /tool` and `navigates through the server`

#### Scenario: A slash tree
- **WHEN** the tree's addresses end in a slash
- **THEN** it panics naming `route /tool` and `end in a slash`

#### Scenario: A mode that is none, a route that is no page
- **WHEN** a tree is registered with the mode `ssr=true`, or with a mode for a route that is no page
- **THEN** registration panics naming the mode and the route

### Requirement: The boot of an ssr=false page
When a document's page region is empty and the pattern of its URL is one of
`pages.js`'s `csr`, the runtime SHALL render the page by the view navigation
of the URL in place, without its fragment: the view module, the reads with the
URL's parameters and query, one page data request, the render, the swap and
the bind, before the page is ready. The runtime SHALL load the boot only for
such a document. A page that `csr` does not name, a region with content and a
page list without `csr` SHALL be left alone. A view that throws, a module that
fails to load, or a boot module that fails to load SHALL end in the server
navigation of the same URL, which answers the page whole. A read the server
answers with the full page SHALL show it as the server's. A boot whose
navigation ended in a document load SHALL mark the URL in the tab's session
storage; the next document's boot of that URL SHALL render nothing and forget the
mark, so that no loop forms. A fragment of the URL SHALL
stay in the address, be restored once the page is bound, and be scrolled to
once; a fragment naming no element stays in the address and scrolls nowhere;
a boot without one scrolls nowhere; the server navigation's fallback keeps it
too.

#### Scenario: The page renders in the browser
- **WHEN** a document with an empty region of a pattern `csr` lists is booted
- **THEN** one page data request is sent, the view is bound in the region and nothing more is fetched

#### Scenario: Pages left alone
- **WHEN** the pattern is not in `csr`
- **THEN** the boot sends no request and renders nothing

#### Scenario: A view that throws
- **WHEN** the view throws, or its module fails to load
- **THEN** the server navigation of the same URL is followed

#### Scenario: A page the server answers whole
- **WHEN** a read is answered with the full page
- **THEN** the page is shown as the server's

#### Scenario: No loop
- **WHEN** a boot's fallback became a document load, and the next document of the URL boots
- **THEN** the second boot sends no page request and loads no document, and the mark is gone, so that the boot after it tries again

#### Scenario: A fragment
- **WHEN** the URL has a fragment that names an element
- **THEN** the address keeps it, and the page scrolls to the element once the region is bound

#### Scenario: A boot module that fails
- **WHEN** `bootView.js` fails to load for an empty region of a csr page
- **THEN** the runtime follows the server navigation of the same URL

#### Scenario: The runtime loads the boot only when needed
- **WHEN** the region is empty and the page list names csr pages, or the region has content, or the list has no csr
- **THEN** the boot loads in the first case only
