## ADDED Requirements

### Requirement: Failing a render with a status
`ui.Fail(status)` SHALL be a component that, when rendered anywhere in a page,
layout, error page or shard placed in a page, or returned by a Go page
function, ends the render with that status. The render SHALL stop at any
depth, and nothing of the page SHALL be sent: the answer SHALL be the error
page for that status as the `routing` capability selects it.

#### Scenario: Guard in a nested component
- **WHEN** a component three levels below a page renders `@ui.Fail(403)`
- **THEN** the response has status 403, holds the nearest error page rendered with `status` 403, and none of the page's HTML

#### Scenario: Go page function
- **WHEN** a Go page function returns `ui.Fail(410)`
- **THEN** the response has status 410 and holds the error page rendered with `status` 410

#### Scenario: Swallowed error
- **WHEN** a component renders `@ui.Fail(403)` and its parent ignores the error templ returns
- **THEN** the response still has status 403 and none of the page's HTML

### Requirement: Accepted statuses
`ui.Fail` and `cx.Fail` SHALL accept every status from 400 to 599. Any other
status SHALL make the render or the call fail as an error: a 500, logged with
the refused status.

#### Scenario: Unregistered status
- **WHEN** a page renders `@ui.Fail(499)`
- **THEN** the response has status 499

#### Scenario: Status outside the range
- **WHEN** a page renders `@ui.Fail(302)` or `@ui.Fail(200)`
- **THEN** the response has status 500 and the log names the refused status

### Requirement: Precedence of outcomes
A redirect recorded by the render SHALL win over a failure with a status, and
a failure SHALL win over the status `ui.NotFound` set. Among failures the last
one recorded SHALL decide. A panic SHALL stay a 500.

#### Scenario: Not found, then failure
- **WHEN** a page renders `ui.NotFound(nil)` and later `@ui.Fail(403)`
- **THEN** the response has status 403 and holds the error page

#### Scenario: Failure, then redirect
- **WHEN** a component renders `@ui.Fail(401)`, its parent swallows the error, and a later component renders `@ui.Redirect("/login")`
- **THEN** the response is the redirect to `/login`

#### Scenario: Panic after failure
- **WHEN** a component renders `@ui.Fail(403)`, its parent swallows the error, and a later component panics
- **THEN** the response has status 500

### Requirement: A chosen status is not logged
A failure with a status from 400 to 599 SHALL NOT be logged, neither for the
page nor for an error page that failed by one; render errors and panics SHALL
be logged as before.

#### Scenario: Forbidden page
- **WHEN** a page renders `@ui.Fail(403)` and the error page renders
- **THEN** the log holds no entry for the request

### Requirement: Failing outside a route tree
A handler made with `ui.Page`, which has no error pages, SHALL answer a
failure with the plain answer of that status: its status text as Go's
`http.StatusText` gives it, or the number when there is none, as
`http.Error` writes it (`text/plain`, one line), without the page header and without any of the page.

#### Scenario: Plain answer
- **WHEN** a component served by `ui.Page` renders `@ui.Fail(503)`
- **THEN** the response has status 503, the text `Service Unavailable`, and no `X-Templstack-Page`

#### Scenario: Status without a text
- **WHEN** a component served by `ui.Page` renders `@ui.Fail(499)`
- **THEN** the response has status 499 and the text `499`
