## MODIFIED Requirements

### Requirement: Event handler
An event SHALL be bound in exactly one way, a direct spread on the element
of a function of package `github.com/yspoof/templstack/on`, imported by name:
`{ on.Click(fn)... }`. `fn` SHALL be a function literal or shared function
of type `func()` or `func(Event)`, run in the browser each time the event
fires on the element.
It SHALL never run on the server and SHALL still be type-checked when the
application is built. It MAY call a procedure, also one declared in another
package.

#### Scenario: Click handler
- **WHEN** `<button { on.Click(func() { count.Set(count.Get() + 1) })... }>` is clicked twice with `count` holding `0`
- **THEN** `count` holds `2` and the handler never ran during the server render

#### Scenario: Handler taking the event
- **WHEN** `<input { on.KeyDown(func(e Event) { last.Set(e.Key()) })... }/>` receives the key `Enter`
- **THEN** `last` holds `Enter`

#### Scenario: Procedure of another package
- **WHEN** a handler calls `store.Save.Call(name.Get())` where `Save` is a procedure declared in package `store`
- **THEN** the handler calls that procedure in the browser

#### Scenario: Shared function as the handler
- **WHEN** a template declares `{{ reset := func() { count.Set(0) } }}` and writes `<button { on.Click(reset)... }>`
- **THEN** the handler's generated entry equals the entry of `on.Click(func() { count.Set(0) })`

## ADDED Requirements

### Requirement: Shared handler functions
A template component SHALL accept a shared function: a local variable set
to a function literal, as `{{ f := func() { ... } }}` or
`{{ var f = func() { ... } }}`, one name and one literal. Each handler of the
same component, also in a children block, MAY give it as its function or
call it in its body. The function SHALL run in the browser with the effects
its body has in Go, at each use.

#### Scenario: A button and Enter in a field
- **WHEN** a template declares `{{ choose := func() { chosen.Set(typed.Get()); typed.Set("") } }}`, writes `<input { Bind(typed)... } { on.KeyDown(choose, on.Keys("enter"), on.Prevent)... }/>` and `<button { on.Click(choose)... }>`, and the visitor types `a` and presses Enter, then types `b` and clicks the button
- **THEN** `chosen` holds `a` after Enter and `b` after the click, the field is empty after each, and the form around the field does not submit

#### Scenario: Called from a handler with its own logic
- **WHEN** a handler writes `func(e Event) { if e.Key() == "Enter" { e.PreventDefault(); choose() } }`
- **THEN** Enter runs `choose` and prevents the default action, and any other key does neither

#### Scenario: Parameters and a result
- **WHEN** a template declares `{{ add := func(n int) int { total.Set(total.Get() + n); return total.Get() } }}` and a handler runs `last.Set(add(5))` with `total` holding `1`
- **THEN** `total` and `last` hold `6`

#### Scenario: One shared function calling another
- **WHEN** `choose` calls `clear`, a shared function declared before it, and a button runs `choose`
- **THEN** the click has the effects of both, in Go's order

#### Scenario: Handler in a children block
- **WHEN** a template declares `{{ choose := func() { ... } }}` and writes `@Card() { <button { on.Click(choose)... }>ok</button> }`
- **THEN** generation succeeds and the button's generated entry defines `choose` and calls it

#### Scenario: Triggers and leave handlers
- **WHEN** a template writes `{ on.Visible(markSeen)... }` and `{ on.Leave(func() { markSeen() })... }` with `markSeen` a shared function
- **THEN** generation succeeds, the trigger's generated entry equals the entry of the literal of `markSeen` written in place, and the leave handler's entry defines `markSeen` and calls it

### Requirement: Shared functions in loops
A shared function declared inside a loop of a template SHALL be one
function per pass, holding the values of that pass. A handler in the same
pass SHALL run that pass's function.

#### Scenario: One function per row
- **WHEN** a template writes `for _, row := range rows { {{ pick := func() { chosen.Set(row.ID) } }} <button { on.Click(pick)... }>pick</button> }` with rows of IDs `1` and `2`
- **THEN** a click on the second button sets `chosen` to `2`

### Requirement: A shared function gets its value once
A handler SHALL refuse a function variable that is not set once to a
function literal of its component: a parameter, a call result, a package
variable, two names in one declaration, or a variable that is assigned
again, redeclared, assigned by a `range` or whose address is taken anywhere
in the component. The error SHALL stand at the handler's use and name the
variable; for an assignment it SHALL also give its position.

#### Scenario: Function passed to a component
- **WHEN** a component takes `fn func()` and writes `{ on.Click(fn)... }`
- **THEN** generation fails at `fn`, naming it and saying a handler shares only a function variable set once to a function literal of its component

#### Scenario: Assigned again
- **WHEN** a template declares `{{ choose := func() { ... } }}`, later writes `{{ choose = func() { ... } }}`, and a handler uses `choose`
- **THEN** generation fails at the handler's use of `choose`, naming the position of the assignment

#### Scenario: Redeclared
- **WHEN** a template declares `choose` and later writes `{{ choose, n := func() {}, 1 }}` in the same block
- **THEN** generation fails at the handler's use of `choose`, naming the position of the redeclaration

#### Scenario: Assigned by range
- **WHEN** a template writes `for _, choose = range fns { ... }` after declaring `choose`
- **THEN** generation fails at the handler's use of `choose`

#### Scenario: Assigned inside a closure
- **WHEN** a template writes `{{ swap := func() { choose = other } }}` after declaring `choose`
- **THEN** generation fails at the handler's use of `choose`

#### Scenario: Value from a call
- **WHEN** a template writes `{{ choose := makeChooser(chosen) }}` and `{ on.Click(choose)... }`
- **THEN** generation fails at `choose`, naming it

### Requirement: Shared functions only in handlers
A shared function SHALL be used only by a handler of package `on`, a trigger,
a leave handler or an `Effect` function. `Text`, `Attr`, `Derived`, `Class`,
`Style` or an `Effect`'s watched value that uses one SHALL fail generation,
saying only handlers may use it and pointing to package functions. Text
`{ f() }` that calls one whose body reads state SHALL be rendered once,
with a warning that says so.

#### Scenario: Shared function in reactive text
- **WHEN** a template declares `{{ label := func() string { return name.Get() } }}` and writes `<p>{ Text(label()) }</p>`
- **THEN** generation fails at `label`, saying only handlers may use it and pointing to package functions

#### Scenario: Shared function as a derived value
- **WHEN** a template writes `{{ d := Derived(ctx, label) }}` with `label` a shared function
- **THEN** generation fails at `label`, saying only handlers may use it

#### Scenario: Plain text calling a shared function
- **WHEN** a template writes `<p>{ label() }</p>` with `label` reading `name.Get()`
- **THEN** generation warns at the text that it reads state but is rendered once, naming `label`, and the server renders it once

#### Scenario: Plain text reading state itself
- **WHEN** a template writes `<p>{ name.Get() + label() }</p>`
- **THEN** generation fails at the text, as for any reactive text that cannot be translated

#### Scenario: Shared function in an effect function
- **WHEN** a template writes `Effect(count.Get(), func(n int) { report() })` with `report` a shared function that sets a signal
- **THEN** generation succeeds and the effect function's generated entry defines `report` and calls it

### Requirement: Captures of a shared function at the handler
The values a shared function captures SHALL be read where the handler is
written, as for a literal written in place. Generation SHALL fail when one
of the names the function reads names another variable there, with a
message naming the function and the variable. A local of the handler with
the same name SHALL NOT count.

#### Scenario: Name declared again before the handler
- **WHEN** `choose` reads the signal `chosen`, and an `if` block between the declaration of `choose` and a handler declares its own `chosen` before the handler uses `choose`
- **THEN** generation fails at the handler's use, naming `choose` and `chosen`

#### Scenario: Local of the handler with the same name
- **WHEN** a template writes `on.Click(func() { chosen := 1; _ = chosen; choose() })` with `choose` reading the signal `chosen`
- **THEN** generation succeeds and the handler's generated form passes the signal `chosen` as a capture

#### Scenario: Variable assigned in a loop
- **WHEN** a template declares `{{ n := 0 }}` and `{{ show := func() { last.Set(n) } }}`, then in `for i := range 3` writes `{{ n = i }}` and `<button { on.Click(show)... }>`
- **THEN** the generated form of each button passes the value `n` has at that button, `0`, `1` and `2`, as `on.Click(func() { last.Set(n) })` would

### Requirement: Shared functions keep generated output unchanged
Generation of a template whose handlers use no shared function SHALL
produce output byte-identical to the output before shared functions were
supported.

#### Scenario: Existing templates
- **WHEN** every example and every generator golden is generated again
- **THEN** each generated file is byte-identical to the one committed before
