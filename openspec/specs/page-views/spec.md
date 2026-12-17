# page-views Specification

## Purpose

Lets a page that is a function of its parameters, state and resource
results have a view, the page body as one browser function, checked against
the server's region in development, and answers the page's resource reads
alone through the page data request, without rendering the page.

## Requirements

### Requirement: The page check
The generator SHALL give a page a view only when the page has a page
region, parameters of type `string`, `int` or `[]string`, no
`//templstack:server`, and a body that follows the rules of a block plus
page-level state, blocks of its own and reads of resources and procedures;
otherwise it SHALL name the first construct that stops it.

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
- **WHEN** a page places a shard, has no layout, takes a `*string`, reads a package variable, holds a form or a stream, or multiplies floating-point values
- **THEN** its verdict is `server:` with that construct's text and place

#### Scenario: A defect of the builder
- **WHEN** the view builder panics on a page
- **THEN** that page stops with `the view builder failed here (a defect: please report)` and generation goes on

#### Scenario: Decisions in a template
- **WHEN** a page or a block calls `ui.Fail`, `ui.Redirect`, `ui.Moved` or `ui.NotFound`
- **THEN** the stop says `calls ui.Fail: move the decision into a resource (cx.Fail, cx.Redirect)`, naming the function

### Requirement: Explain lists the verdicts
`templstack generate -explain` SHALL print, per route tree, one line per
page sorted by pattern, `PATTERN COMPONENT view` or `PATTERN COMPONENT
server: WHAT (at FILE:L:C)`, then `pages with a view: N of M`.

#### Scenario: A tree with every verdict
- **WHEN** `-explain` runs over a tree with qualifying and stopped pages
- **THEN** the output matches the pinned golden

#### Scenario: A read the server alone makes
- **WHEN** a page with a view reads a resource in `{{ }}`
- **THEN** a `note: the view reads R (at FILE:L:C)` line follows the page's line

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
development mode or with `ui.ServerNavigation(false)`, only for a view of
the request's tree; otherwise it SHALL answer 404 `no-store`. A guarded view
SHALL be served through its group's chain, `private, no-cache`; with views
on, any other SHALL be public and immutable.

#### Scenario: Production
- **WHEN** `GET view-X.js` arrives without development mode and with the default
- **THEN** the answer is 404 `no-store`

#### Scenario: Development
- **WHEN** `GET view-X.js` of the tree's view arrives in development mode
- **THEN** the answer is 200; a POST is 405, and a refusing chain refuses it

#### Scenario: Served for navigation
- **WHEN** views are on and `GET view-X.js` arrives in production
- **THEN** a view of no group is answered immutable without its chain, a guarded one through its chain, private and revalidated

### Requirement: Member v
In development, a page render whose region recorded a view SHALL write
member `v` `[FILE, PAYLOAD, READS]`, READS every resource read of the
region with a value; the first record in the region's own scope SHALL win.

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

### Requirement: The development check on first load
In development, on the first load of a page whose table has member `v` and
whose document has a region, the runtime SHALL render the region with the
view, detached, and report in the console the first difference, a read
only one side made, or a failure, once; it SHALL change nothing on the
page and send no request but the module's.

#### Scenario: Equal pages
- **WHEN** a qualifying page loads in development
- **THEN** nothing is reported

#### Scenario: A difference
- **WHEN** a page's view renders a different text
- **THEN** one message names the page and the first differing place

#### Scenario: Reads on one side
- **WHEN** the view reads a set the server did not, or the server read one the view did not
- **THEN** the message names that resource and its arguments, and the page's busy state and error events are untouched

#### Scenario: Nothing to check
- **WHEN** the page has no member `v`, runs in production, navigates in place, or has no region
- **THEN** no view module is imported

#### Scenario: The block check stays strict
- **WHEN** a block's server markup lacks its rows' comments
- **THEN** the block check reports it; only the page check leaves block and rows comments out

### Requirement: The pages coherence suite
For every case page of `internal/coherence/pages`, the view SHALL write the
server's region, payloads aside, with the same state identities and reads.

#### Scenario: Every case page
- **WHEN** the suite renders each case page in development and its view in Node
- **THEN** markup, identities and reads agree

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

### Requirement: The reads of a view
The generator SHALL write with each view its reads, a function of the
page's parameters listing every read of its first render, or null when a
read depends on what only rendering gives; `-explain` SHALL name the first
such read.

#### Scenario: Reads at page level
- **WHEN** a page reads a resource at page level with its parameter
- **THEN** its view's reads list that read for the parameter

#### Scenario: A read only rendering finds
- **WHEN** a page reads a resource in a branch, a row or a function literal, or with an argument from another read
- **THEN** its reads are null and `-explain` prints `server navigation:` with the reason and place

### Requirement: Views named for navigation
With `ui.ServerNavigation(false)`, `pages.js` SHALL export `views`, the
module of each navigable view by page pattern: reads not null, a tree whose
addresses end without a slash, a 64-bit `int`. With the default it SHALL be
the page list alone.

#### Scenario: The export
- **WHEN** views are on and a tree has a navigable view, one whose reads are null and an unregistered one
- **THEN** `views` names the first alone

#### Scenario: No export
- **WHEN** the switch is the default, the tree ends its addresses in a slash, or `int` is narrower
- **THEN** `pages.js` is the page list, byte for byte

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
the page's, else with the page's `GET` navigation answer.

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
