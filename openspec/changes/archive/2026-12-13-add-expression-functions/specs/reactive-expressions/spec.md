## ADDED Requirements

### Requirement: Calls of package functions
A reactive expression, a handler and a called function SHALL be allowed to
call a function declared at package level in the same package, by name. Both
sides SHALL run the same function body and give the same outcome. The call
SHALL be reactive only through its arguments.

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

## MODIFIED Requirements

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
