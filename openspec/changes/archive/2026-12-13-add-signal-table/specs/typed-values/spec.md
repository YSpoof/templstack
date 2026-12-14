## MODIFIED Requirements

### Requirement: Typed pairs and signal entries
A value that travels without a known type SHALL be written as the pair
`[TYPE, value]`, as a procedure result and a shard request's signal values
are, and a signal in a page's signal table, or inline in a marker of a
render without one, as `[id, TYPE, value]`. When the expression expects a signal of a given
type, an entry of another type SHALL be refused.

#### Scenario: Signal of the wrong type
- **WHEN** a page entry declares a signal as `i` where the expression expects `[t]`
- **THEN** the browser refuses the entry with an error
