# reactive-expressions Specification

## Purpose

Defines the subset of Go that may appear in a reactive expression, what each
construct means, and the guarantee that evaluating it on the server and in the
browser gives the same result.

## Requirements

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
`float64` and `string`, the composite value types, `rx.Signal[T]` where `T`
is one of these, and function literals whose parameters and result use
these types. A named type SHALL be accepted and behave as its underlying
type. `int` SHALL be 64 bits wide.

#### Scenario: Every scalar type in one expression
- **WHEN** an expression uses a `bool`, an `int`, a `float64` and a `string` value
- **THEN** the expression is accepted

#### Scenario: Named type
- **WHEN** an expression adds two values of `type Celsius float64`
- **THEN** the expression is accepted and the result equals the `float64` sum

#### Scenario: Unexported field
- **WHEN** an expression uses a struct with an unexported field
- **THEN** the expression is rejected and the message names the field and the struct type

### Requirement: Constant expressions
A constant expression SHALL be evaluated with Go's constant rules before
translation, and both sides SHALL see only its resulting value. This holds
for any operator Go allows in a constant expression, including operators that
are otherwise outside the vocabulary. A constant whose value depends on the
target the server is built for is the exception: where the browser would hold
its value the expression SHALL be refused (capability
`expression-translation`, "A constant of the build target is refused where its
JavaScript is kept").

#### Scenario: Integer constant division
- **WHEN** the expression is `7 / 2`
- **THEN** both sides return the `int` value `3`

#### Scenario: Operator allowed only in constants
- **WHEN** the expression is `n + 1<<40` with `n` of type `int`
- **THEN** the expression is accepted and both sides add `1099511627776` to `n`

#### Scenario: Named constant
- **WHEN** an expression uses a constant declared outside the expression whose value is the same on every target
- **THEN** both sides use the constant's value

#### Scenario: A constant of the build target
- **WHEN** an expression that reads state also reads `runtime.GOOS`
- **THEN** it is refused (`internal/templgen` `TestTargetConstantReactive`)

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
`If(cond, a, b)` SHALL return `a` when `cond` is true and `b` otherwise.
Both `a` and `b` SHALL be evaluated on both sides, whatever `cond` is.

#### Scenario: Choosing a value
- **WHEN** `If(open, "shown", "hidden")` is evaluated with `open = false`
- **THEN** both sides return `"hidden"`

#### Scenario: Unused branch still evaluated
- **WHEN** `If(n != 0, 10/n, 0)` is evaluated with `n = 0`
- **THEN** both sides panic with `runtime error: integer divide by zero`

### Requirement: Signals
`Get` on a `Signal[T]` SHALL return the signal's current value. `Set`
SHALL replace it, and a later `Get` in the same evaluation SHALL return the
new value. `Peek` on a `Signal[T]` and on a `Computed[T]` SHALL return the
same value as `Get`: on the server the current value, also after a `Set` and
for a derived value; in the browser the value `Get` reads, an optimistic
layer included, as an untracked read, so that the effect, derived value or
block that runs it subscribes nothing. An expression that reads state only
through `Peek` SHALL NOT be reactive. Only the signal `Peek` is called on is
read untracked: its receiver is evaluated as any expression, so that what it
reads on the way (`opts.Value.Peek() + label.Get()`, an index
`rows[count.Get()].Peek()`) is read and followed as `Get` reads it. `Peek`
through a pointer SHALL be refused as `Get` is.

#### Scenario: Increment handler
- **WHEN** `func() { count.Set(count.Get() + 1) }` is called once with `count` holding `41`
- **THEN** `count` holds `42` on both sides

#### Scenario: Read after write
- **WHEN** `func() int { count.Set(5); return count.Get() }` is called
- **THEN** both sides return `5`

#### Scenario: Peek on the server
- **WHEN** `count := State(ctx, 41)` is peeked, set to `42` and peeked again, and `total := Derived(ctx, count.Get()*2)` is peeked
- **THEN** `Peek()` gives `41`, then what `Get()` gives (`42`), and `84` for the derived value (`rx` `TestPeekReadsAsGet`)

#### Scenario: Peek is translated untracked
- **WHEN** `label.Set(label.Peek() + "!")` in a handler, `count.Set(v + count.Peek())` in an `Effect`'s function, `total.Peek() + n` as a derived value's expression, and `count.Get() + count.Peek()` are translated
- **THEN** each peek is `$.peek(...)`, and the expression is reactive only for the last, which also reads with `Get` (`internal/transpile` `TestPeek`)

#### Scenario: A peeked receiver
- **WHEN** `opts.Value.Peek() + label.Get()` is translated, `opts` being a struct that holds the signal `Value`
- **THEN** the translation is `(opts_Value, label) => ($.peek(opts_Value) + label.get())` and the expression is reactive, because of `label` (`internal/transpile` `TestPeek`, `peekReceiver`, `testdata/api/peek.go`)

#### Scenario: A receiver the translation cannot capture
- **WHEN** `peekRows[count.Get()].Peek()` is translated with `peekRows` a `[]rx.Signal[int]`
- **THEN** it is rejected with `indexing a []rx.Signal[int] is not supported in a reactive expression`, as the index of any such slice is (`internal/transpile` `TestRejected`, `testdata/rejected/paths.go`)

#### Scenario: An effect that peeks
- **WHEN** an effect reads `followed.get()` and `$.peek(peeked)`, and `peeked` changes, then `followed` changes
- **THEN** the effect does not run for the first change and runs for the second (`browser/test/expr.peek.test.mjs`: `an effect that peeks does not run again for the peeked signal`)

#### Scenario: A derived value that is peeked
- **WHEN** an effect peeks a computed value whose signal then changes
- **THEN** the effect does not run again, and a later peek reads the new value (`browser/test/expr.peek.test.mjs`: `a computed is peeked as it is read, without subscribing`)

#### Scenario: Peek under an optimistic layer
- **WHEN** a signal holding `false` has an optimistic layer of `true`
- **THEN** `$.peek` reads what `get` reads, `true` (`browser/test/expr.peek.test.mjs`: `peek reads what get reads under an optimistic layer`)

#### Scenario: Peek through a pointer
- **WHEN** `popts.Value.Peek()` is translated with `popts` a pointer to a struct that holds the signal `Value`
- **THEN** it is rejected as `popts.Value.Get()` is, with `reading popts.Value through a pointer is not supported in a reactive expression; pass the struct by value, or the field itself as a parameter` (`internal/transpile` `TestRejected`, `testdata/rejected/paths.go`)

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
the expression `switch`, `break`, `continue`, `return`, nested blocks and
call statements. A `var` without a value SHALL start at the type's zero
value.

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
be rejected before any JavaScript is produced. This includes arrays, maps,
pointers, interfaces, channels, embedded fields, struct tags, other numeric
types, non-constant bit operators, slice changes, the type switch,
`fallthrough`, `defer`, `go`, labels, `goto`, multiple assignment, multiple
results, and calls not named in this specification. The message for
`fallthrough` and for a type switch SHALL give the rewrite.

#### Scenario: Unsupported type
- **WHEN** the expression is `len(items)` with `items` of type `map[string]int`
- **THEN** the expression is rejected

#### Scenario: Unsupported call
- **WHEN** the expression is `strings.ToUpper(name)`
- **THEN** the expression is rejected

#### Scenario: Unsupported statement
- **WHEN** a function literal contains a `defer` statement
- **THEN** the expression is rejected

#### Scenario: Fallthrough
- **WHEN** a case of a `switch` ends with `fallthrough`
- **THEN** the expression is rejected, and the message names `fallthrough` and suggests repeating the statements or one case with several values

#### Scenario: Type switch
- **WHEN** a function literal contains `switch v.(type)`
- **THEN** the expression is rejected, and the message names the type switch and suggests a switch on a value

### Requirement: Text form of values
Every scalar value SHALL have one text form, identical on server and browser,
used wherever a value is shown. An `int` is written in decimal, a `bool` as
`true` or `false`, a `string` as itself. A `float64` is written as JavaScript
writes a number: the shortest digits that read back as the same value,
exponent notation from `1e21` upward and below `1e-6`, and `NaN`, `Infinity`,
`-Infinity`; negative zero is written `0`. `Format(v)` SHALL return the text
form in server code.

#### Scenario: Float without exponent
- **WHEN** the text form of the `float64` value `0.000001` is taken on both sides
- **THEN** both give `0.000001`

#### Scenario: Float with exponent
- **WHEN** the text form of `1e21` and of `1.5e-7` is taken on both sides
- **THEN** both give `1e+21` and `1.5e-7`

#### Scenario: Special values
- **WHEN** the text form of not-a-number, negative infinity and negative zero is taken on both sides
- **THEN** both give `NaN`, `-Infinity` and `0`

#### Scenario: Large integer
- **WHEN** the text form of the `int` value `9007199254740993` is taken on both sides
- **THEN** both give `9007199254740993`

### Requirement: Event parameter
A function literal that is the whole reactive expression SHALL be allowed one
parameter of type `Event`. The event SHALL be a snapshot taken when the event
fired. `Value()` SHALL return the value of the element the handler is
attached to as a `string`, `Checked()` its checked state as a `bool`, and
`Key()` the key of a keyboard event as a `string`, each empty or false when
the element or event has none. An `Event` SHALL NOT be accepted anywhere
else.

#### Scenario: Value of an input
- **WHEN** `func(e Event) { name.Set(e.Value()) }` runs for an input holding `héllo`
- **THEN** `name` holds `héllo`

#### Scenario: Event stored in a variable of a nested literal
- **WHEN** a nested function literal declares a parameter of type `Event`
- **THEN** the expression is rejected

### Requirement: Vocabulary package
The names of the reactive vocabulary SHALL live in package `github.com/yspoof/templstack/rx`:
signals are created with `State` and have the type `Signal[T]`, the
conditional helper is `If`, the event type is `Event`, the text form
function is `Format`, and the integer parser is `ParseInt` with its result
type `ParsedInt`. Each name SHALL be usable without the package prefix
through `import . "github.com/yspoof/templstack/rx"` and with it through the ordinary import, with
the same meaning.

#### Scenario: With and without prefix
- **WHEN** one expression is written as `If(open.Get(), "a", "b")` with the dot import and another as `rx.If(open.Get(), "a", "b")` with the ordinary import
- **THEN** both are accepted and both sides give the same result for each

#### Scenario: Parser without prefix
- **WHEN** an expression is written as `ParseInt(s).Value` with the dot import
- **THEN** it is accepted and both sides give the same result as `rx.ParseInt(s).Value`

### Requirement: Composite value types
A struct whose fields are all exported, not embedded, without tags and of
value types SHALL be a value type, and so SHALL a slice of a value type,
nested in any combination. A `var` of such a type without a value SHALL hold
the zero struct or an empty slice.

#### Scenario: Nested struct and slice
- **WHEN** an expression uses a struct with a string field, a slice field and a nested struct field
- **THEN** the expression is accepted

#### Scenario: Zero struct
- **WHEN** a function literal declares `var p Person` and returns it
- **THEN** both sides return the struct with every field at its zero value

### Requirement: Struct value semantics
Assigning, passing, returning, capturing a struct, storing it in a composite
literal and reading it from or writing it to a signal SHALL behave as a copy,
deep through nested structs. A slice inside a struct SHALL be shared by the
copies, as in Go.

#### Scenario: Change through a copy
- **WHEN** a handler runs `p := profile.Get(); p.Name = "x"` and reads `profile.Get().Name`
- **THEN** both sides read the old name, and after `profile.Set(p)` the signal holds `x`

#### Scenario: Copy shares the slice
- **WHEN** `q := p; q.Name = "x"` is followed by `return q.Tags`
- **THEN** both sides return the elements of `p.Tags`

### Requirement: Struct fields and literals
A field SHALL be readable on any struct value. A field of a struct variable
declared inside the expression SHALL be assignable with `=`, the arithmetic
assignment operators, `++` and `--`, also through nested struct fields.
Struct literals SHALL be accepted with keys or by position; a field left out
SHALL hold its zero value.

#### Scenario: Nested field assignment
- **WHEN** a function literal runs `p.Home.City = "Rio"` on its parameter `p` and returns `p`
- **THEN** both sides return the struct with the new city and every other field unchanged

#### Scenario: Keyed literal
- **WHEN** the expression is `Person{Age: age, Name: name}`
- **THEN** both sides return the struct with those fields and empty tags

### Requirement: Slices
A slice SHALL be read-only inside a reactive expression. Slice literals,
`len`, indexing to read and `range` loops SHALL be accepted. A nil slice and
an empty slice SHALL behave alike; comparing a slice with `nil` SHALL be
rejected. An index out of range SHALL panic with Go's message, for example
`runtime error: index out of range [5] with length 3`, and for a negative
index `runtime error: index out of range [-1]`.

#### Scenario: Index out of range
- **WHEN** `s[i]` is evaluated with `s` of length 3 and `i = 5`
- **THEN** both sides panic with `runtime error: index out of range [5] with length 3`

#### Scenario: Negative index
- **WHEN** `s[i]` is evaluated with `i = -1`
- **THEN** both sides panic with `runtime error: index out of range [-1]`

#### Scenario: Element assignment rejected
- **WHEN** a function literal contains `s[0] = 1`
- **THEN** the expression is rejected

#### Scenario: Builtin append rejected
- **WHEN** a function literal contains `append(s, 1)`
- **THEN** the expression is rejected

### Requirement: Range loops over slices
A function literal SHALL accept `for i, v := range s`, `for _, v := range s`,
`for i := range s` and `for range s` over a slice. The slice SHALL be
evaluated once. Each iteration SHALL have its own `i` and `v`, `v` being a
copy of the element. `break` and `continue` SHALL work as in the other loops.

#### Scenario: Field sum
- **WHEN** a function literal sums `p.X` over `for _, p := range points`
- **THEN** both sides return the same `float64`

#### Scenario: Element unchanged
- **WHEN** the loop body assigns `p.X = 99` to its value `p` and the function returns the slice
- **THEN** both sides return the slice unchanged

### Requirement: Slice helpers
`rx.Append(s, values...)` SHALL return a new slice holding the elements of
`s` followed by the values. `rx.With(s, i, v)` SHALL return a new slice equal
to `s` except that element `i` is `v`. `rx.Without(s, i)` SHALL return a new
slice without element `i`. Each result SHALL share nothing with its input.
`rx.With` and `rx.Without` SHALL panic with the message of `s[i]` when `i` is
out of range.

#### Scenario: Append to a signal
- **WHEN** a handler runs `items.Set(rx.Append(items.Get(), v))`
- **THEN** both sides hold the old elements followed by `v`

#### Scenario: Remove out of range
- **WHEN** `rx.Without(s, 3)` is evaluated with `s` of length 3
- **THEN** both sides panic with `runtime error: index out of range [3] with length 3`

### Requirement: Struct equality
`==` and `!=` SHALL compare two structs that contain no slice, at any depth,
field by field, each field with its own `==`. A not-a-number field SHALL make
the structs unequal, and negative zero SHALL equal zero.

#### Scenario: Not-a-number field
- **WHEN** `a == a` is evaluated with `a.X` not-a-number
- **THEN** both sides return `false`

### Requirement: Panicking operations are ordered
A slice index, an integer division or remainder, `rx.With`, `rx.Without` and
calls can panic or change state. Go's compiler moves every call of a
function or method ahead of the rest of its expression with its arguments,
nested calls ahead of the other arguments, and `&&` and `||` like calls. An
index or division beside such a call or operator SHALL be rejected when the
order differs from JavaScript's; indexes and divisions side by side SHALL be
accepted.

#### Scenario: Two indexes side by side
- **WHEN** `s[i] + s[j]` is evaluated with `s` of length 1, `i = 5` and `j = 7`
- **THEN** both sides panic with `runtime error: index out of range [5] with length 1`

#### Scenario: Index before a call holding an index
- **WHEN** a function literal returns `b[j] + rx.If(c, a[i], 0)`
- **THEN** the expression is rejected

#### Scenario: Call holding an index comes first
- **WHEN** `rx.If(c, s[i], 0) + s[j]` is evaluated with both indexes out of range
- **THEN** both sides panic with the message of `s[i]`

#### Scenario: Index next to a call
- **WHEN** a function literal returns `s[5] + bump()`, where `bump` is a local function
- **THEN** the expression is rejected

#### Scenario: Index beside a division
- **WHEN** `s[i] + 10/d` is evaluated with `s` empty, `i = 0` and `d = 0`
- **THEN** both sides panic with `runtime error: index out of range [0] with length 0`

#### Scenario: Division beside a call
- **WHEN** a function literal returns `10/d + rx.If(c, a[i], 0)`
- **THEN** the expression is rejected

#### Scenario: Index beside a logical operator
- **WHEN** a function literal returns `(s[j] > 0) == (ok && t[i] > 0)`
- **THEN** the expression is rejected

### Requirement: Derived values
A `rx.Computed[T]` with `T` a value type SHALL be accepted wherever a signal
is, and `Get` SHALL return its value. Assigning to a variable that holds one
SHALL be rejected with a message saying that a derived value is read-only.

#### Scenario: Read beside a signal
- **WHEN** a handler runs `count.Set(count.Get() + total.Get())` with `total` a derived value
- **THEN** both sides add the derived value to the signal

#### Scenario: Assignment rejected
- **WHEN** a function literal assigns to a variable of type `rx.Computed[int]`
- **THEN** the expression is rejected and the message says the value is read-only

### Requirement: Procedure state
`p.Pending()` and `p.Failed()` on a procedure SHALL be accepted in any
reactive expression, including a reactive value outside a handler. They
SHALL read the procedure's state without waiting and SHALL NOT make a
handler asynchronous. On the server `Pending` SHALL return false and
`Failed` the empty string.

#### Scenario: Pending in a reactive value
- **WHEN** the reactive value is `save.Pending()`
- **THEN** the expression is accepted and reads the state of `save`

#### Scenario: State read in a handler
- **WHEN** a handler reads `fail.Pending()` and `fail.Failed()` and calls no procedure
- **THEN** the handler is not asynchronous

### Requirement: Derived values in expressions
A value returned by `Derived` over a scalar type SHALL be accepted as a
capture, and `Get()` on it SHALL return its current value. It SHALL have no
`Set`. The expression given to `Derived` SHALL follow the vocabulary of a
reactive value: it MAY read signals and derived values and SHALL NOT call a
procedure.

#### Scenario: Derived value read
- **WHEN** `total.Get() * 2` is translated with `total` a derived `float64`
- **THEN** the expression is accepted and both sides return twice the derived value

#### Scenario: Procedure call in a derived expression
- **WHEN** `Derived(ctx, double.Call(n.Get()))` is generated
- **THEN** the expression is rejected

### Requirement: Value parameter of an effect function
A function literal that is the second argument of `Effect` SHALL be allowed
one parameter, whose type SHALL be the type of the first argument. It MAY
call procedures as a handler does. A value parameter on any other root
function literal SHALL still be rejected.

#### Scenario: Effect function
- **WHEN** `Effect(query.Get(), func(q string) { hits.Set(search.Call(q)) })` is generated
- **THEN** both arguments are accepted

#### Scenario: Wrong parameter type
- **WHEN** the first argument is a `string` and the function takes an `int`
- **THEN** generation fails with an error at the function

#### Scenario: Value parameter in a handler
- **WHEN** a click handler is written as `func(n int) { ... }`
- **THEN** the expression is rejected

### Requirement: Watched expression of an effect
The first argument of `Effect` SHALL be a reactive value of a scalar type,
with the same rules as the argument of a reactive text: it SHALL NOT call a
procedure.

#### Scenario: Procedure call watched
- **WHEN** the first argument of `Effect` is `search.Call(q.Get())`
- **THEN** the expression is rejected

### Requirement: Pending and failure state in expressions
`Pending()` on a procedure or a shard SHALL be accepted in any reactive
expression and give a `bool`; `Failed()` SHALL be accepted likewise and give a
`string`. Neither SHALL count as a procedure call. On the server they SHALL
give `false` and the empty string.

#### Scenario: Reactive attribute reads pending
- **WHEN** `Attr("disabled", save.Pending())` is generated
- **THEN** the expression is accepted and the server writes no `disabled` attribute

#### Scenario: Reactive text reads failure
- **WHEN** `@Text(save.Failed())` is rendered on the server
- **THEN** it writes the empty string

#### Scenario: Shard state in a reactive attribute
- **WHEN** `Attr("disabled", results.Pending())` is generated with `results` a `ui.Shard1`
- **THEN** the expression is accepted and the server writes no `disabled` attribute

#### Scenario: Shard state read in a handler
- **WHEN** a handler reads `results.Failed()` and calls no procedure
- **THEN** the handler is not asynchronous

### Requirement: Procedure calls in handlers
A function literal that is the whole reactive expression SHALL be allowed to
call `Call` on a procedure, in a statement of its own body or inside an
expression there. A procedure SHALL be accepted as a capture. A procedure
call inside a nested function literal, or outside a handler, SHALL be
rejected. The rules for unspecified evaluation order SHALL treat a procedure
call like a call of a function value.

#### Scenario: Call in a handler
- **WHEN** `func() { count.Set(double.Call(count.Get())) }` is translated
- **THEN** the translation is accepted and waits for the result before setting the signal

#### Scenario: Call in a reactive value
- **WHEN** `$(double.Call(n.Get()))` is used as a reactive value
- **THEN** the expression is rejected

#### Scenario: Division next to a call
- **WHEN** a handler computes `10/d + double.Call(d)`
- **THEN** the expression is rejected

### Requirement: Navigation calls in handlers
`ui.Go(to)`, `ui.Replace(to)` and `ui.Back()` SHALL be accepted in a function
literal that is a whole event handler or the apply function of `Effect`,
including function literals nested in it. `Go` SHALL add a history entry,
`Replace` SHALL replace the current one, and `Back` SHALL go one entry back.
Each SHALL start the navigation and return; statements after the call SHALL
run.

#### Scenario: Navigation in a click handler
- **WHEN** `on.Click(func() { ui.Go("/posts/" + id.Get()) })` is generated
- **THEN** the expression is accepted and a click goes to `/posts/` followed by the signal's value

#### Scenario: Navigation in an effect
- **WHEN** `Effect(done.Get(), func(d bool) { if d { ui.Replace("/done") } })` is generated
- **THEN** both arguments are accepted

#### Scenario: Back
- **WHEN** a handler runs `ui.Back()`
- **THEN** the browser goes one history entry back

### Requirement: Navigation calls are refused in reactive values
Any other reactive expression that holds `ui.Go`, `ui.Replace` or `ui.Back`
SHALL be rejected with the message "navigating outside a handler". The
argument of `Go` and `Replace` SHALL be a `string`.

#### Scenario: Navigation in a reactive value
- **WHEN** `ui.Go("/x")` is used inside `$( ... )` or a reactive text or attribute
- **THEN** the expression is rejected with "navigating outside a handler"

### Requirement: Destinations of navigation calls
An external URL SHALL be accepted as the argument of `ui.Go` or `ui.Replace`
only as a constant that passes the destination rule's form; any other
argument SHALL be treated as a path, and the browser SHALL refuse a value that
is not one, with one console error.

#### Scenario: Constant external URL
- **WHEN** a handler runs `ui.Go("https://pay.example/checkout")`
- **THEN** the expression is accepted

#### Scenario: Constant that is refused
- **WHEN** a handler runs `ui.Go("//evil.example")` or `ui.Go("javascript:alert(1)")`
- **THEN** the expression is rejected and the message names the destination

#### Scenario: Dynamic external value
- **WHEN** a handler runs `ui.Go(target.Get())` and `target` holds `https://evil.example`
- **THEN** the browser navigates nowhere and logs one console error

### Requirement: Navigation calls on the server
`ui.Go`, `ui.Replace` and `ui.Back` called in server code SHALL panic with a
message that names the function.

#### Scenario: Call on the server
- **WHEN** server code calls `ui.Go("/x")`
- **THEN** it panics and the message names `ui.Go`

### Requirement: Refreshing a shard in a handler
`x.Refresh()`, with `x` a shard declared outside the expression in this
package or written `pkg.Name`, SHALL be allowed as a statement in an event
handler and in an `Effect` function, nested function literals included, and
SHALL NOT be awaited. Anywhere else it SHALL be rejected with a message that
says a shard is refreshed only in a handler.

#### Scenario: In a handler
- **WHEN** a handler is written `func() { results.Refresh() }`
- **THEN** it translates, and running it in the browser renders the shard's instances again

#### Scenario: In an effect function
- **WHEN** an `Effect` function runs `results.Refresh()` when its value changes
- **THEN** it translates and is not asynchronous because of the call

#### Scenario: Outside a handler
- **WHEN** a reactive text is written `{ results.Refresh() }` or a derived value calls it
- **THEN** the expression is rejected with "refreshing a shard outside a handler"

### Requirement: Optimistic values in handlers
`x.SetOptimistic(v)`, with `x` a signal and `v` of its type, SHALL be
allowed as a statement in the root function literal of an event handler, a
trigger and an `Effect` function: a root literal without a result. In a
nested function literal, in a root literal with a result or anywhere else
it SHALL be rejected with "setting an optimistic value outside a handler".

#### Scenario: In a handler
- **WHEN** a handler is written `func() { done.SetOptimistic(true); done.Set(toggle.Call(id)) }`
- **THEN** it translates

#### Scenario: In a reactive text
- **WHEN** a reactive text calls `done.SetOptimistic(true)`
- **THEN** the expression is rejected with "setting an optimistic value outside a handler"

#### Scenario: In a nested literal
- **WHEN** a handler calls `done.SetOptimistic(true)` inside a nested function literal
- **THEN** the expression is rejected with "setting an optimistic value outside a handler"

#### Scenario: In a derived value
- **WHEN** a function literal with a result calls `done.SetOptimistic(true)`
- **THEN** the expression is rejected with "setting an optimistic value outside a handler"

### Requirement: Optimistic values on the server
`SetOptimistic` on a signal on the server SHALL panic with a message that
names `SetOptimistic` and says it runs in the browser only, and SHALL NOT
change the signal.

#### Scenario: Called in a render
- **WHEN** server code calls `done.SetOptimistic(true)` on a signal holding `false`
- **THEN** it panics, the message names `SetOptimistic`, and the signal still holds `false`

### Requirement: Calls of package functions
A reactive expression, a handler and a called function SHALL be allowed to
call a function declared at package level in the same package, by name, and
an exported function of another package of the same module, by its
qualified name. Both sides SHALL run the same function body and give the
same outcome. The call SHALL be reactive only through its arguments.

#### Scenario: Shared total
- **WHEN** `lineTotal(price.Get(), qty.Get())` is evaluated with `func lineTotal(cents, milli int) int { return (cents*milli + 500) / 1000 }`, `price = 1999` and `qty = 1500`
- **THEN** both sides return `2999`

#### Scenario: Function calling another function
- **WHEN** an expression calls `total(lines)`, and `total` calls `lineTotal` for each line in a range loop
- **THEN** both sides return the same `int`

#### Scenario: Panic inside the function
- **WHEN** an expression calls `perUnit(a, n)` with `func perUnit(a, n int) int { return a / n }` and `n = 0`
- **THEN** both sides panic with `runtime error: integer divide by zero`

#### Scenario: Same function in two expressions
- **WHEN** one template has two expressions that call `lineTotal`
- **THEN** both are accepted, and the page shows the Go result of each in the browser after a change of their signals

### Requirement: Signature of a called function
A called function SHALL have no receiver, no type parameters, no variadic
parameter, exactly one unnamed result, and parameters and a result of
value types: `bool`, `int`, `float64`, `string`, the composite value types
and named types of these. Any other function SHALL be rejected at the call,
with a message that names the function and the reason.

#### Scenario: Generic function
- **WHEN** an expression calls `pick[T any](a, b T) T`
- **THEN** the expression is rejected and the message names `pick` and its type parameters

#### Scenario: Signal parameter
- **WHEN** an expression calls `func show(s rx.Signal[int]) int`
- **THEN** the expression is rejected and the message names `show` and the parameter type

#### Scenario: Two results
- **WHEN** an expression calls `func split(n int) (int, int)`
- **THEN** the expression is rejected and the message names `split`

#### Scenario: Variadic function
- **WHEN** an expression calls `func sum(xs ...int) int`
- **THEN** the expression is rejected and the message names `sum`

#### Scenario: Method
- **WHEN** an expression calls `order.Total()` with `Total` a method of a type of the package
- **THEN** the expression is rejected and the message names `order.Total`

#### Scenario: Method expression
- **WHEN** an expression calls `Order.Total(order)` with `Total` a method of `Order`
- **THEN** the expression is rejected and the message names `Order.Total`

#### Scenario: Named types
- **WHEN** an expression calls `func withTax(c Cents, percent int) Cents` with `type Cents int`
- **THEN** both sides return the same `Cents`

### Requirement: Called functions are built the same on every platform
A called function SHALL be rejected when its file holds a build constraint
line or has a `GOOS` or `GOARCH` suffix in its name, because the server may
be built with another file than the one translated. The message SHALL name
the function and the file.

#### Scenario: Function in a platform file
- **WHEN** an expression calls `rate`, declared in `money_linux.go`
- **THEN** the expression is rejected and the message names `rate` and `money_linux.go`

#### Scenario: Function under a build tag
- **WHEN** an expression calls `rate`, declared in a file that starts with `//go:build prod`
- **THEN** the expression is rejected and the message names `rate`

### Requirement: A called function reads only its parameters
The body of a called function SHALL be rejected when it reads, assigns or
uses a package-level variable of any package, or calls a procedure, a stream, a shard's
`Refresh`, `ui.Go`, `ui.Replace`, `ui.Back`, `Dispatch`, `SetOptimistic` or
an element reference. Its body SHALL otherwise accept what a function
literal body accepts. Constants of the package SHALL be accepted.

#### Scenario: Package variable
- **WHEN** a called function reads `var rate = 3` of the package
- **THEN** the expression is rejected and the message names `rate` and the function

#### Scenario: Navigation inside a function
- **WHEN** a handler calls `leave()` with `func leave() bool { ui.Go("/a"); return true }`
- **THEN** the expression is rejected and the message names the function

#### Scenario: Procedure state inside a function
- **WHEN** a called function reads `save.Pending()` with `save` a package-level procedure
- **THEN** the expression is rejected and the message names `save` and the function

#### Scenario: Package constant
- **WHEN** a called function returns `n * scale` with `const scale = 100`
- **THEN** both sides return the same `int`

### Requirement: Called functions are not recursive
A call that leads back to a function already on the chain of calls, directly
or through other functions, SHALL be rejected, with a message that names the
functions of the cycle. The depth of calls is then limited by the number of
functions in the source.

#### Scenario: Direct recursion
- **WHEN** an expression calls `fact(n)` and `fact` calls `fact`
- **THEN** the expression is rejected and the message names `fact`

#### Scenario: Recursion through another function
- **WHEN** `even` calls `odd` and `odd` calls `even`, and an expression calls `even(n)`
- **THEN** the expression is rejected, the message names `even` and `odd`, and the translator returns without crashing

### Requirement: Float products in called functions
In the body of a called function, a multiplication of two `float64` values
that is not a constant SHALL be the whole argument of an explicit conversion
`float64(...)`, or of a conversion to a named float type, and SHALL be
rejected otherwise; `*=` on a `float64` SHALL be rejected. The conversion
keeps Go from fusing the product with an addition, which the browser never
does.

#### Scenario: Product without conversion
- **WHEN** a called function returns `a*b + c` with `float64` values
- **THEN** the expression is rejected and the message asks for `float64(a*b)`

#### Scenario: Compound multiplication
- **WHEN** a called function runs `x *= y` with `float64` values
- **THEN** the expression is rejected and the message asks for `x = float64(x*y)`

#### Scenario: Product with conversion
- **WHEN** a called function returns `float64(a*b) + c` with `a = 0.1`, `b = 10` and `c = -1`
- **THEN** both sides return the same 64 bits

### Requirement: Prefix, suffix and substring tests
`strings.HasPrefix`, `strings.HasSuffix` and `strings.Contains` SHALL give
Go's result on both sides. `strings.Index` SHALL return the offset of the
first match in UTF-8 bytes, `0` for an empty substring and `-1` when there
is none.

#### Scenario: Prefix outside the basic plane
- **WHEN** `strings.HasPrefix(s, p)` is evaluated with `s = "😀a"` and `p = "😀"`
- **THEN** both sides return `true`

#### Scenario: Offset in bytes
- **WHEN** `strings.Index(s, ",")` is evaluated with `s = "é😀,5"`
- **THEN** both sides return `6`

#### Scenario: Empty substring
- **WHEN** `strings.Index(s, "")` and `strings.Contains(s, "")` are evaluated with `s = "abc"`
- **THEN** both sides return `0` and `true`

#### Scenario: No match
- **WHEN** `strings.Index(s, "x")` is evaluated with `s = "😀"`
- **THEN** both sides return `-1`

### Requirement: Replacing, splitting and joining strings
`strings.ReplaceAll`, `strings.Split` and `strings.Join` SHALL give Go's
result on both sides. With an empty `old` or separator, Go's rule SHALL hold:
the string is cut between Unicode code points, never inside one. The
replacement text SHALL be inserted as it is, with no pattern characters.

#### Scenario: Replacement holding a dollar sign
- **WHEN** `strings.ReplaceAll(s, "a", "$&$&")` is evaluated with `s = "a"`
- **THEN** both sides return `"$&$&"`

#### Scenario: Empty old string
- **WHEN** `strings.ReplaceAll(s, "", "-")` is evaluated with `s = "a😀"` and with `s = ""`
- **THEN** both sides return `"-a-😀-"` and `"-"`

#### Scenario: Empty separator
- **WHEN** `strings.Split(s, "")` is evaluated with `s = "é😀"`
- **THEN** both sides return `["é", "😀"]`

#### Scenario: Split of an empty string
- **WHEN** `strings.Split(s, ",")` is evaluated with `s = ""`
- **THEN** both sides return a slice holding one empty string

#### Scenario: Empty string and empty separator
- **WHEN** `strings.Split(s, "")` is evaluated with `s = ""`
- **THEN** both sides return a slice of length `0`

#### Scenario: Join
- **WHEN** `strings.Join(parts, ".")` is evaluated with `parts = ["1", "", "😀"]`
- **THEN** both sides return `"1..😀"`

#### Scenario: Join of an empty slice
- **WHEN** `strings.Join(parts, ".")` is evaluated with `parts` empty
- **THEN** both sides return `""`

### Requirement: Trimming white space
`strings.TrimSpace` SHALL remove, at both ends, the code points Go counts as
white space: tab, line feed, vertical tab, form feed, carriage return,
space, U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F,
U+205F and U+3000. It SHALL NOT remove U+FEFF.

#### Scenario: Next line removed
- **WHEN** `strings.TrimSpace(s)` is evaluated with `s = "\u0085a　"`
- **THEN** both sides return `"a"`

#### Scenario: Byte order mark kept
- **WHEN** `strings.TrimSpace(s)` is evaluated with `s = "﻿a "`
- **THEN** both sides return `"﻿a"`

### Requirement: Integer to text
`strconv.Itoa(n)` SHALL return `n` in decimal, with a leading `-` for a
negative value, on both sides.

#### Scenario: Most negative value
- **WHEN** `strconv.Itoa(n)` is evaluated with `n = -9223372036854775808`
- **THEN** both sides return `"-9223372036854775808"`

### Requirement: Parsing an integer
`rx.ParseInt(s)` SHALL return an `rx.ParsedInt` whose `OK` is true and
whose `Value` is the number when `s` is one or more ASCII digits, after an
optional `+` or `-`, within the 64-bit range. For any other `s`, including
spaces, underscores, base prefixes and other digits, `OK` SHALL be false
and `Value` `0`. Both sides SHALL agree.

#### Scenario: Signed number with leading zeros
- **WHEN** `rx.ParseInt(s)` is evaluated with `s = "-007"`
- **THEN** both sides return `Value` `-7` and `OK` `true`

#### Scenario: Out of range
- **WHEN** `rx.ParseInt(s)` is evaluated with `s = "9223372036854775808"`
- **THEN** both sides return `Value` `0` and `OK` `false`

#### Scenario: Not a plain number
- **WHEN** `rx.ParseInt(s)` is evaluated with each of `""`, `"+"`, `"-"`, `" 1"`, `"1_000"`, `"0x10"` and `"١"`
- **THEN** both sides return `Value` `0` and `OK` `false`

#### Scenario: Decimal input
- **WHEN** a called function turns `"1.234,56"` into cents with `strings.TrimSpace`, `strings.Split`, `strings.Join` and `rx.ParseInt`
- **THEN** both sides return `123456`

### Requirement: Calls of package functions that can panic are ordered
A call of a package function SHALL count, in the order rule for panicking
operations, as a call that can panic when its body, a literal in it, or a
function it calls holds a slice index, an integer division or remainder
whose divisor is not a constant, `rx.With` or `rx.Without`. Any other call
of a package function SHALL NOT be ordered against an index or a division.

#### Scenario: Division beside a package function that can panic
- **WHEN** a function literal returns `10/d + perUnit(a, n)`, where `perUnit` divides by `n`
- **THEN** the expression is rejected

#### Scenario: Package function that cannot panic
- **WHEN** `10/d + lineTotal(a, b)` is evaluated, where `lineTotal` holds no index and divides only by a constant, with `d = 0`
- **THEN** both sides panic with `runtime error: integer divide by zero`

#### Scenario: Package function that can panic comes first
- **WHEN** `perUnit(a, n) + s[j]` is evaluated with `n = 0` and `j` out of range
- **THEN** both sides panic with `runtime error: integer divide by zero`

### Requirement: Parsing a decimal
`rx.ParseDecimal(s, places)` SHALL return an `rx.ParsedInt` whose `OK` is
true and whose `Value` is the number `s` means times 10^places, when `s`
is a decimal of the grammar below and that product is a whole number. A
number with a part finer than 10^-places SHALL give `OK` false and
`Value` 0. The value is exact: digits are read as digits, never through a
float. Both sides SHALL agree. It is a name of the vocabulary package,
usable without the prefix through the dot import.

#### Scenario: Without prefix
- **WHEN** an expression is written as `ParseDecimal(s, 2).Value` with the dot import
- **THEN** it is accepted and both sides give the same result as `rx.ParseDecimal(s, 2).Value`

#### Scenario: Cents
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with each of `"12"`, `"12.5"`, `".5"`, `"-0.25"` and `"007.50"`
- **THEN** both sides return `OK` `true` and `Value` `1200`, `1250`, `50`, `-25` and `750`

#### Scenario: Exponent
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with each of `"1e3"`, `"1E3"`, `"1e+3"`, `"1.5e1"`, `"125e-2"` and `"1e-2"`
- **THEN** both sides return `OK` `true` and `Value` `100000`, `100000`, `100000`, `1500`, `125` and `1`

#### Scenario: Places by value, not by text
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with `"1.500"` and with `"1.005"`
- **THEN** both sides return `Value` `150` and `OK` `true` for the first, and `Value` `0` and `OK` `false` for the second

#### Scenario: No places
- **WHEN** `rx.ParseDecimal(s, 0)` is evaluated with `"1.0"` and with `"1.5"`
- **THEN** both sides return `Value` `1` and `OK` `true` for the first, and `OK` `false` for the second

#### Scenario: Negative zero
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with `"-0"`
- **THEN** both sides return `Value` `0` and `OK` `true`

### Requirement: Grammar of a decimal
After space, tab, line feed, form feed and carriage return are removed at
both ends, `s` SHALL be an optional `-`; then ASCII digits with an
optional `.` and digits, or a `.` and digits; then optionally `e` or `E`,
an optional `+` or `-`, and digits. This is the text the form decoding
accepts for a `float64` field. Any other text SHALL give `OK` false and
`Value` 0, the empty text included.

#### Scenario: Surrounding space
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with `" 1.5 "` and with `"\t2\n"`
- **THEN** both sides return `OK` `true` and `Value` `150` and `200`

#### Scenario: Not a decimal of the grammar
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with each of `""`, `" "`, `"+1"`, `"5."`, `"."`, `"-"`, `"e3"`, `"1e"`, `"1e+"`, `"Inf"`, `"Infinity"`, `"NaN"`, `"0x10"`, `"0x1p3"`, `"1_000"`, `"1,5"`, `"1 000"`, `"١"` and `" 1"`
- **THEN** both sides return `Value` `0` and `OK` `false` for each

### Requirement: Bounds of a decimal
`rx.ParseDecimal` SHALL give `OK` false and `Value` 0 when `s` is longer
than 64 bytes, when `places` is outside 0 to 18, and when the result is
outside the signed 64-bit range of `int`. A zero number SHALL be `0`
whatever its exponent. It SHALL NOT panic on either side.

#### Scenario: Largest and smallest
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with `"92233720368547758.07"` and with `"-92233720368547758.08"`
- **THEN** both sides return `OK` `true` and `Value` `9223372036854775807` and `-9223372036854775808`

#### Scenario: Out of range
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with `"92233720368547758.08"`, `"1e17"` and `"1e400"`
- **THEN** both sides return `Value` `0` and `OK` `false` for each

#### Scenario: Zero with a large exponent
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with `"0e999999"`
- **THEN** both sides return `Value` `0` and `OK` `true`

#### Scenario: Text too long
- **WHEN** `rx.ParseDecimal(s, 2)` is evaluated with `"1"` followed by 64 zeros and `"e-64"`
- **THEN** both sides return `Value` `0` and `OK` `false`

#### Scenario: Places outside the range
- **WHEN** `rx.ParseDecimal("1", p)` is evaluated with `p` `-1` and with `p` `19`, and `rx.ParseDecimal("9.223372036854775807", 18)` is evaluated
- **THEN** both sides return `OK` `false` for the first two, and `OK` `true` with `Value` `9223372036854775807` for the third

### Requirement: Decimal agrees with the form decoding
Every text that `rx.ParseDecimal` accepts SHALL be accepted by the form
decoding of a `float64` field, which SHALL give the `float64` nearest to
`Value` times 10^-places. Every text the decoding refuses with a field
error SHALL be refused by `rx.ParseDecimal`.

#### Scenario: Same number on both paths
- **WHEN** a form with a `float64` field `Price` is submitted with `Price=0.1` and `rx.ParseDecimal("0.1", 2)` is evaluated
- **THEN** the function gets `0.1` as `Price` and `rx.ParseDecimal` returns `Value` `10` and `OK` `true`

#### Scenario: Exponent on both paths
- **WHEN** a form with a `float64` field `Price` is submitted with `Price=1e3` and `rx.ParseDecimal("1e3", 2)` is evaluated
- **THEN** the function gets `1000` as `Price` and `rx.ParseDecimal` returns `Value` `100000`

#### Scenario: Refused on both paths
- **WHEN** a form with a `float64` field `Price` is submitted with `Price=%2B1` and `rx.ParseDecimal("+1", 2)` is evaluated
- **THEN** the submission has the field error of a number that does not parse, and `rx.ParseDecimal` returns `OK` `false`

### Requirement: Switch statement
A function literal and the body of a called package function SHALL accept
the expression `switch`, with or without a tag and with or without an init
statement the body accepts as a statement. The tag and each case value SHALL
compare as `==` does in an expression, with the same refusals.

#### Scenario: Switch with default in the middle
- **WHEN** a function literal switches on a string `s` with `case "a", "b"`, then `default`, then `case "ab"`, each returning its own number, and is called with every boundary string
- **THEN** both sides return the same number for each input, and `"ab"` picks its case, not `default`

#### Scenario: Tagless switch
- **WHEN** a function literal returns the first non-empty of two strings, or `"none"`, through `switch { case a != "": ...; case b != "": ...; default: ... }`
- **THEN** both sides return the same string for every input

#### Scenario: Switch in a package function
- **WHEN** an expression calls a package function that returns from the cases of a `switch` on an `int`
- **THEN** both sides return the same value

### Requirement: Switch runs as in Go
As in Go, the tag SHALL be evaluated once; the cases SHALL be tried in
source order, the values of a case left to right, and evaluation SHALL stop
at the first match; `default` SHALL run only when no case matches, wherever
it stands; no case SHALL fall through to the next. `break` in a case SHALL
end the switch, also inside a `for`, and `continue` SHALL continue the loop.

#### Scenario: Case values evaluated until the first match
- **WHEN** the tag and the case values are calls of local functions that count their calls, and the second value matches
- **THEN** both sides call the tag function once and the case functions up to the match only

#### Scenario: Break and continue inside a loop
- **WHEN** a `for` loop holds a `switch` whose cases use `break` and `continue`
- **THEN** `break` ends the switch and the loop runs on, `continue` starts the next iteration, and both sides return the same value

### Requirement: Functions of other packages of the module
A function of another package SHALL be callable when that package belongs
to the module whose `go.mod` holds the page package, the function is
exported, declared at package level and not a method. It SHALL follow every
rule of a function of the expression's own package, and it MAY call
functions of its own package and of any other package of the module.

#### Scenario: Input mask of a helper package
- **WHEN** an expression calls `masks.CPF(raw.Get())`, with `masks` a package of the page's module whose `CPF` calls `Digits` of its own package
- **THEN** both sides return the same masked text

#### Scenario: Helper calling a third package
- **WHEN** an expression calls `masks.Phone(s)`, and `Phone` calls `text.Group` of a third package of the module
- **THEN** the expression is accepted and both sides return the same text

#### Scenario: Two page packages share one helper
- **WHEN** two page packages of one module each bind an input through `masks.CPF`
- **THEN** typing digits shows the same masked value on both pages

### Requirement: Calls that stay refused across packages
A call of a function of the standard library other than the mapped ones, of
a package of another module, workspace and nested modules included, or of a
package of the framework other than the mapped calls SHALL be rejected as before,
with the same message. A generic, variadic or recursive function of another
package SHALL be rejected as a local one is.

#### Scenario: Another module
- **WHEN** an expression calls `uuid.NewString()` of a module the application requires
- **THEN** the expression is rejected with `calling uuid.NewString is not supported in a reactive expression`

#### Scenario: Nested module
- **WHEN** an expression calls `inner.Shout(s)`, with `inner` in a directory below the page's module that holds its own `go.mod`
- **THEN** the expression is rejected with `calling inner.Shout is not supported in a reactive expression`

#### Scenario: Recursion in a helper package
- **WHEN** an expression calls `masks.Even`, which calls `masks.Odd`, which calls `masks.Even`
- **THEN** the expression is rejected as recursive, naming both functions qualified

#### Scenario: Package variable of a helper
- **WHEN** an expression calls `masks.Table`, whose body reads a package variable of `masks`
- **THEN** the expression is rejected, naming `masks.Table` and the variable

### Requirement: Functions of other packages only where code runs in the browser
A function of another package SHALL be translated only for a handler, an
explicit reactive construct, or a plain expression that reads state. A plain
expression that reads no state, or in a shard only signal arguments, SHALL be
rendered by the server as before, and its package SHALL NOT be read again.

#### Scenario: Shard reading only its argument
- **WHEN** `templ Cart(total Signal[int])` shows `{ money.Format(total.Get()) }`, with `money` a package of the module
- **THEN** the generated file is the one generated before functions of other packages could be called: the server renders the text

#### Scenario: Text without state
- **WHEN** a page shows `{ money.Title(lang) }` with `lang` a plain parameter
- **THEN** the server renders it and the package `money` is not checked again with its bodies
