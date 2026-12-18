## ADDED Requirements

### Requirement: A middleware answers with the error page
A directory's middleware SHALL be able to answer with `ui.ErrorPage(w, r,
status)`, a status from 400 to 599, instead of handing the request on: the
answer of a page of its directory failing with the status, the error page of
that directory or the nearest above it inside the layouts above it, never a
layout or error page of a directory whose middleware has not run. The status
SHALL be neither logged nor told to the error hook.

#### Scenario: A guard above the page's directory refuses
- **WHEN** the root's middleware calls `ui.ErrorPage(w, r, 404)` for a page of `admin`, whose directory has its own middleware, layout and error page
- **THEN** the answer is 404 with the root's error page in the root's layout, without the admin layout or error page, on a document load, a navigation in place and a view navigation (`ui` `TestErrorPageFromMiddleware`, `internal/routes/handlertest` `TestErrorPageOfTheGuard`)

#### Scenario: The page's own guard refuses
- **WHEN** admin's middleware calls `ui.ErrorPage(w, r, 404)` for a page of `admin/reports`, which has a layout and an error page and no middleware
- **THEN** the answer is admin's error page inside the root's and admin's layouts, without that of reports, the same as a page of admin failing with 404

#### Scenario: A view navigation
- **WHEN** a view navigation's page chain answers with `ui.ErrorPage`
- **THEN** no read of the page runs, and the runtime shows the error page in place with no further request and keeps the route's view (`browser` `navigate.viewErrorPage.test.mjs`)

#### Scenario: A request that reads no page
- **WHEN** the middleware calls it for a page data request without navigation, a form submission or a request of an endpoint's chain
- **THEN** the answer is the plain status, as `http.Error` writes it (`ui` `TestErrorPageWhereNoPageIsRead`)

#### Scenario: A cookie the guard set
- **WHEN** the middleware sets a cookie, then calls `ui.ErrorPage`
- **THEN** the answer carries the cookie (`ui` `TestErrorPageFromMiddleware`)

#### Scenario: A handler generated before
- **WHEN** a chain carries no error pages
- **THEN** the answer is the plain status and the process logs once, at WARN, that the tree is to be generated again (`ui` `TestErrorPageOldChain`)
