## ADDED Requirements

### Requirement: Shard redirects
A shard that renders `ui.Redirect(to)` or `ui.Moved(to)` on a render again, or
whose Go function returns one, SHALL be answered with 204,
`X-Templstack-Redirect` holding the destination, `Cache-Control: no-store`,
no body and no `X-Templstack-Token`; both components give the same answer.
The shard's content SHALL stay until the page changes. A destination the destination rule refuses SHALL give a 500 without detail,
logged, and the shard SHALL keep its content as for any failure.

#### Scenario: Redirect on a render again
- **WHEN** a shard renders `@ui.Redirect("/login")` because the session ended
- **THEN** the response is a 204 with `X-Templstack-Redirect: /login`, `no-store` and no body

#### Scenario: Content stays
- **WHEN** the browser receives that answer
- **THEN** the shard's old content is shown until the destination replaces the page

#### Scenario: Refused destination
- **WHEN** a shard renders `@ui.Redirect("//evil.example")`
- **THEN** the response is a 500 and the shard keeps its content

### Requirement: Shard redirects in the browser
The browser SHALL follow a shard's redirect answer without `X-Templstack-Page`,
as for a procedure, after checking the destination's form again, and SHALL
replace the current history entry. A destination the check refuses SHALL be
logged once, and the shard SHALL keep its content.

#### Scenario: Replaced entry
- **WHEN** a shard on `/inbox` answers 204 with `X-Templstack-Redirect: /login`
- **THEN** `/login` is shown and the history entry of `/inbox` now holds `/login`

#### Scenario: Forged destination
- **WHEN** a shard answers with `X-Templstack-Redirect: //evil.example`
- **THEN** nothing navigates, one console error is logged and the content stays

### Requirement: A superseded shard redirect is ignored
A redirect answer to a shard request that a later request superseded SHALL be
ignored, as any superseded response is.

#### Scenario: Superseded request
- **WHEN** a signal changes again before a redirect answer arrives
- **THEN** the redirect is ignored and the later request decides
