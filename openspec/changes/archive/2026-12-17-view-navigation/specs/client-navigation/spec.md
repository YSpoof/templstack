## MODIFIED Requirements

### Requirement: Navigation request and event
The runtime's page requests SHALL carry the header `X-Templstack-Navigate: 1`.
After a page was shown in place, the event `templstack:navigate` with
`{url, driver, swap, render}` SHALL fire on the document, `swap` being
`"page"` when only the page region was replaced, `"body"` when the body was
and `"none"` when only URL state changed; `render` being `"browser"`,
`"server"` or `"none"`.
After a refresh of the page the detail SHALL carry one more member,
`refresh: true`.

#### Scenario: Request header
- **WHEN** a link is followed in place
- **THEN** the request carries `X-Templstack-Navigate: 1`

#### Scenario: Event after the swap
- **WHEN** a page was shown in place
- **THEN** `templstack:navigate` fired on the document with the page's URL, the name of the driver and the kind of swap

#### Scenario: Event after a change of URL state
- **WHEN** a link changes only the page's URL state, after a region swap
- **THEN** `templstack:navigate` fired with `swap` `"none"`

#### Scenario: Event after a refresh
- **WHEN** the page was refreshed in place
- **THEN** `templstack:navigate` fired with the page's URL, the driver, the kind of swap and `refresh: true`

#### Scenario: Who rendered
- **WHEN** a page's view rendered the region in the browser
- **THEN** `render` is `"browser"`; after a server's page it is `"server"`

## ADDED Requirements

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
