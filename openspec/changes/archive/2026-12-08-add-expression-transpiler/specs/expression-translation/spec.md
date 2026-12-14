# Spec Delta

## Purpose

Turns a type-checked Go reactive expression into JavaScript source that the
browser can run, and reports precisely what it cannot translate.

## ADDED Requirements

### Requirement: Translation of a type-checked expression
The translator SHALL accept one Go expression together with the type
information of the package that contains it, and return JavaScript source for
it. It SHALL NOT need the expression to be compiled or run. For the same
input it SHALL always return the same output.

#### Scenario: Expression inside a larger file
- **WHEN** the translator is given an expression node from a type-checked Go file
- **THEN** it returns JavaScript source for that expression only

#### Scenario: Repeatable output
- **WHEN** the same expression is translated twice
- **THEN** both outputs are byte-for-byte equal

### Requirement: Captured names become parameters
The output SHALL be one JavaScript function expression. Each variable the Go
expression uses but does not declare is a capture. The function SHALL take
one parameter per capture, in the order of first use, and return the value of
the Go expression. The translator SHALL return the list of captures in that
same order, each with its Go name and type.

#### Scenario: Two captures
- **WHEN** `count.Get() + step` is translated, where `count` and `step` are declared outside the expression
- **THEN** the output is a function of two parameters, and the capture list is `count`, then `step`

#### Scenario: No captures
- **WHEN** `1 + 2` is translated
- **THEN** the output is a function of no parameters that returns the `int` value `3`

#### Scenario: Capture used twice
- **WHEN** `n * n` is translated with `n` declared outside
- **THEN** the capture list holds `n` once

#### Scenario: Function literal as the expression
- **WHEN** `func() { count.Set(0) }` is translated with `count` declared outside
- **THEN** calling the output with a signal returns a function, and calling that function sets the signal to `0`

### Requirement: Captures are limited to transferable types
A capture SHALL have one of the types `bool`, `int`, `float64`, `string` or
`ui.Signal[T]`, or a named type with one of the first four as its underlying
type. A capture of any other type, including a function, SHALL be rejected.
A constant SHALL NOT be a capture.

#### Scenario: Function capture rejected
- **WHEN** an expression calls a function variable declared outside the expression
- **THEN** the expression is rejected and the message names the variable

#### Scenario: Constant not captured
- **WHEN** `n + limit` is translated with `limit` a constant declared outside
- **THEN** the capture list holds only `n`

### Requirement: Captures are read-only
An assignment to a capture SHALL be rejected, in every assignment form. The
browser receives a copy of the value, so a write there could not reach the
variable on the server. State that changes belongs in a signal.

#### Scenario: Assignment to a capture
- **WHEN** `func() { total = total + 1 }` is translated with `total` declared outside the expression
- **THEN** the expression is rejected and the message names `total`

#### Scenario: Increment of a capture
- **WHEN** `func() { total++ }` is translated with `total` declared outside the expression
- **THEN** the expression is rejected

### Requirement: Values in JavaScript
Translated code SHALL represent `bool` as a JavaScript boolean, `float64` as
a number, `string` as a string, `int` as a `BigInt` within the 64-bit signed
range, and a signal as an object with `get()` and `set(value)`. Parameters
SHALL be passed and results returned in this form.

#### Scenario: Integer result
- **WHEN** the translation of `n + 1` is called with the `BigInt` `1n`
- **THEN** it returns the `BigInt` `2n`

#### Scenario: Signal parameter
- **WHEN** the translation of `count.Get()` is called with an object whose `get()` returns `7n`
- **THEN** it returns `7n`

### Requirement: Self-contained output
Translated code SHALL refer to nothing but its own parameters, its own local
names and one fixed name for the browser helper module. It SHALL be valid in a
JavaScript module in strict mode and SHALL NOT use `eval` or `new Function`.
The helper module SHALL have no dependencies and need no build step.

#### Scenario: Helper module supplied by the caller
- **WHEN** a caller binds the fixed helper name to the browser helper module and evaluates the output
- **THEN** the output runs without any other global name defined by the framework

### Requirement: Go names are safe in JavaScript
Every Go name SHALL map to a JavaScript name that is not a reserved word and
that keeps Go's scoping: two different Go variables with the same name SHALL
NOT be confused, including when an inner declaration reads the outer variable
of the same name.

#### Scenario: Reserved word as a name
- **WHEN** an expression uses a variable named `class` or `new`
- **THEN** the output is valid JavaScript and gives the same result as Go

#### Scenario: Letter that JavaScript does not accept in a name
- **WHEN** an expression uses a variable whose name holds a non-ASCII letter, such as `é`, `名前` or U+2E2F
- **THEN** the output is valid JavaScript and gives the same result as Go

#### Scenario: Blank identifier
- **WHEN** a function literal has a parameter named `_` or assigns to `_`
- **THEN** the output is valid JavaScript and the assigned expression is still evaluated

### Requirement: Rejections are reported with positions
When an expression contains anything outside the reactive expression
vocabulary, the translator SHALL return no JavaScript. It SHALL report every
rejected construct in the expression, each with its source position and a
message that names the construct.

#### Scenario: Two problems in one expression
- **WHEN** `strings.ToUpper(name) + string(items[0])` is translated
- **THEN** the translator reports at least two errors, each with a different position, and returns no JavaScript

#### Scenario: Message names the construct
- **WHEN** `s[0]` is translated with `s` of type `string`
- **THEN** the error message says that indexing a string is not supported
