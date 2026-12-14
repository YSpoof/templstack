# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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

### Requirement: Everything else is rejected
Any type, operator, statement, call or name outside this specification SHALL
be rejected before any JavaScript is produced. This includes arrays, maps,
pointers, interfaces, channels, embedded fields, struct tags, other numeric
types, non-constant bit operators, slice changes, `switch`, `defer`, `go`,
labels, `goto`, multiple assignment, multiple results, and calls not named
in this specification.

#### Scenario: Unsupported type
- **WHEN** the expression is `len(items)` with `items` of type `map[string]int`
- **THEN** the expression is rejected

#### Scenario: Unsupported call
- **WHEN** the expression is `strings.ToUpper(name)`
- **THEN** the expression is rejected

#### Scenario: Unsupported statement
- **WHEN** a function literal contains a `switch` statement
- **THEN** the expression is rejected
