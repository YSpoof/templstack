# Spec Delta

## ADDED Requirements

### Requirement: Field bindings, the leave guard and the leave triggers in a block
A block SHALL build with `BindField(s, field, options...)` and `BindAt(s, key, field, options...)` spread on a control, in the forms the generator's rewrite chose (the field form, the content form of an element's own value, checked state, textarea or select, and `details`), with `Lazy` or `Debounce`, in keyed rows too, and with a field named by a local. It SHALL build with `ConfirmLeave(condition, message)` whose message the translator translates from constants, parameters and locals, and with `on.Leave` (with or without `on.BeforeFetch`), `on.Flash` and `on.Failure`. The browser SHALL render each as the server does: the same markup, payloads aside, and the same signal identities. A block with a `ConfirmLeave` whose message the translator cannot translate SHALL stop with `uses ConfirmLeave with a message the browser cannot compute (REASON): write the message from constants and parameters, or compute it in the resource`.

#### Scenario: Field bindings
- **WHEN** a block binds the controls of a struct state (text, number with `Debounce`, checkbox, `Lazy`, own value, textarea, select, content-editable, `details`, a field named by a local)
- **THEN** the browser's render of the block equals the server's markup, payloads aside, with the same identities (case `FieldBinds`)

#### Scenario: Fields of keyed rows
- **WHEN** a block binds the fields of rows keyed by an `int` and by a `string`, and a key no row has
- **THEN** the browser's render equals the server's (case `FieldBindRows`)

#### Scenario: The leave guard
- **WHEN** a block spreads `ConfirmLeave` with a condition over state, constant and computed messages, in keyed rows
- **THEN** the browser's render equals the server's (case `Guards`)

#### Scenario: The leave, flash and failure triggers
- **WHEN** a block spreads `on.Leave`, `on.Leave(..., on.BeforeFetch)`, `on.Flash` and `on.Failure`
- **THEN** the browser's render equals the server's (case `Triggers`)

#### Scenario: A message the browser cannot compute
- **WHEN** a block writes `ConfirmLeave(n.Get() > 30, fmt.Sprint("x"))`
- **THEN** generation warns that the structure is rendered once, with the stop `uses ConfirmLeave with a message the browser cannot compute (calling fmt.Sprint is not supported in a reactive expression): write the message from constants and parameters, or compute it in the resource`
