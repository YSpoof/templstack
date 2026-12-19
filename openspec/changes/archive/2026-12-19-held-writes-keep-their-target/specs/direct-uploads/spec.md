## MODIFIED Requirements

### Requirement: Cancel and leaving during uploads
`f.Cancel()` or the page's release during uploads SHALL stop every request
and wait, and send one abort request with the tokens begun and not
completed, with `keepalive` when it fits 64 KiB and what the runtime's other
`keepalive` requests under way leave of its one budget (lasting calls, the
live connection's detach), and without it otherwise. Completed uploads SHALL
be kept for reuse.

#### Scenario: Cancel
- **WHEN** the visitor cancels while parts are in flight
- **THEN** the PUTs stop, one abort request is sent, `Pending()` becomes false and `Failed()` stays empty

#### Scenario: Abort over the limit
- **WHEN** the abort request's body is over the direct-upload limit for `keepalive`
- **THEN** it is sent once, without `keepalive` (`browser` `form.direct.test.mjs`)
