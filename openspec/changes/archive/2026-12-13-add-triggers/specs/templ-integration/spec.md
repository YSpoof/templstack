# Spec Delta

## ADDED Requirements

### Requirement: Triggers
Package `on` SHALL have three triggers spread like handlers:
`on.Visible(func(), options...)`, `on.SizeChange(func(w, h int), options...)`
and `on.Interval(d, func())`. A trigger SHALL be spread directly on an
element and SHALL be refused inside `on.Window` and `on.Document`.

#### Scenario: Visible
- **WHEN** a template writes `<div { on.Visible(func() { more.Call() }, on.Once)... }></div>`
- **THEN** generation succeeds and the marker reads `t visible/once`

#### Scenario: Trigger inside a wrapper
- **WHEN** a template writes `{ on.Window(on.Visible(func() { ... }))... }`
- **THEN** generation fails, saying a trigger is spread on its element

### Requirement: Trigger options and intervals are checked
The generator SHALL accept `on.Once` on `on.Visible`, `on.Debounce` and
`on.Throttle` on `on.SizeChange`, and no option on `on.Interval`. The
interval SHALL be a constant whole number of milliseconds from 100 ms to one
hour.

#### Scenario: Interval too short
- **WHEN** a template writes `on.Interval(10*time.Millisecond, func() { ... })`
- **THEN** generation fails, giving the minimum of 100ms

#### Scenario: Option a trigger does not take
- **WHEN** a template writes `on.Visible(func() { ... }, on.Prevent)`
- **THEN** generation fails, naming the options `on.Visible` takes
