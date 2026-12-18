## ADDED Requirements

### Requirement: Statements in a body
A `{{ }}` statement that is not one declaration in a block's body, or in a
page's view, SHALL be translated by `transpile.Statements` to a function of its
captures that returns the final values of the locals it writes, which the
builder assigns. A statement SHALL write only locals of the template: those
it declares and those declared before it at template level in the same
component, block or view; the locals it declares SHALL be the builder's,
scoped as Go scopes them, `let` when a statement assigns them after their
declaration, else `const`. A statement inside a loop's body or a branch SHALL
write the JavaScript block of that body, and a row's own variable MAY be
assigned in its body. A statement that writes no local, as `{{ _ = x }}`, SHALL
write nothing. The browser SHALL write the markup the server writes.

#### Scenario: Assignments across branches
- **WHEN** a block declares `n := len(s)` and `label`, assigns `label` in `if` and `else if` branches, then writes `n = n * 2`, `n++`, a `var tail string` with a `for` and an `if` inside `{{ }}`, a `switch` inside `{{ }}`, and a row's own `w = w + "!"`
- **THEN** the block builds and the browser's markup equals the server's for every input of the coherence suite (`Statements`)

#### Scenario: Statements that build
- **WHEN** the package `statements` is generated
- **THEN** `Counts`, `Across`, `Loops`, `Field`, `Inits` and `Counted` build, and only the blocks of `Stops` warn

#### Scenario: A statement with several values
- **WHEN** a block's `{{ }}` is `a, b := 1, 2`
- **THEN** generation warns `has a {{ }} statement the browser cannot run: a, b := 1, 2 assigns several values in one statement: write one assignment per statement`

#### Scenario: A statement that writes what a template may not
- **WHEN** a statement writes `p.Name`, a local the block does not own, a parameter, or calls `shown.Set(false)`
- **THEN** the warnings say `writes the field p.Name: a template writes only whole locals; declare a local with the new value`, `writes outer, which this template does not own: declare a local`, `writes parameter s: declare a local, as x := s, and write it` and `calls shown.Set for its effect: a template cannot run a call for its effect, since a render has none; compute a value with it, or call it in a handler or an effect`

#### Scenario: A field read in a statement
- **WHEN** a block assigns `name = p.Name` in a statement for each person of a slice whose type has only `Name`, and shows `name`
- **THEN** the block builds, and `Name` counts as read

### Requirement: Initializers of if and switch
The initial statement of an `if`, of an `else if` and of a `switch` SHALL be
translated as a statement of the body and written inside a JavaScript block
around the node's chain, so that its locals are scoped as Go scopes them: the
initializer of an `else if` opens one more scope, and a local shadows the
block's own of the same name only inside the chain.

#### Scenario: Scopes of a chain
- **WHEN** a block declares `x := "outer"`, writes `if x := n * 2; x > 10 {...} else if y := x + 1; y < 0 {...} else {...}`, shows `x` after the chain, and writes `switch k := n % 3; k`
- **THEN** the block builds, the `x` after the chain is the block's, and the browser's markup equals the server's (`Initializers`)

#### Scenario: An initializer with several values
- **WHEN** a block's `if` has the initializer `a, b := 1, 2`
- **THEN** generation warns `has an initializer the browser cannot run: a, b := 1, 2 assigns several values in one statement: write one assignment per statement`

### Requirement: Loops that are not a range over a slice
A `for range n`, `for i := range n`, `for cond { }` and the three-clause `for`
SHALL build; the initial statement of a three-clause `for` SHALL be written in a
JavaScript block around the loop and its post statement in the loop's header
after the body, and each iteration's handler SHALL capture its own
variables, as Go gives them. Such a loop SHALL never be a list of rows: when
what it reads changes, the whole block renders again, and its rows need no
key; a row a visitor can focus in a loop without one SHALL warn as a row of a
slice does. A `range` over a map,
a string, a channel or a function SHALL stop the block, with `has a for loop
the browser cannot run: ` and the translator's message, which says what to
write instead.

#### Scenario: Four loops
- **WHEN** a block loops `for range n`, `for i := range n`, `for i := 0; i < n; i++` with a handler that sets `picked` to `i`, and `for k > 0` with `{{ k-- }}`, for `n` of 0, 1, 3 and -2
- **THEN** the block builds, each handler captures its own `i`, and the browser's markup equals the server's (`Loops`)

#### Scenario: Not a list of rows
- **WHEN** the package `statements` is generated and its `Counted` is read
- **THEN** its loops write `for (let i2 = 0n; i2 < s2; i2++)`, the three-clause and the condition forms, with no row list, and a button with a handler in the three-clause loop warns `this loop's rows have no data-templstack-key or id: when the list changes, rows are matched by position, so typed text and focus may move to another item`

#### Scenario: A range over a map
- **WHEN** a block ranges over a `map[string]int`
- **THEN** generation warns `has a for loop the browser cannot run: range loop over map[string]int is not supported in a reactive expression: a map's order differs between runs; range a slice in the order wanted`

### Requirement: class with a list of items
`class={ items }` SHALL build when each item is a `string`, a `[]string`,
`templ.KV(name, on)` with a string name and a bool flag, or `templ.Classes`
of those, nested to any depth, with no spread. The browser SHALL write the
attribute as templ does, through `b.cls` over `[name, on]` pairs: always
`class="..."`, also when empty, the last flag of a name winning, each name
that is on written once at its first place, names escaped. The attribute name
SHALL be written `class` in lower case. Any other item SHALL stop the block
with its type and what to write instead, and `style={ ... }` SHALL stop it
with what to write instead.

#### Scenario: Items of every kind
- **WHEN** a block writes `class={ s }`, `class={ "btn", s, templ.KV("active", on.Get()), names, templ.KV(s, !on.Get()) }`, a nested `templ.Classes`, and an empty `class={ }`
- **THEN** the block builds and the browser's markup equals the server's for every `s` and every list (`Classes`)

#### Scenario: A named string type
- **WHEN** an item is `t` of the type `tone`, based on string
- **THEN** generation warns `writes class item t of type classes.tone: templ writes it as --templ-css-class-unknown-type; convert it, string(t)`

#### Scenario: A CSS class and a KeyValue that is no call
- **WHEN** an item is `templ.Class("x")`, or a variable of type `templ.KeyValue[string, bool]`
- **THEN** the warnings say `writes class item templ.Class("x") of type templ.CSSClass: use a class of the stylesheet` and `writes class item kv of type templ.KeyValue[string, bool]: write a string, a []string, templ.KV(string, bool) or templ.Classes of those, each in the list`

#### Scenario: A map
- **WHEN** an item is `map[string]bool{...}`, in the block or in a component of another file it calls
- **THEN** generation warns `writes class item map[string]bool{…} of type map[string]bool: write templ.KV(name, on) per class`, naming the callee's place for a callee

#### Scenario: The attribute written as Class
- **WHEN** a block writes `Class={ ... }`
- **THEN** generation warns `writes Class={ ... }: write the name class in lower case`

#### Scenario: style
- **WHEN** a block writes `style={ ... }`
- **THEN** generation warns `writes style={ ... }, which is removed: write { Style("STATIC", "property", value)... } (reactive or not), a constant style="…", or a class`

### Requirement: Keep in a block
A block SHALL build with `Keep` in its body; a page's view SHALL not (see
`page-views`).

#### Scenario: Keep in a block
- **WHEN** a block's element carries `{ Keep()... }`
- **THEN** the block builds (`Markers`)
