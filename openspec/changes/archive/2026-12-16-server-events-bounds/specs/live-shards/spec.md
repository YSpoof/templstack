## ADDED Requirements

### Requirement: A connection that carries nothing ends
At each ping tick, a connection that kept no name and holds no attached
stream SHALL write `["reconnect"]` and end, giving its place in the total
count back.

#### Scenario: Empty body
- **WHEN** a connection lists no name and no stream attaches to it
- **THEN** it ends with `["reconnect"]` at its first ping tick and no longer counts toward the limit

#### Scenario: Restarting streams only
- **WHEN** a connection lists no name and holds an attached stream
- **THEN** it stays open and pings
