## MODIFIED Requirements

### Requirement: The server does not write storage
Setting a storage signal on the server, during a render, SHALL fail the
render with a message that says the server cannot write the browser's
storage. `templstack generate` SHALL refuse such a `Set` where it can follow it
(`url-state`, "No template sets stored state while it renders"); the panic
remains for the rest.

#### Scenario: Set in a template
- **WHEN** a template runs `{{ favs.Set([]string{"x"}) }}` on a `LocalStorage` signal
- **THEN** the render fails with a message saying to set it in an event handler or an Effect

#### Scenario: Refused at generation
- **WHEN** `templstack generate` reads a template that sets a `LocalStorage` signal while it renders
- **THEN** generation fails at the call, naming the key (`internal/templgen` `TestErrors` case `storedset`)
