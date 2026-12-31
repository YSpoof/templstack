# page-views Specification

## Purpose

Lets a page that is a function of its parameters, state and resource
results have a view, the page body as one browser function, checked against
the server's region in development, and answers the page's resource reads
alone through the page data request, without rendering the page.

## Requirements

### Requirement: The page check
The generator SHALL give a page a view only when the page has a page
region, parameters of type `string`, `int`, `[]string` or, last, `*string`, no
`//templstack:server`, and a body that follows the rules of a block plus
page-level state, blocks of its own and reads of resources, procedures and
forms, and, at page level outside every block, calls of `ui.Head`, `Query`,
`QueryFlag`, `LocalStorage`, `SessionStorage` and `Snapshot`, and shards
placed with `Component`, `Defer` or `Lazy`; otherwise it SHALL name the
first construct that stops it.

#### Scenario: A qualifying page
- **WHEN** a page with a layout reads a resource of its package in a `for` and declares `State`
- **THEN** the page has a view

#### Scenario: Live state counts as state
- **WHEN** a qualifying page declares `LiveState` instead of `State`
- **THEN** the page still has a view

#### Scenario: A resource of another package
- **WHEN** a page reads `shared.Items.Get(ctx)`, a resource of another package
- **THEN** the page has a view, as with an alias of it in its own package

#### Scenario: Each stop has its text
- **WHEN** a page has no layout, takes a `*int`, reads a package variable, writes a checkbox of a `bool` field without a value, or multiplies floating-point values
- **THEN** its verdict is `SSR:` with that construct's text and place

#### Scenario: A defect of the builder
- **WHEN** the view builder panics on a page
- **THEN** that page stops with `the view builder failed here (a defect: please report)` and generation goes on

#### Scenario: Decisions in a template
- **WHEN** a page or a block calls `ui.Fail`, `ui.Redirect` or `ui.Moved`
- **THEN** the stop says `calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server`, naming the function

### Requirement: Explain lists the verdicts
`templstack generate -explain` SHALL print, per route tree, `route tree
DIR`, one line per page sorted by pattern, `PATTERN  COMPONENT  VERDICT`,
then the page's notes, then the counts. VERDICT SHALL be `SSR+CSR` for a page
whose view navigates in the browser; `SSR+CSR; CSR navigation through the
server: WHY` for one whose view serves the development check while its
navigations go through the server; `CSR, ssr=false: the browser renders the
first load`; `SSR, csr=false: no runtime`; `SSR: //templstack:server` followed
by the mark's reason as written for a page marked `//templstack:server`; or
`SSR: WHAT (at FILE:L:C)` for a page the server alone renders. The counts
SHALL be `pages: N; SSR+CSR: N (K navigate through the server); ssr=false: N;
csr=false: N; server: N (views navigate after ui.ServerNavigation(false)
only); marked //templstack:server: N (todo: K); not universal: M`, the marked
pages being those that carry the mark (K those whose reason starts with
`todo:`) and M the pages that break the universal rule. After the trees it SHALL
print `universal rule: U of P pages universal; N marked //templstack:server (K
todo); M not universal; components marked //templstack:server: C`.

#### Scenario: A tree with every verdict
- **WHEN** `-explain` runs over a tree with qualifying and stopped pages
- **THEN** the output matches the pinned golden

#### Scenario: A page of each mode
- **WHEN** `-explain` runs over pages marked `ssr=false` and `csr=false`
- **THEN** their lines say `CSR, ssr=false: the browser renders the first load` and `SSR, csr=false: no runtime`, and the counts say `ssr=false: 1; csr=false: 1`

#### Scenario: A read the server alone makes
- **WHEN** a page with a view reads a resource in `{{ }}`
- **THEN** a `note: the view reads R (at FILE:L:C)` line follows the page's line

#### Scenario: Every stop
- **WHEN** `-explain=all` runs over a `csr=false` page
- **THEN** it lists the stop `csrFalse`, `csr=false: the page loads no runtime`, with its place

#### Scenario: Marked pages
- **WHEN** `-explain` runs over a tree with pages marked with a reason, with `todo:`, with none and by a package mark
- **THEN** their verdicts say `SSR: //templstack:server` and the reason, the counts say `marked //templstack:server: 6 (todo: 3); not universal: 3`, and the last line is the rule's (`cmd/templstack` `TestExplainUniversal`)

### Requirement: A view's shape
A view SHALL be `[FUNCTION, TYPES]`, a function of the page's parameters
then its resource and procedure handles in order of first read, that
writes the region as the server does; its state identities SHALL be
`"0:N"` in render order and a block in it SHALL write the server's block
comments and identities.

#### Scenario: Region identities
- **WHEN** a view declares two states and a block that declares one
- **THEN** their identities are `"0:0"`, `"0:1"`, `"0:2"` and the block's end comment lists `"0:2"`

#### Scenario: Components
- **WHEN** a view calls a same-file component built only for it, and one the table holds for a block
- **THEN** the first is called as a function and the second by its reference

#### Scenario: Binding a view's render
- **WHEN** the runtime binds a region a view rendered, rows included
- **THEN** it binds as the server's region, rows by their fast path

### Requirement: Production output is unchanged
Generated Go SHALL add only the view registration, a development-only
`PageView` call and `TreeSpec.Views`; outside development no page SHALL
carry member `v`, and while `ui.ServerNavigation` is the default
`exprs.js`, `pages.js` and every page's bytes SHALL equal those without
views.

#### Scenario: Production bytes
- **WHEN** a page whose component records its view renders with development mode off
- **THEN** its bytes equal those of the same page without the call, and `exprs.js` and `pages.js` are unchanged

#### Scenario: Generated files
- **WHEN** the repository is regenerated
- **THEN** every changed generated file differs by added lines only

### Requirement: Where views are served
`view-X.js` in the runtime directory SHALL answer the view's module only in
development mode or with `ui.ServerNavigation(false)`, only for a view of the
request's tree; otherwise it SHALL answer the plain 404 with `Cache-Control:
no-store` and without the server's build, as for any unknown name and as a
guard's `ui.ErrorPage(w, r, 404)` refusal of the module. A method other than
GET and HEAD SHALL get that same 404 before the view is looked up and before
any middleware runs, with no 405 and no `Allow`, in development mode too. A
guarded view SHALL be served through its group's chain, `private, no-cache`,
and what that chain answers itself SHALL NOT be stored (guarded-code, "Code
module served behind its middleware"); with views on, any other SHALL be
public and immutable. Views of two route trees whose texts are equal, so whose
content names are equal, SHALL each be served to their own tree: the module of
that name answers a tree's request with the view that tree serves, never with
another tree's view. Where several views one tree serves share a name, the
tree's handler SHALL serve that module when any of them is an `ssr=false`
page's, whichever the registry lists first.

#### Scenario: Production
- **WHEN** `GET view-X.js` arrives without development mode and with the default
- **THEN** the answer is 404 `no-store`, for `GET` and `HEAD`, and so it is with the default after views were on (`ui` `TestViewServing`, `TestViewServedForNavigation`)

#### Scenario: Development
- **WHEN** `GET view-X.js` of the tree's view arrives in development mode
- **THEN** the answer is 200; a POST is the unknown name's 404 with no `Allow`, and a refusing chain refuses it (`ui` `TestViewServing`, `TestViewBehindMiddleware`)

#### Scenario: Served for navigation
- **WHEN** views are on and `GET view-X.js` arrives in production
- **THEN** a view of no group is answered immutable without its chain, a guarded one through its chain, private and revalidated; a `POST` and a name no view has are the unknown name's 404 (`ui` `TestViewServedForNavigation`)

#### Scenario: Equal text in two trees
- **WHEN** a tree `web` and a tree `lan` each register a view whose text is `<h1>Home</h1>`, so that both views have one module name
- **THEN** that name names two views, and the module is served to `web` as `web`'s view and to `lan` as `lan`'s (`ui` `TestViewSameTextTwoTrees`)

#### Scenario: A refused view looks like an unknown one
- **WHEN** a view's guard refuses its module with `ui.ErrorPage(w, r, 404)`, in production with views on and in development mode, and a view name no view has is requested, with every method
- **THEN** the two answers have the same status, body and headers, and a method other than GET and HEAD gets that 404 also where the guard would hand the request on (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)

#### Scenario: A guard's own answer
- **WHEN** a view's guard answers itself instead of handing the request on
- **THEN** the answer carries `Cache-Control: no-store` unless the guard set one (`ui` `TestModuleRefusalOfTheChainIsNeverStored`)

#### Scenario: Equal text in one tree
- **WHEN** two pages of one tree have views of equal text and one of them is marked `ssr=false`
- **THEN** the name they share is served as the `ssr=false` page's view (`ui` `TestViewSameTextOneTreeBrowserPage`)

### Requirement: Member v
In development, a page render whose region recorded a view SHALL write
member `v` `[FILE, PAYLOAD, READS]`, READS every resource read of the
region with a value; the first record in the region's own scope SHALL win. When the
result of one of those reads holds text that is not valid UTF-8, the table
SHALL leave out member `v`, a warning naming the resource and holding no text
of the result SHALL be logged, and the render SHALL NOT fail for it.

#### Scenario: Region reads only
- **WHEN** a layout and the page region each read a resource
- **THEN** member `v` lists the region's read only

#### Scenario: No record
- **WHEN** the record is made in a shard, outside the region, for an unregistered key, or outside development
- **THEN** no member `v` is written

#### Scenario: A page called as a component
- **WHEN** the region of a route calls another page's component, which records its own view first
- **THEN** member `v` names the route's view only

#### Scenario: Both routes of a page with a tail
- **WHEN** a page with a rest parameter is loaded without the tail
- **THEN** it carries member `v` as with it

#### Scenario: Strict shape in the browser
- **WHEN** the browser reads a table whose member `v` is malformed
- **THEN** the whole table is refused, as for any member

#### Scenario: A result that cannot travel
- **WHEN** a development page of a view reads, without a consumer, a resource whose result holds text that is not valid UTF-8, on a `GET` navigation and then a view navigation that sends the read
- **THEN** the page answers 200 with U+FFFD in its place and no member `v`, one warning names the resource and no failure is told; the view navigation answers 200 with the page and the hook is told once, with kind `resource` and the name (`ui` `TestInvalidTextOfAnUnfollowedReadInDevelopment`; `internal/render` `TestInvalidTextOfAResource`)

### Requirement: The development check on first load
In development, on the first load of a page whose table has member `v` and
whose document has a region, the runtime SHALL render the region with the
view, detached, and report in the console the first difference, a read
only one side made, or a failure, once; it SHALL change nothing on the
page and send no request but the module's. After the render it SHALL evaluate
what the server computes where it is declared and the view defers: each derived
value, each `Effect`'s value and each leave guard's condition, so that what
they read counts as read by the view.

#### Scenario: Equal pages
- **WHEN** a qualifying page loads in development
- **THEN** nothing is reported

#### Scenario: A difference
- **WHEN** a page's view renders a different text
- **THEN** one message names the page and the first differing place

#### Scenario: Reads on one side
- **WHEN** the view reads a set the server did not, or the server read one the view did not
- **THEN** the message names that resource and its arguments, and the page's busy state and error events are untouched

#### Scenario: A derived value the first render does not show
- **WHEN** a resource is read only by a derived value that the view's first render does not show, and the server read it where the `Derived` is declared
- **THEN** nothing is reported and no request is sent (`browser` `blockPage.test.mjs`: `a read of a derived value the first render does not show is the view's`)

#### Scenario: A derived value the server did not read
- **WHEN** a derived value of the view reads a resource the server's render did not read
- **THEN** one message says the browser reads that resource, which the server's render did not read, and no request is sent (`browser` `blockPage.test.mjs`: `a read of a derived value the server did not make is reported`)

#### Scenario: An Effect's value and a leave guard's condition
- **WHEN** the value of an `Effect` reads one resource and the condition of a `ConfirmLeave` another, and the server read both
- **THEN** nothing is reported and no request is sent; when the server read only the guard's, one message names the `Effect`'s (`browser` `blockPage.test.mjs`: `the reads of an Effect's value and a leave guard's condition are the view's`, `a read of an Effect's value the server did not make is reported`)

#### Scenario: Nothing to check
- **WHEN** the page has no member `v`, runs in production, navigates in place, or has no region
- **THEN** no view module is imported

#### Scenario: The block check stays strict
- **WHEN** a block's server markup lacks its rows' comments
- **THEN** the block check reports it; only the page check leaves block and rows comments out

### Requirement: The pages coherence suite
For every case page of `internal/coherence/pages`, the view SHALL write the
server's region, payloads aside, with the same reads and the same state
identities: both renderers take an identity at each declaration of state, shown
or not, and the server's region lists only those something shows (a marker's
payload, a block's end comment, a reference), so every identity the server
lists SHALL be one the view took, and an identity only the view took SHALL be
one that nothing the view wrote shows, neither the signals its markers capture
nor its markup. A counter one apart, in either direction, SHALL fail the suite.

#### Scenario: Every case page
- **WHEN** the suite renders each case page in development and its view in Node
- **THEN** markup, identities and reads agree

#### Scenario: A state only components' arguments read
- **WHEN** the case page `/argstate` declares a state that only components' arguments read, then a state a text shows, and the block case `ArgState` does the same inside a block
- **THEN** the view numbers the second state as the server does, and its first identity, which the server does not list, is shown by nothing the view wrote (`internal/coherence/pages` `TestPagesCoherence`, page `/argstate`; `internal/coherence/blocks` `TestBlocksCoherence`, cases `ArgState`)

#### Scenario: The identity rule
- **WHEN** the view takes `0:0` and `0:1` and the server lists `0:1`; or the view takes `0:0` and `0:1`, the server lists `0:0` and the view shows `0:1` in a marker's capture or in a block's end comment; or the view takes `0:0` and the server lists `0:1`
- **THEN** the first agrees; the second, in either form, fails with `0:1 is shown by the view but not listed by the server`, and the third with `0:1 is the server's only` (`internal/coherence/pages` `TestSameIDs`)

### Requirement: The page data request is off by default
`ui.ServerNavigation(only bool)` SHALL decide whether the page data request is served: while `only` is true, the default, `X-Templstack-Data` SHALL be ignored; `false` SHALL turn the request on.

#### Scenario: Off by default
- **WHEN** a POST carrying `X-Templstack-Data: 1` reaches a page and the application never called `ui.ServerNavigation(false)`
- **THEN** it is answered byte for byte as the same POST without the header, and no resource runs

#### Scenario: Turned on
- **WHEN** the application called `ui.ServerNavigation(false)`
- **THEN** the page data request is answered as the requirement below says

### Requirement: The page data request
A POST to a page's URL with `X-Templstack-Data: 1` SHALL answer the results
of the reads its body names, `[[NAME, ARGS],...]`, only for a route-tree page
with a view, each read passing what its resource endpoint requires of the
visitor and running with the endpoint's request; no page function, layout or
render SHALL run.

#### Scenario: Reads of a page
- **WHEN** a page with a view gets a data request with two reads
- **THEN** the items equal the endpoint's for the same sets, the page's chain runs once and the page function never

#### Scenario: Never more than the endpoint
- **WHEN** a read's endpoint would refuse the visitor, such as a chain that checks a path value or exempts the page's path
- **THEN** the whole data request is refused as the endpoint answers

#### Scenario: The endpoint's request
- **WHEN** a resource runs for a data request
- **THEN** it sees `POST /_templstack/resource/NAME` without path values, and its chain runs once per resource named

#### Scenario: State a page's middleware stored does not reach the resource
- **WHEN** the page's middleware stores a context value, marks the request, or adds a header in place
- **THEN** the resource's chain and function see the request as it arrived, and answer as the endpoint does

#### Scenario: Only pages with a view
- **WHEN** the data request goes to a hand-mounted page or to a tree page without a view
- **THEN** the answer is 404 `no-store`

#### Scenario: Request checks
- **WHEN** a data request lacks `X-Templstack-Request`, is cross-site or cross-origin, of another build, not JSON or over 1 MiB
- **THEN** it is answered 403, 412, 415 or 413 before the page's middleware

#### Scenario: Body checks
- **WHEN** the body is empty, holds more than 32 reads, a read twice, bad arguments, or an unknown or refused name
- **THEN** it is answered 400 with nothing run, one text for unknown and refused names

#### Scenario: Ends early
- **WHEN** a resource redirects, the deadline passes, or a flash waits in its cookie
- **THEN** the answer is 204 with later reads skipped, 503, or 204 without a body

#### Scenario: Other requests unchanged
- **WHEN** a GET or HEAD carries the header, or a POST without it arrives
- **THEN** the answer is the page, the form submission's or 405, as before

#### Scenario: A page that ends in Fail
- **WHEN** a data request, with no navigation header, with `X-Templstack-Navigate: 1` alone and with a frame digest alone, and with no `Accept`, with `*/*` and with `text/html`, goes to `/hidden/fail` and `/hidden/forbid`, pages whose functions end in `Fail(404)` and `Fail(403)`
- **THEN** each answers 200 as `application/json` with `Cache-Control: no-store` and no error page in its body: the page function is not run, so the failure is not met; only a view navigation (both headers) runs the page (`ui` `TestBareDataRequestToFailAnswersItems`)

### Requirement: The reads of a view
The generator SHALL write with each view its reads, a function of the
page's parameters listing every read of its first render, or null when a
read depends on what only rendering gives; `-explain` SHALL name the first
such read. The server evaluates the expression of a `Derived(ctx, EXPR)` where
it is declared, an `Effect`'s value and a `ConfirmLeave` condition at render,
so the reads inside them SHALL be listed too, with the arguments of the first
render, whether or not the first render shows the value, at page level and at
the top level of a component rendered at page level; a page whose only such
reads these are SHALL navigate in the browser.

#### Scenario: Reads at page level
- **WHEN** a page reads a resource at page level with its parameter
- **THEN** its view's reads list that read for the parameter

#### Scenario: A read only rendering finds
- **WHEN** a page reads a resource in a branch, a row or a function literal, or with an argument from another read
- **THEN** its reads are null and `-explain` prints `SSR+CSR; CSR navigation through the server:` with the reason and place

#### Scenario: Reads of deferred values
- **WHEN** pages declare a derived value over a resource at page level, in a component rendered at page level, over two resources, shown or only by a closed block, or over a read whose argument is state, and pages run an `Effect` over a resource, over a read whose argument is state, or guard leaving with a condition that reads a resource
- **THEN** each view's reads list those reads, none of the pages stops or navigates through the server (`internal/templgen` `TestDerivedReadsListed`)

#### Scenario: Explain lists such pages as browser navigations
- **WHEN** `-explain=all` runs over that tree
- **THEN** every page is `SSR+CSR` with no reason to navigate through the server (`cmd/templstack` `TestExplainAllDerivedReads`)

### Requirement: Views named for navigation
With `ui.ServerNavigation(false)`, `pages.js` SHALL export `views`, the
module of each navigable view by page pattern: reads not null and a 64-bit
`int`. For a tree whose addresses end in a slash it SHALL say so after
`views` with `export const slash = true;`, for the browser to send a
navigation to the address the server answers. With the default it SHALL be
the page list alone.

#### Scenario: The export
- **WHEN** views are on and a tree has a navigable view, one whose reads are null and an unregistered one
- **THEN** `views` names the first alone

#### Scenario: No export
- **WHEN** the switch is the default, or `int` is narrower
- **THEN** `pages.js` is the page list, byte for byte

#### Scenario: A slash tree
- **WHEN** views are on and a tree whose addresses end in a slash has navigable views
- **THEN** `pages.js` names them as for any tree and ends with `export const slash = true;` after `views`, and a tree without the slash form says nothing of it

### Requirement: Guarded view names
A guarded view's module SHALL be named by a hash of its group's package and
its key, never of its text, and the build value SHALL take its content.

#### Scenario: Another text
- **WHEN** two guarded views of the same key have different texts
- **THEN** their names are equal and neither is the hash of its text

#### Scenario: Public views
- **WHEN** a view of no group is named
- **THEN** its name is the hash of its text

### Requirement: The view navigation
A page data request with `X-Templstack-Navigate: 1` and a frame digest to a
page whose view `pages.js` names SHALL be answered, after its reads, with
the frame document (`X-Templstack-View: 1`) when the frame and visitor are
the page's, else with the page's `GET` navigation answer. A request that also
carries `X-Templstack-Prefetch: 1`, the runtime's fetch ahead of what its click
sends, SHALL be answered as the click's request would be, but for the decline
of a flash waiting ("A page with a flash waiting is not fetched ahead"); the
page's chain sees it as a prefetch (`ui.IsPrefetch`).

#### Scenario: The frame document
- **WHEN** the frame and visitor are those the page renders
- **THEN** the answer holds the layouts around an empty region, the reads' results in its table; the page function and each read run once

#### Scenario: Fallbacks
- **WHEN** the frame or visitor differ, a read fails, a flash waits, the parameter names no page, or the page has no region
- **THEN** the answer is the page's `GET` navigation answer

#### Scenario: No frame
- **WHEN** the frame digest sent is empty
- **THEN** the page's `GET` navigation answer is sent and no read runs

#### Scenario: A chain's redirect
- **WHEN** a middleware of the page's chain redirects
- **THEN** the answer is the redirect answer with the build, as for the `GET` navigation

#### Scenario: Not a named view
- **WHEN** the page's view has null reads or would not be named
- **THEN** the request is answered as the page data request

#### Scenario: Fetched ahead
- **WHEN** the request carries `X-Templstack-Prefetch: 1` and no flash waits
- **THEN** the answer is the frame document, as for the click's request, and the page's chain sees `IsDataRequest`, `IsViewNavigation` and `IsPrefetch` (`ui` `TestIsPrefetch`, `TestFlashPrefetchDeclinedDataRequest`)

### Requirement: A page's view calls components of its package
A page's view SHALL call a component of any file of the page's package and
be built as if the component were in the page's file, the component's blocks
written by reference into the table of its own file. A page that calls, from
another file, a component the browser cannot render SHALL have no view, its
table SHALL have no member `v`, and the server SHALL render it.

#### Scenario: A component with state, a handler and a block
- **WHEN** a page calls `otherPanel` of another file twice, a component with state, a handler and a block of its own
- **THEN** the page has a view, and the browser's render equals the server's

#### Scenario: A component that reads ctx
- **WHEN** a page calls `otherGreeting` of another file, which reads `viewer(ctx)`
- **THEN** the page has no view, its table has no member `v` and the server renders it

#### Scenario: A page that calls a component of another file
- **WHEN** the generator runs over a package whose page `OtherFile` calls `Home` of another file
- **THEN** the page has a view, and the pinned views and their diff goldens hold it

### Requirement: A page's view calls components of other packages
A page's view SHALL call a component of another package of the module and be
built as if the component were in the page's file, its blocks written by
reference into the table of its own package, the stops of "A component of
another package that stops keeps the block on the server" applying to it:
the page then has no view, naming the stop. The view SHALL be written only
when the tables the component refers to are in the view's own code group or
in none.

#### Scenario: A page that calls kit.Row
- **WHEN** the page `Home` calls `kit.Row("home")`
- **THEN** it has a view, and the browser's render equals the server's

#### Scenario: Components with state, a block and a handle
- **WHEN** a page calls `kit.Panel` twice, a component with state, a handler and a block of its own, and `kit.Fav(Rename)`
- **THEN** the page has a view and the browser's render equals the server's

#### Scenario: A guarded callee
- **WHEN** a public page calls a component whose tables are behind middleware that is not the page's code group
- **THEN** the page has no view

### Requirement: Explain lists the components
After the route trees, `templstack generate -explain` SHALL print a section
per package generated, `components of PACKAGE`, one line per component,
sorted by name: `NAME  browser`, `NAME  browser (views only: has a block)`
for a component that renders a block of its own, or `NAME  server: STOP (at
PLACE)`, then `components rendered in the browser: N of M`.

#### Scenario: Two packages
- **WHEN** `-explain` runs over `kit` and `page`
- **THEN** `Badge`, `Fav`, `PersonCard`, `PersonName`, `Row` are `browser`, `Greet` is `server:` with its stop, `Names` is `browser (views only: has a block)` and `Favs` is `server:` with the variable it reads, as the pinned golden has

### Requirement: Explain lists every stop
`templstack generate -explain=all` SHALL print, for each route tree, each
page with its verdict as `-explain` does, and below it every stop of the page
(`CLASS  TEXT (at FILE:L:C)`, files from the working directory), the stops of
the body of each component of another file or package of the module that the
page calls following the call that names it, once, each with `in A > B`
naming the components that hold it, and the stops of the arguments and the
children of a call that stops (those of a `//templstack:server` component
too), for a page marked `//templstack:server` as for any other; a component of
another module SHALL not be
followed, a component written in Go SHALL be a stop of class `goComponent` and a
package that does not generate one of class `unresolved`. A page marked
`//templstack:server` SHALL list a stop of class `server` at its mark first,
followed by what its body holds. It SHALL then print `pages with a view: N of M;
marked: K (todo: T)` and, per class, `CLASS  on N pages`. With `-json` it SHALL
print one object per page: `tree`, `pattern`, `component`, `verdict`, `reason`
(the words after the page's mark) and `stops`, each stop with `class`, `text`,
`file`, `line`, `col`, `calls` and `under`. The classes include `callee`,
`goComponent`, `unresolved`, `guarded`, `stmt`, `classItem`, `styleExpr`,
`fail`, `paramType`, `float`, `doctype`, `unread`, `requestRead`, `ctxRead`, `rowState`
(state declared in a row whose element has no key or id) and `server`; a stop outside every class is `otherStop`.

#### Scenario: A page with stops of its own and of its callees
- **WHEN** `-explain=all` runs over a page with three stops that calls `widgets.Card`, which has two, and `Other`, which calls `widgets.Card` again
- **THEN** the page's own stops come in order, each `callee` stop is followed by the stops of the callee `in` its path, and `Card`'s are not repeated below `Other`

#### Scenario: Text and JSON
- **WHEN** `-explain=all` and `-explain=all -json` run over the page-view test trees
- **THEN** the output equals the pinned goldens

#### Scenario: The more specific class wins
- **WHEN** the text of each class row's stop is classed
- **THEN** it is classed as that row, so `rowState`, a row's own state, is no `declared`, which is broader (`internal/templgen` `TestStopClassRows`)

#### Scenario: Marked pages and reasons
- **WHEN** `-explain=all` and `-explain=all -json` run over a tree with marked pages
- **THEN** a marked page lists its `server` stop, the footer counts the marked pages, and each JSON object carries the page's `reason` (`cmd/templstack` `TestExplainUniversal`)

#### Scenario: A marked page's callees and a stopped call's children
- **WHEN** `-explain=all` runs over a page marked `//templstack:server` that calls `kit.Frame`, itself marked `//templstack:server`, with `@kit.Shell("a")` as its children, and over an unmarked page that calls `kit.Shell("b")`
- **THEN** the marked page lists its `server` stop, the stop of the call of `kit.Frame`, and the stops inside `kit.Shell` and the `Card` it calls, as the unmarked page lists them (`cmd/templstack` `TestExplainAllMarkedCallees`, golden `explainall_marked.golden`)

### Requirement: Statements, loops and class in a view
A page's view SHALL write the statements, initializers, loops and `class`
items of "Statements in a body", "Initializers of if and switch", "Loops that are
not a range over a slice" and "class with a list of items", as a block does,
and the browser's render SHALL equal the server's. The verdict of a page
SHALL name the first of them that stops, with the translator's message.

#### Scenario: A statement that writes nothing
- **WHEN** a page's body has `{{ _ = greeting }}`
- **THEN** the view writes nothing for it and the page has a view

#### Scenario: A statement with several values
- **WHEN** a page's body has a statement that assigns several values
- **THEN** its stop is `has a {{ }} statement the browser cannot run: ... assigns several values in one statement: write one assignment per statement (at FILE:L:C)`, class `stmt`

### Requirement: Reads that statements assign
A page's reads SHALL be known before rendering only when their arguments
are: a read whose argument is a local that a statement assigns after its
declaration SHALL make the page's view navigate through the server, with
`reads R with an argument that depends on NAME, which only rendering gives`
(at the read); a statement that assigns a local no read depends on SHALL
leave the view navigating in the browser.

#### Scenario: An assigned argument
- **WHEN** a page declares `query := "a"`, then `query += "!"`, and reads `listRows.Get(ctx, query)`
- **THEN** its navigation is `reads listRows with an argument that depends on query, which only rendering gives (at assigned.templ:13:24)`

#### Scenario: An assigned local no read depends on
- **WHEN** a page declares `n := 1`, writes `n++`, and reads `listRows.Get(ctx, "a")`
- **THEN** its view navigates in the browser

### Requirement: Keep stops a view
A page whose body keeps an element with `Keep` SHALL have no view, its stop
being `keeps an element with Keep, whose token a page's view does not write as
the server's navigation does (at FILE:L:C)`, class `keepView`.

#### Scenario: A kept panel
- **WHEN** a page writes `<aside id="panel" { Keep()... }>kept</aside>`
- **THEN** its stop starts with the Keep message at the attribute's place

### Requirement: Explain says a slash tree's views navigate in the browser
For a page with a view in a tree whose addresses end in a slash
(`//templstack:slash`), `templstack generate -explain` SHALL print the
verdict of any page with a view: `SSR+CSR` when its reads are known before
rendering, counting it as a view that navigates in the browser; a page that
stops keeps its stop. It SHALL NOT say that the tree's addresses end in a
slash.

#### Scenario: The pages of a slash tree
- **WHEN** `-explain` and `-explain=all` run over the examples, which hold a slash tree with a page
- **THEN** its pages with a view print `SSR+CSR`, as the pinned goldens have it, and the navigable count of the examples equals their count of pages with a view

### Requirement: A view's forms are placed at navigation
A view navigation SHALL be answered with the frame document only where the
middleware of the package of every form its view reaches ran for the request
the page's chain handed on, as a render of the page by the server checks for
each form it writes (`viewFormsPlaced`). Where one did not, the answer SHALL
be the page's answer to the request, rendered whole, as the server navigation
gives it. A frame document SHALL keep the generation of a live read and the
descriptors of its forms.

#### Scenario: A form behind middleware the chain did not run
- **WHEN** the form of a view is behind middleware the page's chain did not run, and a view navigation asks
- **THEN** the answer equals the `GET` navigation's

#### Scenario: A live read and a form
- **WHEN** a page with a live read and a form is view-navigated to
- **THEN** the frame document holds the generation read before the reads (member `l`) and the form's descriptor (member `d`); with the form behind middleware that did not run, the answer is the server navigation's, but for the generation, which the reads moved

### Requirement: ui.NotFound in a page of a view
A page that calls `ui.NotFound(body)` SHALL answer a document load with 404
and the body, and a server navigation with 404, a frame digest and the body;
a view navigation SHALL be answered 200 with the frame document
(`X-Templstack-View: 1`) and the region left to the browser's render of the
view, which renders the body; the page data request SHALL answer the reads as
for any page. The generator builds a page that calls `ui.NotFound` with a
component of the module or `nil` (see "ui.NotFound in a view or a block"), so
the generated view renders the body.

#### Scenario: A post that is gone
- **WHEN** a page whose region decides from its read that the post is gone calls `ui.NotFound` with a body, and is loaded, navigated to by the server, and by view
- **THEN** the load answers 404 with `<p>no post `, the server navigation 404 with a frame digest, the view navigation 200 with the frame document and none of the body, and the page data request 200 with no view header

### Requirement: The head region of a frame document in two parts
The frame document of a view navigation SHALL write its head region as
`<!--ts^ TOKEN-->BEFORE<!--ts^ TOKEN page-->AFTER<!--/ts^ TOKEN-->`: BEFORE the
head's own elements merged with the layouts' `ui.Head` blocks ahead of the
page region, AFTER the blocks behind it merged; the head of a layout with no
block before is its own elements alone, and the page's own blocks SHALL never
render. A `GET` navigation's region SHALL have no separator. Merging as the
server merges, each block removes the elements before it of a key it holds
and keeps its own repeats, and of the titles left, all from one block, the last
stays; folding the merged BEFORE, the page's blocks and the merged AFTER SHALL
equal folding the head's elements and every block in render order. The key of
an element SHALL be `title`, `meta ` and the first of `name`, `property` and
`itemprop` trimmed and lower-cased (A to Z; `meta` for none), or `link ` and
the tokens of `rel` in lower case joined by a space; `browser/testdata/headmerge.json`
pins the keys and the merges for both sides.

#### Scenario: Before, after and none
- **WHEN** a layout writes a `ui.Head` before the page region and one after it, or only one of them, and the page's block is `<title>Page</title><meta name="description" content="page">`
- **THEN** the frame document's region is the merged prefix, the separator and the merged suffix, as each case lists, and merging the two parts around the page's block gives the `GET` navigation's region

#### Scenario: The split merge equals the merge
- **WHEN** the cases of titles in each part, a title only after the region, repeats inside a block, the same key before and after, several blocks per part and empty blocks are merged whole and in parts
- **THEN** the results are equal

#### Scenario: The tables of both sides
- **WHEN** `headmerge.json`'s key and merge cases run through the server's `headKey` and `mergeHead`, and the browser's
- **THEN** each gives the case's key and merge

### Requirement: The browser renders the head of a view navigation
After a view navigation, `mergeViewHead` SHALL write, in place of everything
between the start and end comments of the frame document's head region, the
elements before its separator, the view's head blocks (`b.head`, one
`[[KEY, HTML], ...]` per `ui.Head` call, in render order) and the elements
after the separator, merged, with the separator removed, so that the swap
shows it as a server navigation's region. A frame document without a head
region in two parts SHALL be left as it is, and the swap copies the title. In
development, the check after a view navigation SHALL compare the head region
too, reporting once where it differs from the server's render of the URL and
nothing where equal. `viewHead.js` SHALL load only with the view navigation.
The builder collects `b.head` (`headBlock`), which the generator writes for
`ui.Head` calls.

#### Scenario: Blocks between the layouts' elements
- **WHEN** a view's head blocks are merged with the layouts' elements before and after the page region
- **THEN** the head holds the merge, the separator is gone and the swap takes the region as a server navigation's

#### Scenario: A view without head blocks
- **WHEN** a view has no head blocks
- **THEN** the layouts' elements show and the separator is removed

#### Scenario: No two parts
- **WHEN** the frame document has no head region in two parts
- **THEN** nothing changes

#### Scenario: Loading
- **WHEN** pages.js names no views, or names one
- **THEN** `viewHead.js` does not load in the first case and does in the second

#### Scenario: The development check
- **WHEN** a view's head differs from the server's, and when it equals it
- **THEN** one report is made, and none

### Requirement: Islands in a view the browser renders
A shard placed in a view the browser renders SHALL write the shard's comments
as the server's placement does: `<!--ts# TOKEN NAME 0.N WORDS PAYLOAD-->`,
the instance `0.N` in render order, the placement's word (`Component` as
`defer`, with no content, which the runtime loads after the bind; `Defer`
and `Lazy` with the fallback the view renders), the words of the handle
(`live` as `live=0`, the browser holding no generation), the payload of the
arguments as the server's writer encodes it (a signal as `[ID, TYPE, VALUE]`,
its binding after), the fallback's markup with its markers as the view's, and
the end comment; its fallbacks SHALL take the identities of the region in
render order. A kind other than `component`, `defer` or `lazy`, an empty name,
a word the runtime's reader refuses, a slice or a derived value as argument
SHALL throw. An island inside a block, or in a render without a page view's
slots, SHALL throw: the generator will stop such a page. After the bind the
runtime SHALL load the islands as it loads the server's deferred shards: one
shard request per `Component` and `Defer`, none for `Lazy` until its fallback
comes near the viewport, each carrying the instance the view numbered and its
arguments; a failed load SHALL keep the fallback and set `Failed()`. A live
island SHALL be listed by the page's live connection with generation 0, a
refresh frame SHALL ask for exactly one shard request, and an open frame
without a refresh frame none. The development checks (on the first load and
after a view navigation) SHALL compare the islands' comments, without tokens,
generations and the form of signal entries, skipping a `Component`'s body; the words of the comment stand in it, a shard's `limit=MS` among them, so a limit that the two renders write differently, or one writes and the other not, is a difference.
`browser/testdata/islands.json` pins the comments against the server's render
(`rx/ref` `TestIslandsTwins`).

#### Scenario: Every case of the table
- **WHEN** the views written by hand for `islands.json` render in the browser
- **THEN** each has a case and writes what the server's placement writes

#### Scenario: Identities in render order
- **WHEN** a view places three islands that declare state
- **THEN** their fallbacks' signals are `"0:0"`, `"0:1"`, `"0:2"`

#### Scenario: A live island
- **WHEN** a view places `["app.cards", "every=5000", "live"]` with `Lazy`
- **THEN** it writes `<!--ts# T app.cards 0.1 lazy every=5000 live=0 []--><!--/ts# T-->`

#### Scenario: A fallback with markers
- **WHEN** a `Defer` fallback holds a reactive text of a state of the view
- **THEN** it renders the marker as the view's, payloads aside, as the server's

#### Scenario: Islands that throw
- **WHEN** an island is placed inside a block, outside a page view's slots, with a kind `later`, an empty name, the word `later` or `every=5`, a slice, or a derived value
- **THEN** it throws, naming the block, the kind, the name, the word, `every`, the slice or the derived value

#### Scenario: Islands after a navigation
- **WHEN** a view with a `Component`, a `Defer` and a `Lazy` is navigated to
- **THEN** one shard request is made for each of the first two, none for the third until it is seen, each with its instance and arguments, and a failed one keeps its fallback and sets `Failed()`

#### Scenario: A live island of a browser render
- **WHEN** the page's live connection opens, and the server answers with a refresh frame for the island, or with an open frame only
- **THEN** the island is listed with generation 0, and exactly one shard request follows the refresh frame and none the open frame

#### Scenario: The checks
- **WHEN** the server's first load and the browser's render are compared, where the islands agree and where a fallback differs
- **THEN** the check is silent in the first case and reports in the second, a `Component`'s content and the empty `defer` being one

#### Scenario: A time limit that differs
- **WHEN** the islands of the two renders are compared with `limit=300` on both, with `limit=300` against `limit=0`, and with `limit=300` against none
- **THEN** only the first pair is equal, and the compared text keeps the word (`<!--ts# app.cards 0.1 defer every=5000 limit=300 []-->`) (`browser` `blockIsland.check.test.mjs`: `islandsAside keeps a shard's time limit: a limit the two renders write differently is a difference`)

### Requirement: URL state and stored state in a view the browser renders
A view's render SHALL start a URL-state signal from the destination URL's
query by the server's rule (`browser/testdata/query.json`): `$.query(b, key,
type, initial)` the value of the key, the initial where the query holds none
of its form, with the binding `["q", key, initial]`, and `$.queryFlag(b, key)`
whether the query holds the key; a render with no URL reads an empty query.
A key the page reads where the browser does not follow it (a render key,
capability `url-state`) SHALL be declared with a last argument `true`,
`$.query(b, key, type, initial, true)` and `$.queryFlag(b, key, true)`, whose
binding carries `"render"` after the initial value (after `"flag"` for a
flag), as the server's entry does. The view's `reads` SHALL take the URL's
query, without `?`, as their last input (`$q`), and a view navigation's
request SHALL keep the query. Once the view is bound its URL state SHALL be
the page's, so a navigation that changes only it, none of its keys a render
key, fetches nothing and the signal follows the address, and one that changes
a render key renders the view again for the new address. `b.stored(kind, key,
type, initial)`, kind `l` or `t`, SHALL render the initial value as the
server does, then the bind SHALL read storage and render its readers again in
the swap's task, and a change SHALL be written back to storage; a storage
signal given to an island SHALL carry the stored value, and the registry's
signal SHALL be the one the view's markers read.

#### Scenario: The query rule
- **WHEN** each row of `query.json` is rendered with its query
- **THEN** `$.query` and `$.queryFlag` give the row's value, and `$.query` with no URL gives the initial

#### Scenario: A navigation with a query
- **WHEN** a view navigation goes to `/a?page=3&add`, `page` and `add` being no render keys
- **THEN** one `POST` goes to `/a?page=3&add`, the reads get `page=3&add`, the view shows `3` and `true`, and the page's URL state is `add` and `page`; a following navigation to `/a?page=4&add` makes no request and shows `4`

#### Scenario: A render key declared by the view
- **WHEN** a view declares `page` with `$.query(b, "page", "i", 1n, true)` and `sort` with `$.query(b, "sort", "t", "")`, and is rendered for `/a?page=2`, then navigated to `/a?page=3` and to `/a?page=3&sort=new`
- **THEN** the second render is one request to `/a?page=3` whose reads get `page=3` and the view shows `3`; the third makes no request, shows `new` for `sort` and keeps `3` (`browser/test/blockIsland.renderKey.test.mjs`: `a view's render key: a navigation that changes it renders the page again for the new address; a followed key changes alone`)

#### Scenario: A storage signal
- **WHEN** a view with a storage signal whose key holds `"y"` is navigated to
- **THEN** the view's render sees the initial `x`, the swap shows `y`, and a change to `z` is written to storage as `"z"`

#### Scenario: A storage signal as an island's argument
- **WHEN** an island is given the storage signal
- **THEN** its request carries `["0:2","t","y"]` and setting the registry's signal changes the text the view shows

### Requirement: ui.Head in a view
A page that calls `ui.Head` at page level, in its own body or in a component
its view calls, SHALL have a view that writes each call's child elements
(`title`, `meta`, `link`) with the builder's own writers into one list of
`[KEY, HTML]` per call and hands it to the render context with
`b.headBlock(hd)`, writing nothing where the call stands; what the children
write between their elements goes nowhere. An `if`, a `for` or a `switch`
among the children that reads no state, and a declaration, SHALL be written
as anywhere. KEY SHALL be computed at generation as the server's `tag.key`
gives it: `title`; `meta ` and the first of `name`, `property` and
`itemprop` trimmed and in lower case, or `meta`; `link ` and the tokens of
`rel` in lower case joined by one space. `browser/testdata/headmerge.json`
SHALL pin the key for the generator and the browser, and the generator's
descriptive meta names and prefixes SHALL be the server's.

#### Scenario: A page with a head
- **WHEN** a page calls `ui.Head` with a title, a `link rel="Icon  shortcut"`, a `meta property="og:title"` whose content is a variable, and a `meta` under an `if` that reads no state
- **THEN** the page has a view that pushes `["title", …]`, `["link icon shortcut", …]`, `["meta og:title", …]` and, under the `if`, `["meta robots", …]` to one list, and ends the call with `b.headBlock(hd)`

#### Scenario: Components that set the title
- **WHEN** a page calls a component of its package and one of another package whose body is a `ui.Head`
- **THEN** each is called as a component of the view and writes its own block

#### Scenario: The key table
- **WHEN** the keys of `headmerge.json` are computed by the generator
- **THEN** each equals the server's, and the descriptive names and prefixes equal `ui/head.go`'s

#### Scenario: The view's head equals the server's
- **WHEN** the case pages `/head` and `/headtitle` render on the server and their views render in the browser
- **THEN** the head region merged from the frame document's two parts and the view's blocks equals the server's

### Requirement: What ui.Head refuses at generation
The generator SHALL stop the page's view where the server would refuse the
call or would have the head change at run time, with the text after `calls
ui.Head` as follows. A child element other than `title`, `meta` and `link`
(`it may hold only title, descriptive meta and link elements that load no
stylesheet`), an element that counts toward the head digest (`<link
rel="stylesheet">`, `<link as="style">`, a `<link>` with an `on` attribute,
`<meta http-equiv>`, a `<meta>` without `name`, `property` or `itemprop` or
with one that does not only describe the page), the value of `name`,
`property`, `itemprop`, `http-equiv`, `rel` or `as` that is not a constant
(`whose NAME is not a constant: write it as a constant, which decides the
element's key`) or holds a character reference, a reactive value among the
children or in an attribute (`with a reactive value, which the head does not
update; pass a plain value`), text, a call of a component, a spread or a
conditional attribute among the children, and `ui.Head` inside a block
(`inside a block, which renders again in the browser: call it at page level,
outside an if, a for or a switch over state`) SHALL each stop the view.

#### Scenario: A stylesheet
- **WHEN** a page calls `ui.Head` with `<link rel="stylesheet" href="/app.css"/>`
- **THEN** `-explain` says `SSR: calls ui.Head with <link rel="stylesheet">, which counts toward the head digest, so pages would load as documents; put it in the layout's head`, with its place

#### Scenario: An http-equiv
- **WHEN** a page calls `ui.Head` with `<meta http-equiv="refresh" content="5"/>`
- **THEN** `-explain` says `SSR: calls ui.Head with <meta http-equiv>, which counts toward the head digest, so pages would load as documents; put it in the layout's head`

#### Scenario: A key that is not a constant
- **WHEN** a page calls `ui.Head` with `<meta name={ q } content="x"/>`
- **THEN** `-explain` says `SSR: calls ui.Head with <meta name> whose name is not a constant: write it as a constant, which decides the element's key`

#### Scenario: A reactive value
- **WHEN** a page calls `ui.Head` with `<meta name="description" content={ n.Get() }/>`, `n` a state
- **THEN** `-explain` says `SSR: calls ui.Head with a reactive value, which the head does not update; pass a plain value`

#### Scenario: Inside a block
- **WHEN** a page calls `ui.Head` inside an `if` that reads a state
- **THEN** `-explain` says `SSR: calls ui.Head inside a block, which renders again in the browser: call it at page level, outside an if, a for or a switch over state`, and the block warning names the same stop

### Requirement: A read in the children of ui.Head is a page-level read
A read of a resource written in the children of a call of `ui.Head` SHALL be
a read of the page's first render, unlike a read in the children of another
component: the view's reads SHALL list it, the page SHALL navigate in the
browser, and `-explain` SHALL give the page the note of a read the view makes.

#### Scenario: A title from a read
- **WHEN** a page's `ui.Head` holds `{{ rows := listRows.Get(ctx, q) }}` and `<title>{ rows[0].Title }</title>`
- **THEN** the page has a view that navigates in the browser, its reads list `listRows` for `q`, and `-explain` adds the note `the view reads listRows`

#### Scenario: The reads equal the server's
- **WHEN** the case page `/headtitle` reads a resource inside `ui.Head`
- **THEN** the reads its module lists, in order, equal the server's

### Requirement: URL state, storage signals and snapshots in a view
A page that declares `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`
or `Snapshot` at page level SHALL have a view that declares each as a page
state with its binding: `$.query(b, KEY, TYPE, INITIAL)`, `$.queryFlag(b,
KEY)`, `b.stored("l" or "t", KEY, TYPE, INITIAL)` and `b.snapshot(KEY, TYPE,
INITIAL)`. A storage key MAY be an expression; a `Query` or `QueryFlag` key
SHALL be a constant. The view's reads SHALL take the URL's query as `$q` and
a state in them SHALL start from it for URL state, from its initial for the
others, so a read whose argument is URL state stays known before rendering.
The browser renders the initial of a storage signal and a snapshot and
restores them at the bind. A declaration inside a block, which renders
again in the browser, SHALL stop the page's view (`declares NAME inside a
block, which renders again in the browser: declare it at page level`).

#### Scenario: A page with each kind
- **WHEN** a page declares `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`, `Snapshot` and a `SessionStorage` under the key `"seen:"+id`
- **THEN** the page has a view that declares `$.query`, `$.queryFlag`, `b.stored("l", …)`, `b.stored("t", …)`, `b.snapshot` and a `b.stored` whose key is the expression

#### Scenario: A read of URL state
- **WHEN** a page reads `listRows.Get(ctx, q.Get())`, `q` a `Query`
- **THEN** its reads function takes `$q`, starts `q` from the query and lists the read, and the page navigates in the browser

#### Scenario: The view starts from the URL
- **WHEN** the case page `/query` is requested with `q=go+lang&n=7&f=-0.25&on=true&all`, with hostile values (`n=9223372036854775807`, `f=1e400`, `on=1`), with a repeated `a;b` and `NaN`, and with a BOM-led key and `%ZZ`
- **THEN** the view's region, identities and reads equal the server's for each URL

#### Scenario: Storage and snapshots
- **WHEN** the case page `/storage` declares a storage signal of each kind and a snapshot
- **THEN** the view renders their initial values, as the server does, and its reads equal the server's

#### Scenario: Inside a block
- **WHEN** a page declares `Query` inside an `if` that reads a state
- **THEN** `-explain` says `SSR: declares Query inside a block, which renders again in the browser: declare it at page level`; the same holds for `QueryFlag`, `LocalStorage`, `SessionStorage` and `Snapshot`

### Requirement: Shard placements in a view
A page that places a shard at page level with `Component`, `Defer` or
`Lazy`, itself or through components of another package that pass the
placement's arguments on, SHALL have a view that writes `b.island(KIND, HANDLE, [ARGS],
FALLBACK)`: KIND `component`, `defer` or `lazy`; HANDLE the shard's name
alone, or `[NAME, WORDS…]` with the words of its declaration in the order
`debounce=MS`, `every=MS`, `limit=MS`, `live`, read from `var x = ui.NewShardN("name",
F, options…)` of the page's package or of another package of the module
(`@pkg.X.Component(…)`, X exported; a shard of a package behind middleware
that guards code, placed where that middleware does not run for the page,
SHALL stop the view with class `guardedCode`, as ui refuses the placement;
reading its handle SHALL not), or from the one assignment of `x` in a
`func init` for a shard whose component places it, each option a call of
`ui.Live`, `ui.Debounce`, `ui.Every` or `ui.TimeLimit` with a constant duration; ARGS the
placement's arguments; FALLBACK `null` for `nil` and for `Component`, which
has none, or a function that writes the call of a component of the module
the view can render, of the page's package or another. The browser SHALL
number the instances and load the islands after the render, one shard
request each. A placement inside a block (`places a shard inside a block,
which renders again in the browser: place it at page level, inside an element that state hides (hidden?={ … }), and with Lazy it loads when first shown`), a shard whose
declaration the generator cannot read, and a fallback that is not `nil` or a
call of a component (`places a shard whose fallback is not nil or a call of
a component: write nil or @Component(args) there`) SHALL stop the page's
view. Children of a placement, in any template, SHALL be an error: `an island
takes no children: its content is rendered by the server for each request;
pass values as arguments`.

#### Scenario: Each placement
- **WHEN** a page places `later.Component()`, `initLater.Component()` (set in `func init`), `results.Defer(q, nil)` and, in an `if` that is constant, `results.Lazy(q, Loading("results"))`, `results` declared with `ui.Live()`, `ui.Debounce(300ms)` and `ui.Every(2s)`
- **THEN** the view writes `b.island("component", "pageviews.later", [], null)`, the same for `initLater`, `b.island("defer", ["pageviews.results", "debounce=300", "every=2000", "live"], [q], null)` and a lazy island whose fallback calls the component

#### Scenario: Islands equal the server's
- **WHEN** the case page `/islands` places shards at page level, in a `div` and in a `for`, with words, a signal argument and fallbacks of its package and of another
- **THEN** the view's region, with the instances numbered as the server numbers them, equals the server's, a `Component`'s content aside

#### Scenario: In a block
- **WHEN** a page places a shard inside an `if` that reads a state
- **THEN** `-explain` says `SSR: places a shard inside a block, which renders again in the browser: place it at page level, inside an element that state hides (hidden?={ … }), and with Lazy it loads when first shown`

#### Scenario: A shard shown by state
- **WHEN** a page places `files.Lazy(args, Spinner())` at page level inside `<div hidden?={ tab.Get() != "files" }>`
- **THEN** the view equals the server's for the tab at its start and the attribute follows the state; at run time the island loads when the wrapper is first shown, once, and stays mounted when hidden again (`internal/coherence/pages` `TestPagesCoherence`, `TestPageSiblingSteps`; `browser/test/runtime.lazyHidden.test.mjs`)

#### Scenario: A fallback that is a value
- **WHEN** a page places `later.Defer(spinner)`, `spinner` a `templ.Component` variable
- **THEN** `-explain` says `SSR: places a shard whose fallback is not nil or a call of a component: write nil or @Component(args) there`

#### Scenario: Children
- **WHEN** a template places `@later.Component() { <p>lost</p> }` or `@later.Defer(nil) { <p>lost</p> }`
- **THEN** generation fails at each placement with `an island takes no children: its content is rendered by the server for each request; pass values as arguments`

#### Scenario: A shard placed through two components of another package
- **WHEN** a page passes `n.Get()` to `kit.RelayPlace`, which passes it on to `kit.Place`, which places `base.Spot`, a shard of a third package
- **THEN** the view places the shard, with no warning (`internal/templgen` `TestNestedCallee`, page `Spots`: `pages_templ.go.golden` places `nestedcallee.spot`)

### Requirement: Streams are handles in a view
A page's view SHALL hold a stream (`ui.NewStream0` to `ui.NewStream3`) as it
holds a resource or a procedure: a handle, read whole, whose calls, `Each`,
`Pending` and `Failed`, a handler or a marker makes in the browser; a stream
SHALL not stop the page. A stream or a resource handle passed to a component
of another package SHALL build.

#### Scenario: A page with a stream
- **WHEN** a page's handler calls `Ticks.Each(3, ...)` and its markup reads `Ticks.Pending()` and `Ticks.Failed()`
- **THEN** the page has a view, and the view's region, identities and reads equal the server's

#### Scenario: Handles passed to another package
- **WHEN** blocks pass a stream handle and a resource handle as arguments to components of another package
- **THEN** both blocks build with no warning

### Requirement: Components, children and values in a view
A page's view SHALL call components with children, make and render component
values, declare `Ref` and `Derived`, spread attributes and call generic
components as a block does, with the page's own rules for state and reads.

#### Scenario: A page with all of it
- **WHEN** the case pages `/children`, `/refs` and `/spreads` render on the server and their views in the browser
- **THEN** each page region, with the state identities and the reads, equals the server's

### Requirement: The view navigation in a slash tree
In a tree whose addresses end in a slash, a view navigation and a page data
request SHALL be answered at the page's slash address as in any tree: the
frame document for the view navigation, the page data request's checks for
the other. The same request to the page's address without the final slash
SHALL be answered with the tree's redirect, `308` to the slash address, as a
submission would.

#### Scenario: The slash address
- **WHEN** `POST /posts/2/` is sent as a view navigation with the frame on screen to a slash tree whose page `/posts/{id}` has a named view
- **THEN** the answer is 200 with `X-Templstack-View: 1` and an empty region, and the page data request to `/posts/2/` with no reads is refused with 400

#### Scenario: The other form
- **WHEN** the view navigation, or the page data request, is sent to `/posts/2`
- **THEN** each is answered 308 to `/posts/2/`

### Requirement: Field bindings, the leave guard and the leave triggers in a view
A page's view SHALL build with the constructs of "Field bindings, the leave guard and the leave triggers in a block", at page level and in a block, with the rules and the stop of that requirement; the browser's render of the page region SHALL equal the server's. A view whose module writes them SHALL import `blockMarkers.js` once, and a view that does not SHALL NOT.

#### Scenario: The markers page
- **WHEN** a page binds the fields of a struct state and of keyed rows (every control kind) at page level and in a block, guards the page with a condition over state, and spreads `on.Leave`, `on.Flash` and `on.Failure`
- **THEN** it has a view, and the browser's render equals the server's (`/markers` of the pages suite)

#### Scenario: The module imports what it uses
- **WHEN** the view modules of `/markers`, `/refs` and `/blocks` are read
- **THEN** only `/markers`'s imports `./blockMarkers.js`, once, and writes `b.bindField(`; the tree's expression table imports it once

### Requirement: ui.NotFound in a view or a block
A view or a block SHALL build with `@ui.NotFound(c)` when `c` is `nil` or a call of a component of the module (of the page's package or of another package of the module that generates), not generic and not written in Go. The browser SHALL write the body of `c`, or nothing for `nil`, where the server renders `c` and sets the status 404 on a document's answer; the browser's render equals the server's markup. The decision SHALL stay in the template: the page's resource data decides, and the browser, which has the same data, takes the same branch.

#### Scenario: A page that decides it has nothing to show
- **WHEN** a page reads a resource and, for 4 rows, calls `@ui.NotFound(goneRow(rows[3].Title, len(rows)))`, otherwise writes `found`, then `after` and `@ui.NotFound(nil)`; and is rendered by the server and by its view
- **THEN** the page region is equal, and the server's answer to the document load is 404 (`/notfound` of the pages suite)

#### Scenario: In a block
- **WHEN** a block calls `ui.NotFound` with a component and with `nil`
- **THEN** the browser's render equals the server's (`NotFound`)

#### Scenario: In the verdicts
- **WHEN** `-explain` lists a page that calls `@ui.NotFound(missing(strconv.Itoa(n)))` and `@ui.NotFound(nil)` in a `switch`
- **THEN** its verdict is `view; navigable`

#### Scenario: A component held in a variable
- **WHEN** a page binds `body := missing("x")` and calls `@ui.NotFound(body)`
- **THEN** the page has no view: `server: has an expression the browser cannot run: result of missing of type templ.Component is not supported in a reactive expression`

### Requirement: templ.Raw in a view or a block
A view or a block SHALL build with `@templ.Raw(s)` of a string the browser computes (a resource's field, a parameter, a constant, a function the translator translates), written by `b.raw(s)`, unescaped as templ writes it. It SHALL stop with `writes templ.Raw of HTML the browser cannot compute (REASON): return the HTML from a resource, or place it through a shard` for HTML Go computes at render, and with `writes templ.Raw with errors: pass the HTML alone, and handle the errors where it is made` for a call with more than one argument or a spread.

#### Scenario: Raw HTML in a view
- **WHEN** a page writes `@templ.Raw(r.Title)` for each row of a resource, `@templ.Raw("&amp;&nbsp;<!-- c --><br><b>open")` and `@templ.Raw(icon("trash"))` of a package function of constants
- **THEN** the browser's render equals the server's, entities, a comment, a void element and an unclosed element included (`/raw`)

#### Scenario: In a block
- **WHEN** a block writes `@templ.Raw` of a parameter
- **THEN** the browser's render equals the server's (`Raw`)

#### Scenario: HTML that Go computes
- **WHEN** a page writes `@templ.Raw(fmt.Sprint(greeting))`, and a block the same
- **THEN** the page's verdict is `server: writes templ.Raw of HTML the browser cannot compute (calling fmt.Sprint is not supported in a reactive expression): return the HTML from a resource, or place it through a shard`, and the block's stop is the same text

#### Scenario: With errors
- **WHEN** a block writes `@templ.Raw` with an error as its second argument
- **THEN** the block stops with `writes templ.Raw with errors: pass the HTML alone, and handle the errors where it is made`

### Requirement: The ctx rule in a view or a block
In a view or a block the template's `ctx` SHALL appear only as the first argument of a call whose callee is declared in a package of the framework's module and, in package `ui`, is a method (`State`, `Query`, `res.Get`, `f.At`): any other use SHALL stop with `X reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server`. A function of package `ui` given `ctx` (`ui.Request`, `ui.Cookie`, `ui.Flashed`, `ui.Session`, ...) SHALL stop with `X reads the request: take the path from the page's parameters, the query from URL state (Query), cookies, headers, the session or the viewer from a resource; or mark the component //templstack:server`. The message SHALL replace the translator's where a translation fails on such a use, and name the use as written.

#### Scenario: A function given ctx
- **WHEN** a page writes `{ viewerOf(ctx) }` with `viewerOf` a function of its package that reads `ctx.Value`
- **THEN** its verdict is `server: viewerOf(ctx) reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server`

#### Scenario: A value of ctx
- **WHEN** a page writes `{ ctx.Value(viewerKey{}).(string) }`
- **THEN** its verdict is `server: ctx.Value(viewerKey{}) reads the request through ctx: …` with the same text

#### Scenario: A function of package ui
- **WHEN** a page writes `{ ui.Cookie(ctx, "theme") }` or `{ ui.Request(ctx).URL.Path }`
- **THEN** its verdict is `server: ui.Cookie(ctx, "theme") reads the request: take the path from the page's parameters, …` and, for the second, `ui.Request(ctx).URL.Path reads the request: …`

#### Scenario: In a component a block calls
- **WHEN** a block calls `greet`, whose body calls `viewer(ctx)`
- **THEN** the block stops with `calls greet, whose body viewer(ctx) reads the request through ctx: …`, at the place in the callee

### Requirement: Stops that name what to write instead
A view or a block SHALL stop at `ui.Fail`, `ui.Redirect` and `ui.Moved` with `calls ui.NAME: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server`; at a read of a package variable with `reads NAME, a package variable: the browser has no value for it; use a constant, a parameter or a resource`; and a page function written in Go with `a page function written in Go: write it as a templ page, or mark it //templstack:server`.

#### Scenario: A decision
- **WHEN** a page calls `ui.Fail` and a block calls `ui.Fail`
- **THEN** the page's verdict and the block's stop say `calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server`

#### Scenario: A package variable
- **WHEN** a page reads `greeting`, a package variable
- **THEN** its verdict is `server: reads greeting, a package variable: the browser has no value for it; use a constant, a parameter or a resource`

#### Scenario: A page written in Go
- **WHEN** a page is a Go function
- **THEN** its verdict is `server: a page function written in Go: write it as a templ page, or mark it //templstack:server`

### Requirement: A component marked //templstack:server
A component marked `//templstack:server` SHALL never be built for the browser, and its body, which may read the request, SHALL not be judged. A page or a block that calls it SHALL stop with `calls NAME, which is marked //templstack:server, so the browser cannot render it; place it as an island: var NAME = ui.NewShardN("PKG.NAME", C) and @NAME.Component(ARGS), or mark the page //templstack:server`, `ui.NewShard0` to `ui.NewShard3` by the number of parameters, and with more than three parameters `a shard of C with at most three arguments (ui.NewShard0 to ui.NewShard3)`. `-explain=all` SHALL list the component as `//templstack:server`.

#### Scenario: A page and a block that call it
- **WHEN** a page calls `@Comments("x")` of a marked component, once at page level and once inside an `if` over state
- **THEN** the page has no view, its verdict and the block's stop say `calls Comments, which is marked //templstack:server, so the browser cannot render it; place it as an island: var comments = ui.NewShard1("servermark.comments", Comments) and @comments.Component(id), or mark the page //templstack:server`, and the component's stop is `//templstack:server`

### Requirement: A view whose component reads a resource of its package navigates through the server
A page whose view renders a component that reads a resource declared as a package
variable of the component's package, which the reads of the page's function do
not list because only the rendering finds it, SHALL have a view whose navigation
goes through the server: its verdict SHALL say `renders a component that reads
R, a resource of its package, which only rendering finds (at FILE:L:C)`. A page
whose view renders a component of a package behind middleware that guards code,
that is not the code group of the page's view, SHALL have no view, as for any
guarded callee. A component that reads a form of its package SHALL be rendered
by the view as a form the page writes itself: a view navigation answers only
where the form's package placed it.

#### Scenario: A resource read in a component
- **WHEN** `Feed`'s component reads the resource `count` of its package
- **THEN** `Feed` has a view and the verdict `navigation=renders a component that reads count, a resource of its package, which only rendering finds (at feed.templ:10:3)`, and `Home`, which reads a procedure, has no stop and no reason to navigate through the server

#### Scenario: A guarded callee
- **WHEN** a public page's view calls `admin/kit.Busy`, which reads `admin`'s procedure
- **THEN** the page has no view and its stop is `calls kit.Busy, whose expressions are behind the middleware of PKGPATH/admin, which is not the code group of the page's view (at public.templ:10:3)`

### Requirement: A statement's stop is classed by the statement
`-explain=all` SHALL give the stop of a `{{ }}` statement the browser cannot run
the class `stmt`, whatever the statement reads: a call made for its effect and
an assignment of two values from one expression. A statement that assigns an
expression which reads `ctx` outside a call of the framework SHALL be classed
by the ctx rule, `ctxRead`, which the rule's message takes first.

#### Scenario: Three statements
- **WHEN** a page holds `{{ touch(1) }}`, `{{ a, b := two() }}` and `{{ n = one(ctx) }}`
- **THEN** the stops are of classes `stmt`, `stmt` and `ctxRead`, the first two with `has a {{ }} statement the browser cannot run: calls touch for its effect` and `a, b := two() takes two values from one expression, which a template cannot`

### Requirement: Shard handles in a view
A page's view SHALL hold a shard's handle (`ui.Shard0` to `ui.Shard3`) of its
package, or one another package exports, as it holds a resource, a procedure or
a stream: `Refresh` in a handler, `Pending()` and `Failed()` read in the
template, the handle passed to a component, a shard that a component of the
view's package reads as a hidden handle. The view SHALL name a shard of its own
package by the name its declaration gives, as `a component's form` does, and
that reaches every instance of the shard on the page, the islands the view
placed included; a view that cannot read the declaration SHALL stop with the
message of a component's form.

#### Scenario: Handles in a view
- **WHEN** `Home` refreshes `panel` and reads `results.Pending()`, `results.Failed()`, `rows.Failed()` (assigned in `init`), places `results.Defer(q, nil)` and `panel.Component()`, passes `results` to `busy` and calls `spinner` and `kit.Status`, which reads `kit`'s unexported shard
- **THEN** `Home` has a view with no stop and its generated files type-check (`internal/templgen` `TestShardHandles`)

#### Scenario: The case page
- **WHEN** the case page `/shardhandles` renders on the server and its view in the browser
- **THEN** each page region, with the state identities, equals the server's (`internal/coherence/pages` `TestPagesCoherence`, page `/shardhandles`)

### Requirement: A shard declared in init is read among the init's statements
A page's view SHALL read the name and the options of a shard it places, of its
package or of another package of the module, and the name of a server event of
its package, from the declaration `var x = ui.NewShardN("name", F,
options...)`, or, for a declaration without a value, from the one assignment `x =
CALL` among the top-level statements of a `func init`, whatever other statements
the init holds. The name SHALL be a constant (a constant expression too), each
option a call of `ui.Live`, `ui.Debounce`, `ui.Every` or `ui.TimeLimit` with a constant duration,
in any order, and the view SHALL write the words in the order `debounce=MS`,
`every=MS`, `limit=MS` (`limit=0` for `ui.NoLimit`), `live`. The address of the variable, `&x`, SHALL not make the
declaration unreadable when it goes only to a parameter of type `ui.Refreshable`
of a function of package `ui` (`ui.Refreshes(&x)`, `ui.Invalidate(&x)`), or to
the registry of a package's generated forms file (`gen.RegisterHandles`), which
only read it. A shard whose declaration the generator cannot read SHALL
stop the view, class `shardDecl`: an assignment inside a structure of the init
(an `if`), by a function literal, an address handed to any other function, or
more than one assignment SHALL stop it with `places the shard X, whose declaration the generator cannot
read: declare it in its package as var X = ui.NewShardN("name",
Component, options), each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with
constant durations`; a name that is not a constant with `places the shard X,
whose name the generator cannot read: EXPR is not a constant; give ui.NewShardN a
constant string`; an option that is not such a call with `places the shard X,
whose option the generator cannot read: EXPR; each option a call of ui.Debounce,
ui.Every, ui.TimeLimit or ui.Live with constant durations`. Each message SHALL end with the
place of the placement.

#### Scenario: Shards set in init among other statements
- **WHEN** a page places `list.Defer(nil)`, `list` assigned in an `init` after `count := 0; count++` with `ui.Live(), ui.Debounce(pause)` and a constant `listName`, and its address taken by a procedure's `ui.Refreshes(&list, &board)` and by `ui.Invalidate(&list)`, and another places `board.Component()`, set with `ui.Every(2*time.Second), ui.Debounce(pause)`
- **THEN** both pages have a view with no stop, whose placements are `b.island("defer", ["shardinit.list", "debounce=300", "live"], [], null)` and `b.island("component", ["shardinit.board", "debounce=300", "every=2000"], [], null)` (`internal/templgen` `TestShardInit`)

#### Scenario: A name or an option that is not a constant
- **WHEN** a page places a shard set in `init` with the name `nameOf(count)`, another with `ui.Debounce(delay)`, another with `ui.TimeLimit(delay)`, `delay` a variable, and another with an option `steady()` that a function makes
- **THEN** each view stops, class `shardDecl`, with the message of the name, or of the option naming `ui.Debounce(delay)`, `ui.TimeLimit(delay)` or `steady()`, at the placement (`internal/templgen` `TestShardInit`; for a `ui.Debounce` or `ui.Every` that is not constant, `TestShardDeclarations`)

#### Scenario: An assignment the generator cannot count on
- **WHEN** a page places a shard assigned inside an `if` of an `init`, one whose address `keep(&handed)` goes to a function of the package, and one assigned by a function literal held in a package variable
- **THEN** each view stops, class `shardDecl`, with the message of an unreadable declaration (`internal/templgen` `TestShardInit`)

#### Scenario: A shard of another package
- **WHEN** a page places `kit.Cards.Component("a")` and `kit.Cards.Defer("b", kit.Loading())`, `kit.Cards` declared in package kit with `ui.Debounce(300*time.Millisecond), ui.Live()`, and `kit.Panel.Lazy(nil)`, `kit.Panel` assigned in kit's `init`; and another page places `kit.Built.Component()`, made by a function
- **THEN** the first page has a view whose placements are `b.island("component", ["shardforeign.cards", "debounce=300", "live"], …)` and `b.island("lazy", "shardforeign.panel", [], null)`, and the second stops with `places the shard kit.Built, whose declaration the generator cannot read: declare it in its package as var Built = ui.NewShardN(…)` (`internal/templgen` `TestShardForeign`)

#### Scenario: A time limit in a declaration
- **WHEN** a page places `limited.Defer(nil)` declared in `init` with `ui.Live(), ui.TimeLimit(pause), ui.Every(2*time.Second)`, `pause` a constant of 300 ms, and `lifted.Defer(nil)` with `ui.TimeLimit(ui.NoLimit)`
- **THEN** the views have no stop and place `b.island("defer", ["shardinit.limited", "every=2000", "limit=300", "live"], [], null)` and `b.island("defer", ["shardinit.lifted", "limit=0"], [], null)` (`internal/templgen` `TestShardInit`)

### Requirement: A page's reads include the components it renders at page level
The `reads` of a page's view SHALL list, at its place in render order, the reads
of each component of the module that the page renders at page level (not in a
branch, a loop, the children of a component or a function literal), of its
package or of another, whose own reads are known before rendering by the rules of
a page's: a read at its top level with arguments that are its parameters, a
constant or a value a read's arguments may hold. The entry SHALL be the
component's reads function applied to the page's captures of the component's
hidden handles, the JavaScript of each argument a read uses (`undefined` for
the others) and `$q`; a component that a component renders at its top level
SHALL add its reads to that component's, transitively. A component that reads
nothing while rendering (`Pending()` alone) SHALL add none and leave the
navigation in the browser. A component of the page's package that reads a
resource of its package as a hidden handle SHALL join in the same way. A
component rendered in a branch, a row, children or a function literal of the
page, passed as a value to another component (`@Wrap(Header(id))`), or reading
in a branch of its own, or with an argument that depends on a read, SHALL keep
the page's navigation through the server, and `-explain` SHALL say so after
`server navigation: `: `reads R through C in a branch` (the reason of the
page's own reads, with `through C` naming the component), `renders C, which reads
R in a branch` (the component's own reason, at its place), `renders C, which
reads R with an argument that depends on the read of R`, `passes C, which reads
R, to another component as a value, which renders it where and as often as it
chooses`. A result whose fields neither the component's file nor the components it passes
the result to read SHALL warn once,
at the page, when the view lists the read: `the resource R is read at FILE:L:C by
a component that the view of page P renders, so its whole result reaches the
browser on a navigation: field T.F is read nowhere in that component's file;
return a view type that holds only what the page shows`.

#### Scenario: Components of the page's package and of another
- **WHEN** the page `Lifted(id int)` renders `Header(id)` (reads `Viewer` by `id`), `kit.Panel(id+1, "x")` (reads `cards` by its first parameter, not by the label, and renders `Badge`, which reads `badges` by a constant and its parameter) and `Pending()` (asks `Viewer.Pending()` only)
- **THEN** the page's reads function is `(c0, $q) => { return [...(Header's reads)(1, ((id) => id)(c0), $q), ...(Panel's reads)(2, 3, ((id) => $.add(id, 1n))(c0), undefined, $q)]; }`, Panel's holding Badge's reads at its place (`internal/templgen` `TestComponentReads`: `testdata/compreads/reads.js.golden`)

#### Scenario: A component of the page's package that reads its own resource
- **WHEN** the page `Feed` renders a component that reads `count`, a resource of its package
- **THEN** its verdict has no navigation reason, and its reads are `[...((v_count, $q) => { return [[v_count, []]]; })(0, $q)]` (`internal/templgen` `TestFormHandles`: `testdata/formhandles/formhandles.golden`)

#### Scenario: Reads only rendering finds
- **WHEN** the page `InBranch` renders `Header(id)` inside an `if` that reads a state, `OwnBranch` renders `HeaderBranch`, which reads `Viewer` in an `if` of its own, `Dependent` renders `HeaderDependent`, which reads `Viewer` by the result of another read, and `AsValue` renders `Wrap(Header(id))`
- **THEN** each page has a view and navigates through the server, its reads null and its reasons `reads Viewer through Header in a branch (at pages.templ:55:4)`, `renders HeaderBranch, which reads Viewer in a branch (at pages.templ:17:8)`, `renders HeaderDependent, which reads Viewer with an argument that depends on the read of Viewer (at pages.templ:24:7)` and `passes Header, which reads Viewer, to another component as a value, which renders it where and as often as it chooses (at pages.templ:77:8)` (`internal/templgen` `TestComponentReads`)

#### Scenario: Fields a component never reads
- **WHEN** `Lifted` lists the read of `cards` by `kit.Panel`, whose file never reads `Card.Secret`, and the file's `OwnBranch` follows `Viewer`, whose `Person.Email` the file never reads
- **THEN** the generator warns of `Card.Secret` at the page (`the resource cards is read at ...kit/kit.templ:6:10 by a component that the view of page Lifted renders ...`) and of `Person.Email` once, as followed (`the resource Viewer is followed by the browser ...`), and of nothing else: `Badge`'s result, a string, holds no field (`internal/templgen` `TestComponentReads`)

#### Scenario: Equal to the server's
- **WHEN** the case page `/compreads` renders `kit.Header(size.Get()*3, title, "unused")` (reads `greeting`, renders `Badge`), a component of its own package that reads `Rows` by its parameter, and `kit.Badge(7)`
- **THEN** the sets the view reads and its reads export lists equal the server's, in the server's order (`internal/coherence/pages` `TestPagesCoherence`, page `/compreads`)

### Requirement: The island hint of a server-marked component of another package
A page that calls a component marked `//templstack:server` of another
package SHALL stop with the message of a server-marked component, whose island
hint spells what the caller's author can write: the shard is declared in the
component's own package, which renders it, under an exported name, and placed
from the caller by that handle: `place it as an island: declare it as a shard in
package kit: var ThreeShard = ui.NewShard3("kit.three", Three), and place it with
@kit.ThreeShard.Component(a, b, c)`, `ui.NewShard0` to `ui.NewShard3` by the
number of the component's parameters. A component with more than three
parameters SHALL keep the hint of the same package: `a shard of Wide with at most
three arguments (ui.NewShard0 to ui.NewShard3)`. The same-package hint SHALL be
unchanged.

#### Scenario: Another package's marked components
- **WHEN** the page `CallsThree` calls `kit.Three("x", 1, "y")` and `CallsWide` calls `kit.Wide("a", "b", "c", "d")`, both marked `//templstack:server` in `kit`
- **THEN** `CallsThree` stops with `calls kit.Three, which is marked //templstack:server, so the browser cannot render it; place it as an island: declare it as a shard in package kit: var ThreeShard = ui.NewShard3("kit.three", Three), and place it with @kit.ThreeShard.Component(a, b, c), or mark the page //templstack:server (at page.templ:9:3)`, and `CallsWide` with `... place it as an island: a shard of Wide with at most three arguments (ui.NewShard0 to ui.NewShard3), or mark the page //templstack:server (at page.templ:16:3)` (`internal/templgen` `TestServerMarkedForeignHint`)

### Requirement: A view's handles are read at first use and checked at start-up
The generated registration of a page's view, `gen.RegisterView(key, source,
reads, names, handles)`, SHALL read no package-level value in `init`: `names`
SHALL be the handles' variables as the page writes them (`"save"`, and `"kit.listen"`
for a handle of another package that the registry gives), and `handles` a
function that returns them, both `nil` for a view with none. The view's
payload of handles (each form as its capture) and the names of the forms among
them SHALL be computed once, at the view's first use, so that a handle whose
declaration reads a variable that another `init` assigns (`ui.Refreshes(&list)`)
is read once every `init` ran. `RegisterHandles`, which the forms file of a
package calls from `init`, SHALL record a pointer to each handle's variable, and
`gen.Handle` SHALL read the variable at each call. `ui.Assets()` SHALL check
every registered view once every package's `init` ran, and SHALL panic with
`ui: the view of page KEY: its handle NAME was never created: assign it in its
declaration, or in an init function of its package` for a procedure, a stream,
a shard, a resource or a form of no name (`NAME` the variable as written, or the position of the
handle from 1 for an unnamed one), and with `ui: the view of page KEY: its
handle NAME: ERR` for a handle the wire format cannot write.

#### Scenario: A handle another init assigns
- **WHEN** a view is registered with the procedure `add`, declared with `ui.Refreshes(&list)`, and `list` is assigned afterwards
- **THEN** the view's module, built after the assignment, lists the procedure with the shard: `export const handles = [["uiViewTest.lateAdd","overlap",["uiViewTest.lateList"]]];` (`ui` `TestViewHandlesReadAtFirstUse`)

#### Scenario: A handle never created
- **WHEN** a view is registered with `save`, a `Proc0[int]` never assigned, and `ui.Assets()` is called
- **THEN** it panics with a message that names the view's key, `save` and `never created` (`ui` `TestViewHandleNeverCreated`)

#### Scenario: Every kind of handle never created
- **WHEN** a view's second handle is a `Proc0`, a `Stream0`, a `Shard0`, a `Resource0` or a `Form` that was never assigned, named `late` or unnamed
- **THEN** the handles' check fails for each kind with `ui: the view of page KEY: its handle late was never created: assign it in its declaration, or in an init function of its package`, and unnamed with `its handle 2 was never created`; a procedure, a stream, a shard, a resource and a form that were created pass (`ui` `TestViewHandleOfEachKindNeverCreated`)

#### Scenario: A shard never created
- **WHEN** a view is registered with `list`, a `Shard1[int]` never assigned, and `ui.Assets()` is called
- **THEN** it panics at start-up, not at the view's first use, with a message that names the view's key and `its handle list was never created` (`ui` `TestViewShardNeverCreatedAtStartUp`)

#### Scenario: A handle the wire cannot write
- **WHEN** a view is registered with a function as its first handle and the views are checked
- **THEN** the check panics naming the view and `handle 1` (`ui` `TestViewHandleNeverCreated`)

#### Scenario: Forms among the handles
- **WHEN** a view's handles are `formRenderSecret.At("x")`, a resource, `formRenderPlain` and `formRenderSecret`
- **THEN** the payload names each form as its capture, `[["uiFormRender.secret","x",{}],"uiResourceTest.how",["uiFormRender.plain",{}],["uiFormRender.secret",{}]]`, and the view's forms are `uiFormRender.plain` and `uiFormRender.secret`, each once, sorted (`ui` `TestViewHandlesForms`)

#### Scenario: The generated registration
- **WHEN** the pages of `testdata/pageviews` and `testdata/formhandles` are generated
- **THEN** a page with no handle registers `, nil, nil)`, a page with `listRows` registers `[]string{"listRows"}, func() []any { return []any{listRows} }`, one that also takes `kit`'s `listen` by the registry registers `[]string{"save", "kit.listen"}` and a function (`func() []any {`), and `kit`'s forms file registers its handles as `"PKGPATH.name": &name` (`internal/templgen` `TestPageViewsChangeOnlyTheirLines`, `TestFormHandles`)

#### Scenario: A late capture in a view
- **WHEN** the case page `/latecapture` captures `lateAdd`, declared with `ui.Refreshes(&lateList)`, `lateList` assigned by the `init` of `zz_late.go`, which runs after the init of the page's generated file
- **THEN** the view's handles are read after that init, and its region, with the state identities, equals the server's (`internal/coherence/pages` `TestPagesCoherence`, page `/latecapture`)

#### Scenario: The refresh example
- **WHEN** the page `/{$}` of `examples/refresh`, which registers its procedure `add` and places the shard `list`, is rendered by the server and by the browser
- **THEN** the pages look the same after a server navigation, a navigation the browser renders and an interaction (`examples/refresh` `TestDifferRefresh`, with the `e2e` build tag)

### Requirement: The unread-fields warning counts what the page renders
The warning that a view lists the read of a resource whose fields the page
never reads SHALL count the reads of what the page renders, not of what its
file reads: a field read only by a component marked `//templstack:server`, by a
component the page does not render, or by a Go function such a component calls
SHALL be named as read nowhere. A field a method the page calls reads, or a
component of another file the page renders reads, SHALL count as read. A
struct the page or a component it renders passes to a component counts the
fields that component reads, through the components it renders, when the
generator can read it (of the page's package or of another package of the
module, also when it passes the struct on to a second component, of its own
package or of a third); passed to anything else (a Go function, a component value, a component
of another module, a component marked `//templstack:server`, a shard
placement) it counts every field; a call of `rx`, `on` or `templ` counts
nothing. A field no one reads SHALL still be named. The
reads of a component a view lists count that component's function the same
way. The texts SHALL say `read nowhere by the page`, and `by that component` for
a component's.

#### Scenario: Five pages of one file set
- **WHEN** `GoFunc`, `Marked`, `Method`, `Shown` and `Whole` of `testdata/viewfields` list the reads of `rc`, `ra`, `rb`, `person` and `rd`
- **THEN** the warnings name `field C.Email` (read only by a Go function of a component the page does not render), `field A.Email` (by a marked component), `field B.Email` (a method reads `Name`), `fields Person.Email, Person.Secret`, and `field D.Email` (a component of another file reads `Name`), each as `the resource R is read by the view of page P, so its whole result reaches the browser on a navigation: ... read nowhere by the page; return a view type that holds only what the page shows` (`internal/templgen` `TestViewReadsCountThePageOnly`)

#### Scenario: Structs passed to components
- **WHEN** `Locals` passes the followed `local` whole to `label`, a component of its package that shows `Label`, and `Top` renders `topCard`, which passes the read of `top`, a `Card`, to `kit.ItemCard` (shows `Title`, and `Kind` through `Badge`)
- **THEN** the warnings name `field Local.Note` as read nowhere by the page, and `fields Card.ID, Card.Extra` as read nowhere by that component, and name no field of `Card` that `kit.ItemCard` or `kit.Badge` reads (`internal/templgen` `TestPassedReadsCountTheCallee`, pages `Locals`, `Top`)

#### Scenario: A struct handed whole to a callee the generator cannot read
- **WHEN** a page hands a resource's result to a Go function of another package, to a component value and to a component of a package that does not generate, and a control page reads its title and hands it to nobody
- **THEN** the first three warn of no unread field, and the control warns `field Control.Body is read nowhere in this file` (`internal/templgen` `TestPassedWholeToUnreadableCallees`)

#### Scenario: A struct handed whole to a component of another module
- **WHEN** a page hands `widgets.Item` whole to `widgets.Card`, a component written in Go of another module, and another page reads only the title of its own `Local`
- **THEN** the first page warns of no field and the second warns `field Local.Body is read nowhere in this file` (`internal/templgen` `TestPassedWholeToAnotherModule`)

#### Scenario: Fields read two components deep in another package
- **WHEN** a page passes a resource's `base.Item` to `kit.Relay`, of another package, which passes it on to `kit.ShowNote` of its package, which shows `Note`, and to `base.Show` of a third package, which shows `Title`, and `Item` has a field `Extra` that no component shows
- **THEN** the only warning is `field Item.Extra is read nowhere by the page`, none for `Title` or `Note` (`internal/templgen` `TestNestedCallee`, page `Items`)

### Requirement: A failed read of a view navigation is told once
A view navigation whose read fails (an error, a panic of the resource's
function, a status the function chose) SHALL answer as the page's `GET`
navigation answers, and every failure of its reads SHALL be told to the error
hook exactly once: the failure the fallback render fails on itself is told as
the `GET` navigation tells it (`Kind: "page"`), not as the batch's read; a read
that failed in the batch only (arguments the page does not read, a failure that
does not come again, a read after the one the render stops at) SHALL be told
after the render, as the batch's (`Kind: "resource"`). When that render
ended with its context done, such a failure SHALL be told with the status of
the answer in place of its own: 503 while the client is there, 500 when it
went away. A page data request that
no navigation follows SHALL tell the resource's own failure, once, with kind
`resource`.

#### Scenario: A read that fails
- **WHEN** a view navigation reads a resource that returns an error, panics or fails with a chosen status
- **THEN** the answer equals the `GET` navigation's and the hook is told what the `GET` told, once (`ui` `TestViewNavigationTellsAsTheGETDoes`, `TestViewNavigationTellsAFailedReadOnce`)

#### Scenario: A failure the fallback render does not repeat
- **WHEN** a read fails in the batch and the fallback render does not fail on it, or stops at an earlier read
- **THEN** the answer equals the `GET` navigation's, and that failure is told once, after the render, with kind `resource` (`ui` `TestViewNavigationTellsEveryHeldFailure`)

#### Scenario: A page data request alone
- **WHEN** a page data request reads a resource that returns an error or panics
- **THEN** the answer is `200` and the hook is told once with kind `resource` (`ui` `TestPageDataWithoutNavigationTellsAFailedRead`)

#### Scenario: A render that ends with its context after a failed read
- **WHEN** a view navigation's read returns an error and the page's chain cancels the context of the render, the client still there
- **THEN** the answer is 503 and the hook is told once with kind `resource` and status 503 (`ui` `TestEndedRequestToldOnEveryPath`: `view_navigation,_the_page's_chain`)

### Requirement: A view navigation asks a live resource's audience behind the resource's chain
A view navigation SHALL read the generation of a live resource it was sent only
once the resource's own middleware chain handed the endpoint's request on, as the
live connection does, and before the resource's reads. A visitor that chain
refuses SHALL get its refusal and no code of the resource's package SHALL run
for them; one it admits SHALL get the frame document with the generation. An
audience function that fails or panics SHALL fail the navigation's reads as it
fails the page's render: the answer SHALL be the page's `GET` navigation answer,
the panic SHALL NOT leave the handler, and no read SHALL run after it.

#### Scenario: A guard that exempts its page by path
- **WHEN** the resource's chain refuses its endpoint's request without the cookie `member`, and a view navigation reads it, without and with the cookie
- **THEN** the first answer is `403 forbidden` and the audience function did not run; the second is `200` with the view header and the function ran once (`ui` `TestViewNavigationAudienceBehindTheResourcesChain`)

#### Scenario: An audience that panics
- **WHEN** the audience function panics and a view navigation reads the live resource and another
- **THEN** the answer equals the page's `GET` navigation, no panic leaves the handler, and only the page's own read ran (`ui` `TestViewNavigationAudiencePanics`)

### Requirement: Each marker names the state the view's marker names
The pages coherence suite SHALL compare, for each marker of the server's page
region and of the view's markup, in the markup's order (a reactive text, an
effect, a block's start, a `data-ts-REF` marker, a binding), the identities of the
signals its payload captures, not only the identities of the region as sets: a
view whose two states took each other's identity SHALL fail the suite, since a page
refresh, a kept element and a shard's request pair state by identity. The
driver SHALL list, per marker in the markup's order, the identities its entry
captures, sorted, and the suite SHALL compare them with those the server's payloads
name (`markerSignals`), the derived values of the page's table counted.

#### Scenario: Two states that took each other's identity
- **WHEN** the markers of a region are read (`data-ts-ab12.0` capturing `0:0`, `.1` capturing `0:2`, a reactive text capturing `0:1` and a derived value, a model binding capturing `0:1`, an effect capturing none, a handler capturing `0:0`, a block capturing `0:3`), and a view whose states `0:0` and `0:1` swapped is read
- **THEN** the markers' signals are `[[0:0] [0:2] [0:1] [0:1] [] [0:0] [0:3]]` for the server's and differ for the swapped view, where `sameIDs` of the sets agrees (`internal/coherence/pages` `TestMarkerSignals`)

#### Scenario: Every case page
- **WHEN** the suite renders each case page in development and its view in Node
- **THEN** the signals of each marker, in order, are equal in the view and the server (`internal/coherence/pages` `TestPagesCoherence`)

### Requirement: An optional string parameter in a view
The last parameter of a page of type `*string` (nil when the address leaves its
segment out) SHALL travel to the view as `null` or its string. In the view,
`p == nil`, `p != nil`, `*p` and passing `p` or `nil` to a component or a
function that takes a `*string` SHALL run as on the server, a link among them
(`links.Docs(p)`, `links.Docs(nil)`), in the page and in its blocks; `*p` of nil
SHALL panic as Go does, so the navigation goes to the server. A page whose
parameter is a typed one (`UnmarshalText`), also optional, an optional `*int` or
any other type SHALL keep its place on the server with a stop that says what a
view takes. For a navigation, the browser SHALL read the parameter from the
address on both patterns of the route: `null` for the one without its segment,
the string, escaped as the server reads it, for the one with it; a value the
server refuses SHALL leave the navigation to the server, and only the last
parameter MAY be left out.

#### Scenario: The parameter types
- **WHEN** the page check judges a page without parameters and pages that take `float64`, a named string type `Slug`, `*int`, `*string` and `*Code` whose pointer has `UnmarshalText`
- **THEN** only the plain page and the one that takes `*string` have a view; the others stop with `parameter x has type float64; a view takes string, int, []string or *string`, `parameter s has type Slug; a view takes string, int, []string or *string`, `parameter n is optional (*int): a view's optional parameter has type *string` and `parameter c has type *Code, whose UnmarshalText runs only on the server` (`internal/templgen` `TestPageParamTypes`)

#### Scenario: The view of a page with an optional parameter
- **WHEN** a page branches on `lang == nil`, shows `*lang`, and passes `lang` and `nil` to a component that shows it when it is not nil
- **THEN** it has a view whose source and reads are pinned, and its generated Go differs from the server-only build only by the view's lines (`internal/templgen` `TestPageViewSources`, `testdata/pageviews/views.js.golden`; `TestPageViewsChangeOnlyTheirLines`, `views.diff.golden`)

#### Scenario: Both patterns of the route
- **WHEN** the browser reads `/docs` and `/docs/en` for the pattern `/docs` and `/docs/{}`, `/docs/caf%C3%A9%20%3F%23` and `/docs/pt-BR/`, and `/{}/x` and `/{}/x/{}` for a page of a string and an optional one
- **THEN** the values are `[null]`, `["en"]`, `["café ?#"]`, `["pt-BR"]`, `["a", null]` and `["a", "b"]` (`browser` `navigateView.params.test.mjs`: `an optional string, last, is read from the route's two patterns: absent null, present read as a string`)

#### Scenario: What the browser refuses
- **WHEN** the address holds `a%2Fb`, `%2E`, `%2E%2E`, `a%5Cb`, `a%00b` or `%FF` for the optional segment, or the pattern `/docs` has no optional last parameter, or the optional one is not last, or two are optional
- **THEN** the browser reads nothing and the server decides (`browser` `navigateView.params.test.mjs`: `an optional string, last, is read from the route's two patterns: absent null, present read as a string`)

#### Scenario: Server and view agree
- **WHEN** the case page `Optional` renders at `/optional`, `/optional/en`, `/optional/a%3Cb%3E%26%22'%3F%23%25%2B%20`, `/optional/caf%C3%A9%F0%9F%98%80`, `/optional/javascript:alert(1)` and `/optional/...`
- **THEN** the view writes the server's markup, identities and reads (`internal/coherence/pages` `TestPagesCoherence`)

#### Scenario: A nil dereference falls back to the server
- **WHEN** a view dereferences its nil optional string (`$.deref(null)`) while a navigation renders it, and again when the server's answer for the address is a 500
- **THEN** `$.deref` panics with `runtime error: invalid memory address or nil pointer dereference` and gives a string as it is; the browser makes one server navigation of the same address, the route is marked (a later navigation is a `GET` with no data request), the page shows the server's answer, and for the 500 it loads the address as a document (`browser` `navigate.viewDeref.test.mjs`: all three tests)

#### Scenario: A handler and a function value that capture it
- **WHEN** a page whose parameter `lang` is a `*string` has a handler `func() { shown.Set(*lang) }` and passes a component a function value that reads `lang == nil` and `*lang`
- **THEN** each page has a view; the handler is written with the capture type `?t` and `$.deref(lang)`, and the function value is the page's capture `c0` applied to the function (`internal/templgen` `TestOptionalStringCaptures`, pages `Greet` and `Links`; `TestOptionalStringFixtureTypeChecks`)

#### Scenario: Nil to a keyed row
- **WHEN** a block's rows call a keyed component `row(name, nil)` whose second parameter is a `*string`
- **THEN** the page has a view, and the row and the function that gives its key both take `null` for the `nil` (`internal/templgen` `TestOptionalStringCaptures`, page `Rows`)

### Requirement: A redirect or a chosen status answers a view navigation
A redirect of the page's directory chain (an HTTP redirect of 302, 303, 307 or
308) SHALL answer a view navigation as it answers the page's `GET` navigation:
204, the destination in `X-Templstack-Redirect`, the build in
`X-Templstack-Page`, `Cache-Control: no-store`, no body and no `Location`,
with nothing behind the chain run, and a page data request alone SHALL get the
same answer without the page header. A destination with a query SHALL go whole,
a relative one as `http.Redirect` resolves it against the page's path, and
one the redirect rule refuses (another site, a scheme-relative address, a
backslash in the path or the query) SHALL be a 500 equal to the `GET`
navigation's, logged and told to the error hook with that navigation's, with no
redirect header and no `Location`. A read whose function calls `cx.Redirect(to)`
SHALL end the request alike in a view navigation and a page data request: the
same redirect answer, the reads after it not run, none of the reads' results
sent, and a destination refused as a chain's is. A read whose function calls
`cx.Fail(403)` or `cx.Fail(410)` SHALL be no redirect: the page data request
answers 200 with the item `[STATUS]`, a view navigation the `GET`
navigation's answer with that status, the reads around it all run.

#### Scenario: A chain redirects
- **WHEN** the page's chain answers `http.Redirect` with each of the four statuses to `/login`, `/login?next=%2Fposts%2F3` and `login`
- **THEN** a view navigation gets 204 with `X-Templstack-Redirect` `/login`, `/login?next=%2Fposts%2F3` and `/posts/login`, the build in `X-Templstack-Page`, `no-store`, `Vary` naming the navigate header, no body; a page data request the same without the page header; no page function and no read ran (`ui` `TestViewNavigationChainRedirectAnswers`)

#### Scenario: A destination the rule refuses
- **WHEN** the chain redirects to `https://evil.example/x`, `//evil.example/x`, `/login?next=a\b` or `/a\b`
- **THEN** the view navigation is the `GET` navigation's 500, both logged `ui: redirect destination refused` and told, nothing ran behind the chain (`ui` `TestViewNavigationChainRedirectRefused`)

#### Scenario: A resource redirects
- **WHEN** a batch reads `a`, one that calls `cx.Redirect("/signin")` and `b`
- **THEN** a view navigation and a page data request answer 204 with `X-Templstack-Redirect` `/signin`, the page header, no `Location`, `no-store` and no body, and two reads ran (`ui` `TestViewNavigationResourceRedirect`)

#### Scenario: A resource redirects off the site
- **WHEN** a read calls `cx.Redirect("https://evil.example/x")`
- **THEN** both paths answer 500 without a redirect header or `Location`, and each is logged and told (`ui` `TestViewNavigationResourceRedirectRefused`)

#### Scenario: A resource chooses a status
- **WHEN** a read among others calls `cx.Fail(403)` or `cx.Fail(410)`
- **THEN** the page data request is 200 with `[["t","a"],[STATUS],["t","b"]]`, and the view navigation equals the `GET` navigation's page with that status, byte for byte but the render's token (`ui` `TestViewNavigationResourceFail`)

### Requirement: The first-load check renders with the page's query
The development check of a first load SHALL render the view with the page's
query as the address carries it, so that URL state (`Query`, `QueryFlag`) and
what is bound to it start from the same values as the server's render did:
a bound control's value or checked, a condition on the state, a text and an
island's argument, whether the query is present, absent, empty or hostile. The
address SHALL be the one the page was shown at when the check started, not the
one the window holds once the view's module has loaded: a page left in place
meanwhile (`history.pushState`, a navigation) SHALL be checked at its own
address, its form actions and URL state included, and report no difference
that the next page's address made. A page that agrees with its server render
SHALL report nothing.

#### Scenario: A search page
- **WHEN** the check renders a view that binds `Query(ctx, "q", "")` to a search input, shows it in a text, a `hidden` attribute and an island's argument, for `?q=test`, no query, `?q=` and `?q=%22%3C%26%C3%A9+a%20b`
- **THEN** it reports neither a difference nor a failure of the view (`browser` `blockPage.test.mjs`: `URL state starts from the page's query: a bound input, a condition and an island's argument agree`)

#### Scenario: A page left while its view loads
- **WHEN** the page was shown at `/search?q=test` and the window's address is `/` once the view's module has loaded
- **THEN** the check renders at `/search?q=test` and reports nothing (`browser` `blockPage.test.mjs`: `a page left while its view loads is checked at its own address`)

### Requirement: Bound controls in the pages coherence suite
The pages coherence suite SHALL hold pages that bind every control kind
(text, search, textarea, select, checkbox, number, radio group, `details`) to
URL state, a debounced search input to URL state with live shards and a
procedure's form, and controls to storage signals, a snapshot and states
initialised from expressions, rendered with the query absent, present, empty,
repeated and hostile: the view SHALL write the server's region for each.

#### Scenario: Controls bound to URL state
- **WHEN** `/bindquery` renders with no query, with every parameter, with every parameter empty, with hostile values and with repeated or malformed ones, and `/bindsearch` with no query, `?q=test`, `?q=` and a hostile one
- **THEN** the view's region equals the server's, with the same reads and state identities (`internal/coherence/pages` `TestPagesCoherence`)

#### Scenario: Storage, snapshot and expression states
- **WHEN** `/bindstorage` renders
- **THEN** the view writes the initials of its storage signals, snapshot and expression states as the server does (`internal/coherence/pages` `TestPagesCoherence`)

### Requirement: A block opened later shows a derived value alike
A derived value that a block over state shows, closed at the first render, SHALL
read its resource from the results the server's table carries when the block
opens, on a first load and after a navigation the browser renders, and the
block's markup SHALL be the server's for the page opened. The pages coherence
suite SHALL evaluate what the view defers as the check does, and SHALL hold a
page whose derived value only a block shows, shown or hidden, and a page
whose `Effect` and leave guard read resources.

#### Scenario: A first load
- **WHEN** the block of `/derivedhidden` is bound as a first load binds it, then opened
- **THEN** the derived value reads its resource from the table's results and the block's markup equals the server's for `/derivedhidden?shown=true` (`internal/coherence/pages` `TestDerivedOpensOnFirstLoad`)

#### Scenario: A navigation
- **WHEN** the view of `/derivedhidden` is rendered as a navigation the browser renders does, from the results of the reads its module lists, then its block is opened
- **THEN** the markup equals the server's for the page opened (`internal/coherence/pages` `TestDerivedOpensOnNavigation`)

#### Scenario: The coherence pages
- **WHEN** the suite renders `/derivedhidden`, `/derivedhidden?shown=true` and `/effectsreads` on the server and the view in Node
- **THEN** markup, identities and reads agree (`internal/coherence/pages` `TestPagesCoherence`)

### Requirement: A form's values beside file fields in a view
A page's view SHALL build with `f.Values(initial)` of a form whose input holds
a stored file field (a direct-upload form) or a file field (a multipart form),
the browser giving back the visitor's text after a refused submission as the
server does. A view that reads a left-out field through `f.Values` SHALL stop,
its stop `has an expression the browser cannot run: reads Doc of
docForm.Values(DocIn{}), a stored file field, which does not reach the
browser: show it from a resource`.

#### Scenario: Values of two inputs
- **WHEN** the route tree has a page whose view shows `docForm.Values(DocIn{Title: "start"}).Title` for an input with a stored file field, a page that does the same for an input with a file field, and a page that reads `docForm.Values(DocIn{}).Doc.Name`
- **THEN** the first two views build, with the form's descriptor `{Title:t}`, and the third stops with that stop (`internal/templgen` `TestLeftOutValues` and its golden)

#### Scenario: The server and the view give the text back alike
- **WHEN** the coherence pages of two direct-upload forms and a multipart form with a file field are shown again after a refused submission
- **THEN** the server's `f.Values` and the view give the visitor's text back, byte for byte (`internal/coherence/pages` `TestValuesBackBesideFiles`, `TestPagesCoherence`)

### Requirement: A data block in ui.Head stops the view
A page's view SHALL stop at a `<script>` element among the children of
`ui.Head` whose first constant `type` attribute, stripped of ASCII white space
and in lower case, is `application/ld+json` or `application/json`, with `calls
ui.Head with <script type="TYPE">, a data block; put it in the page's body: a
head that differs from page to page makes every navigation a document load`,
its place at the element. Any other script SHALL keep its stop,
`writes a <script> element`, in the class `script`.

#### Scenario: Data blocks and a script
- **WHEN** a page calls `ui.Head` with `<script type="application/ld+json">{"@type":"Thing"}</script>`, one with `<script type=" Application/JSON ">{}</script>`, and one with `<script src="/x.js"></script>`
- **THEN** the first two stop with `calls ui.Head with <script type="application/ld+json">, a data block; ...` and `... <script type="application/json">, a data block; ...` at their elements, the third with `writes a <script> element`, and the server's refusal of the same blocks says the same (`internal/templgen` `TestHeadDigestAgrees`; `ui` `TestPageHeadDigestTwin`)

### Requirement: The view writes structured data as the server does
The view of a page that writes a whole data block a resource returned with
`@templ.Raw(...)` SHALL render the same bytes as the server, for hostile data
alike.

#### Scenario: The coherence page
- **WHEN** the page `/structureddata` renders on the server and its view in the browser
- **THEN** the page regions are equal (`internal/coherence/pages` `TestPagesCoherence`, `/structureddata`)

### Requirement: Explain lists the render keys
`templstack generate -explain` and `-explain=all` SHALL print, under the line
of each page, one line per render key its template writes, a `Query` or `QueryFlag`
call with a constant key declared by a statement or written where its signal
is used (capability `url-state`, requirement "Render keys"), in source
order, also under a page the server alone renders: `  render key "KEY"
(at FILE:L:C): USE (at FILE:L:C): a link, a GET form, a history move or a write that changes it renders the page
again`, the first place being the key's `Query` or
`QueryFlag` call, USE the use the browser does not follow that makes it a
render key as written, followed by what that use is, and for a key written as
a component's argument the parameter it lands in (`step in orderBody, a read in
a statement`; `given to kit.SearchBox, which the generator does not read
(...)`; `a read in a block that stops, which the server alone renders`; `page.Get(), a read in a
statement`; `q.Get(), an argument of the resource read search.Get`; `v.Get()
in Results, the seed of State shown, through v, a Derived of it`), and the
second place that use, with files from the working directory. Below the line of a key, except on a `csr=false` page, the
command SHALL print `  note: ...` with the way out where there is one, then a
`note:` per write of the key (capability `url-state`, requirement "The generator
notes the render keys of a package"). A page without a render key SHALL get no
line. In the section of a package's components, a
component that is no page SHALL carry the lines of the keys it declares under
its own line. `-explain=all -json` SHALL carry them as the member `renderKeys`
of the page's object, a list of objects with `key`, `file`, `line`, `col`,
`use`, `useFile`, `useLine` and `useCol`, `advice` where there is a way out,
`writes`, for a key that is written, a list of objects with `write`, `file`,
`line` and `col`, and `inLayout`, true where a layout reads the key so that its frame counts it; and
SHALL leave `renderKeys` out for a page without any.

#### Scenario: Keys under a page and a component
- **WHEN** `-explain` runs over a tree with a page `Home` that reads `page` in a statement and calls the component `Filter`, which reads its own key `tag` in a statement, a page `Search` whose key seeds the `State` of `Results` through a `Derived`, and a page `Dialog` with no render key
- **THEN** a line for `page` follows `/home`, a line for `q` with the use `v.Get() in Results, the seed of State shown, through v, a Derived of it` follows `/search`, none follows `/dialog`, and the line for `tag` follows `Filter` in the components section, as the pinned golden has (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)

#### Scenario: Keys in the JSON
- **WHEN** `-explain=all -json` runs over the same tree
- **THEN** the objects of `/home` and `/search` carry `renderKeys` with the key, its place and the use and its place, the object of `/order` carries the write `step.Set` with its place, that of `/search` the `advice` of a seed and the write `Bind(q, Debounce(300 * time.Millisecond))`, and the object of `/dialog` has no such member (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)

#### Scenario: Keys of an example
- **WHEN** `-explain=all` runs over the examples
- **THEN** the page `Home` of `examples/get_forms` lists `q` and `page` with the use `an argument of the resource read search.Get` at the call (`cmd/templstack` `TestExamplesExplainAll`, `testdata/examples_explainall.golden`)

#### Scenario: A key given to a component, under a page the server renders
- **WHEN** `-explain` and `-explain=all -json` run over a tree whose page `Order` gives `Query(ctx, "step", 1)` to `orderBody`, which reads it in a statement, and whose page `QueryBlock` declares `q` in a block that stops
- **THEN** `/order` and `/queryblock` carry the lines `render key "step" (at cmd/templstack/testdata/renderkeys/order.templ:16:13): step.Get() in orderBody, a read in a statement (at cmd/templstack/testdata/renderkeys/order.templ:21:10): ...` and `render key "q" (at internal/templgen/testdata/pageviews/queryblock.templ:11:11): a read in a block that stops, which the server alone renders (at internal/templgen/testdata/pageviews/queryblock.templ:10:5): ...`, and `renderKeys` in the JSON; the verdict of `/order` is `SSR+CSR`, the page's view declaring the call it writes (requirement "A page signal written where it is used"), and that of `/queryblock` is `SSR: declares Query inside a block, which renders again in the browser: declare it at page level (at queryblock.templ:11:6)` (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`, the lines of `/order`, its verdict and the footer `pages: 4; SSR+CSR: 4`; `TestExplain`, `testdata/explain.golden`; `TestExplainAll`, `testdata/explainall_json.golden`, the lines of `/queryblock`)

### Requirement: A view navigation names the head on screen
The page data request of a view navigation, a prefetch of it included, SHALL
carry `X-Templstack-Head` with the head digest of the page on screen, as the
page's `GET` navigation does, and its answer SHALL be the one `GET` navigation
would get: `204 No Content` with the build and no redirect (capability
`flash-messages`, "A flash survives a navigation shown as a document") when the
page's head differs, and the runtime SHALL then load the destination as a
document. A prefetch given that answer anyway SHALL be dropped as a decline:
the click sends its own request.

#### Scenario: Headers of the data request
- **WHEN** a link to a page with a view is followed in place
- **THEN** the one `POST` carries `X-Templstack-Navigate: 1`, `X-Templstack-Head` with the head digest on screen, the frame, the visitor and the build (`browser/test/navigate.view.test.mjs`: `a view navigation sends one page data request with the reads, the frame, the visitor and the head on screen`)

#### Scenario: Short answer under the History driver
- **WHEN** the data request of a link is answered 204 with this build and no redirect
- **THEN** one `POST` was sent, it carried the head on screen, and the destination loads as a document (`browser/test/navigate.viewDocument.test.mjs`: `history: a view navigation sends the head on screen; answered short, it loads the destination as a document`)

#### Scenario: Short answer under the Navigation API driver
- **WHEN** the data request of a link, after the first navigation to the route has loaded the view's module, is answered the same way
- **THEN** one `POST` was sent, it carried the head on screen, and the destination loads as a document (`browser/test/navigate.viewDocument.test.mjs`: `api: a view navigation sends the head on screen; answered short, it loads the destination as a document`)

#### Scenario: A view prefetch
- **WHEN** a hover prefetch of the data request is answered 204 with no redirect
- **THEN** it carried `X-Templstack-Prefetch: 1` and the head on screen, it is dropped, the click sends a second `POST`, and the page is rendered by the browser with no document load (`browser/test/navigate.viewDocument.test.mjs`: `a view prefetch sends the head too; answered short, it is dropped as declined: the click sends its own request`)

### Requirement: A page signal written where it is used
A page signal (`Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`, `Memory`,
`Broadcast`, `Leader`, `Snapshot`) written inside an expression at page level, where the page evaluates
it exactly once and unconditionally, SHALL be declared by the page's view under a
generated name right before the statement that uses it, as a declaration
`{{ x := Query(ctx, …) }}` would be, and the page SHALL keep its view. The name
is the call's key when that is a constant Go identifier, else the function's
name with a lower-case first letter, and a call nested in another's initial is
declared first; a key written inline twice in one render is refused at generation
(capability `url-state`, requirement "Keys of URL state"). The server
evaluates the call where it stands, in the same order among the page's
statements. The places where the page evaluates the call exactly once are: a
component's argument, a component value's argument, a read (`.Get()`) in a
statement, a `switch` tag of a
static switch, a `range` operand and an int range of a static loop,
`templ.Raw`, the first condition of a static `if`, a conditional attribute's
condition, the arguments of `If`, a shard's arguments, a class
`templ.KV`, a spread's value and the initial value of another page signal.
What a declared signal makes the view stop at, written inline stops it the same
way: a signal given to a helper (`offset(Query(ctx, "off", 1))`) or held by a
struct's field (`options{Step: Query(ctx, "step", 1)}`) stops with the stop of
the declared one (`parameter p of offset of type rx.Signal[int] is not supported
in a reactive expression`; `composite literal of type ... with the field
options.Step of type rx.Signal[int] is not supported in a reactive expression`).

A page signal written in a position the page evaluates not exactly once SHALL
stop the view, with a stop of class `query`, `storage` or `snapshot` that says
to declare it at page level: `calls NAME where the page evaluates it not exactly
once (the right of && or ||, an else if, a case, a loop, a branch, a
component's children, a shard's fallback): declare it at page level, {{ x :=
NAME(ctx, …) }}, and use x there`. Those positions are the right of `&&` and
`||`, the condition of an `else if`, a `case` value, a loop's condition, post
statement and body, the body of an `if` or `switch` (an `else` and a `case`
included), the `Then` and `Else` of a conditional attribute, the children of a
component and a shard's fallback. Inside a block, which renders again in the
browser, it SHALL stop as a declaration there does (`declares NAME inside a
block, which renders again in the browser: declare it at page level`). In a
function literal, in the initial statement of an `if` or a `switch`, the
translator SHALL refuse it (`calling NAME is not supported in a reactive
expression`). Read directly in a text, in a bool attribute, in the attribute of
a child of `ui.Head` or in the value of an attribute of a conditional
attribute's `Then` or `Else`, it SHALL be refused at generation with `calling
NAME is not supported in a reactive expression`, as before.

A render key SHALL be judged for an inline call as for a declared one
(capability `url-state`, requirement "Render keys"): the keys the page's view
declares with `true` are those the server's code marks with `RenderKey`.

#### Scenario: Given to a component, read in a statement, a flag, a storage signal, a default
- **WHEN** a page writes `@shown(Query(ctx, "page", 1))`, `{{ q := Query(ctx, "q", "").Get() }}`, `@flag(QueryFlag(ctx, "all"))`, `@shown(LocalStorage(ctx, "size", 3))` and, after `{{ base := Query(ctx, "base", 2) }}`, `@shown(Query(ctx, "from", base.Get()))`
- **THEN** the page has a view that declares `v_page` with `$.query(b, ("page"), "i", (1n))` right before the component call that reads it, `v_q` before the statement, `v_all` with `$.queryFlag`, `v_size` with `b.stored("l", ...)` and `v_from`, whose initial reads `base` (`internal/templgen` `TestInlinePageSignals`, `testdata/inlinequery/inlinequery.golden`: `Inline`)

#### Scenario: Two calls of one key
- **WHEN** a page writes `@shown(Query(ctx, "i", 1))` twice
- **THEN** generation fails at the second, `page.templ:21:9: Query declares the key "i" a second time in this render (first by Query at 20:9), ...`, the view declaring no second signal (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `Inline`)

#### Scenario: Storage, memory and snapshot
- **WHEN** a page writes `@shown(SessionStorage(ctx, "tab", 1))`, `@shown(Memory(ctx, "mem", 2))` and `@shown(Snapshot(ctx, "snap", 3))`
- **THEN** the page has a view that declares each before the component call that uses it, `v_tab` with `b.stored("t", ...)`, `v_mem` with `b.stored("m", ...)` and `v_snap` with `b.snapshot(...)` (`internal/templgen` `TestInlinePageSignals`, `testdata/inlinequery/inlinequery.golden`: `Kept`)

#### Scenario: A component's own body
- **WHEN** a page renders `@own()`, whose body writes `@shown(Query(ctx, "own", 1))`
- **THEN** the page's view declares `v_own` with `$.query(b, ("own"), "i", (1n))` right before the call that uses it, the component's body being its own place (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `OwnPlace`)

#### Scenario: A render key on the server and in the view
- **WHEN** the page `Inline` writes `@shown(Query(ctx, "page", 1))`, which reads its parameter in markup only, and `{{ q := Query(ctx, "q", "").Get() }}`, a read in a statement
- **THEN** the server's code writes `templstackref.RenderKey` around `q` alone, and the view declares `q` alone with `true`, as `{{ q := Query(ctx, "q", "") }}` and its read would (`internal/templgen` `TestInlinePageSignals`)

#### Scenario: The keys listed, the server's and the view's
- **WHEN** `templstack generate -explain` and the view's declarations are compared over every route tree and fixture of the repository
- **THEN** the keys the views pass `true` for are those the server marks and those listed, an inline call among them; the page `Order`, which gives `Query(ctx, "step", 1)` to `orderBody`, has a view (`cmd/templstack` `TestRenderKeysAsListed`; `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`: `/order` is `SSR+CSR`)

#### Scenario: A helper's argument and a struct's field
- **WHEN** a page writes `offset(Query(ctx, "off", 1))` and another `options{Step: Query(ctx, "step", 1)}`, whose field is a `Signal[int]`
- **THEN** each stops with the stop its declared form (`{{ page := Query(ctx, "off", 1) }}` then `offset(page)`; `{{ step := Query(ctx, "step", 1) }}` then `options{Step: step}`) stops with, the helper's `parameter p of offset of type rx.Signal[int] is not supported in a reactive expression`, the struct's `composite literal of type ... options with the field options.Step of type rx.Signal[int] is not supported in a reactive expression` (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `Helper`, `HelperDeclared`, `Field`, `FieldDeclared`)

#### Scenario: Inside a block
- **WHEN** a page writes `@shown(Query(ctx, "page", 1))` inside an `if` over a `State`
- **THEN** its verdict is `declares Query inside a block, which renders again in the browser: declare it at page level`, as for a declaration there (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `Blocked`)

#### Scenario: The right of && and ||
- **WHEN** a page writes `{{ and := ok && QueryFlag(ctx, "and").Get() }}` and `{{ or := ok || QueryFlag(ctx, "or").Get() }}`
- **THEN** its verdict is `calls QueryFlag where the page evaluates it not exactly once (the right of && or ||, ...): declare it at page level, {{ x := QueryFlag(ctx, …) }}, and use x there` at the first, and the second is a stop of class `query` as well (`internal/templgen` `TestInlinePageSignals`, `inlinequery.golden`: `Partial`)

#### Scenario: Evaluated once: a switch tag, a range operand, a nested default, If's arguments, a computed key
- **WHEN** a static `switch` is over `Query(ctx, "tab", 1).Get()`, a static `for _, r := range first(Query(ctx, "rows", 2).Get())`, a page writes `@shown(Query(ctx, "a", Query(ctx, "b", 0).Get()))`, `If(ok, Query(ctx, "if", 1).Get(), 0)` and `@shown(LocalStorage(ctx, "seen:"+id, 0))`
- **THEN** each page has a view that declares the signal before its statement: `v_tab`, `v_rows`, `v_b` before `v_a`, a signal named `query` for the key `if` (not a Go identifier) and `localStorage` for the computed key (`internal/templgen` `TestInlinePageSignalPositions`, `testdata/inlinequerypos/inlinequerypos.golden`: `SwitchTag`, `ForRange`, `Nested`, `Chosen`, `ComputedKey`)

#### Scenario: Evaluated once: more positions
- **WHEN** a page writes a static `if` over `QueryFlag(ctx, "first").Get()`, a conditional attribute whose condition is `QueryFlag(ctx, "cond").Get()`, `@results.Defer(Query(ctx, "q", ""), nil)`, `@wrap(shown(Query(ctx, "cv", 1)))`, `templ.KV("on", QueryFlag(ctx, "kv").Get())` in a class, `templ.Attributes{"data-x": Query(ctx, "sp", "").Get()}...` in a spread, a static `for i := range Query(ctx, "ir", 2).Get()` and `@templ.Raw(Query(ctx, "raw", "").Get())`
- **THEN** each page has a view that declares the signal before its statement, the `Raw` one as a render key (`true`), and the shard's argument as the island's argument (`internal/templgen` `TestInlinePageSignalMorePositions`, `testdata/inlinequerymore/inlinequerymore.golden`: `FirstIf`, `CondAttr`, `ShardArg`, `ComponentValue`, `ClassKV`, `Spread`, `IntRange`, `Raw`)

#### Scenario: An else if, a case, a loop
- **WHEN** a static page writes `QueryFlag(ctx, "elif").Get()` as an `else if` condition, `Query(ctx, "want", 1).Get()` as a `case` value, `Query(ctx, "n", 2).Get()` in a loop's condition, or `@shown(Query(ctx, "row", 1))` in a loop's body
- **THEN** each page's verdict is the stop `calls NAME where the page evaluates it not exactly once ... declare it at page level ...` at the call (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `ElseIfStatic`, `SwitchCase`, `ForCond`, `LoopBody`)

#### Scenario: A branch, children, a conditional attribute's branches, a shard's fallback
- **WHEN** a page writes `@shown(Query(ctx, "body", 1))` in an `if` body, `@shown(Query(ctx, "else", 1))` in an `else`, `@shown(Query(ctx, "case", 1))` in a `case` body, `@shown(Query(ctx, "child", 1))` in the children of `@frame()`, `Query(ctx, "then", "").Get()` in a spread in a conditional attribute's `Then` (and its `Else`), and `shown(Query(ctx, "fb", 1))` as the fallback of `@results.Defer(...)`
- **THEN** each page's verdict is that stop, at the call (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `IfBody`, `Children`; `TestInlinePageSignalMorePositions`, `inlinequerymore.golden`: `ElseBody`, `CaseBody`, `CondAttrThen`, `Fallback`)

#### Scenario: A function literal and an initial statement
- **WHEN** a page writes `Query(ctx, "lit", 1).Get()` in a function literal, or `Query(ctx, "init", 1).Get()` in the initial statement of an `if`, or `Query(ctx, "sinit", 1).Get()` in that of a `switch`
- **THEN** the page's verdict is the translator's `calling Query is not supported in a reactive expression` (`has an expression the browser cannot run: ...` for the literal, `has an initializer the browser cannot run: ...` for the initial statements) (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `FuncLit`; `TestInlinePageSignalMorePositions`, `inlinequerymore.golden`: `IfInit`, `SwitchInit`)

#### Scenario: Refused at generation
- **WHEN** a page reads `Query(ctx, "q", "").Get()` directly in a text, `QueryFlag(ctx, "off").Get()` in `disabled?={ ... }`, `Query(ctx, "desc", "").Get()` in the `content` of a `<meta>` in `ui.Head`, or `Query(ctx, "then", "").Get()` in `data-then={ ... }` of a conditional attribute's `Then`, and the same in its `Else`
- **THEN** generation fails with `calling Query is not supported in a reactive expression` (`calling QueryFlag ...` for the flag) at each, five errors (`internal/templgen` `TestInlinePageSignalMorePositions`, `testdata/inlinequerytext`)

#### Scenario: A broadcast and a leader signal
- **WHEN** a page writes `@badge(Broadcast(ctx, "inline", 3))` and another `@follower(Leader(ctx, "inline"))`, and two pages write such a call in a loop's body
- **THEN** the first two have views that declare `v_inline` with `b.stored("b", ...)` and `b.stored("e", ...)` before the call, and the other two stop with `calls NAME where the page evaluates it not exactly once ...` (`internal/templgen` `TestTabSignalViews`, `testdata/tabstate/tabstate.golden`: `Shared`, `Leads`, `PartlyShared`, `PartlyLeads`)

### Requirement: A declared page signal that repeats stops the view
`Query`, `QueryFlag` and `Snapshot` declared with `{{ x := … }}` in the body of a
loop or in the children of a component SHALL stop the page's view, as the same
call written inline does there, because the page may evaluate the declaration
more than once and the server refuses a key declared twice in one render
(capability `url-state`, requirement "Keys of URL state"). The stop is of class
`query` or `snapshot` and SHALL say `declares NAME where the page may evaluate
it more than once (a loop's body, a component's children), and the server refuses
a key declared twice: declare it before, {{ x := NAME(ctx, …) }}, and use x
there`. A declaration in a branch of an `if` SHALL keep the view, declared in that
branch, and a storage signal (`LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`,
`Leader`) in a
loop's body SHALL keep it, its key being one signal.

#### Scenario: Declared in a loop's body or a component's children
- **WHEN** a page declares `{{ row := Query(ctx, "row", 1) }}` in the body of a `for`, and another declares `{{ kept := Snapshot(ctx, "kept", 1) }}` in the children of `@frame()`
- **THEN** each page's verdict is `declares NAME where the page may evaluate it more than once (a loop's body, a component's children), and the server refuses a key declared twice: declare it before, {{ x := NAME(ctx, …) }}, and use x there`, a stop of class `query` and `snapshot`, at the declaration (`internal/templgen` `TestInlinePageSignalPositions`, `testdata/inlinequerypos/inlinequerypos.golden`: `DeclaredInLoop`, `DeclaredInChildren`)

#### Scenario: Declared in a branch
- **WHEN** a page declares `{{ a := Query(ctx, "branch", 1) }}` in the `if` branch and `{{ b := Query(ctx, "branch", 2) }}` in its `else`
- **THEN** the page has a view that declares the key in the branch that runs (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `DeclaredInIf`)

#### Scenario: A storage signal in a loop's body
- **WHEN** a page declares `{{ seen := LocalStorage(ctx, "seen", 1) }}` in the body of a `for`
- **THEN** the page has a view that declares it with `b.stored("l", ("seen"), "i", (1n))` in the loop (`internal/templgen` `TestInlinePageSignalPositions`, `inlinequerypos.golden`: `DeclaredStoredInLoop`)

### Requirement: A view navigation whose read cannot travel
A view navigation whose read gave a result with text that is not valid UTF-8
SHALL be answered as the page's `GET` navigation, and its failure SHALL be told
to the error hook once: with kind `page` when that render fails on the same
read, with kind `resource` when it shows the read, one the browser does not
follow.

#### Scenario: A read with such text
- **WHEN** a view navigation sends a read whose resource returns such text to a page that reads it
- **THEN** the answer is 500, the hook is told once with kind `page` and an error naming `ui: resource "NAME": value`, and nothing holds the text (`ui` `TestInvalidTextOfAViewNavigation`)
