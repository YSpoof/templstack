## MODIFIED Requirements

### Requirement: Capture types are described
The translator SHALL return, for each capture, a descriptor of its full
type: `i`, `f`, `t` and `b` for `int`, `float64`, `string` and `bool`; a
slice as its element's descriptor in brackets; a struct as its fields in
declaration order, each `name:descriptor`, separated by commas, in braces; a
signal or derived value as `s` followed by the descriptor of its value; a
procedure as `p`; a shard as `h`. A
named type SHALL be described as its underlying type.

#### Scenario: Slice of structs
- **WHEN** an expression captures `users` of type `[]User` with `type User struct { Name string; Tags []string }`
- **THEN** its descriptor is `[{Name:t,Tags:[t]}]`

#### Scenario: Signal of a slice
- **WHEN** an expression captures a `rx.Signal[[]int]`
- **THEN** its descriptor is `s[i]`

#### Scenario: Shard
- **WHEN** an expression reads `results.Pending()` with `results` a `ui.Shard2[rx.Signal[string], int]`
- **THEN** the descriptor of `results` is `h` and the expression is `(results) => results.pending()`

### Requirement: Reactivity is reported
The translator SHALL report whether the value of an expression can change in
the browser: true when it reads a signal, a derived value, or the `Pending`
or `Failed` of a procedure or a shard, and false otherwise, so a caller can
render a value that cannot change once and without a binding.

#### Scenario: Procedure state is reactive
- **WHEN** `save.Pending()` is translated
- **THEN** the expression is reported as reactive

#### Scenario: Shard state is reactive
- **WHEN** `results.Failed()` is translated
- **THEN** the expression is reported as reactive

#### Scenario: Scalar captures only
- **WHEN** `a + b` is translated with `a` and `b` of type `int`
- **THEN** the expression is reported as not reactive
