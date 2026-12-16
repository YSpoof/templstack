## MODIFIED Requirements

### Requirement: Handler options
A handler function of package `on` SHALL take options after its function:
`on.Prevent`, `on.Stop`, `on.Once`, `on.Self`, `on.Capture`, `on.Passive`,
`on.Outside`, `on.NotEditable`, `on.Debounce(d)`, `on.Throttle(d)` and
`on.Keys(keys...)`, of type `on.Option`, each written in the call with
constant arguments; anything else SHALL be an error at generation. A
handler without options SHALL generate the same code as before.

#### Scenario: Shortcut
- **WHEN** a template writes `<input { on.KeyDown(func() { save.Call(text.Get()) }, on.Keys("ctrl", "s"), on.Prevent)... }/>`
- **THEN** generation succeeds and the marker's event field is `keydown/prevent,keys:ctrl+s`

#### Scenario: Option held in a variable
- **WHEN** a template writes `{{ o := on.Prevent }}` and `{ on.Click(func() { ... }, o)... }`
- **THEN** generation fails at `o`, saying an option is written in the handler's call as a constant option of package `on`

#### Scenario: Duration that is not a constant
- **WHEN** a template writes `on.Debounce(wait)` with `wait` a variable
- **THEN** generation fails, saying the duration has to be a constant

#### Scenario: Window shortcut that leaves typing alone
- **WHEN** a template writes `{ on.Window(on.KeyDown(func() { ... }, on.Keys("space"), on.Prevent, on.NotEditable))... }`
- **THEN** generation succeeds and the marker's event field is `keydown/prevent,keys:space,notEditable`
