## ADDED Requirements

### Requirement: Optional values in a call
A procedure SHALL take and give optional values (`*bool`, `*int`, `*float64`,
`*string`), alone or in a struct field or a slice element, as `null` for nil and
the scalar's form otherwise, and its result SHALL come with the descriptor of
the type (`["?b",null]`). A body that holds `null` where the type is not
optional, a value of another type or out of range for the scalar, and an
optional field that is missing SHALL be refused with 400, and the function
SHALL NOT run.

#### Scenario: A struct of optional values
- **WHEN** a procedure that gives back its struct with the count raised is called with `[{"Title":"a","News":null,"Count":null,"Rate":null,"Note":null}]`, and with `[{"Note":"","Rate":"-0","Count":"-1","News":false,"Title":""}]` (fields in another order)
- **THEN** the answers are `["{Title:t,News:?b,Count:?i,Rate:?f,Note:?t}",{"Title":"a","News":null,"Count":null,"Rate":null,"Note":null}]` and `[...,{"Title":"","News":false,"Count":"0","Rate":"-0","Note":""}]` (`ui` `TestCallOptionalValues`)

#### Scenario: An optional bool alone
- **WHEN** a procedure that flips a `*bool` is called with `[null]` and `[true]`
- **THEN** the answers are `["?b",null]` and `["?b",false]` (`ui` `TestCallOptionalValues`)

#### Scenario: A forged value
- **WHEN** the body holds `null` for a string field, `"true"` for an optional bool, `"1.5"` and `"9223372036854775808"` for an optional int, `true` for an optional string, the number `1.5` for an optional float, no value for an optional field, `[true]` or `"false"` for an optional bool alone
- **THEN** each answers 400 and the function does not run (`ui` `TestCallOptionalForged`)
