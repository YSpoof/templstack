## MODIFIED Requirements

### Requirement: Arguments are input on every render
A shard's arguments SHALL be treated as input from the browser on every
render again, since the browser sends them back and a forged request can
change them. The component SHALL validate or clamp them.

#### Scenario: Forged limit
- **WHEN** a request sends a shard whose component clamps its `limit` argument a `limit` of `1000000`
- **THEN** the shard renders at most its maximum number of results
