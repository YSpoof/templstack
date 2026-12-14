## ADDED Requirements

### Requirement: Middleware and rule failures reach the error hook
The error hook SHALL be told of a middleware that hands a request on twice
or with a context not derived from its own (kind `middleware`, status 500),
and of a refused redirect destination that a middleware or a path rule
answered with (the kind of the request by its path, status 500). It SHALL
NOT be told of a panic in a middleware, which net/http recovers and logs.

#### Scenario: Handed on twice
- **WHEN** a middleware of a page's directory calls the next handler twice
- **THEN** the hook is told of the second time with kind `middleware` and status 500

#### Scenario: Refused middleware redirect
- **WHEN** a middleware answers a procedure call with a redirect to `//evil.example`
- **THEN** the answer is 500 and the hook is told with kind `procedure`, the procedure's name and an error that names the destination

#### Scenario: Panicking middleware
- **WHEN** a middleware panics
- **THEN** the hook is not told
