## ADDED Requirements

### Requirement: State rendered by a component of another package
A component form SHALL record that it renders a component it is given (a
component-typed parameter, a struct of components, children), and a block that
calls such a form of another package SHALL name its scopes as a block that
holds state does, so that the state of a component value given to it keeps its
signal when a sibling statement leaves the render. The form's fingerprint SHALL
include that fact. Rows without a key SHALL keep the state they are given by
their index, and a row that declares state without a key SHALL still stop.

#### Scenario: Two siblings give a component to another package's component
- **WHEN** two sibling `if`s each render `@kit.Frame(Counter())`, directly, through a wrapper of the same package, or as a struct of components, and the first leaves the render
- **THEN** the second's state keeps its value (`browser` `blockRender.frames.test.mjs`; `internal/coherence/blocks` steps SiblingFrames, SiblingWrapped, SiblingParts)

#### Scenario: Rows without a key
- **WHEN** an unkeyed loop's row renders children or a component value that holds state, and when a row declares state without a key
- **THEN** the state follows the row's index, and the declaring row stops (`internal/templgen` `TestRowStateByIndex`)
