## MODIFIED Requirements

### Requirement: Trigger options and intervals are checked
The generator SHALL accept `on.Once` on `on.Visible`, `on.Debounce` and
`on.Throttle` on `on.SizeChange`, `on.BeforeFetch` on `on.Leave`, and no
option on `on.Interval`, `on.Mount`, `on.Flash` and `on.Failure`. The
interval SHALL be a constant whole number of milliseconds from 100 ms to one
hour. A leave, mount, flash or failure handler takes no event, so a function
with an `rx.Event` parameter, and with it `e.PreventDefault()`, SHALL fail
the type check.

#### Scenario: Interval too short
- **WHEN** a template writes `on.Interval(10*time.Millisecond, func() { ... })`
- **THEN** generation fails, giving the minimum of 100ms

#### Scenario: Option a trigger does not take
- **WHEN** a template writes `on.Visible(func() { ... }, on.Prevent)`
- **THEN** generation fails, naming the options `on.Visible` takes

#### Scenario: Option on a leave handler
- **WHEN** a template writes `on.Leave(func() { ... }, on.Debounce(time.Second))`
- **THEN** generation fails at the option, saying `on.Leave` takes the option `on.BeforeFetch` only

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

### Requirement: Leave option BeforeFetch
Package `on` SHALL have the option `on.BeforeFetch`, which makes a
navigation in place wait for that leave handler before it fetches the
destination. The marker of an `on.Leave` with it SHALL read
`t leave/beforeFetch`. The generator SHALL refuse it on any other trigger
and on every event handler, and SHALL refuse it written twice.

#### Scenario: Leave before the fetch
- **WHEN** a template writes `<form { on.Leave(func() { save.Call(draft.Get()) }, on.BeforeFetch)... }>`
- **THEN** generation succeeds and the marker reads `t leave/beforeFetch`

#### Scenario: On an event handler
- **WHEN** a template writes `on.Click(func() { ... }, on.BeforeFetch)`
- **THEN** generation fails at the option, saying `on.BeforeFetch` is an option of `on.Leave` only

#### Scenario: On another trigger
- **WHEN** a template writes `on.Mount(func() { ... }, on.BeforeFetch)`
- **THEN** generation fails at the option, saying `on.Mount` takes no options

#### Scenario: Twice
- **WHEN** a template writes `on.Leave(func() { ... }, on.BeforeFetch, on.BeforeFetch)`
- **THEN** generation fails, saying `on.BeforeFetch` is given twice
