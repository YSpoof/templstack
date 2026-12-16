## MODIFIED Requirements

### Requirement: Block comments
The server SHALL write a block as `<!--ts% TOKEN REF PAYLOAD-->`, templ's
markup of the block, and `<!--/ts% TOKEN-->`, or `<!--/ts% TOKEN STATES-->`
with `STATES` the JSON array of the identities of the `State` calls the body
made, and each list of rows rendered alone between `<!--ts%r TOKEN -->` and
`<!--/ts%r TOKEN-->`. Test helpers that strip the framework's markup SHALL
strip them.

#### Scenario: Stripped render
- **WHEN** a page with a block is rendered, and its framework markup is stripped
- **THEN** the result equals the render of the same page with the block opted out

#### Scenario: A list of rows
- **WHEN** a block writes `<ul>` with `for _, w := range list.Get() { <li data-templstack-key={ w.ID }>...</li> }`
- **THEN** the rows stand between one `<!--ts%r TOKEN -->` and one `<!--/ts%r TOKEN-->` inside the `<ul>`, with nothing per row

### Requirement: Disposal of a body
A render again SHALL stop every effect, listener and trigger of the markup it
replaces before it binds the new markup, and the `ui.After` timers of its
effects and of the triggers `visible`, `size` and `interval`. A row rendered
alone that is unchanged or moved SHALL keep them. A handler's run and its
`ui.After` timers SHALL belong to the page, as in a shard.

#### Scenario: Timer of a panel that closes
- **WHEN** a handler in a panel starts a `ui.After` timer and the panel closes before it fires
- **THEN** the timer's function runs, and its write to a signal declared outside the panel shows

#### Scenario: Effect's timer of a panel that closes
- **WHEN** an `Effect` function in a panel starts a `ui.After` timer and the panel closes before it fires
- **THEN** the timer's function does not run

#### Scenario: Trigger of an unchanged row
- **WHEN** a row with `on.Visible` is in view and another row of its list changes
- **THEN** the row's trigger does not run again

## ADDED Requirements

### Requirement: Rows rendered again alone
A `for` of a block's own body, not inside another `for`, whose row is one
element with no space between rows, SHALL render its rows again alone: only
rows whose markup or captured values changed, and new rows, SHALL be parsed,
morphed and bound; a removed row's bindings SHALL stop; an unchanged or moved
row SHALL keep its element and bindings. Anything else SHALL render the block
whole.

#### Scenario: One row changes
- **WHEN** one row of 1000 changes its text
- **THEN** only that row is parsed and bound again, and the others keep their elements and bindings

#### Scenario: A captured value that is not shown
- **WHEN** a row's handler captures a field that changes but is not shown
- **THEN** the row is bound again, and its handler acts on the new value

#### Scenario: Equal data in a new slice
- **WHEN** the list is set to a new slice with equal rows
- **THEN** no row is parsed or bound again

#### Scenario: Repeated keys
- **WHEN** two rows of a list have the same key
- **THEN** the block renders whole, as before
