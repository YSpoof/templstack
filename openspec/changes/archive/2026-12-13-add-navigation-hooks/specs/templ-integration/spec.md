## ADDED Requirements

### Requirement: Leave guard attribute
`{ ConfirmLeave(condition, message)... }` spread directly on an element SHALL
render a binding marker that guards the page while the element's part of the
page is live and the condition, a `bool` that may read state, is true.
`message`, a `string` that reads no state, SHALL be rendered once with the
marker. The marker SHALL carry the render's token and the kind `g`, pinned
with the other kinds in the shared table; a marker without the token SHALL
guard nothing.

#### Scenario: Guarded form
- **WHEN** a template renders `<form { ConfirmLeave(dirty.Get(), "Discard?")... }>` with `dirty` false
- **THEN** the form carries a marker of kind `g` with the token and the message, and the page is not guarded until `dirty` becomes true

#### Scenario: Forged marker
- **WHEN** content placed as data carries a `g` marker without the page's token
- **THEN** the page is not guarded by it

### Requirement: Leave guard checked by the generator
The generator SHALL refuse `ConfirmLeave` anywhere but as a direct spread on
an element, a condition that is not a `bool`, and a message that reads state,
each with a message that names the rule.

#### Scenario: Message that reads state
- **WHEN** a template writes `{ ConfirmLeave(dirty.Get(), name.Get())... }` with `name` a signal
- **THEN** generation fails with `the message of ConfirmLeave is rendered once on the server; it cannot read state`

#### Scenario: Held in a variable
- **WHEN** a template assigns `ConfirmLeave(...)` to a variable and spreads it
- **THEN** generation fails with `ConfirmLeave can only be spread directly into an element, as <form { ConfirmLeave(...)... }>`
