## MODIFIED Requirements

### Requirement: Structure that reads state renders again in the browser
An `if`, `for` or `switch` of a template whose header reads state SHALL be
rendered again in the browser whenever that state changes, unless the line
before it is `//templstack:static`. The header of a `switch` is its tag and
each of its `case` expressions. Its header and body SHALL translate. The
server SHALL render it as templ does, and the browser SHALL render it again
with no request.

#### Scenario: A filtered list
- **WHEN** a page writes `for _, w := range filter(words, query.Get()) { <li>{ w }</li> }` and the visitor types into a field bound to `query`
- **THEN** the list shows the words that match, and no request is sent

#### Scenario: A panel
- **WHEN** a page writes `if open.Get() { <section>...</section> }` and a click sets `open`
- **THEN** the section appears, with markup the server never wrote, and goes when `open` is false again

## ADDED Requirements

### Requirement: A switch follows its tag and its cases
A `switch` SHALL be a block whenever its tag OR ANY of its `case` expressions
reads state: a `State`, a derived value, or a resource read the browser
follows. A tagless `switch`, a `switch` on a tag that reads no state with a
`case` that does, and a `switch` in the row of a list SHALL each be a block.
The browser SHALL pick the first `case` that matches, in Go's order, and each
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
