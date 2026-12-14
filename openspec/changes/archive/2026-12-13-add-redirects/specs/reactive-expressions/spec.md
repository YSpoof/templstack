## ADDED Requirements

### Requirement: Navigation calls in handlers
`ui.Go(to)`, `ui.Replace(to)` and `ui.Back()` SHALL be accepted in a function
literal that is a whole event handler or the apply function of `Effect`,
including function literals nested in it. `Go` SHALL add a history entry,
`Replace` SHALL replace the current one, and `Back` SHALL go one entry back.
Each SHALL start the navigation and return; statements after the call SHALL
run.

#### Scenario: Navigation in a click handler
- **WHEN** `on.Click(func() { ui.Go("/posts/" + id.Get()) })` is generated
- **THEN** the expression is accepted and a click goes to `/posts/` followed by the signal's value

#### Scenario: Navigation in an effect
- **WHEN** `Effect(done.Get(), func(d bool) { if d { ui.Replace("/done") } })` is generated
- **THEN** both arguments are accepted

#### Scenario: Back
- **WHEN** a handler runs `ui.Back()`
- **THEN** the browser goes one history entry back

### Requirement: Navigation calls are refused in reactive values
Any other reactive expression that holds `ui.Go`, `ui.Replace` or `ui.Back`
SHALL be rejected with the message "navigating outside a handler". The
argument of `Go` and `Replace` SHALL be a `string`.

#### Scenario: Navigation in a reactive value
- **WHEN** `ui.Go("/x")` is used inside `$( ... )` or a reactive text or attribute
- **THEN** the expression is rejected with "navigating outside a handler"

### Requirement: Destinations of navigation calls
An external URL SHALL be accepted as the argument of `ui.Go` or `ui.Replace`
only as a constant that passes the destination rule's form; any other
argument SHALL be treated as a path, and the browser SHALL refuse a value that
is not one, with one console error.

#### Scenario: Constant external URL
- **WHEN** a handler runs `ui.Go("https://pay.example/checkout")`
- **THEN** the expression is accepted

#### Scenario: Constant that is refused
- **WHEN** a handler runs `ui.Go("//evil.example")` or `ui.Go("javascript:alert(1)")`
- **THEN** the expression is rejected and the message names the destination

#### Scenario: Dynamic external value
- **WHEN** a handler runs `ui.Go(target.Get())` and `target` holds `https://evil.example`
- **THEN** the browser navigates nowhere and logs one console error

### Requirement: Navigation calls on the server
`ui.Go`, `ui.Replace` and `ui.Back` called in server code SHALL panic with a
message that names the function.

#### Scenario: Call on the server
- **WHEN** server code calls `ui.Go("/x")`
- **THEN** it panics and the message names `ui.Go`
