## ADDED Requirements

### Requirement: Shard failures chosen by the application
A shard that renders `ui.Fail(status)` on a render again, or whose Go function
returns it, SHALL be answered with that status, `Cache-Control: no-store`, the
status text as the only body and no `X-Templstack-Token`. The browser SHALL
keep the content and report the failure as for any failed render again, and
the shard's `Failed()` SHALL be `status N`. In a page's first render a
failure in a shard SHALL fail the page.

#### Scenario: Session ended
- **WHEN** a shard renders `@ui.Fail(401)` on a render again
- **THEN** the response has status 401, `no-store` and no token, the old content stays, and the shard's `Failed()` is `status 401`

#### Scenario: First render
- **WHEN** a page places a shard that renders `@ui.Fail(403)` while the page renders
- **THEN** the page's response has status 403 and holds the error page

## MODIFIED Requirements

### Requirement: Shard response
A successful render again SHALL answer 200 with `text/html; charset=utf-8`,
`Cache-Control: no-store`, the content without the two shard comments, and
the header `X-Templstack-Token` with that render's token. A status set inside the
component by `ui.NotFound` SHALL be ignored; a failure with `ui.Fail` SHALL
give its status, as "Shard failures chosen by the application" says. A
failing or panicking component SHALL give 500 without detail.

#### Scenario: Content and token
- **WHEN** a shard renders again
- **THEN** the response holds the new content, `Cache-Control: no-store` and an `X-Templstack-Token` header whose token every marker in the content carries

#### Scenario: Not found inside a shard
- **WHEN** the component renders `ui.NotFound(...)` on a render again
- **THEN** the response status is 200

#### Scenario: Panic
- **WHEN** the component panics with `db down`
- **THEN** the response has status 500 and does not contain `db down`
