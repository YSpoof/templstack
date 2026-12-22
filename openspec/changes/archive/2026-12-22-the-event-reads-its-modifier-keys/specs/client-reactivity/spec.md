## ADDED Requirements

### Requirement: Modifier keys of the event
`e.CtrlKey()`, `e.ShiftKey()`, `e.AltKey()` and `e.MetaKey()` SHALL be true
when the event's `ctrlKey`, `shiftKey`, `altKey` and `metaKey` is the boolean
`true`, and false otherwise: for an event without the member, for a member of
another value, and on the server. The four SHALL be read from the event once
per run of the handler, at the first call of any of them. They read the event,
not an element, so a handler of `on.Window` or `on.Document` may call them.

#### Scenario: A modified click
- **WHEN** an event with the control and shift keys held and a key event with the shift key held reach a handler
- **THEN** `e.CtrlKey()` and `e.ShiftKey()` are true for the first and `e.ShiftKey()` alone for the second, the others false, and the event's members are read once for several calls (`browser/test/handlers.test.mjs`)

#### Scenario: An event without modifier keys, and a forged one
- **WHEN** an event without the members, and one whose `ctrlKey` is `"yes"`, `1`, an object or an array, reach a handler
- **THEN** each of the four is false (`browser/test/handlers.test.mjs`)

#### Scenario: On the server
- **WHEN** the four methods are called on the server's `Event`
- **THEN** each is false (`rx` `TestEventModifiersOnTheServer`)
