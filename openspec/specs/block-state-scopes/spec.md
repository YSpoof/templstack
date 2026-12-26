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
declares state itself does. A block's function, and a function of a component
for a block, SHALL also name them where an `Effect` may run: one written in it,
in a component it calls or in one that a call of a component written in an `@`
element or a `{{ }}` makes, also one of another package, or one that children
or a component value may bring. So SHALL a component with a parameter that is a
component value or a struct holding one, for a block: each value it renders,
also through `ui.NotFound`, is then in a scope of its own. Only a call whose
type is a component SHALL be followed, so a plain function is never read for an
`Effect`, and stale generated files of its package do not fail the generation.

A scope named only because an `Effect` may run extends the call path of effects
alone and SHALL NOT change the name of any `State`'s slot: a `State` gets the
slots it had before the `Effect` was written, also where both stand together
behind a component value. `State` does not follow such a value: two branches
that give a component with `State` to `ui.NotFound` share one slot, and a loop
whose rows do so takes their slots in the order of its calls and does not stop
(known limit).

A page's view and its components name no scope for an `Effect`. A function in
which neither state nor an `Effect` may run, with no such parameter, SHALL name
none. A loop that is not a list of rows and is scoped only for an `Effect`
SHALL name a row by its key only where the key is on the element the row starts
with, and else by its index, so that a template that generated as a block
before still does. The browser SHALL keep a `State` signal by the path of the
names given for state, so a `State` never takes the signal of a sibling that
left the render, and a sibling that returns starts from its initial value.

The names around a call of `Effect` are its call path, which its render in the
browser SHALL record with it, also in a row rendered flat, and which the
marker's text does not tell. In it a row named by its index reads `"#0"`,
never a name a key gives; the name `State` uses for that row is unchanged. Two
call sites of one component have equal references and different paths; one call
site has the same path in every render, whatever stands before it. Outside any
scope the path is empty. It is unknown in a page's view and in code generated
before the generator said that it names the scopes.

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

#### Scenario: Call sites of a component with an Effect
- **WHEN** a block that declares no state calls a component in both branches of an `if`, in a loop's row and in a `switch`'s case, and an `if` of the component holds an `Effect`
- **THEN** the block and the component's function open and close a scope at each of them and the `Effect`'s call says so; with the `Effect` taken out neither names any, and the functions are otherwise the same (`internal/templgen` `TestEffectScopes`)

#### Scenario: One component in two branches
- **WHEN** a block renders a component with an `Effect` in one branch and, in the next render, in the other
- **THEN** both renders write the same marker and record different paths (`browser` `runtime.effectPath.test.mjs`: `the same component in two branches: two paths`, `the marker's text does not tell the path`)

#### Scenario: A conditional call before another leaves
- **WHEN** a block calls a component with an `Effect` behind a condition and again after it, and the condition turns false
- **THEN** the second call's `Effect` keeps its path (`one call site: the same path in every render, whatever stands before it`)

#### Scenario: Two calls in a row
- **WHEN** each row of a list calls the component twice, also in rows rendered flat
- **THEN** each path names the row's key, and the two calls of a row differ (`in a row: the row's scope and, of two call sites, two paths`, `rows rendered flat hold their paths too`)

#### Scenario: An Effect in a page's view
- **WHEN** a page with a view writes an `Effect`
- **THEN** the view's call of it does not say that scopes are named (`internal/templgen` `TestPageViewSources`, `testdata/pageviews/views.js.golden`)

#### Scenario: Two calls through ui.NotFound
- **WHEN** both branches of an `if` give `ui.NotFound` a component with an `Effect`, as a call, as a local that holds one, or through a component that passes its parameter on
- **THEN** each branch and each call has a scope of its own, and a component without an `Effect`, or `nil`, names none (`internal/templgen` `TestNotFoundEffectScopes`)

#### Scenario: A State beside an Effect keeps its slots
- **WHEN** components with a `State`, an `Effect` or both stand in two branches or in loops, called, given to `ui.NotFound` as a call or a local, or passed as a parameter, a type parameter or a struct's field
- **THEN** each `State` slot is named as before effects named scopes, one name in both branches for `@ui.NotFound(both(n))`, while its effects have two paths (`internal/templgen` `TestStateSlotsAsBeforeEffects`; `browser` `runtime.effectPath.test.mjs`: `a scope for an Effect alone is in its path, and names no slot of a State`)

#### Scenario: Two component values in one component
- **WHEN** a component renders two of its parameters through `ui.NotFound`, or one of two in the branches of an `if`
- **THEN** the effects of the two have different paths (`TestStateSlotsAsBeforeEffects`: `parameters side by side`, `parameter with an Effect`)

#### Scenario: Known limit: State behind a component given to ui.NotFound
- **WHEN** both branches of an `if` give `ui.NotFound` a component that declares a `State`, or each row of a loop does
- **THEN** the two branches share one slot, and the loop builds without a warning, its rows' slots in call order (`TestStateSlotsAsBeforeEffects`: `value in two branches`, `value in a loop`)

#### Scenario: A helper of a stale package
- **WHEN** a block calls a plain function, in a `{{ }}`, of a package whose generated files are stale, and renders none of its components
- **THEN** the block builds without a warning (`internal/templgen` `TestForeignStaleHelper`)

#### Scenario: A shard's block
- **WHEN** a shard's block renders a component with a `State` and an `Effect`, through `ui.NotFound` in one branch and called in the other, or one with an `Effect` alone
- **THEN** the first stays on the server, refused as a `State` in a shard is, and the second is built with scopes for the `Effect` alone (`internal/templgen` `TestShardEffectScopes`)

#### Scenario: A row named by its index
- **WHEN** an `Effect` stands in a row of a list, or of another loop, that is named by its index, and other rows have keys such as `0`, `#0` or `["#0`
- **THEN** the path marks the index, no key's path looks so, and a `State` there takes the same slot as without the mark (`a row named by its index is marked in the path, in a list and in another loop; a key never looks so`, `a State's slot is the same whether its row is marked or not`)

#### Scenario: Rows that say they are named by index
- **WHEN** a list's rows have no key, with an `Effect` in them, in children a caller gives, or with none
- **THEN** the rows say so only where an `Effect` may run in them (`internal/templgen` `TestIndexRowsMarked`)

#### Scenario: A loop scoped for an Effect alone
- **WHEN** a block declaring no state inside it calls, in loops that are not lists of rows, a component with an `Effect`: under an element with an `id` that starts the row, under one inside an `if`, and as the row itself, keyed inside the component
- **THEN** only the first loop's rows are named by their key, the others by their index, and the block builds (`internal/templgen` `TestForeignEffectScopes`)

#### Scenario: Outside any scope
- **WHEN** an `Effect` is rendered outside any scope, by a page's view, or by code of an older generator
- **THEN** its path is empty outside any scope and unknown in the other two (`outside any scope the path is empty`, `in a page's view, which keeps no scopes, the path is unknown`, `in code of an older generator, which does not say that it names the scopes, the path is unknown`)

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
include that fact. A form SHALL also record that it, or a component it calls,
holds an `Effect`, and a block that calls such a form of another package SHALL
name its scopes, so that the `Effect` has its call path. Rows without a key
SHALL keep the state they are given by their index, and a row that declares
state without a key SHALL still stop.

#### Scenario: Two siblings give a component to another package's component
- **WHEN** two sibling `if`s each render `@kit.Frame(Counter())`, directly, through a wrapper of the same package, or as a struct of components, and the first leaves the render
- **THEN** the second's state keeps its value (`browser` `blockRender.frames.test.mjs`; `internal/coherence/blocks` steps SiblingFrames, SiblingWrapped, SiblingParts)

#### Scenario: Rows without a key
- **WHEN** an unkeyed loop's row renders children or a component value that holds state, and when a row declares state without a key
- **THEN** the state follows the row's index, and the declaring row stops (`internal/templgen` `TestRowStateByIndex`)

#### Scenario: An Effect of another package's component
- **WHEN** a block calls a component of another package that holds an `Effect`, and another block one that holds none, neither block declaring state
- **THEN** only the first block names its scopes (`internal/templgen` `TestForeignEffectScopes`)
