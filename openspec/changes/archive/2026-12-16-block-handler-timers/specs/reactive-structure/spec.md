## MODIFIED Requirements

### Requirement: Disposal of a body
A render again SHALL stop every effect, listener and trigger of the markup it
replaces before it binds the new markup, and the `ui.After` timers of its
effects and of the triggers `visible`, `size` and `interval`. A handler's run
and its `ui.After` timers SHALL belong to the page, as in a shard.

#### Scenario: Timer of a panel that closes
- **WHEN** a handler in a panel starts a `ui.After` timer and the panel closes before it fires
- **THEN** the timer's function runs, and its write to a signal declared outside the panel shows

#### Scenario: Effect's timer of a panel that closes
- **WHEN** an `Effect` function in a panel starts a `ui.After` timer and the panel closes before it fires
- **THEN** the timer's function does not run
