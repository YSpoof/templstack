## ADDED Requirements

### Requirement: Error page for a chosen status
A page, layout or Go page function that fails with `ui.Fail(status)` SHALL get
the nearest error page from the page's directory, rendered with that status,
selected and falling back as for a failed page. The response SHALL carry the
page header. Generated route code SHALL be the same as without `ui.Fail`.

#### Scenario: Forbidden below posts
- **WHEN** `posts` and the root each have an error page and the page `/posts/7` renders `@ui.Fail(403)`
- **THEN** the response has status 403 and the error page of `posts` rendered with `status` equal to `403`, inside the `posts` layout and the root layout

#### Scenario: Guard in a layout
- **WHEN** the `admin` layout renders `@ui.Fail(401)` for a visitor who is not signed in, `admin` has an error page and the root has one
- **THEN** the error page of `admin` fails inside the same layout, and the root's error page is sent with status 401

## MODIFIED Requirements

### Requirement: Error page
A templ component marked `//templstack:error` with the signature
`templ Name(status int)` SHALL render for a path that names no page, with
status 404, for a page whose render fails, with status 500 and no detail
of the failure on the page, and for a page that failed with `ui.Fail`, with
the status it chose. Its response SHALL carry the page header, so
in-place navigation shows it, as the requirement "The page header" of
`add-navigation` says; a plain error answer carries none.

#### Scenario: Path that names no page
- **WHEN** an error page exists and `GET /nothing-here` is requested
- **THEN** the response has status 404, the error page rendered with `status` equal to `404`, and the page header

#### Scenario: Failing page
- **WHEN** a page's render returns an error with the message `db down`
- **THEN** the response has status 500, the error page rendered with `status` equal to `500`, and no `db down` in it

#### Scenario: Shown in place
- **WHEN** a visitor follows a link to a listed page whose render fails
- **THEN** the error page is shown in place, since its response carries the page header

#### Scenario: Chosen status
- **WHEN** an error page exists and a page renders `@ui.Fail(410)`
- **THEN** the response has status 410, the error page rendered with `status` equal to `410`, and the page header

### Requirement: Without an error page
In a program without any error page, a path that names no page SHALL get the
plain 404 (`http.Error`, text, no page header), a page that fails SHALL
get the plain 500 without the header, and a page that failed with `ui.Fail`
SHALL get the plain answer of its status without the header. A plain answer
SHALL never carry the page header.

#### Scenario: No error page, unknown path
- **WHEN** no component is marked `//templstack:error` and `GET /nothing-here` is requested
- **THEN** the response is the plain 404 and carries no page header

#### Scenario: No error page, failing page
- **WHEN** no error page exists and a page's render fails
- **THEN** the response is the plain 500 without the page header

#### Scenario: No error page, chosen status
- **WHEN** no error page exists and a page renders `@ui.Fail(403)`
- **THEN** the response is the plain 403 without the page header

### Requirement: Error pages fall back
When the nearest error page, or a layout around it, fails to render, or
fails with `ui.Fail`, the next error page up the tree SHALL be tried. The
plain answer SHALL be sent only when none renders, with no detail and
without the page header. Error pages SHALL be tried nearest first, each
keeping the status of the request (404, 500 or the status `ui.Fail` chose
for the page), and the plain answer of that status SHALL follow when none
renders.

#### Scenario: Failing error page, one above
- **WHEN** a page fails, its nearest error page fails too, and the root has an error page that renders
- **THEN** the root's error page is sent with status 500 and the page header

#### Scenario: Failing layout around the error page
- **WHEN** a layout around the nearest error page fails
- **THEN** the next error page up the tree is tried

#### Scenario: Nothing renders, failed page
- **WHEN** a page fails and no error page renders
- **THEN** the response is the plain 500

#### Scenario: Nothing renders, unknown path
- **WHEN** a path names no page and no error page renders
- **THEN** the plain answer has status 404

#### Scenario: Error page that fails with a status
- **WHEN** a page renders `@ui.Fail(403)` and its nearest error page renders `@ui.Fail(500)`
- **THEN** the next error page up the tree is rendered with `status` equal to `403`, and the response has status 403
