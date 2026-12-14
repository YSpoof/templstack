# Spec Delta

## ADDED Requirements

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
