# block-state-scopes Specification

## Purpose

TBD - created by archiving change block-state-scopes. Update Purpose after archive.

## Requirements

### Requirement: Every scope of a block has its own name
The emitter SHALL name each branch of an `if` (`i1b0`), each case of a `switch`
(`s2b1`), each loop (`l3`) and each call site of a component, of children or of
a component value (`c5`) with an ordinal no other scope of its function has,
and a row inside a loop with `r` and its key. A function that places children
or renders component values, whose state is declared by the caller or by the
value's template, SHALL name its branches, loops and call sites as one that
declares state itself does. The browser SHALL keep a `State` signal by the path
of these names, so a `State` never takes the signal of a sibling that left the
render, and a sibling that returns starts from its initial value.

#### Scenario: Two ifs
- **WHEN** the first of two sibling `if`s, each declaring a `State`, closes and opens again
- **THEN** the second `if`'s state is its own throughout, and the first starts again from its initial value (`browser` `blockRender.siblings.test.mjs`: `the state of the second if is not the first if's when the first closes`)

#### Scenario: Two lists
- **WHEN** an item with editing state moves from the todo list to the done list, rows of the same key
- **THEN** the done row shows its own state, not the todo row's (`a row of the second list does not take the state of the first list's row of the same key`)

#### Scenario: Two calls of one component
- **WHEN** a block calls `@toggle(a.Get(), 10)` and a second `@toggle`, and the branch of the first closes after its state was set
- **THEN** the second shows its own state (`the state of the second call of a component is not the first call's when its branch closes`)

#### Scenario: A switch beside an if
- **WHEN** an `if` beside a `switch` closes after its state was set
- **THEN** the case's state is its own (`the state of a switch's case is not the state of an if beside it when the if closes`)

#### Scenario: Reordered rows
- **WHEN** the rows `a` and `b` are reordered after row `a`'s state was set
- **THEN** each row keeps its own state by its key (`a row's state follows its key when the rows are reordered`)

#### Scenario: Equal to the server's after each step
- **WHEN** a block with stateful siblings (ifs, lists with the same keys, calls of one component, rows reordered, keys that hold the path's separators) is bound as the browser binds it and rendered again after each step's actions
- **THEN** each render's markup equals the server's for the step's values, a step that keeps the siblings keeps every signal, and no `State` shows a sibling's signal (`internal/coherence/blocks` `TestSiblingSteps`)

#### Scenario: A page's block
- **WHEN** the block of a page with stateful siblings is bound by adopting the region identities its end comment lists and rendered again after each step
- **THEN** each render equals the block of the page the server answers for the step's values, and no `State` shows a sibling's signal (`internal/coherence/pages` `TestPageSiblingSteps`)

### Requirement: State in children and component values
Children that a component places twice SHALL keep a state each, the caller's
state going to the scope each placement opens, and component values a block
holds (`v := counter(1)`, a value given to another component) SHALL keep their
own state: a value that leaves the render SHALL NOT give its signal to the value
beside it.

#### Scenario: Children placed twice
- **WHEN** a component places its children in `<header>` and in `<footer>`, the children declare a `State`, and the first placement closes
- **THEN** the footer's children keep their own state (`browser` `blockRender.siblings.test.mjs`: `children a component places twice keep a state each when the first placement closes`)

#### Scenario: Component values beside each other
- **WHEN** a block holds `counter(1)` as a value and gives `counter(3)` to another component, and one value leaves
- **THEN** the other keeps its state (`a component value keeps its state when a value beside it leaves`; `internal/coherence/blocks` `TestSiblingSteps`)

### Requirement: A row's key never joins two scope names
The path of a signal's slot SHALL be written so that no key and no ordinal makes
one path out of two: a row whose key holds the separator of the path's
earlier form (U+0000), a quote, a comma, a bracket, `#` or an ordinal-like text
SHALL share no state with another row or branch.

#### Scenario: A key with the separator
- **WHEN** row `a` has a branch `b0` that holds a `State`, and another row has the key `a\u0000b0` and holds a `State`
- **THEN** the two signals differ, and the next render finds each again under its own path (`browser` `blockRender.slots.test.mjs`: `a key that holds the path's separator does not share another row's state`)

#### Scenario: A key that looks like an ordinal
- **WHEN** row `a` holds states numbered `0` and `1` and the row `a#1` holds one
- **THEN** it is no other slot (`a key that looks like an ordinal is no other slot`)

#### Scenario: Keys that look like other names of a path
- **WHEN** the rows `a\u0000i0b0`, `a","i0b0`, `a]#0`, `ri0b0`, `bl0` and `\u0000` are rendered beside row `a`'s branch `i0b0`
- **THEN** none takes the state of row `a`'s branch (`blockRender.siblings.test.mjs`: `a row key holding the path's separator does not take another row's state`)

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
