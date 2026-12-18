# Spec Delta

## ADDED Requirements

### Requirement: A view's module loads after any server answer
A navigation in place to a route that has a view (`views` in `pages.js`), whose
module is not loaded, SHALL start the load of that module whatever way the
server's answer comes: a request sent for the navigation, a page fetched ahead
on a hover, a visibility or a press and taken by the click, and a navigation
made before the view navigation exists, whose load SHALL start once the view
navigation is made. The next navigation to that route SHALL be rendered by the
browser, in a slash tree of either form of its address. A module that fails to
load SHALL be imported once: the route stays the server's, and no navigation
to it imports the module again.

#### Scenario: A press and a click before the view navigation exists
- **WHEN** the view navigation is not made yet, a link to `/b`, a route with a view, is pressed and then clicked, and the view navigation is made afterwards
- **THEN** one `GET /b` is sent and the server renders it, the module of `/b`'s view is imported once the view navigation exists, and the next navigation to a page of the same route, `/a`, sends `POST /a` and is rendered by the browser

#### Scenario: A press before, the click after
- **WHEN** a link to `/b` is pressed before the view navigation is made, and clicked after it
- **THEN** `GET /b` is the only request for the click, it is rendered by the server, and the view's module is imported; the next navigation to a route with a view is `POST /a`, rendered by the browser

#### Scenario: A page fetched ahead
- **WHEN** a link to `/b`, whose view module is not loaded, is marked `hover`, the pointer rests on it and the visitor clicks
- **THEN** one `GET /b` is sent, rendered by the server, the module of its view is imported, and the next navigation to a route with a view is rendered by the browser

#### Scenario: A slash tree, either address
- **WHEN** a link to `/x/` or to `/y` in a slash tree, marked `hover`, is clicked while its view module is not loaded
- **THEN** one `GET` of the tree's form of the address (`/x/` or `/y/`) is sent, the module is imported, and a click on `/z` sends `POST /z/` and is rendered by the browser

#### Scenario: A module that fails to load
- **WHEN** the view module of `/b` fails to load after a page fetched ahead, and the visitor then navigates to `/a`, whose module is the same one, and back to `/b`
- **THEN** every navigation is the server's, and the module was imported once

#### Scenario: In Chrome, a click before the view navigation exists
- **WHEN** the example `slash` serves `navigateView.js` late, a click on `/posts/` is made before it arrives, the page goes back to `/` and the click is made again
- **THEN** the first render is the server's and the view module is requested after `navigateView.js` is served, the second render is the browser's, and the page reports no error
