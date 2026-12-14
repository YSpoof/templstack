# Spec Delta

## ADDED Requirements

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
`Pending()` on a procedure SHALL be accepted in any reactive expression and
give a `bool`; `Failed()` SHALL be accepted likewise and give a `string`.
Neither SHALL count as a procedure call. On the server they SHALL give
`false` and the empty string.

#### Scenario: Reactive attribute reads pending
- **WHEN** `Attr("disabled", save.Pending())` is generated
- **THEN** the expression is accepted and the server writes no `disabled` attribute

#### Scenario: Reactive text reads failure
- **WHEN** `@Text(save.Failed())` is rendered on the server
- **THEN** it writes the empty string
