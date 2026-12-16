## ADDED Requirements

### Requirement: Functions of another package travel with the expression
A function of another package that an expression reaches SHALL be defined
in the expression's output as a function of its own package is, once per
expression, under the name of its package, `$` and its name, such as
`masks$CPF`. A function reached directly and through another function SHALL
be defined once.

#### Scenario: Qualified name
- **WHEN** an expression calls `masks.CPF(s)`, and `CPF` calls `Digits` of `masks`
- **THEN** the output defines `masks$CPF` and `masks$Digits` once each and returns `masks$CPF(s)`

#### Scenario: Reached twice
- **WHEN** an expression calls `masks.Digits(s)` and `masks.CPF(s)`, which calls `Digits` too
- **THEN** the output defines `masks$Digits` once

### Requirement: Messages about functions of another package
A message about a function of another package SHALL name it qualified with
its package name, such as `calling generic function masks.Pick` or `in
function masks.CPF`. Using it other than by calling it SHALL be rejected
with `using function masks.CPF except to call it`. When its package does
not type-check, the message SHALL say so and give the first error.

#### Scenario: Function value
- **WHEN** an expression passes `masks.CPF` as a value
- **THEN** the expression is rejected with `using function masks.CPF except to call it is not supported in a reactive expression`

#### Scenario: Helper that does not type-check
- **WHEN** an expression calls `masks.CPF`, and the package `masks` does not type-check
- **THEN** the message is `calling masks.CPF, whose package does not type-check:` followed by the first error

### Requirement: Places in another package
The place a rejection in a body of another package names SHALL be the
file's path relative to the module's root, with line and column, such as
`internal/masks/masks.go:7:30`. A function declared in a template of
another package SHALL be reported at its generated Go file.

#### Scenario: Package variable read by a helper
- **WHEN** a template calls `masks.CPF`, whose body reads the package variable `table` at `internal/masks/masks.go:7:30`
- **THEN** generation fails at the call with `in function masks.CPF: using package variable table is not supported in a reactive expression (at internal/masks/masks.go:7:30)`
