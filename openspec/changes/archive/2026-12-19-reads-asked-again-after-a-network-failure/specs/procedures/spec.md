## ADDED Requirements

### Requirement: A call that got no answer is not sent again
A procedure call that failed without an answer SHALL NOT be sent again by
the runtime, since it may have reached the server. It SHALL fail with
`Failed()` `network` and a `templstack:error`, and the application decides.

#### Scenario: Call without an answer
- **WHEN** a procedure call's fetch fails without an answer
- **THEN** one request was sent and one `templstack:error` of kind `procedure` is dispatched (`browser` `networkChange.reads.test.mjs`)
