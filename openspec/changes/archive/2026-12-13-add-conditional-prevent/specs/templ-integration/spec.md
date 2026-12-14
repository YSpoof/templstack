## ADDED Requirements

### Requirement: Handlers that prevent conditionally
A handler that calls `PreventDefault` on its `Event` SHALL be generated as
`ActiveHandlerRef`, whose marker adds the option `active` to the handler's
options; a handler that does not SHALL be generated as before. The
generator SHALL refuse `on.Prevent`, `on.Passive`, `on.Outside`,
`on.Debounce` and `on.Throttle` beside the call, each with a message that
says why; the server and the runtime SHALL refuse `active` with the same
options in a marker.

#### Scenario: Marker of a picker
- **WHEN** a template writes `<input { on.KeyDown(func(e Event) { if open.Get() { e.PreventDefault() } })... }/>`
- **THEN** the input's handler marker has the field `keydown/active`

#### Scenario: Prevent beside the call
- **WHEN** a template writes `on.KeyDown(func(e Event) { e.PreventDefault() }, on.Prevent)`
- **THEN** generation fails, saying `on.Prevent` prevents every event already

#### Scenario: Debounce beside the call
- **WHEN** a template writes `on.Input(func(e Event) { e.PreventDefault() }, on.Debounce(time.Second))`
- **THEN** generation fails, saying the delayed handler would run after the event was handled
