## MODIFIED Requirements

### Requirement: Session-dependent pages are not stored
A page whose request called `ui.Session`, `ui.StartSession` or `ui.EndSession`,
in its render or in a middleware before it, SHALL answer `Cache-Control:
private, no-store`, replacing a `Cache-Control` the application set before.
A failure the framework answers SHALL be `no-store` instead
("Every failure answer is no-store" of `routing`).
Any other answer whose request read the session SHALL carry `Cache-Control:
private, no-store` when it sets no `Cache-Control` itself; a middleware's own
refusal is such an answer.

#### Scenario: Public cache set by a middleware
- **WHEN** a middleware sets `Cache-Control: public, max-age=600` and the page reads the session
- **THEN** the answer carries `Cache-Control: private, no-store` only

#### Scenario: Guarded by the session
- **WHEN** a middleware reads `ui.Session(r.Context())` and hands the request on to a page that does not
- **THEN** the page's answer carries `Cache-Control: private, no-store`

#### Scenario: Signed-in page
- **WHEN** a layout reads `ui.Session(ctx)` to show the user's name
- **THEN** the page's answer carries `Cache-Control: private, no-store`

#### Scenario: Endpoint that reads the session
- **WHEN** an endpoint calls `ui.Session(r.Context())` and writes JSON without a `Cache-Control`
- **THEN** the answer carries `Cache-Control: private, no-store`, and one that sets its own keeps it

#### Scenario: Middleware's own answer
- **WHEN** a middleware reads the session and answers 403 itself
- **THEN** the answer carries `Cache-Control: private, no-store`

#### Scenario: Page without the session
- **WHEN** a page never reads the session
- **THEN** its answer keeps `Cache-Control: private, no-cache`

#### Scenario: A failed page that read the session
- **WHEN** a page reads the session and its render fails
- **THEN** the answer carries `Cache-Control: no-store` only (`ui` `TestSessionPagesAreNotStored`)

#### Scenario: A refused form that read the session
- **WHEN** a form's function reads the session and returns `ui.Invalid` for a document submission
- **THEN** the 422 page carries `Cache-Control: no-store` only (`ui` `TestFormFailureOfASession`)
