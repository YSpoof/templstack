## ADDED Requirements

### Requirement: Refreshing a shard in a handler
`x.Refresh()`, with `x` a shard declared outside the expression in this
package or written `pkg.Name`, SHALL be allowed as a statement in an event
handler and in an `Effect` function, nested function literals included, and
SHALL NOT be awaited. Anywhere else it SHALL be rejected with a message that
says a shard is refreshed only in a handler.

#### Scenario: In a handler
- **WHEN** a handler is written `func() { results.Refresh() }`
- **THEN** it translates, and running it in the browser renders the shard's instances again

#### Scenario: In an effect function
- **WHEN** an `Effect` function runs `results.Refresh()` when its value changes
- **THEN** it translates and is not asynchronous because of the call

#### Scenario: Outside a handler
- **WHEN** a reactive text is written `{ results.Refresh() }` or a derived value calls it
- **THEN** the expression is rejected with "refreshing a shard outside a handler"
