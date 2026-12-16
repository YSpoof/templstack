## ADDED Requirements

### Requirement: Navigation answers leave out the preload links
`ui.Scripts()` SHALL write no preload link when the request carries
`X-Templstack-Navigate: 1`, a prefetch included: the runtime that asked has
its modules loaded. The rest of the page, the head digest included, SHALL be
the same as in the answer to a document load. A page answer to GET or HEAD,
an error page included, SHALL carry `Vary: X-Templstack-Navigate`, once.

#### Scenario: Navigation in place
- **WHEN** a page is requested with `X-Templstack-Navigate: 1`, with or without `X-Templstack-Prefetch: 1`
- **THEN** the answer holds no preload link, and its script element and head digest are those of the document answer

#### Scenario: Document load
- **WHEN** the same page is requested without the header
- **THEN** its preload links are written as before

#### Scenario: Vary
- **WHEN** a page, or an error page, is answered to GET, and a middleware set `Vary: Cookie` before
- **THEN** `Vary` holds `Cookie` and `X-Templstack-Navigate`, the latter once
