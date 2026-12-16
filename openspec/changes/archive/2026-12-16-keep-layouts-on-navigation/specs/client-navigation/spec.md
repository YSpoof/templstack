## MODIFIED Requirements

### Requirement: Navigation request and event
The runtime's page requests SHALL carry the header `X-Templstack-Navigate: 1`.
After a page was shown in place, the event `templstack:navigate` with
`{url, driver, swap}` SHALL fire on the document, `swap` being `"page"`
when only the page region was replaced and `"body"` when the body was.
After a refresh of the page the detail SHALL carry one more member,
`refresh: true`.

#### Scenario: Request header
- **WHEN** a link is followed in place
- **THEN** the request carries `X-Templstack-Navigate: 1`

#### Scenario: Event after the swap
- **WHEN** a page was shown in place
- **THEN** `templstack:navigate` fired on the document with the page's URL, the name of the driver and the kind of swap

#### Scenario: Event after a refresh
- **WHEN** the page was refreshed in place
- **THEN** `templstack:navigate` fired with the page's URL, the driver, the kind of swap and `refresh: true`

## ADDED Requirements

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
scroll positions and focus SHALL stay, and `on.Mount` of their elements
SHALL NOT run again.

#### Scenario: Layout mount
- **WHEN** a layout element has `on.Mount` and the visitor navigates within the frame
- **THEN** the mount handler ran once, at the first load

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
the leave guards inside the region. A guard of a layout SHALL be asked only
once the destination's answer shows a body swap, not for a redirect or a
back or forward, and a visitor who refuses then SHALL keep the page as it
is.

#### Scenario: Layout guard on a page swap
- **WHEN** a guard of a layout is true and the visitor follows a link to a page of the same frame
- **THEN** no confirmation appears and the layout stays

#### Scenario: Layout guard on a body swap
- **WHEN** a guard of a layout is true and the destination has another frame
- **THEN** the confirmation appears once the answer arrived, and a refusal keeps the page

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
