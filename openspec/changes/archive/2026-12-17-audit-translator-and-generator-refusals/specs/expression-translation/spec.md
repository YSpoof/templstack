## ADDED Requirements

### Requirement: A float product assignment is refused where the server runs the code
`x *= y` and `u.X *= k` on `float64` SHALL be refused where the server runs the
code as written (a derived value's literal, a function value, a template's
statements), since Go may fuse the product with an addition after it, also one
of a later statement. The error SHALL read `x *= on float64 is not supported in
a reactive expression: Go may fuse the product with an addition after it; write
x = x * b`, naming the target and the operand as written (`u.X = u.X * (k +
1)`). A handler and a shared function body, which only the browser runs, SHALL
keep `x *= y`.

#### Scenario: A derived value's literal
- **WHEN** `func(a, b, c float64) float64 { x := a; x *= b; return x + c }` and `func(u struct{ X float64 }, k float64) float64 { u.X *= k + 1; return u.X }` are translated
- **THEN** the errors are `x *= on float64 is not supported in a reactive expression: Go may fuse the product with an addition after it; write x = x * b` and the same for `u.X`, ending `write u.X = u.X * (k + 1)` (`internal/transpile` `TestRejected`)

#### Scenario: A template's statements
- **WHEN** a statement block of a template does `x := f; x *= f`
- **THEN** the error ends `write x = x * f` (`internal/transpile` `TestStatementsRejected`)

#### Scenario: A handler
- **WHEN** a handler does `v := fa.Get(); v *= fb.Get(); fx.Set(v + 1)`
- **THEN** it translates to `(fa, fb, fx) => () => { let v = fa.get(); v = (v * fb.get()); fx.set((v + 1)); }` (`internal/transpile` `TestHandlerTimes`)

### Requirement: A literal does not return append of a variable around it
`return append(s, x)` in a function literal SHALL be refused when `s` is a
variable of the function around the literal, since each call may write into the
one array and Go's earlier result then holds what the later call wrote, while
the browser's arrays are separate. The error SHALL read `append to s, a variable
of the function around the one that returns the result, is not supported in a
reactive expression: each call may write into the same array, depending on its
capacity; copy it first, as c := append([]T{}, s...)`. The returned form
SHALL need `s` to be a variable of the function that returns. A copy made so,
`s := append([]T{}, x...)`, SHALL be a fresh slice that can grow by `s =
append(s, v)`, and the copy and the variable both SHALL give Go's result.

#### Scenario: The refused literal
- **WHEN** `more := func(x int) []int { return append(s, x) }` is translated with `s := make([]int, 0, 8)` of the function around it
- **THEN** the error is the one above (`internal/transpile` `TestRejected`: `testdata/rejected/appends.go`)

#### Scenario: Copies and the variable itself
- **WHEN** a literal appends to a copy it makes (`c := []int{}; c = append(c, s...); return append(c, x)`) and another appends to `s` itself and returns it, and `s := append([]int{}, xs...)` grows and is held and grown again
- **THEN** Go and the browser give the same lengths and elements (`internal/transpile` `TestAppendsRun`: programs `ClosureCopies`, `CopyThenGrow`)

### Requirement: A reactive value sets no signal
`Set` SHALL be accepted only where its root is a function literal (a handler, a
trigger, an `Effect`'s function), as navigation and procedure calls are. A
value the server computes once and the browser computes again whenever a signal
it read changes (`rx.Format(func() int { count.Set(...); return ... }())`)
SHALL be refused with `setting a signal outside a handler`.

#### Scenario: Set in a literal called in place
- **WHEN** `rx.Format(func() int { count.Set(count.Get() + 1); return count.Get() }())` and `rx.If(func() bool { count.Set(1); return true }(), "a", "b")` are translated
- **THEN** each error contains `setting a signal outside a handler` (`internal/transpile` `TestRejected`, variable `Sets`)

### Requirement: nil for a function parameter is refused, for a slice parameter it is empty
An untyped `nil` given for a parameter of a function type SHALL be refused, as
any expression that is no function value, with `the function value nil is not
supported in a reactive expression; give a function of this module by its name,
or a function literal`, not a failure of the translator. An untyped `nil` given
for a slice parameter SHALL be an empty slice at every call of a translated
function: a package function, a shared function, a literal called in place and a
function variable.

#### Scenario: nil for a function
- **WHEN** `func(n int) string { return pager(n, nil) }` is translated
- **THEN** the error contains the message above (`internal/transpile` `TestFuncValuesRejected`)

#### Scenario: nil for a slice
- **WHEN** a handler calls a shared function `tally(nil)`, a literal `func(xs []int) int { return len(xs) }(nil)` and a function variable `size(nil)`
- **THEN** each passes `[]` as the argument: `tally([])`, `(...)([])` and `size([])` (`internal/transpile` `TestNilArguments`)
