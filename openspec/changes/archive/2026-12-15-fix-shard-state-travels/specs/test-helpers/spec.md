## MODIFIED Requirements

### Requirement: The state a refresh sends
The signals `Refresh` sends SHALL be those of the instance and of the shards
nested in it that the signal table of the answer the placement came from
holds, each with the table's type and value, as a browser sends them. A
signal the shard creates with `State` SHALL be sent whether or not a marker
captures it, as it reaches the browser either way; an answer without a
signal table SHALL send none.

#### Scenario: Uncaptured signal
- **WHEN** a shard creates a signal of its own scope that no marker captures, and a test refreshes it
- **THEN** the request carries it, with the value the table holds

#### Scenario: Nested scope
- **WHEN** a shard places another shard in its content and a test refreshes the outer one
- **THEN** the request carries the outer shard's signals and those of the inner instance, and nothing else

#### Scenario: Placement of a shard's answer
- **WHEN** a test refreshes the inner placement found in the outer shard's answer
- **THEN** the request carries the values of that answer's signal table
