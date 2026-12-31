# Spec Delta

## MODIFIED Requirements

### Requirement: A marker's arguments are written in its call
A marker of package `rx` or `on` (also inside `on.Window`) and a declaration
with `Query`, `QueryFlag`, `Snapshot`, `LocalStorage`, `SessionStorage`,
`Memory`, `Broadcast` or `Leader`, anywhere in a `.templ` file, its Go functions included, and a
`State` or `LiveState` in a template's body, at any depth, SHALL have its
arguments written in the call: the generator reads them by their place. One
fed there by the results of one call, as `Derived(pair(ctx))` or
`State(pair(ctx))`, SHALL be an error of generation at its place: `NAME takes
its arguments written in the call, where templstack generate reads them: not
from one call that returns them all, as EXPR`. The generator SHALL NOT fail on
it. The calls of a `.go` file, a `State` or `LiveState` in a Go function of a
`.templ` file, and `If` SHALL be no error.

#### Scenario: A marker fed by one call
- **WHEN** a template, a page or not, writes `Derived`, `Attr`, `Attrs`, `Effect`, `Class`, `Style`, `ConfirmLeave`, `Keep`, `Bind`, `BindGroup`, `BindAt`, `BindField`, `on.Click`, `on.Interval`, `on.Visible`, `on.Window(on.KeyDown(...))`, `Query`, `QueryFlag`, `Snapshot`, `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast` or `Leader` with the results of one call, also inside a block
- **THEN** generation fails with `NAME takes its arguments written in the call` (`internal/templgen` `TestArgumentsFromOneCall`)

#### Scenario: State fed by one call
- **WHEN** a template writes `State(pair(ctx))` or `LiveState(pair(ctx))`, in its body or inside a block
- **THEN** generation fails at the call (`internal/templgen` `TestArgumentsFromOneCall`, `TestBlockResultsAsArguments`, `TestSeedOfQueryFromOneCall`)

#### Scenario: If fed by one call
- **WHEN** a block writes `If(chosen())`
- **THEN** generation succeeds (`TestArgumentsFromOneCall`: `If`)

#### Scenario: Outside a template's body
- **WHEN** a Go function of a `.templ` file, or of a `.go` file, holds `State`, `LiveState` or a marker or declaration fed by one call
- **THEN** generation fails only for a marker or a declaration of URL state, a snapshot or a storage signal in the `.templ` file (`internal/templgen` `TestArgumentsFromOneCall`)
