## MODIFIED Requirements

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
