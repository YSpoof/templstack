## MODIFIED Requirements

### Requirement: Failure texts
`p.Failed()` SHALL be one of `status N` (N the HTTP status), `network`,
`timeout` (no answer within the call's time limit, capability `browser-runtime`,
requirement "A call past its time limit fails with timeout"),
`malformed response`, `stale page` (a page of another build, as "No reload
loop" of `browser-runtime` says) or `visitor changed` (an act of another
visitor's page, capability `browser-runtime`, "A refused act fails as visitor
changed").

#### Scenario: Server answers 500
- **WHEN** a call of `save` is answered with status 500
- **THEN** `save.Failed()` is `status 500`

#### Scenario: Network failure
- **WHEN** the request cannot be sent
- **THEN** `save.Failed()` is `network`

#### Scenario: No answer within the limit
- **WHEN** a call of `app.save` has no answer for 30 seconds
- **THEN** `Failed()` reads `timeout` (`browser` `procedure.limit.test.mjs`: `a call without an answer fails with timeout once its limit passes, and its handler stops at the call`)

#### Scenario: Another visitor's page
- **WHEN** a call of `save` is refused because the page is of another visitor
- **THEN** `save.Failed()` is `visitor changed` (`browser` `visitor.test.mjs`: `a refused call fails as visitor changed, and nothing else happens`)
