# page-modes Specification

## Purpose

TBD - created by archiving change page-modes. Update Purpose after archive.

## Requirements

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
page; when the request names the head on screen in `X-Templstack-Head` and the
page rendered with 200, the answer SHALL be the short answer of capability
`flash-messages` ("A flash survives a navigation shown as a document"), `204 No
Content`, which the runtime loads as a document too. The page SHALL have no view:
it is not in the views `pages.js` names even when the tree lists one and views are on, and its page data request SHALL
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

#### Scenario: A navigation to it naming the head on screen
- **WHEN** the runtime's navigation requests a `csr=false` page and names a head digest in `X-Templstack-Head`
- **THEN** the page renders once and the answer is a 204 with no body, `X-Templstack-Page` and `Cache-Control: no-store` (`ui` `TestCSRFalseNavigationIsADocument`)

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
known before it renders`, or `int is narrower than 64 bits here, so the
browser cannot read its parameters`. A `csr=false` route needs none. A tree
whose addresses end in a slash SHALL NOT be a reason. Registering a tree
SHALL panic for a mode that is neither `csr=false` nor `ssr=false`, and for a
mode of a route that is no page of the tree.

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
- **WHEN** the tree's addresses end in a slash and its `ssr=false` page has a view that navigates
- **THEN** it does not panic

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

### Requirement: An ssr=false page needs a view that navigates in the browser
The generator SHALL report, as an error at the page's template, an
`ssr=false` page whose view does not exist (`ssr=false page: the browser
renders its first load, but it has no view: it WHY (at FILE:L:C); make it
renderable in the browser or remove ssr=false`) or whose view navigates
through the server (`ssr=false page: the browser renders its first load, but
its view navigates through the server: it WHY (at FILE:L:C); make its reads
known before rendering or remove ssr=false`), WHY the construct the page
check names. A page with `//templstack:server` SHALL be left to the routes
generator's error.

#### Scenario: No view
- **WHEN** an `ssr=false` page writes a `<script>` element
- **THEN** generation fails at the template with `ssr=false page: the browser renders its first load, but it has no view: it writes a <script> element (at page.templ:14:2); make it renderable in the browser or remove ssr=false`

#### Scenario: A view that navigates through the server
- **WHEN** an `ssr=false` page reads a resource inside an `if` over a state
- **THEN** generation fails at the template with `ssr=false page: the browser renders its first load, but its view navigates through the server: it reads count in a branch (at page.templ:23:8); make its reads known before rendering or remove ssr=false`

#### Scenario: A page that qualifies
- **WHEN** an `ssr=false` page holds a paragraph
- **THEN** it has a view that navigates and `-explain` says `CSR, ssr=false: the browser renders the first load`

### Requirement: A csr=false page has no view and runs nothing that needs the runtime
The page check SHALL give a `csr=false` page no view and the verdict stop
`csr=false: the page loads no runtime`. The generator SHALL report, as an
error at its call, each construct of the page and of the components it calls,
each followed once, that only the runtime makes work: `State`, `LiveState`,
`Derived`, `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader`,
`Snapshot`, `Effect`, `Keep`,
`Ref`, `ConfirmLeave`, `Bind`, `BindGroup`, `BindAt` and `BindField` of
package `rx`, any function of package `on`, a shard placed with `Defer` or
`Lazy`, and a shard declared with `ui.Live`, `ui.Every` or `ui.Debounce` placed
with `Component`, as `csr=false page: X needs the browser runtime, which this
page does not load`, X naming the construct (`on.Click`, `later.Defer`, `the
shard live, with Live, Every or Debounce,`). A component of the page's package
SHALL be reported at its own file and line. A component of another package of
the module that has such a construct, or calls a component that has one, in
that package or in a third, SHALL be reported at the call in the page as
`csr=false page: calls PKG.NAME, which uses X (at FILE:L:C): it needs the
browser runtime, which this page does not load`, the place relative to the
module's root. A component called by two `csr=false` pages SHALL be reported
once. The generator SHALL refuse what it cannot look into, as an error at the
call, since a handler there would never run: a shard whose declaration it
cannot read (built by a call, its options spread), as `csr=false page: the
options of the shard S cannot be read here: declare it as var S =
ui.NewShardN(NAME, fn, options…) so a page without the runtime can be
checked`; a call of a Go function that returns a component (`templ.Component`, or any
type that implements it: `templ.ComponentFunc`, a pointer to a named type with a
`Render` method), `templ.Attributes`, `templ.Attributer` or a type of package
`rx`, as
`csr=false page: F is written in Go and returns T, which a page without the
runtime cannot check: write it in the template, or remove csr=false`, also
when a component of another package calls it, as `calls PKG.NAME, which calls
F, which is written in Go and returns T (at FILE:L:C): a page without the
runtime cannot check it: write it in the template, or remove csr=false`.
Resources, `Query` read by `Get`, forms, `ui.Head`, `templ.Raw`, a shard placed
with `Component` and no words, a component of another package that needs
nothing, and a Go function that returns a plain value SHALL be no error, and
layouts SHALL not be checked.

#### Scenario: Constructs of the runtime
- **WHEN** a `csr=false` page declares `State`, writes `on.Click(...)` and `Keep()`, and places `later.Defer(nil)` and `live.Component()`, `live` declared with `ui.Every`
- **THEN** generation fails at each call with `csr=false page: State needs the browser runtime, which this page does not load`, and the same for `on.Click`, `Keep`, `later.Defer` and `the shard live, with Live, Every or Debounce,`

#### Scenario: A component of the page's package
- **WHEN** two `csr=false` pages call a component that declares `LocalStorage` and writes `Bind(v)`
- **THEN** each of the two calls is reported once, at the component's file and line

#### Scenario: What works without it
- **WHEN** a `csr=false` page reads `Query` with `Get`, reads a resource, calls `ui.Head` and places `later.Component()`
- **THEN** no error is reported for them, and `-explain` says `SSR, csr=false: no runtime`

#### Scenario: A component of another package
- **WHEN** a `csr=false` page calls `kit.Counter` (a handler of its own), `kit.Card` (which calls `Counter` of its package after plain markup), `kit.Mounted` (which calls `deep.Deep` of a third package, with `on.Mount`), `kit.Framed` (which calls `Badge`, written in Go and returning a `templ.Component`) and `kit.Plain` (plain markup and a component of a third package that needs nothing), in a run of the three packages and in a run of the page's alone
- **THEN** each of the first four calls is an error at its line, `csr=false page: calls kit.Counter, which uses State (at …/kit/kit.templ:18:10): it needs the browser runtime, which this page does not load` and its likes naming the construct and its place, and `kit.Plain` is no error

#### Scenario: A Go function that returns a component
- **WHEN** a `csr=false` page calls `kit.Badge()`, a function written in Go that returns a `templ.Component`, and `@templ.Raw("<i>raw</i>")`
- **THEN** generation fails at `kit.Badge` with `csr=false page: kit.Badge is written in Go and returns templ.Component, which a page without the runtime cannot check: write it in the template, or remove csr=false`, and `templ.Raw` is no error

#### Scenario: A Go function that returns a concrete component
- **WHEN** a `csr=false` page calls a Go function that returns `templ.Component`, one that returns `templ.ComponentFunc`, one that returns a pointer to a named type with a `Render` method, and a template by name
- **THEN** the first three are each an error at their call, `csr=false page: iface is written in Go and returns templ.Component, which a page without the runtime cannot check: write it in the template, or remove csr=false`, and its likes naming `templ.ComponentFunc` and `*nojsgocalls.Card`, at 7:3, 14:3 and 21:3, and the template called by name is no error (`internal/templgen` `TestNoRuntimeGoCallsConcrete`)

#### Scenario: What a Go function returns
- **WHEN** a `csr=false` page calls Go functions that return `rx.Signal[int]`, `templ.Attributer` (also made by a function value), `templ.Attributes` and `templ.Component`, one that returns a string, and places a shard built by a function call and one declared with spread options
- **THEN** each of those but the string is an error at its call with the message above naming the function and the type, each shard with `csr=false page: the options of the shard built cannot be read here: declare it as var built = ui.NewShardN(NAME, fn, options…) so a page without the runtime can be checked`, and the string function is no error

#### Scenario: Broadcast and Leader
- **WHEN** a `csr=false` page declares `Broadcast`, and another `Leader`
- **THEN** generation fails at each with `csr=false page: Broadcast needs the browser runtime, which this page does not load`, and the same for `Leader` (`internal/templgen` `TestNoRuntimeRefused`, `testdata/gapsnojs/refused/broadcast.templ`, `leader.templ`)

### Requirement: A page does not write the document
The generator SHALL report, as an error at the element, each `<!DOCTYPE>`
and each `html`, `head` and `body` element of a page template and of an error
page template (`//templstack:error`), whatever its mode and also when it is
`bare`, also among the nodes of an `if`, a `for` or a `switch`: `pages do not
write the document: the root layout or the framework's default document writes
it; remove <!DOCTYPE>, <html>, <head> and <body> and set the title with
ui.Head`. A page marked `bare` SHALL have this text followed by `; the old
//templstack:page bare is a page without a layout, whose document the framework
writes with its scripts: for a page without the runtime write
//templstack:page csr=false`. A call of a component of the module that writes
one of them, in the page's package or in another package of the module, SHALL
be an error at the call, `calls NAME, which writes a doctype (at PLACE): ` and
the message above, PLACE naming the first part the callee writes (from the
module's root for another package), also when the callee reaches it through
components of its own. A template that is no page SHALL be no error.

#### Scenario: A bare page that writes the document
- **WHEN** a `//templstack:page bare` template writes `<!DOCTYPE html>` and `<html><body>…</body></html>`
- **THEN** generation fails at the doctype and at `<html>` with the message and the sentence about `bare`

#### Scenario: A head in an if
- **WHEN** a page writes `<head>` inside an `if` and `<body>` after it
- **THEN** each is reported

#### Scenario: A component that is no page
- **WHEN** a template without `//templstack:page` writes `<!DOCTYPE html><html></html>`
- **THEN** no error is reported

#### Scenario: A component of the page's package
- **WHEN** a page marked `bare` calls `frame()`, which writes a doctype
- **THEN** generation fails at the call with `calls frame, which writes a doctype (at page.templ:37:2): pages do not write the document: ...` followed by the sentence about `bare`; an error page that calls it has the message without the sentence

#### Scenario: A component of another package
- **WHEN** a page calls `shell.Document()` of another package of the module, which writes a doctype, and `shell.Plain()`, which writes nothing of the document
- **THEN** generation fails at the call of `shell.Document` alone, with the callee's place `internal/templgen/testdata/pagedocs/shell/shell.templ:5:2`

#### Scenario: An error page
- **WHEN** an error page writes `<html>` and calls `frame()`, which writes a doctype
- **THEN** each is an error as for a page, at the element and at the call

### Requirement: An ssr=false page in a slash tree
An `ssr=false` page MAY be in a tree whose addresses end in a slash. With the
default `ui.ServerNavigation(true)`, `pages.js` of such a tree SHALL name the
views of its `ssr=false` pages, say that its addresses end in a slash and
list the pages in `csr`.

#### Scenario: The list
- **WHEN** a slash tree has the pages `/a` and `/tool`, the second marked `ssr=false`, and views are off
- **THEN** `pages.js` is the page list, `export const views` naming `/tool` alone, `export const slash = true;` and `export const csr = ["/tool"];`, in that order

### Requirement: A csr=false page and the handles of its components
A `csr=false` page SHALL accept a component that reads a procedure, a form or a
resource of its package as a hidden handle when nothing the component does with
it needs the runtime: `Pending()`, `Error`, a form's `Attrs` and `Field` render
on the server. A handler of the component that calls the procedure SHALL be
an error at the handler, `csr=false page: on.Click needs the browser runtime,
which this page does not load`.

#### Scenario: Rendered by the server alone
- **WHEN** a `csr=false` page calls a component whose form reads `signup.Attrs()`, `signup.Field("Name")` and `save.Pending()`
- **THEN** generation reports no error and the page's verdict is `csr=false: the page loads no runtime`

#### Scenario: A handler that calls the procedure
- **WHEN** a `csr=false` page calls a component whose button has `on.Click(func() { _ = save.Call() })`
- **THEN** generation fails at `on.Click` with `csr=false page: on.Click needs the browser runtime, which this page does not load`

### Requirement: A page does not call ui.Styles or ui.Scripts
The generator SHALL report, as an error at the call, a call of `ui.Styles` or
`ui.Scripts` in a page template or an error page template, also among the
nodes of an `if`, a `for` or a `switch`: `calls ui.Styles, which the layout or
the framework's document writes: remove it`. A call of a component of the module
that calls one of them, in the page's package or in another, SHALL be an error
at the call, `calls NAME, which calls ui.Scripts (at PLACE): the layout or the
framework's document writes it: remove it`.

#### Scenario: Itself and through a component
- **WHEN** a page writes `@ui.Styles()` and `@scripts()`, `scripts` a component that writes `@ui.Scripts()` in a `div`
- **THEN** generation fails at the first call with `calls ui.Styles, which the layout or the framework's document writes: remove it` and at the second with `calls scripts, which calls ui.Scripts (at page.templ:51:4): the layout or the framework's document writes it: remove it`

### Requirement: A csr=false page refuses values it cannot check
A `csr=false` page SHALL refuse every component and every set of attributes
that reaches it without a call, whose origin the generator cannot read: a
component held in a package variable (`@banner`), in a field of a struct
(`@box.Body`), or in a parameter of a component (`@body`), a component being a
value of any type that implements `templ.Component` (the interface,
`templ.ComponentFunc`, and a named type whose `Render` has a pointer receiver
too), and attributes spread
from a variable or a parameter (`{ extra... }`, `{ attrs... }`), each as an error
at the use: `csr=false page: X is a component value the generator cannot check:
call the component by name, or remove csr=false` and `csr=false page: X are
attributes the generator cannot check: write them in the template, or remove
csr=false`. A component called by name, with children, `templ.NopComponent` and
a `templ.Attributes` literal SHALL pass.

#### Scenario: Each value
- **WHEN** a `csr=false` page renders a package variable, a struct field, a component's parameter, and spreads attributes from a package variable and from a parameter
- **THEN** each file has one error, at 7:3, 7:3, 12:4, 7:7 and 11:12, with the message above (`internal/templgen` `TestNoRuntimeValues`)

#### Scenario: Components of a concrete type
- **WHEN** a `csr=false` page renders a package variable of type `templ.ComponentFunc`, a package variable of a named type whose `Render` has a pointer receiver, a field of type `templ.ComponentFunc` of a struct, and spreads a variable of a type of its own that provides attributes
- **THEN** each is an error at its use with the message above, at 12:3 for the function variable, and at 7:3, 14:3 and 21:7 for the others, and a template called by name beside them is no error (`internal/templgen` `TestNoRuntimeFuncValue`, `TestNoRuntimeConcreteValues`)

#### Scenario: What passes
- **WHEN** a `csr=false` page calls components by name, with children, renders `templ.NopComponent` and spreads an attributes literal
- **THEN** it has no error and its stop is the page's `csr=false` stop (`internal/templgen` `TestNoRuntimeValuesRead`)

### Requirement: A csr=false page is checked whatever marks it
The check of what a `csr=false` page needs from the runtime SHALL run for every
`csr=false` page, also one marked `//templstack:server`, by itself or by its
package, and also in a package outside every route tree, whose route check of
the page modes would otherwise be the only refusal of the two together.

#### Scenario: A marked package outside a tree
- **WHEN** a package marked `//templstack:server` has a `csr=false` page that calls `State`
- **THEN** generation fails with one error at the call, `counter.templ:12:10: csr=false page: ...` naming `State` (`internal/templgen` `TestNoRuntimeMarkedPackage`)

### Requirement: A csr=false page refuses values behind calls and literals
The refusal of values a `csr=false` page cannot check SHALL also cover a
component or attributes that reach the page through a function of templ
(`templ.Join`, `templ.WithChildren`), a conversion (`templ.Component(x)`,
`templ.ComponentFunc(f)`) of a package variable or of a Go function, a literal
of a component type written in Go (`Wrap{Body: banner}`), and attributes of a
type of the application that implements `templ.Attributer`, from a Go function
and in a literal, each with the messages of "A csr=false page refuses values
it cannot check". What the check reads (a component called by name) SHALL have
no error.

#### Scenario: Each value behind a call
- **WHEN** a `csr=false` page renders `@templ.Join(banner)`, `templ.WithChildren(ctx, banner)`, `@templ.Component(banner)`, `@templ.ComponentFunc(render)`, `@Wrap{Body: banner}`, attributes of a Go function that returns an `Attributer` of the package, and `held{…}` in a literal
- **THEN** the errors are `csr=false page: banner is a component value the generator cannot check: call the component by name, or remove csr=false` (at 7:14, 7:35, 7:19), the same for `render` (7:23) and `Wrap{…}` (7:3), `csr=false page: custom is written in Go and returns nojscalls.held, which a page without the runtime cannot check: write it in the template, or remove csr=false` (8:7) and `csr=false page: held{…} are attributes the generator cannot check: write them in the template, or remove csr=false` (8:7); the file that reads only what the check reads has none (`internal/templgen` `TestNoRuntimeValuesThroughCalls`)

### Requirement: A csr=false page's head has no region comments
`ui.Head` of a `csr=false` page SHALL merge the head's elements at the end of
the head without `<!--ts^ TOKEN-->` and `<!--/ts^ TOKEN-->` around them, under a
layout and in the framework's default document: only the runtime reads them,
and the page carries no script and no `data-templstack-` attribute. The same
page in the default mode SHALL have them.

#### Scenario: Title of a csr=false page
- **WHEN** a page sets `<title>T</title>` with `ui.Head` under a layout and in the default document, in the default mode and with `csr=false`
- **THEN** the default mode has the region comments; with `csr=false` the body holds no region comment, no `<script` and no `data-templstack-`, and holds `<title>T</title></head>` and the page (`ui` `TestCSRFalseHeadWritesNoRegionComments`)

### Requirement: The boot of an ssr=false page takes its address as it is
The boot of an `ssr=false` page, and the fallback of the runtime when
`bootView.js` does not load, SHALL give the navigation the page's own address
as a URL of the page's origin, a path the runtime read itself, not as a
destination the form rule of redirect destinations checks. A query with a
backslash or longer than 4096 bytes SHALL render as any other, the region
staying filled, and the server navigation the boot falls back to SHALL be the
address as it is.

#### Scenario: A query the rule refuses
- **WHEN** a document of an `ssr=false` page whose address is `/b?q=a\b`, or `/b?q=` and 5000 characters, boots
- **THEN** one `POST /b` is sent, the render is the browser's, and the address is unchanged (`browser` `bootView.test.mjs`: `the page's own address is no destination to refuse: a query with a backslash, or a long one, renders as any other`)

#### Scenario: The fallback
- **WHEN** the boot's module fails and the document's address is `/?q=a\b`
- **THEN** the document navigation is to `https://site.test/?q=a\b`, nothing is refused (`browser` `runtime.bootView.test.mjs`: `that server navigation is of the page's own address: a backslash in its query refuses nothing`)
