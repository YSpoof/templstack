## ADDED Requirements

### Requirement: Active handlers
A handler marker with the option `active` SHALL be registered with
`passive: false`, and the event view its handler receives SHALL hold the
live event's `preventDefault`, which the handler may call until its first
await. A handler without `active` SHALL be registered as before and SHALL
get no `preventDefault`. A marker with `active` beside `prevent`, `passive`,
`outside`, `debounce` or `throttle` SHALL bind nothing.

#### Scenario: Prevented only when the handler calls it
- **WHEN** a `keydown` handler with `active` calls `e.preventDefault()` for Enter only, and the visitor types `a` then Enter
- **THEN** the default of Enter is prevented and that of `a` is not

#### Scenario: Wheel on the window
- **WHEN** a `wheel` handler of the window has `active`
- **THEN** its listener is registered with `passive: false`

#### Scenario: Active with a delay
- **WHEN** a marker carries `input/active,debounce:300`
- **THEN** the runtime binds nothing and reports the reference
