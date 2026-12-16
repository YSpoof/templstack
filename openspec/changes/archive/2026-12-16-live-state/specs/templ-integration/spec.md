## ADDED Requirements

### Requirement: Warning for a read of live state
`templstack generate` SHALL warn once per state and line at a read of live
state the browser does not follow, in a component that is not a page, an
error page or a shard.

#### Scenario: Component argument
- **WHEN** a layout passes `pos.Get()` of a live state to a component
- **THEN** the generator warns at that read

#### Scenario: Followed read
- **WHEN** the live state is read in a reactive text, a binding, a block or passed as the signal
- **THEN** the generator does not warn

#### Scenario: Page
- **WHEN** a page reads its live state in Go
- **THEN** the generator does not warn
