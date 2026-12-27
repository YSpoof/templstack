## MODIFIED Requirements

### Requirement: Promoted methods
A method promoted from an embedded field, `card.Label()` for `type Card struct{ Money }`, SHALL be called on that field: `Money$Label(card_Money)`, with `card.Money` captured as a field path. A struct with an embedded field is no value the browser holds, so the receiver SHALL be a variable of the template or a field path of one. The field SHALL be captured under the rule of every capture: a signal, a type that travels, or, under `BrowserLocals`, any value. Otherwise the expression SHALL be refused, naming the field, as `capturing stockCard.Stock of type T with the field Stock.Units of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)`; so also for a marker whose value reads no state, which the server alone would compute.

#### Scenario: A promoted method
- **WHEN** `labeled.Label()` is translated, `Label` promoted from the embedded `Money` of `labeled`
- **THEN** the output calls `Money$Label(labeled_Money)`, captures `Money` with the expression `labeled.Money`

#### Scenario: Promoted, run
- **WHEN** the program `MethodPromoted` calls `c.Label()` and `c.Money.Units()` on a `Card` and runs in Go and in Node
- **THEN** both give the same text for a card with 1234 cents and for the zero card

#### Scenario: A field that does not travel
- **WHEN** `stockCard.Count()` is translated, `Count` promoted from the embedded `Stock`, whose `Units` is an `int64`
- **THEN** the error is `capturing stockCard.Stock of type rejected.Stock with the field Stock.Units of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)` (`internal/transpile` `TestRejected`, `testdata/rejected/methods.go`)

#### Scenario: A field that does not travel, under BrowserLocals
- **WHEN** the same kind of receiver is translated under `BrowserLocals`
- **THEN** it is accepted, its capture of code `n` (`internal/transpile` `TestPromotedSized`)

### Requirement: Several values in one assignment, min and max
`a, b = b, a`, `a, b := x, y` and `c, a = a, c` in a function body SHALL compute every value first and assign left to right, as Go does; each target SHALL be a plain variable or `_`. A `:=` that declares every target but its blanks, as `_, j := n, 0`, SHALL be one declaration, also in the initializer of a loop. `a, b := f()` and `v, ok := m[k]` SHALL be refused with `assigning several values from one call is not supported in a reactive expression: every function the browser calls has one result; return a struct`, a target that is not a variable with `assigning to u.Name among several values is not supported in a reactive expression; assign it in its own statement`, and a write to a captured variable among them as a write to a capture. `min(a, b, ...)` and `max(a, b, ...)` of integers, floats and strings SHALL give Go's result: a float not-a-number makes the result not-a-number, `min(-0.0, 0.0)` is `-0.0`, strings order by bytes. `min` of a `float32` SHALL be refused with `calling min on float32`.

#### Scenario: Swaps
- **WHEN** `a, b = b, a`, `c, d := a*2, b*2` and `c, a = a, c` run, then `min(a, b, c)` and `max(a, b, c, d)`, in Go and in Node
- **THEN** the results are equal (`Swap`)

#### Scenario: A declaration beside a blank
- **WHEN** a called function loops `for _, j := n, 0; j < 3; j++` and writes `if _, k := s, n; k > 0`, run in Go and in Node
- **THEN** the module loads and the results are equal (`internal/transpile` `TestStatementsRunMore`, `BlankInit`)

#### Scenario: Floats and strings
- **WHEN** `min` and `max` run over floats with negative zero and not-a-number, and over `""`, `"\U0001F600"`, `"é"` and `"e"`
- **THEN** the results are equal (`MinMax`, `MinText`), and `$.min(-0, 0)` is `-0`, `$.min(1, NaN)` is not-a-number and `$.min("", "\u{1F600}")` is `""`

#### Scenario: The refusals
- **WHEN** `a, b := table["x"]`, `u.Name, v = "x", 2` and `n, b = a, b` with `n` captured are translated
- **THEN** the errors are `assigning several values from one call is not supported in a reactive expression: every function the browser calls has one result; return a struct`, `assigning to u.Name among several values is not supported in a reactive expression; assign it in its own statement` and `assigning to captured variable n`

## ADDED Requirements

### Requirement: A constant of the build target is refused where its JavaScript is kept
The generated code holds the value a constant has where the generator runs,
while the server may be built for another target. An expression that reads a
constant whose value depends on the target SHALL be refused wherever its
JavaScript is kept: an expression that reads state, a handler, and everything
in a block or view that the browser renders, with `the constant NAME depends on
the target the binary is built for: ...; read it from a variable, whose value
the server sends`; where only a constant can stand (a name, a key, an option's
constant, a handle's initial value) the text SHALL end `write a constant`, `a
key` or `a value` `that is the same on every target` instead. Such a constant is `runtime.GOOS` or `GOARCH`,
`os.PathSeparator`, `PathListSeparator`, `DevNull` or one of the `os.O_*` flags
that differ, `filepath.Separator` or `ListSeparator`, any constant of package
`syscall`, any constant declared in a file with a build line or a `_GOOS` or
`_GOARCH` name (a file that only imports `"C"` is none), and a constant whose
declaration reads one of these; `len` and `cap` of an array depend on its
length alone. A constant that depends on the width of `int` alone, such as
`math.MaxInt` or `strconv.IntSize`, SHALL be translated: the framework does not
compile where `int` has fewer than 64 bits. A marker's value that reads no
state, which the server renders once, SHALL be accepted, as SHALL the options
and names of a handler or a toggle outside a block and a view, which stay the
server's Go. Limit: the declaration
of a constant is read in the expression's package and in the packages of the
module; a constant that another package derives from one of these, outside a
file with build constraints, SHALL be translated.

#### Scenario: Constants of the target
- **WHEN** an expression reads `runtime.GOOS`, `os.PathSeparator`, `syscall.O_CREAT`, a constant of the package or of the module derived from them, the length of an array of such a length, or a constant of a file with build constraints
- **THEN** it is refused naming the constant and what it reads (`internal/transpile` `TestTargetConstant`, `TestTargetConstantFiles`, `TestTargetConstantUndottedModule`)

#### Scenario: Constants the same everywhere
- **WHEN** an expression reads durations, `math.Pi`, `math.MaxInt`, `strconv.IntSize`, array lengths, the module's own plain constants, or a constant another package derives from one of the target
- **THEN** it is translated to the value (`TestEveryTargetConstant`)

#### Scenario: A value rendered once
- **WHEN** a page's `Class`, `Style`, `Attr` or `Text` that reads no state reads `runtime.GOOS`
- **THEN** generation gives no warning and the generated code is the same as for any other constant (`internal/templgen` `TestTargetConstantRenderedOnce`)

#### Scenario: In a block, or with state
- **WHEN** such a marker stands in a block, or its value reads state
- **THEN** the block stops with the message, or generation fails with it (`internal/templgen` `TestTargetConstantInBlock`, `TestTargetConstantReactive`)

### Requirement: A constant the generator folds is the same on every target
Where the generator itself writes a constant's value into a block, a page's
view or a handle, a constant that depends on the build target SHALL be refused
with the translator's message: the names of `Keep`, `Attr` and `Attrs`, the
names of server and custom events, the delays and keys of `on.Interval`,
`on.Debounce`, `on.Throttle` and `on.Keys`, the static text and the names of
`Class` and `Style`, the delay of `rx.Debounce`, the keys of a spread literal,
and a shard's name and the durations of its options. The block or view SHALL
stop, a view's stop naming the place of a declaration it uses; a handle's key
or initial value SHALL be an error of generation at its use.

#### Scenario: In a block
- **WHEN** a block, or a component it calls, folds one of these from a constant declared in a file of one target
- **THEN** the block stops naming the constant, and with a constant of every target it is built with the value (`internal/templgen` `TestTargetConstantFolded`)

#### Scenario: In a page's view
- **WHEN** a page places or holds a shard, or listens to a server event, whose name or option duration is such a constant
- **THEN** the page has no view, the stop standing at the use and naming the declaration (`TestTargetConstantFoldedInView`)

#### Scenario: In a handle
- **WHEN** the key or the initial value of a handle's declaration is such a constant and a page uses the handle
- **THEN** generation fails at the use, naming the handle and the constant (`TestTargetConstantInHandle`)

#### Scenario: Outside a block
- **WHEN** a handler's options and a toggle's names outside every block read such constants
- **THEN** generation gives no warning and the server's Go holds the expressions (`TestTargetConstantOutsideBlock`)

### Requirement: The server's Go holds no value of a build-target constant
Generated server Go SHALL NOT hold the value a constant of the build target has
where the generator runs: `Keep`'s names SHALL be written as the template
writes them, and a key of URL state that the seed of a `State` or `LiveState`
reads SHALL be refused at the key. A key that no seed reads is the server's
own.

#### Scenario: Keep's names
- **WHEN** a page spreads `Keep` with such a constant and `"data-"+runtime.GOOS`
- **THEN** the generated Go passes the expressions (`internal/templgen` `TestTargetConstantInServerGo`)

#### Scenario: A seed's key
- **WHEN** a `State` is seeded from `Query`, `QueryFlag` or a `Derived` of one whose key is such a constant
- **THEN** generation fails once at the key, and with a constant of every target the key stands in `SeedKeys` (`TestTargetConstantInServerGo`)
