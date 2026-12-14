## MODIFIED Requirements

### Requirement: Triggers
Package `on` SHALL have seven triggers spread like handlers:
`on.Visible(func(), options...)`, `on.SizeChange(func(w, h int), options...)`,
`on.Interval(d, func())`, `on.Leave(func(), options...)`,
`on.Mount(func(), options...)`,
`on.Flash(func(on.FlashMessage), options...)` and
`on.Failure(func(on.RequestFailure), options...)`. A trigger SHALL
be spread directly on an element and SHALL be refused inside `on.Window` and
`on.Document`.

#### Scenario: Visible
- **WHEN** a template writes `<div { on.Visible(func() { more.Call() }, on.Once)... }></div>`
- **THEN** generation succeeds and the marker reads `t visible/once`

#### Scenario: Leave
- **WHEN** a template writes `<form { on.Leave(func() { save.Call(draft.Get()) })... }>`
- **THEN** generation succeeds and the marker reads `t leave`

#### Scenario: Mount
- **WHEN** a template writes `<h2 { heading.Attr()... } { on.Mount(func() { heading.Focus() })... }>`
- **THEN** generation succeeds and the marker reads `t mount`

#### Scenario: Flash and failure
- **WHEN** a template writes `<ol { on.Flash(func(f on.FlashMessage) { last.Set(f.Text) })... } { on.Failure(func(f on.RequestFailure) { code.Set(f.Status) })... }>`
- **THEN** generation succeeds and the markers read `t flash` and `t failure`

#### Scenario: Trigger inside a wrapper
- **WHEN** a template writes `{ on.Window(on.Visible(func() { ... }))... }` or `{ on.Document(on.Mount(func() { ... }))... }`
- **THEN** generation fails, saying a trigger is spread on its element

#### Scenario: Flash inside the document wrapper
- **WHEN** a template writes `{ on.Document(on.Flash(func(f on.FlashMessage) { ... }))... }`
- **THEN** generation fails, saying `on.Flash` needs no wrapper and showing `{ on.Flash(...)... }` on the element

### Requirement: Trigger options and intervals are checked
The generator SHALL accept `on.Once` on `on.Visible`, `on.Debounce` and
`on.Throttle` on `on.SizeChange`, and no option on `on.Interval`,
`on.Leave`, `on.Mount`, `on.Flash` and `on.Failure`. The interval SHALL be a
constant whole number of milliseconds from 100 ms to one hour. A leave,
mount, flash or failure handler takes no event, so a function with an
`rx.Event` parameter, and with it `e.PreventDefault()`, SHALL fail the type
check.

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

#### Scenario: Option on a flash handler
- **WHEN** a template writes `on.Flash(func(f on.FlashMessage) { ... }, on.Once)`
- **THEN** generation fails at the option, saying `on.Flash` takes no options

#### Scenario: Event parameter on a failure handler
- **WHEN** a template writes `on.Failure(func(e rx.Event) { ... })`
- **THEN** generation fails with the type error of the argument

## ADDED Requirements

### Requirement: Framework event names through on.Event
`on.Event` with a name starting with `templstack:` in any case SHALL bind it
as before, with a warning: outside `on.Document`, that the runtime's events
fire on the document only and never reach it; for `templstack:flash` and
`templstack:error`, that the detail does not reach the handler, naming
`on.Flash` or `on.Failure`; for a name the runtime never dispatches, listing
its events. The output SHALL be the same as without the warning.

#### Scenario: Flash through on.Event
- **WHEN** a template writes `{ on.Document(on.Event("templstack:flash", func(e Event) { ... }))... }`
- **THEN** generation succeeds with a warning naming `on.Flash`, and the output equals that of the same template generated before this change

#### Scenario: Misspelled framework event
- **WHEN** a template writes `{ on.Document(on.Event("templstack:flsh", func() { ... }))... }`
- **THEN** generation succeeds with a warning that the runtime dispatches no `templstack:flsh`, listing `templstack:navigate`, `templstack:leave`, `templstack:shard`, `templstack:error` and `templstack:flash`

#### Scenario: Navigate through on.Event
- **WHEN** a template writes `{ on.Document(on.Event("templstack:navigate", func() { ... }))... }`
- **THEN** generation succeeds without a warning

#### Scenario: Framework event on an element
- **WHEN** a template writes `<div { on.Event("templstack:navigate", func() { ... })... }>` or the same inside `on.Window`
- **THEN** generation succeeds with a warning that the event fires on the document only, showing `on.Document(on.Event(...))`
