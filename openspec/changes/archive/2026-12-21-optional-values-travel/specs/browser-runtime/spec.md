## RENAMED Requirements

- FROM: `### Requirement: The optional string on the wire`
- TO: `### Requirement: Optional values on the wire`

## MODIFIED Requirements

### Requirement: Optional values on the wire
The capture type `?` followed by `b`, `i`, `f` or `t` SHALL be the optional
bool, int, float or string, a `*bool`, `*int`, `*float64` or `*string`
of a page, of a struct field, of a slice element or of a signal's content: it
SHALL be a capture's type at any depth (`?i`, `[?i]`, `{A:?b,B:[?t]}`, `s?f`),
and a value type inside a value or a signal's content, but never a signal's own
type (`s?b` as a value type is refused), so that `?`, `??t`, `?t?`, `?[t]`,
`?{}`, `?s`, `?p`, `?x`, `?bb`, `[?]` and `{A:?}` SHALL be refused. Its value
SHALL be `null` or the scalar's own form (an `int` as a BigInt from its decimal
string, a `float64` from its string, a `bool`, a `string`), and anything else
(`undefined`, a number where the scalar is a string, a text where it is a bool,
a list, an object, an out-of-range or malformed `int`) SHALL be refused with
the plain scalar's error (`string expected` for an optional string). The
server SHALL write `null` for nil and the scalar's form for any other, and
`null` SHALL be refused where the type is not optional. The browser's equality
(`sameValue`) SHALL tell nil from `false`, `0` and `""`, and a struct or slice
with nil fields from one decoded anew only by what differs, so that a signal of
an optional value notifies when it goes from nil to `false`, `0` or `""` and
back, and a struct with a nil field does not count as changed when it did not
change.

#### Scenario: The type
- **WHEN** the wire parses `?b`, `[?i]`, `s?f` and `?t` as capture types, `?t` as a value type, and `?`, `??t`, `?t?`, `?[t]`, `?{}`, `?s`, `?p` and `[?]` as capture types
- **THEN** `?b`, `[?i]`, `s?f` and `?t` each parse to an optional of the scalar's kind (bare, as a slice's element, as a signal's content), and each other is an error (`browser` `wire.optional.test.mjs`: `?t is the optional string, a capture and a value`, `an optional of anything but a scalar is refused`; `wire.optionals.test.mjs`: `an optional is its scalar's type behind ?, a capture or a value`)

#### Scenario: The value
- **WHEN** an optional string decodes `null`, `""`, `"café"`, and `undefined`, `0`, `false`, `[]`, `{}`, `["x"]`
- **THEN** the first three are kept and each other fails with `string expected` (`browser` `wire.optional.test.mjs`: `an optional string decodes from null or a string, nothing else`)

#### Scenario: Every scalar and depth
- **WHEN** the browser parses and decodes the descriptors and values of `browser/testdata/optionals.json`
- **THEN** each parses and decodes exactly when the table says valid, and a valid value encodes back to itself (`browser` `wire.optionals.test.mjs`: `the descriptors of the shared table parse exactly when valid`, `the values of the shared table decode exactly when valid, and encode back`)

#### Scenario: A procedure's argument
- **WHEN** the browser encodes the argument `null` and `{ A: null, B: [null, 2n] }`
- **THEN** they are `null` and `{ A: null, B: [null, "2"] }` (`browser` `wire.optionals.test.mjs`: `a procedure argument holds null for nil`)

#### Scenario: The server's entry
- **WHEN** a payload holds a nil `*string` and a `*string` of `café`
- **THEN** it is `[null,"café"]` (`internal/render` `TestPayloadOptionalString`)

#### Scenario: A handler's capture
- **WHEN** a handler `shown.Set(*lang)` captures `lang` with the type `?t` and its payload holds a string, `null`, or something that is neither
- **THEN** the string is the handler's `*lang`; `null` is a nil, the handler panics as Go does and sets nothing; anything else skips the binding (`browser` `wire.optionalHandler.test.mjs`: the three tests)

#### Scenario: Equality
- **WHEN** `sameValue` compares `{A: null}` with `{A: null}`, `[null, true]` with `[null, true]`, `{A: null}` with `{A: false}`, `null` with `false` and `false` with `null`, and `[null]` with `[0n]`
- **THEN** the first two are the same and the others differ (`browser` `wire.optionals.test.mjs`: `a struct with nil fields equals one decoded anew, and nil is no false`)
