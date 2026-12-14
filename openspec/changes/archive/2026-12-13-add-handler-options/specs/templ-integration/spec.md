# Spec Delta

## ADDED Requirements

### Requirement: Handler options
A handler function of package `on` SHALL take options after its function:
`on.Prevent`, `on.Stop`, `on.Once`, `on.Self`, `on.Capture`, `on.Passive`,
`on.Outside`, `on.Debounce(d)`, `on.Throttle(d)` and `on.Keys(keys...)`, of
type `on.Option`, each written in the call with constant arguments; anything
else SHALL be an error at generation. A handler without options SHALL
generate the same code as before.

#### Scenario: Shortcut
- **WHEN** a template writes `<input { on.KeyDown(func() { save.Call(text.Get()) }, on.Keys("ctrl", "s"), on.Prevent)... }/>`
- **THEN** generation succeeds and the marker's event field is `keydown/prevent,keys:ctrl+s`

#### Scenario: Option held in a variable
- **WHEN** a template writes `{{ o := on.Prevent }}` and `{ on.Click(func() { ... }, o)... }`
- **THEN** generation fails at `o`, saying an option is written in the handler's call as a constant option of package `on`

#### Scenario: Duration that is not a constant
- **WHEN** a template writes `on.Debounce(wait)` with `wait` a variable
- **THEN** generation fails, saying the duration has to be a constant

### Requirement: Handler option values are checked
The generator SHALL refuse a duration that is not a whole number of
milliseconds from 1 ms to one hour, a key outside the key table, a key
combination without exactly one key that is not a modifier or with a name
twice, and an option given twice.

#### Scenario: Unknown key
- **WHEN** a template writes `on.Keys("return")`
- **THEN** generation fails, listing the key names

#### Scenario: Fraction of a millisecond
- **WHEN** a template writes `on.Throttle(1500 * time.Microsecond)`
- **THEN** generation fails, saying a duration is a whole number of milliseconds

### Requirement: Handler option combinations
The generator SHALL refuse `on.Passive` with `on.Prevent`, `on.Debounce` with
`on.Throttle`, `on.Outside` with `on.Prevent`, `on.Stop`, `on.Self` or
`on.Capture`, `on.Self` and `on.Outside` inside `on.Window` or
`on.Document`, `on.Keys` on an event other than `keydown`, `keyup` and
`keypress`, each with a message that says why. With `on.Capture` or
`on.Outside` the wrappers SHALL accept element events that do not bubble,
which reach the window and the document in the capture phase.

#### Scenario: Outside on the window
- **WHEN** a template writes `{ on.Window(on.Click(func() { ... }, on.Outside))... }`
- **THEN** generation fails, saying a window handler has no element to be outside of

#### Scenario: Passive and prevent
- **WHEN** a template writes `on.Wheel(func() { ... }, on.Passive, on.Prevent)`
- **THEN** generation fails, saying a passive listener cannot prevent the default action

#### Scenario: Focus of descendants on the document
- **WHEN** a template writes `{ on.Document(on.Focus(func() { ... }, on.Capture))... }`
- **THEN** generation succeeds; without `on.Capture` it fails, naming `on.Window`

#### Scenario: Keys on a click
- **WHEN** a template writes `on.Click(func() { ... }, on.Keys("enter"))`
- **THEN** generation fails, saying keys filter keyboard events

### Requirement: Binding options
`Bind` SHALL take the options `Lazy` and `Debounce(d)` of type `BindOption`
of package `rx`, at most one of them. On a `<select>` the generator SHALL
refuse them. `ref.BindRef` SHALL take the same options and fail the render
for an invalid duration or two options.

#### Scenario: Debounced search field
- **WHEN** a template writes `<input type="search" { Bind(q, Debounce(300*time.Millisecond))... }/>`
- **THEN** generation succeeds and the marker reads `[SIGNAL] debounce:300`

#### Scenario: Options on a select
- **WHEN** a template writes `<select { Bind(size, Lazy)... }>`
- **THEN** generation fails, saying a select writes its signal on each choice
