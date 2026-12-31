## MODIFIED Requirements

### Requirement: Answers are not cached
Every answer of the call endpoint SHALL carry `Cache-Control: no-store`. A
`Cache-Control` the procedure's chain sets in its place stays on an answer that
is no failure; a failure the framework answers is `no-store` whatever the chain
set ("Every failure answer is no-store" of `routing`).

#### Scenario: Successful call
- **WHEN** a call succeeds
- **THEN** the response carries `Cache-Control: no-store`

#### Scenario: A failed call behind a public chain
- **WHEN** a procedure behind a chain that sets `Cache-Control: public, max-age=60` calls `cx.Fail(409)`
- **THEN** the 409 carries `Cache-Control: no-store` only (`ui` `TestEndpointFailureNeverStored`)
