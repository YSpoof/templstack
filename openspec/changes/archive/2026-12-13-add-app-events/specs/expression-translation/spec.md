## ADDED Requirements

### Requirement: Translating Dispatch and Detail
`Dispatch` SHALL be translated only in an event handler, a root function
literal with no parameter or one `rx.Event` parameter, to a call of the
helper `dispatch` with the handler's event and the arguments; a handler
without an event parameter SHALL get one. `Dispatch` elsewhere SHALL be
rejected. `e.Detail()` SHALL be translated like `e.Key()`.

#### Scenario: Handler without an event parameter
- **WHEN** the handler `func() { Dispatch("todo:saved") }` is translated
- **THEN** the result is `() => (e$) => { $.dispatch(e$, "todo:saved"); }`

#### Scenario: Effect function
- **WHEN** an `Effect` function calls `Dispatch("todo:saved")`
- **THEN** generation fails with "dispatching outside a handler"

### Requirement: Dispatch names are checked at generation
The name of `Dispatch` SHALL be a constant that follows the application event
name rule, and `Dispatch` SHALL take at most one detail; anything else SHALL
be rejected with a message naming the construct.

#### Scenario: Two details
- **WHEN** a handler calls `Dispatch("todo:saved", "a", "b")`
- **THEN** generation fails with a message about the detail

#### Scenario: Name refused
- **WHEN** a handler calls `Dispatch("click")`
- **THEN** generation fails and the message gives the name rule

#### Scenario: Name not a constant
- **WHEN** a handler calls `Dispatch(name)` with `name` a variable
- **THEN** generation fails with a message that the name must be a constant
