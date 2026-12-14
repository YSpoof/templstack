# Spec Delta

## ADDED Requirements

### Requirement: Vocabulary package
The names of the reactive vocabulary SHALL live in package `github.com/yspoof/templstack/rx`:
signals are created with `State` and have the type `Signal[T]`, the
conditional helper is `If`, the event type is `Event` and the text form
function is `Format`. Each name SHALL be usable without the package prefix
through `import . "github.com/yspoof/templstack/rx"` and with it through the ordinary import, with
the same meaning.

#### Scenario: With and without prefix
- **WHEN** one expression is written as `If(open.Get(), "a", "b")` with the dot import and another as `rx.If(open.Get(), "a", "b")` with the ordinary import
- **THEN** both are accepted and both sides give the same result for each

## MODIFIED Requirements

### Requirement: Supported types
A reactive expression SHALL accept values of the types `bool`, `int`,
`float64`, `string`, `Signal[T]` of package `github.com/yspoof/templstack/rx` where `T` is one of
the first four, and function literals whose parameters and result use these
types. A named type whose underlying type is `bool`, `int`, `float64` or
`string` SHALL be accepted and behave as its underlying type. `int` SHALL be
64 bits wide.

#### Scenario: Every scalar type in one expression
- **WHEN** an expression uses a `bool`, an `int`, a `float64` and a `string` value
- **THEN** the expression is accepted

#### Scenario: Named type
- **WHEN** an expression adds two values of `type Celsius float64`
- **THEN** the expression is accepted and the result equals the `float64` sum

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
new value.

#### Scenario: Increment handler
- **WHEN** `func() { count.Set(count.Get() + 1) }` is called once with `count` holding `41`
- **THEN** `count` holds `42` on both sides

#### Scenario: Read after write
- **WHEN** `func() int { count.Set(5); return count.Get() }` is called
- **THEN** both sides return `5`
