## ADDED Requirements

### Requirement: A shard answer ends with its signal table
A successful render again whose markers captured a signal or derived value
SHALL end its content with the signal table of that render, carrying the
token of the `X-Templstack-Token` header. Its entries SHALL cover the
arguments, the scope's signals and those of nested shards that the
content's markers capture.

#### Scenario: Table of the answer
- **WHEN** a shard whose argument is the page's signal `0` renders again and its content creates the scoped signal `1:0`
- **THEN** the answer ends with one signal table, with the header's token, holding entries `0` and `1:0`, and its markers refer to them as `[0]` and `["1:0"]`

#### Scenario: Content without signals
- **WHEN** a shard whose content captures no signal renders again
- **THEN** the answer holds no signal table

### Requirement: Shard requests do not change with the table
A shard's request SHALL carry, for a signal argument, `[id, TYPE, value]`
with the browser's current value, and the scope's signals as before; the
start comment's argument `[id]` SHALL be resolved in the table of the render
that placed the shard.

#### Scenario: Argument changed by the visitor
- **WHEN** a shard placed with `[0]` for a query signal whose table entry is `[0,"t","go"]` renders again after the visitor typed `gol`
- **THEN** the request's first argument is `[0,"t","gol"]`
