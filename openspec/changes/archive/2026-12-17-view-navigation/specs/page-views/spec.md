## RENAMED Requirements

- FROM: `### Requirement: Views are served in development only`
- TO: `### Requirement: Where views are served`

## MODIFIED Requirements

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

## ADDED Requirements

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
