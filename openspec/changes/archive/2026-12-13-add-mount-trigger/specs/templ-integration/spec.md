## MODIFIED Requirements

### Requirement: Triggers
Package `on` SHALL have five triggers spread like handlers:
`on.Visible(func(), options...)`, `on.SizeChange(func(w, h int), options...)`,
`on.Interval(d, func())`, `on.Leave(func(), options...)` and
`on.Mount(func(), options...)`. A trigger SHALL be spread directly on an
element and SHALL be refused inside `on.Window` and `on.Document`.

#### Scenario: Visible
- **WHEN** a template writes `<div { on.Visible(func() { more.Call() }, on.Once)... }></div>`
- **THEN** generation succeeds and the marker reads `t visible/once`

#### Scenario: Leave
- **WHEN** a template writes `<form { on.Leave(func() { save.Call(draft.Get()) })... }>`
- **THEN** generation succeeds and the marker reads `t leave`

#### Scenario: Mount
- **WHEN** a template writes `<h2 { heading.Attr()... } { on.Mount(func() { heading.Focus() })... }>`
- **THEN** generation succeeds and the marker reads `t mount`

#### Scenario: Trigger inside a wrapper
- **WHEN** a template writes `{ on.Window(on.Visible(func() { ... }))... }` or `{ on.Document(on.Mount(func() { ... }))... }`
- **THEN** generation fails, saying a trigger is spread on its element

### Requirement: Trigger options and intervals are checked
The generator SHALL accept `on.Once` on `on.Visible`, `on.Debounce` and
`on.Throttle` on `on.SizeChange`, and no option on `on.Interval`,
`on.Leave` and `on.Mount`. The interval SHALL be a constant whole number of
milliseconds from 100 ms to one hour. A leave or mount handler takes no
event, so a function with an `rx.Event` parameter, and with it
`e.PreventDefault()`, SHALL fail the type check.

#### Scenario: Interval too short
- **WHEN** a template writes `on.Interval(10*time.Millisecond, func() { ... })`
- **THEN** generation fails, giving the minimum of 100ms

#### Scenario: Option a trigger does not take
- **WHEN** a template writes `on.Visible(func() { ... }, on.Prevent)`
- **THEN** generation fails, naming the options `on.Visible` takes

#### Scenario: Option on a leave handler
- **WHEN** a template writes `on.Leave(func() { ... }, on.Debounce(time.Second))`
- **THEN** generation fails at the option, saying `on.Leave` takes no options

#### Scenario: Option on a mount handler
- **WHEN** a template writes `on.Mount(func() { ... }, on.Once)`
- **THEN** generation fails at the option, saying `on.Mount` takes no options and runs once when its element is first bound

#### Scenario: Event parameter on a leave handler
- **WHEN** a template writes `on.Leave(func(e rx.Event) { e.PreventDefault() })`
- **THEN** generation fails with the type error of the argument

#### Scenario: Event parameter on a mount handler
- **WHEN** a template writes `on.Mount(func(e rx.Event) { e.PreventDefault() })`
- **THEN** generation fails with the type error of the argument
