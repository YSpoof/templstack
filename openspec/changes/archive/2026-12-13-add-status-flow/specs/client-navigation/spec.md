## ADDED Requirements

### Requirement: Chosen statuses shown in place
A link followed in place to a page that failed with `ui.Fail` SHALL follow the
same rule as any other answer: the error page, which carries the page header,
SHALL be shown in place with the link's URL in the address and a new history
entry, under both drivers; a plain answer, which carries none, SHALL load as a
document.

#### Scenario: Forbidden page with an error page
- **WHEN** a visitor follows a link to a listed page that renders `@ui.Fail(403)` and an error page renders
- **THEN** the error page is shown in place, the address is the link's URL, and no document was loaded

#### Scenario: Forbidden page without an error page
- **WHEN** the same link is followed in a program without error pages
- **THEN** the destination loads as a document and shows the plain 403

## MODIFIED Requirements

### Requirement: The page header
A response whose body is a page rendered by the framework SHALL carry
`X-Templstack-Page: BUILD`, whatever its status: a page (200), a page that used
`ui.NotFound` (404), and the error page (404, 500, or the status `ui.Fail`
chose). A page an
application renders itself through the framework, such as
`ui.Page(ui.NotFound(nil))`, SHALL carry it too. It SHALL be sent only for
`GET` and `HEAD`.

#### Scenario: Page and not-found page
- **WHEN** `GET /` renders with status 200 and a page renders `ui.NotFound(...)` with status 404
- **THEN** both responses carry `X-Templstack-Page` with the build value the script element announces

#### Scenario: Error page
- **WHEN** the error page renders for a path that names no page (404) and for a failed page (500)
- **THEN** both responses carry `X-Templstack-Page` with the build value the script element announces

#### Scenario: Error page of a chosen status
- **WHEN** the error page renders for a page that rendered `@ui.Fail(403)`
- **THEN** the response carries `X-Templstack-Page` with the build value the script element announces

#### Scenario: HEAD request
- **WHEN** `HEAD /` is requested
- **THEN** the response carries the header

#### Scenario: Other methods
- **WHEN** a page is requested with `POST`
- **THEN** the response carries no `X-Templstack-Page`

#### Scenario: Not-found page rendered by the application
- **WHEN** an application serves `ui.Page(ui.NotFound(nil))` for unknown paths
- **THEN** that 404 is rendered through the framework and carries `X-Templstack-Page`

#### Scenario: Plain 404 of a tree without an error page
- **WHEN** a route tree without any error page receives a path that names no page
- **THEN** the plain 404 carries no `X-Templstack-Page`

#### Scenario: Plain error answer
- **WHEN** a page's render fails and no error page is declared, or the error page itself fails, and the response is the plain 500
- **THEN** the response carries no `X-Templstack-Page`

#### Scenario: Framework files
- **WHEN** `/_templstack/runtime.js` or a procedure endpoint answers
- **THEN** the response carries no `X-Templstack-Page`
