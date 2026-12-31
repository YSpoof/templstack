## MODIFIED Requirements

### Requirement: A page that shows a flash is not stored
A page whose render called `ui.Flashed` and got a flash SHALL answer
`Cache-Control: private, no-store`, replacing a `Cache-Control` the
application set before. A call that got none SHALL leave `Cache-Control` as
it was. A failure the framework answers, a 422 page that shows a flash too,
SHALL be `no-store` instead ("Every failure answer is no-store" of `routing`).

#### Scenario: Public cache rule
- **WHEN** a middleware sets `Cache-Control: public, max-age=600` and the page reads a flash
- **THEN** the answer carries `Cache-Control: private, no-store` only

#### Scenario: No flash waiting
- **WHEN** a layout calls `ui.Flashed(ctx)` and the request carries no flash
- **THEN** the page keeps `Cache-Control: private, no-cache`

#### Scenario: A flash shown by a 422 page
- **WHEN** a form's function sets a flash and returns `ui.Invalid` for a document submission, and the page rendered again reads it
- **THEN** the 422 page shows the flash and carries `Cache-Control: no-store` (`ui` `TestFlashOfARender`)

### Requirement: An answer that carries a flash is not stored
An answer that sets the cookie `flash`, its deletion included, or carries
`X-Templstack-Flash` SHALL answer `Cache-Control: private, no-store`,
replacing a `Cache-Control` a rule, a middleware or the application set
before, so no shared cache hands one visitor's flash to another. A failure the
framework answers SHALL be `no-store` instead, whether it carries a flash or
not ("Every failure answer is no-store" of `routing`).

#### Scenario: Flash cookie under a public rule
- **WHEN** a middleware sets `Cache-Control: public, max-age=600` and the page sets a flash, then renders `ui.Redirect("/next")` or renders without reading it
- **THEN** the answer carries the cookie `flash` and `Cache-Control: private, no-store` only

#### Scenario: Flash header under a public rule
- **WHEN** a procedure sets a flash and returns a result
- **THEN** the 200 carries `X-Templstack-Flash` and `Cache-Control: private, no-store` only
