# Spec Delta

## Purpose

Defines the subset of Go that may appear in a reactive expression, what each
construct means, and the guarantee that evaluating it on the server and in the
browser gives the same result.

## ADDED Requirements

### Requirement: Identical results on server and browser
A reactive expression SHALL produce the same outcome when evaluated by Go and
when its translation is evaluated by JavaScript, for the same input values.
An outcome is either a value of the same type and exact content, or a panic
with the same message. Signals written during the evaluation SHALL hold the
same final values on both sides.

#### Scenario: Same value
- **WHEN** `a + b` with `a` and `b` of type `int` is evaluated on both sides with `a = 9223372036854775807` and `b = 1`
- **THEN** both sides return the `int` value `-9223372036854775808`

#### Scenario: Same panic
- **WHEN** `a / b` with `a` and `b` of type `int` is evaluated on both sides with `b = 0`
- **THEN** both sides panic with the message `runtime error: integer divide by zero`

#### Scenario: Floating-point values compared exactly
- **WHEN** an expression returns a `float64` on both sides
- **THEN** the two results have the same 64 bits, where every not-a-number value counts as equal to every other

### Requirement: Supported types
A reactive expression SHALL accept values of the types `bool`, `int`,
`float64`, `string`, `ui.Signal[T]` where `T` is one of the first four, and
function literals whose parameters and result use these types. A named type
whose underlying type is `bool`, `int`, `float64` or `string` SHALL be
accepted and behave as its underlying type. `int` SHALL be 64 bits wide.

#### Scenario: Every scalar type in one expression
- **WHEN** an expression uses a `bool`, an `int`, a `float64` and a `string` value
- **THEN** the expression is accepted

#### Scenario: Named type
- **WHEN** an expression adds two values of `type Celsius float64`
- **THEN** the expression is accepted and the result equals the `float64` sum

### Requirement: Constant expressions
A constant expression SHALL be evaluated with Go's constant rules before
translation, and both sides SHALL see only its resulting value. This holds
for any operator Go allows in a constant expression, including operators that
are otherwise outside the vocabulary.

#### Scenario: Integer constant division
- **WHEN** the expression is `7 / 2`
- **THEN** both sides return the `int` value `3`

#### Scenario: Operator allowed only in constants
- **WHEN** the expression is `n + 1<<40` with `n` of type `int`
- **THEN** the expression is accepted and both sides add `1099511627776` to `n`

#### Scenario: Named constant
- **WHEN** an expression uses a constant declared outside the expression
- **THEN** both sides use the constant's value

### Requirement: Integer arithmetic
The operators `+`, `-`, `*` and unary `-` on `int` SHALL wrap around at 64
bits in two's complement, as in Go. Unary `+` SHALL leave an `int` or
`float64` unchanged. The operators `/` and `%` SHALL truncate
toward zero. A division or remainder by zero SHALL panic with the message
`runtime error: integer divide by zero`.

#### Scenario: Multiplication overflow wraps
- **WHEN** `a * b` is evaluated with `a = 9223372036854775807` and `b = 2`
- **THEN** both sides return `-2`

#### Scenario: Division truncates toward zero
- **WHEN** `a / b` and `a % b` are evaluated with `a = -7` and `b = 2`
- **THEN** both sides return `-3` and `-1`

#### Scenario: Most negative value divided by minus one
- **WHEN** `a / b` and `a % b` are evaluated with `a = -9223372036854775808` and `b = -1`
- **THEN** both sides return `-9223372036854775808` and `0`

#### Scenario: Values above 2^53 stay exact
- **WHEN** `a + b` is evaluated with `a = 9007199254740993` and `b = 0`
- **THEN** both sides return `9007199254740993`

### Requirement: Floating-point arithmetic
The operators `+`, `-`, `*`, `/` and unary `-` on `float64` SHALL follow
IEEE 754 double precision. Division by zero SHALL NOT panic.

#### Scenario: Division by zero
- **WHEN** `a / b` is evaluated with `a = 1` and `b = 0`, both `float64`
- **THEN** both sides return positive infinity

#### Scenario: Negative zero
- **WHEN** `-a` is evaluated with `a = 0` of type `float64`
- **THEN** both sides return negative zero

### Requirement: Comparison
The operators `==`, `!=`, `<`, `<=`, `>` and `>=` SHALL be supported between
two `int`, two `float64` or two `string` values, and `==` and `!=` between two
`bool` values. Strings SHALL be ordered by Unicode code point, which is Go's
byte order.

#### Scenario: Strings outside the basic plane
- **WHEN** `a < b` is evaluated with `a = ""` and `b = "😀"`
- **THEN** both sides return `true`

#### Scenario: Not-a-number
- **WHEN** `a == a` is evaluated with `a` holding a not-a-number `float64`
- **THEN** both sides return `false`

#### Scenario: Large integers
- **WHEN** `a < b` is evaluated with `a = 9007199254740992` and `b = 9007199254740993`
- **THEN** both sides return `true`

### Requirement: Boolean logic
The operators `&&`, `||` and `!` SHALL be supported on `bool`. `&&` and `||`
SHALL evaluate the right operand only when the left operand does not decide
the result.

#### Scenario: Right operand skipped
- **WHEN** `b != 0 && a/b > 1` is evaluated with `b = 0`
- **THEN** both sides return `false` and neither panics

### Requirement: Strings
The operator `+` SHALL concatenate two strings. `len` of a string SHALL return
its length in UTF-8 bytes as an `int`. Indexing and slicing a string SHALL be
rejected.

#### Scenario: Length counts bytes
- **WHEN** `len(s)` is evaluated with `s = "héllo😀"`
- **THEN** both sides return `10`

#### Scenario: Concatenation
- **WHEN** `a + b` is evaluated with `a = "é"` and `b = "😀"`
- **THEN** both sides return `"é😀"`

#### Scenario: Indexing rejected
- **WHEN** the expression is `s[0]` with `s` of type `string`
- **THEN** the expression is rejected

### Requirement: Conversion from int to float64
The conversion `float64(x)` of an `int` SHALL give the nearest `float64`,
rounding to even on a tie. A conversion between two types with the same
underlying type SHALL be accepted and leave the value unchanged. Every other
conversion SHALL be rejected, including `int(x)` of a `float64`, whose result
for out-of-range values differs between processor architectures in Go.

#### Scenario: Rounding to even
- **WHEN** `float64(n)` is evaluated with `n = 9007199254740993`
- **THEN** both sides return `9007199254740992`

#### Scenario: Float to int rejected
- **WHEN** the expression is `int(f)` with `f` of type `float64`
- **THEN** the expression is rejected

### Requirement: Conditional value
`ui.If(cond, a, b)` SHALL return `a` when `cond` is true and `b` otherwise.
Both `a` and `b` SHALL be evaluated on both sides, whatever `cond` is.

#### Scenario: Choosing a value
- **WHEN** `ui.If(open, "shown", "hidden")` is evaluated with `open = false`
- **THEN** both sides return `"hidden"`

#### Scenario: Unused branch still evaluated
- **WHEN** `ui.If(n != 0, 10/n, 0)` is evaluated with `n = 0`
- **THEN** both sides panic with `runtime error: integer divide by zero`

### Requirement: Signals
`Get` on a `ui.Signal[T]` SHALL return the signal's current value. `Set`
SHALL replace it, and a later `Get` in the same evaluation SHALL return the
new value.

#### Scenario: Increment handler
- **WHEN** `func() { count.Set(count.Get() + 1) }` is called once with `count` holding `41`
- **THEN** `count` holds `42` on both sides

#### Scenario: Read after write
- **WHEN** `func() int { count.Set(5); return count.Get() }` is called
- **THEN** both sides return `5`

### Requirement: Function literals
A function literal SHALL be usable as the whole expression or as a local
value, with any number of parameters and at most one result. A local function
value SHALL be callable, and so SHALL a function literal written directly
before its arguments. A function literal SHALL see and change the local
variables of the function literals that enclose it. A function literal nested
in another SHALL NOT take or return a function, so that the depth of calls is
limited by the size of the source.

#### Scenario: Local helper
- **WHEN** `func(n int) int { double := func(x int) int { return x * 2 }; return double(n) + 1 }` is called with `n = 4`
- **THEN** both sides return `9`

#### Scenario: Literal called in place
- **WHEN** `func() int { return 2 }() + n` is evaluated with `n = 1`
- **THEN** both sides return `3`

#### Scenario: Nested literal that takes a function
- **WHEN** a function literal declares `apply := func(f func(int) int) int { return f(1) }`
- **THEN** the expression is rejected

#### Scenario: Enclosed variable changed
- **WHEN** a function literal declares `total := 0`, calls a nested literal that runs `total += 5`, and returns `total`
- **THEN** both sides return `5`

### Requirement: Function variables are bound once
A variable of function type SHALL get its value where it is declared. Any
later assignment to it SHALL be rejected. A function literal can then never
call itself, so recursion, whose depth limit differs between Go and the
browser, cannot occur.

#### Scenario: Reassignment rejected
- **WHEN** a function literal declares `f := func() int { return 0 }` and later assigns `f = func() int { return 1 }`
- **THEN** the expression is rejected and the message names `f`

### Requirement: Unspecified evaluation order is rejected
Go does not define whether a variable is read before or after a function call
in the same expression that changes it. An expression SHALL be rejected when
it reads a variable that a nested function literal assigns and also calls a
function value, unless the read is part of that call's own callee or
arguments. The same SHALL hold for an integer division or remainder, which
can panic, next to such a call. Calls that follow one another SHALL run left
to right on both sides.

#### Scenario: Read next to a call that changes the variable
- **WHEN** a function literal declares `a := 1` and `f := func() int { a = 10; return 0 }` and returns `a + f()`
- **THEN** the expression is rejected and the message names `a`

#### Scenario: Division next to a call
- **WHEN** a function literal returns `10/d + bump()`, where `bump` is a local function that sets a signal
- **THEN** the expression is rejected

#### Scenario: Read in a separate statement
- **WHEN** a function literal declares `total := 0`, calls a nested literal that runs `total += 5` as its own statement, and then returns `total`
- **THEN** the expression is accepted and both sides return `5`

#### Scenario: Two calls in one expression
- **WHEN** `first() + second()` is evaluated, where each function appends its name to a local string
- **THEN** both sides record `first` before `second`

### Requirement: Statements in function literals
The body of a function literal SHALL accept: variable declaration with `:=`
or `var`, assignment with `=`, `+=`, `-=`, `*=`, `/=`, `%=`, `++` and `--`,
`if` with optional initializer and `else`, `for` in its three forms (no
clauses, condition only, and initializer, condition and post statement),
`break`, `continue`, `return`, nested blocks and call statements. A `var`
without a value SHALL start at the type's zero value.

#### Scenario: Loop with early exit
- **WHEN** a function literal sums `i` for `i := 0; i < n; i++`, skips odd `i` with `continue` and stops with `break` above 100, and is called with `n = 10`
- **THEN** both sides return `20`

#### Scenario: Zero value
- **WHEN** a function literal declares `var s string` and `var f float64` and returns `len(s)` plus a comparison `f == 0`
- **THEN** both sides see the empty string and `0`

#### Scenario: Shadowing with self reference
- **WHEN** a function literal declares `x := 1` and, in a nested block, `x := x + 1`, then returns the outer `x`
- **THEN** both sides return `1`

#### Scenario: Function literal made inside a loop
- **WHEN** a function literal returns, from inside the second iteration of `for i := 0; i < 3; i++`, a nested literal that reads `i`, and that literal is called afterwards
- **THEN** both sides see `1`

### Requirement: Everything else is rejected
Any type, operator, statement, call or name outside this specification SHALL
be rejected before any JavaScript is produced. This includes slices, arrays,
maps, structs, pointers, interfaces, channels, other integer and float types,
bit operators on non-constant values, `switch`, `range`, `defer`, `go`,
labels, `goto`, multiple assignment, multiple results, and calls to any
function or method not named in this specification.

#### Scenario: Unsupported type
- **WHEN** the expression is `len(items)` with `items` of type `[]string`
- **THEN** the expression is rejected

#### Scenario: Unsupported call
- **WHEN** the expression is `strings.ToUpper(name)`
- **THEN** the expression is rejected

#### Scenario: Unsupported statement
- **WHEN** a function literal contains a `switch` statement
- **THEN** the expression is rejected
