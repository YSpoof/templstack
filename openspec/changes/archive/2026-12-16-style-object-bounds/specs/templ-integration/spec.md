## MODIFIED Requirements

### Requirement: Warning for per-row state written after a wait
Generation SHALL warn, and not fail, when a handler sets a signal declared
inside a `for` of the template on a path after the handler waited for a
procedure call, a stream or `ui.CopyText`. A wait in a branch that returns,
in another branch of the same `if` or `switch`, or in a nested function
literal SHALL not count.

#### Scenario: Set after a call
- **WHEN** a row's handler declared in the loop runs `shown.Set(pick.Call(id))` with `shown` a `State` of the row
- **THEN** generation warns that the write may land on another row and names `BindAt` and a shard refresh

#### Scenario: Set before the call
- **WHEN** the handler runs `shown.Set(id)` before `pick.Call(id)`
- **THEN** there is no warning

#### Scenario: Signal of the page
- **WHEN** the signal set after the call is declared outside the loop
- **THEN** there is no warning

#### Scenario: Wait in a branch that returns
- **WHEN** the handler runs `if id < 0 { pick.Call(id); return }; shown.Set("x")`
- **THEN** there is no warning
