# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Presses on routes the browser renders from a view
A press SHALL NOT fetch a link whose route the browser renders from a view
(`views` in `pages.js`), in a tree of either form of address; the click SHALL
send the view's page data request and no `GET`. A link marked `hover` or
`visible` SHALL be fetched ahead on those triggers (not on press) also when
its route has a view, and the click SHALL take that answer without a request.

#### Scenario: A press on a view route
- **WHEN** a link to a route with a view is pressed by a mouse and then clicked
- **THEN** the press requests nothing, and the click sends `POST /a`

#### Scenario: A press on a view route marked hover
- **WHEN** the link is marked `hover`, is pressed by a pen before the pointer rested on it, and is then clicked
- **THEN** the press requests nothing, and the click sends `POST /a`

#### Scenario: Hover or visible on a view route
- **WHEN** the link to a route with a view is marked `hover` (or `visible`) and the pointer rests on it, and the visitor clicks
- **THEN** one `GET /a` is sent on the hover, and the click takes its answer
