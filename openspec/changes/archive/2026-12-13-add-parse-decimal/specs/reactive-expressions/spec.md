## ADDED Requirements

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
