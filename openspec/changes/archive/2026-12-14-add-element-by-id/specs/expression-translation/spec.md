## ADDED Requirements

### Requirement: ElementByID method calls in handlers and effect functions
`ElementByID(id).Method()` SHALL be translated in a handler, a trigger, an
effect function and a shared handler function to the method of the
element found by the id, the id a string literal of the generated
JavaScript, with no capture. In a package function and anywhere outside a
handler it SHALL be refused.

#### Scenario: Focus in a handler
- **WHEN** a handler is `func() { ElementByID("loadButton").Focus() }`
- **THEN** its JavaScript calls `$.byID("loadButton").focus()` and it has no capture

#### Scenario: In a package function
- **WHEN** a handler calls a package function that calls `ElementByID("loadButton").Focus()`
- **THEN** generation fails with "acting on an element outside a handler"
