## MODIFIED Requirements

### Requirement: The optional string on the wire
The capture type `?t` SHALL be the optional string, a page's `*string`
parameter: it SHALL be read only at the top of a capture's type, so `?`, `?i`,
`??t`, `?t?`, `[?t]`, `{A:?t}` and `s?t` SHALL be refused, as SHALL a value type
that is `?t`. Its value SHALL be `null` or a string, and anything else
(`undefined`, a number, a bool, a list, an object) SHALL be refused with
`string expected`. The server SHALL write `null` for a nil `*string` and the
string for any other.

#### Scenario: The type
- **WHEN** the wire parses `?t` as a capture type, and `?`, `?i`, `??t`, `?t?`, `[?t]`, `{A:?t}` and `s?t`, and `?t` as a value type
- **THEN** the first is `{ kind: "optional" }` and each other is an error (`browser` `wire.optional.test.mjs`: `?t is a capture type, the optional string`, `an optional of anything but a string, or inside a value or a signal, is refused`)

#### Scenario: The value
- **WHEN** an optional string decodes `null`, `""`, `"café"`, and `undefined`, `0`, `false`, `[]`, `{}`, `["x"]`
- **THEN** the first three are kept and each other fails with `string expected` (`browser` `wire.optional.test.mjs`: `an optional string decodes from null or a string, nothing else`)

#### Scenario: The server's entry
- **WHEN** a payload holds a nil `*string` and a `*string` of `café`
- **THEN** it is `[null,"café"]` (`internal/render` `TestPayloadOptionalString`)

#### Scenario: A handler's capture
- **WHEN** a handler `shown.Set(*lang)` captures `lang` with the type `?t` and its payload holds a string, `null`, or something that is neither
- **THEN** the string is the handler's `*lang`; `null` is a nil, the handler panics as Go does and sets nothing; anything else skips the binding (`browser` `wire.optionalHandler.test.mjs`: the three tests)
