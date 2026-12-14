## ADDED Requirements

### Requirement: Calls of another build are refused
A procedure call or stream read whose `X-Templstack-Page` names another
build than the server's SHALL be answered `412 Precondition Failed` with
`X-Templstack-Page` naming the server's build and `Cache-Control: no-store`,
after the request checks and before its body is read; the procedure and its
middleware SHALL NOT run. A call without the header SHALL be served as
before. The build SHALL change whenever the executable changes.

#### Scenario: Old page
- **WHEN** a call carries `X-Templstack-Page: b1` and the server's build is `b2`
- **THEN** the answer is 412 with `X-Templstack-Page: b2` and the procedure did not run

#### Scenario: No header
- **WHEN** a call carries no `X-Templstack-Page`
- **THEN** it is served as before
