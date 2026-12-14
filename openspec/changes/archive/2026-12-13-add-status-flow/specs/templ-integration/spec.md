## MODIFIED Requirements

### Requirement: Status from the render
A page SHALL have status 200, unless the rendered component was wrapped by
`ui.NotFound`, which SHALL give status 404 with the component's HTML, or the
render rendered `ui.Fail(status)`, which SHALL give that status with the
error page and none of the page's HTML.

#### Scenario: Not found
- **WHEN** a page renders `ui.NotFound(Missing())`
- **THEN** the response has status 404 and the HTML of `Missing`

#### Scenario: Fail
- **WHEN** a page renders `ui.Fail(403)`
- **THEN** the response has status 403 and none of the page's HTML
