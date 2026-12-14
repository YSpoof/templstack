## ADDED Requirements

### Requirement: Optimistic values in handlers
`x.SetOptimistic(v)`, with `x` a signal and `v` of its type, SHALL be
allowed as a statement in the root function literal of an event handler, a
trigger and an `Effect` function: a root literal without a result. In a
nested function literal, in a root literal with a result or anywhere else
it SHALL be rejected with "setting an optimistic value outside a handler".

#### Scenario: In a handler
- **WHEN** a handler is written `func() { done.SetOptimistic(true); done.Set(toggle.Call(id)) }`
- **THEN** it translates

#### Scenario: In a reactive text
- **WHEN** a reactive text calls `done.SetOptimistic(true)`
- **THEN** the expression is rejected with "setting an optimistic value outside a handler"

#### Scenario: In a nested literal
- **WHEN** a handler calls `done.SetOptimistic(true)` inside a nested function literal
- **THEN** the expression is rejected with "setting an optimistic value outside a handler"

#### Scenario: In a derived value
- **WHEN** a function literal with a result calls `done.SetOptimistic(true)`
- **THEN** the expression is rejected with "setting an optimistic value outside a handler"

### Requirement: Optimistic values on the server
`SetOptimistic` on a signal on the server SHALL panic with a message that
names `SetOptimistic` and says it runs in the browser only, and SHALL NOT
change the signal.

#### Scenario: Called in a render
- **WHEN** server code calls `done.SetOptimistic(true)` on a signal holding `false`
- **THEN** it panics, the message names `SetOptimistic`, and the signal still holds `false`
