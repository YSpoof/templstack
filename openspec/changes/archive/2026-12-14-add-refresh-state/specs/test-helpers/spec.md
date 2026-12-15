## MODIFIED Requirements

### Requirement: Rendering a shard again
`Refresh(placement, args...)` SHALL request the shard's content as the
runtime does, for the placement's instance: with the placed arguments, or
with `args`, checked as call arguments, a signal argument keeping its
identity. It SHALL send the signals of the instance's scope with the values
the page rendered, as a browser does on its first refresh.

#### Scenario: New value for a signal argument
- **WHEN** a test refreshes the first placement of a search shard with `"gol"` and `5`
- **THEN** the answer is 200 and its `Clean()` lists only `golang`

#### Scenario: Own state
- **WHEN** a shard keeps a step in a signal of its own scope, which the page rendered at 3 from its query where the shard's initial value is 0, and a test refreshes it
- **THEN** the request carries the step's identity with 3, and the content renders the step at 3

## ADDED Requirements

### Requirement: The state a refresh sends
The signals `Refresh` sends SHALL be those of the instance and of the shards
nested in it that the signal table of the answer the placement came from
holds, each with the table's type and value, as a browser sends them. A
signal no marker captures SHALL NOT be sent, as it never reaches the
browser; an answer without a signal table SHALL send none.

#### Scenario: Uncaptured signal
- **WHEN** a shard creates a signal of its own scope that no marker captures, and a test refreshes it
- **THEN** the request does not carry it

#### Scenario: Nested scope
- **WHEN** a shard places another shard in its content and a test refreshes the outer one
- **THEN** the request carries the outer shard's signals and those of the inner instance, and nothing else

#### Scenario: Placement of a shard's answer
- **WHEN** a test refreshes the inner placement found in the outer shard's answer
- **THEN** the request carries the values of that answer's signal table
