## MODIFIED Requirements

### Requirement: State in children and component values
Children that a component places twice SHALL keep a state each, the caller's
state going to the scope each placement opens, and component values a block
holds (`v := counter(1)`, a value given to another component) SHALL keep their
own state: a value that leaves the render SHALL NOT give its signal to the value
beside it.

A `State` or a `Ref` in a component passed as a value (`@ui.NotFound(counter(x))`;
a local, a parameter or a struct's field given to `ui.NotFound`; a component
that only hands its value on; a component of another package that does) SHALL
have a slot of its own for each written call that renders it: two branches SHALL
NOT share it, and a call that leaves the render SHALL NOT hand its state to the
next. In a loop it SHALL follow the row's key where the row's element carries one
that the generator can express: the element the row starts with, or the one the
component starts with that the row calls, or gives to `ui.NotFound` in the call
itself, whatever that call takes, a struct that holds a component or a function
included. Otherwise it SHALL follow the row's index, without a warning. Outside
a shard, because of such a `State` the generator SHALL NOT stop a block, warn, or
drop a page's view that it built without it; inside a shard it SHALL refuse the
block (`reactive-structure`, "Rows and state in a body"). A `State` it sees
directly SHALL stop a shard's block and an unkeyed row as before. A shard's block
is one of the shard's template or of a helper of it, as that requirement says: a
block of any other component the shard calls is not checked, is built without a
warning, and its state can show another value after an answer. The first render
in the browser SHALL adopt the server's values in call order.

#### Scenario: Children placed twice
- **WHEN** a component places its children in `<header>` and in `<footer>`, the children declare a `State`, and the first placement closes
- **THEN** the footer's children keep their own state (`browser` `blockRender.siblings.test.mjs`: `children a component places twice keep a state each when the first placement closes`)

#### Scenario: Component values beside each other
- **WHEN** a block holds `counter(1)` as a value and gives `counter(3)` to another component, and one value leaves
- **THEN** the other keeps its state (`a component value keeps its state when a value beside it leaves`; `internal/coherence/blocks` `TestSiblingSteps`)

#### Scenario: A component value in two branches
- **WHEN** both branches of an `if` give `ui.NotFound` a component with a `State`, as a call or as a local, or a component that renders the parameter or the struct's field it is given
- **THEN** each branch has a slot of its own (`internal/templgen` `TestStateSlotsAsBeforeEffects`: `value in two branches`, `local with an Effect`, `parameter`, `field`)

#### Scenario: A call that leaves before another
- **WHEN** two calls give `ui.NotFound` the same component with a `State`, and the first, behind a condition, leaves the render
- **THEN** the second keeps its slot and does not take the first's (`TestHiddenStateSlots`: `a first call gone`)

#### Scenario: Held in a body or handed on
- **WHEN** two branches render a component that makes the value in its own body, called or given to `ui.NotFound`, or one that only hands the value on to another component
- **THEN** each branch has a slot of its own (`TestHiddenStateSlots`: `held in the body of a call`, `held in the body of a value`, `handed on`)

#### Scenario: A keyed row behind a component value
- **WHEN** the first row of a loop leaves, the key being on the element the row's component starts with, the row giving it to `ui.NotFound` in the call itself or calling it, or on the row's own element around the call
- **THEN** each remaining row keeps the slot of its key, and the loop builds without a warning (`TestHiddenStateSlots`: `a keyed first row gone`, `a first row gone, keyed by its call`; `TestStateSlotsAsBeforeEffects`: `value in a loop`, `value with an Effect in keyed rows`)

#### Scenario: A row without a key that can be used
- **WHEN** the first row leaves a loop whose rows have no key, start with an element without one before the call, or have a key the generator cannot express
- **THEN** the slots follow the rows' index and the block builds without a warning (`TestHiddenStateSlots`: `an unkeyed first row gone`, `a first row gone, keyed by its call`, `a key that cannot be expressed`)

#### Scenario: A key of a call that takes a component or a function
- **WHEN** a loop's row is `@ui.NotFound(rowOf(x, slot{Body: plain(n)}))`, or gives `ui.NotFound` a call that takes a function, and the first row leaves
- **THEN** each slot is named by its row's key, and the row that stays keeps its own (`TestHiddenStateSlots`: `a row given a component in a struct`, `a row given a function`)

#### Scenario: A key held in a local
- **WHEN** a row is `{{ k := x }} @ui.NotFound(row(k))` and the first row leaves
- **THEN** each slot is named by its row's key (`TestHiddenStateSlots`: `a row keyed by a local`)

#### Scenario: A value held in a local
- **WHEN** a row is `{{ v := row(x) }} @ui.NotFound(v)` and the first row leaves
- **THEN** the slots follow the rows' index, the local no longer showing the call's key (`TestHiddenStateSlots`: `a row that is a local`)

#### Scenario: Keyed rows in rows without a key
- **WHEN** a loop without a key holds a loop whose rows give `ui.NotFound` a keyed component with a `State`, and an inner row leaves
- **THEN** each slot is named by the outer row's index and the inner row's key (`TestHiddenStateSlots`: `keyed rows in unkeyed rows`)

#### Scenario: Two branches in the browser
- **WHEN** a block whose two branches give `ui.NotFound` a component with a `State` is bound as the browser binds it, a value is typed, the branch changes, a value is typed and the branch changes back
- **THEN** the first render adopts the identities the server wrote, each render equals the server's for the step's values, and no `State` shows the other branch's signal (`internal/coherence/blocks` `TestSiblingSteps`: `HiddenBranches`)

#### Scenario: Keyed rows in the browser
- **WHEN** a block whose rows give `ui.NotFound` a keyed component with a `State` is bound as the browser binds it, a row's state is set, the first row leaves, returns, and the rows are reordered
- **THEN** the first render adopts the identities the server wrote, each render equals the server's for the step's values, and each row's state follows its key (`TestSiblingSteps`: `HiddenRows`)

#### Scenario: A hidden State stops nothing
- **WHEN** a row without a key gives `ui.NotFound` a component with a `State`, and a page's view renders a component that makes such a value
- **THEN** the blocks are built without a warning, and the page keeps its view, which names no scope (`internal/templgen` `TestHiddenStateStopsNothing`: `a row`, `a page`)

#### Scenario: A hidden State in a shard
- **WHEN** a shard's block calls a component that makes a value with a `State`
- **THEN** the block stops with `calls wrap, whose body declares state inside a shard` (`TestHiddenStateStopsNothing`: `a shard`)

#### Scenario: A State seen directly still stops
- **WHEN** a shard's block calls a component with a `State`, or a row without a key calls one beside the component value
- **THEN** the block stops with `declares state inside a shard`, or with `declares state in a row whose element has no data-templstack-key or id` (`TestHiddenStateStopsNothing`: `a State seen in a shard`, `a State seen beside it a row`)
