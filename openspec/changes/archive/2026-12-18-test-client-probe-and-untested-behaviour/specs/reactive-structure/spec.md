## MODIFIED Requirements

### Requirement: A switch follows its tag and its cases
A `switch` SHALL be a block whenever its tag OR ANY of its `case` expressions
reads state: a `State`, a derived value, or a resource read the browser
follows. A tagless `switch`, a `switch` on a tag that reads no state with a
`case` that does, and a `switch` in the row of a list SHALL each be a block.
A tag the translator cannot compare as Go does, a state itself or a slice against `nil`,
SHALL stop the block with the translator's message, and an initializer, with
the tag it declares or the explicit tag `true`, SHALL open a block of its own
around the switch. The browser SHALL pick the first `case` that matches, in Go's order, and each
case SHALL keep the state it declares, which starts again when the case
returns.

#### Scenario: A tagless switch over state
- **WHEN** a template writes `switch { case v.Get().Phase == "listening": ... case v.Get().Phase == "matched": ... default: ... }` with `v` a derived value, or `switch { case Count.Get(ctx) > 0 && phase.Get() == "listening": ... }` over a followed read
- **THEN** the switch is a block that follows the state and the read (`internal/templgen` `TestGolden`, `testdata/golden/switchblocks`: `Tagless`, `Followed`; `internal/coherence/blocks` `TestSiblingSteps`, case `SwitchDerived`; `internal/coherence/pages` `TestPageSiblingSteps`, page `/switches`)

#### Scenario: A state in a later case only
- **WHEN** a tagless `switch` reads no state in its first `case limit < 0` and reads a state in its second, `case n.Get() > limit`
- **THEN** the switch is a block (`internal/templgen` `TestGolden`, `switchblocks`: `Some`)

#### Scenario: A plain tag with a state case
- **WHEN** a template writes `switch kind { case cur.Get(): ... case "b": ... }` with `kind` a parameter and `cur` a state
- **THEN** the switch is a block, and the browser shows the case of the new state after each change (`internal/templgen` `TestGolden`, `switchblocks`: `Kind`; `internal/coherence/blocks` `TestSiblingSteps`, case `SwitchKind`)

#### Scenario: A tag that reads state
- **WHEN** a template writes `switch v.Get().Phase { case "listening": ... case "matched", "done": ... default: ... }`
- **THEN** the switch is a block (`internal/templgen` `TestGolden`, `switchblocks`: `Tagged`)

#### Scenario: A switch in a row
- **WHEN** each row of a list that reads no state holds `switch { case picked.Get() == id: ... default: ... }`
- **THEN** the switch is a block of the row (`internal/templgen` `TestGolden`, `switchblocks`: `Rows`)

#### Scenario: The state of a case
- **WHEN** the first two cases of a tagless switch over `phase` each bind a state to an input, and `phase` moves from `listening` to `matched`, then to `done`, `idle` and back to `listening`
- **THEN** the markup the browser renders equals the server's after each step, the state of `matched` stays for `done` (one case list), and the state of a case that left starts again when it returns (`internal/coherence/blocks` `TestSiblingSteps`, case `SwitchState`; `internal/coherence/pages` `TestPageSiblingSteps`, page `/switches`)

#### Scenario: A struct tag
- **WHEN** a template writes `switch v.Get() { case first: ... }` with `v` a state that holds a struct and `first` a struct of the same type
- **THEN** the cases compare field by field, as Go's `==` does (`transpile.Equal`), and a state with equal fields in another struct selects the case (`internal/templgen` `TestGolden`, `switchblocks`: `Whole`; `internal/coherence/blocks` `TestSiblingSteps`, case `SwitchWhole`)

#### Scenario: A fallthrough
- **WHEN** a case of a `switch` that reads state ends with `fallthrough`
- **THEN** generation warns `reads state but is rendered once on the server` with the stop `has a fallthrough: list the values in one case, or repeat the markup`, and the switch renders once (`internal/templgen` `TestWarnings`, `switchblocks`)

#### Scenario: A tag of type any
- **WHEN** a template writes `switch x { case v.Get().Count: ... }` with `x` a parameter of type `any`
- **THEN** generation warns `reads state but is rendered once on the server` with the stop `has an expression the browser cannot run: capturing x of type any is not supported in a reactive expression`, and the switch renders once (`internal/templgen` `TestWarnings`, `switchblocks`)

#### Scenario: A tag that is a state, or a slice against nil
- **WHEN** a block's `switch` has a state itself as its tag (`switch a { case b: }`), a state declared in a block as its tag, or a slice read from state as its tag with `case nil`
- **THEN** generation warns `reads state but is rendered once on the server` with the stop `operator == on rx.Signal[int] is not supported in a reactive expression` for the first two and `nil is not supported in a reactive expression` for the third, each with the place of the tag, and the switch renders once (`internal/templgen` `TestSwitchForms`, pages `Nil`, `Signals`, `Local`)

#### Scenario: An initializer
- **WHEN** a `switch h := half(n.Get()); h` has cases `0` and `1, 2`, and a `switch h := half(n.Get()); true` has the cases `h < 0, h > 10`
- **THEN** both are blocks: the initializer opens a block of its own around the switch, in which the variable is declared before the tag is read (`internal/templgen` `TestSwitchForms`, pages `Tagged`, `Explicit`)
