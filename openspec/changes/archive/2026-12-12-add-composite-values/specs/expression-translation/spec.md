# Spec Delta

## ADDED Requirements

### Requirement: Capture types are described
The translator SHALL return, for each capture, a descriptor of its full
type: `i`, `f`, `t` and `b` for `int`, `float64`, `string` and `bool`; a
slice as its element's descriptor in brackets; a struct as its fields in
declaration order, each `name:descriptor`, separated by commas, in braces; a
signal or derived value as `s` followed by the descriptor of its value; a
procedure as `p`. A
named type SHALL be described as its underlying type.

#### Scenario: Slice of structs
- **WHEN** an expression captures `users` of type `[]User` with `type User struct { Name string; Tags []string }`
- **THEN** its descriptor is `[{Name:t,Tags:[t]}]`

#### Scenario: Signal of a slice
- **WHEN** an expression captures a `rx.Signal[[]int]`
- **THEN** its descriptor is `s[i]`

### Requirement: Reactivity is reported
The translator SHALL report whether the value of an expression can change in
the browser: true when it reads a signal, a derived value, or a procedure's
`Pending` or `Failed`, and false otherwise, so a caller can render a value
that cannot change once and without a binding.

#### Scenario: Procedure state is reactive
- **WHEN** `save.Pending()` is translated
- **THEN** the expression is reported as reactive

#### Scenario: Scalar captures only
- **WHEN** `a + b` is translated with `a` and `b` of type `int`
- **THEN** the expression is reported as not reactive

## MODIFIED Requirements

### Requirement: Captures are limited to transferable types
A capture SHALL have one of the types `bool`, `int`, `float64` or `string`, a
struct or slice type accepted as a value type by the reactive expression
vocabulary, `rx.Signal[T]` or `rx.Computed[T]` of a value type, or a named
type of these. A
capture of any other type, including a function, SHALL be rejected. A
constant SHALL NOT be a capture.

#### Scenario: Function capture rejected
- **WHEN** an expression calls a function variable declared outside the expression
- **THEN** the expression is rejected and the message names the variable

#### Scenario: Constant not captured
- **WHEN** `n + limit` is translated with `limit` a constant declared outside
- **THEN** the capture list holds only `n`

#### Scenario: Struct capture
- **WHEN** an expression reads `profile.Name` with `profile` a struct declared outside
- **THEN** the capture list holds `profile`

### Requirement: Values in JavaScript
Translated code SHALL represent `bool` as a JavaScript boolean, `float64` as
a number, `string` as a string, `int` as a `BigInt` within the 64-bit signed
range, a struct as a plain object keyed by the Go field names, a slice as an
array, and a signal as an object with `get()` and `set(value)`. Parameters
SHALL be passed and results returned in this form. Translated code SHALL NOT
change an object or array it receives or creates; a change to a struct
builds a new object.

#### Scenario: Integer result
- **WHEN** the translation of `n + 1` is called with the `BigInt` `1n`
- **THEN** it returns the `BigInt` `2n`

#### Scenario: Signal parameter
- **WHEN** the translation of `count.Get()` is called with an object whose `get()` returns `7n`
- **THEN** it returns `7n`

#### Scenario: Frozen input
- **WHEN** the translation of a function literal that assigns a field of its struct parameter is called with a frozen object
- **THEN** it runs without error and the object is unchanged
