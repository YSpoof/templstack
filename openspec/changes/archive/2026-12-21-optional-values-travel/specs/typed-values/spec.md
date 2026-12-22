## MODIFIED Requirements

### Requirement: Type descriptors
Every value that travels SHALL be described by the same descriptor the
translator reports for a capture: `i`, `f`, `t`, `b` for `int`, `float64`,
`string`, `bool`; `?i`, `?f`, `?t`, `?b` for the optional values `*int`,
`*float64`, `*string`, `*bool` ("Optional values travel"); a slice as its
element's descriptor in brackets; a struct as `name:descriptor` per field, in
declaration order, comma-separated, in braces. Structs and slices SHALL nest at
most eight levels.

#### Scenario: Same descriptor on both sides
- **WHEN** the server describes a value of type `[]User` with `type User struct { Name string; Tags []string }`
- **THEN** the descriptor is `[{Name:t,Tags:[t]}]`, which the browser parses to the same type

#### Scenario: Malformed descriptor
- **WHEN** the browser receives the descriptor `{Name:t,Name:t}` or `[i`
- **THEN** it refuses the entry with an error

### Requirement: Encoded form of values
An `int` SHALL travel as a decimal string, a `float64` as a string in its
text form with `NaN`, `Infinity`, `-Infinity` and `-0` kept, a `string` as a
JSON string, a `bool` as a JSON boolean, a slice as an array (a nil slice as
an empty one), a struct as an object holding exactly its fields under
their Go names, and an optional value as `null` for nil and as the encoded
form of its scalar otherwise.

#### Scenario: Large integer and special floats
- **WHEN** a struct with an `int` field `9007199254740993` and a `float64` field not-a-number travels from server to browser and back
- **THEN** both fields arrive unchanged on each side

#### Scenario: Negative zero
- **WHEN** the browser sends the `float64` negative zero
- **THEN** the server receives negative zero

### Requirement: Strict decoding
Each side SHALL decode a value only by its expected type and SHALL refuse a
JSON value of the wrong kind, `null` where the type is not an optional value,
an `int` outside 64 bits or not in decimal form, a malformed number, and a
struct with a missing, unknown or repeated field. Struct fields MAY come in any
order.

#### Scenario: Extra field
- **WHEN** the server receives an object with a field the struct does not have
- **THEN** the value is refused and the function does not run

#### Scenario: Number where a string is expected
- **WHEN** the browser decodes the JSON number `5` for an `int`
- **THEN** it refuses the value with an error

#### Scenario: Fields in another order
- **WHEN** the server receives `{"Tags":[],"Name":"a"}` for `User`
- **THEN** it decodes the struct with `Name` equal to `a` and empty `Tags`

#### Scenario: Null for a plain scalar
- **WHEN** `null` is decoded as `b`, `i`, `f`, `t` and `[?b]`, and `[null]` as `[b]`
- **THEN** each is refused (`internal/render` `TestOptionalValuesShared`, the rows of `browser/testdata/optionals.json` with type `b`, `i`, `f`, `t`, `[?b]` and `[b]`; `browser` `wire.optionals.test.mjs`: `the values of the shared table decode exactly when valid, and encode back`)

## ADDED Requirements

### Requirement: Optional values travel
`*bool`, `*int`, `*float64` and `*string`, unnamed, SHALL be optional values and
travel wherever a value travels, at any depth: a struct field, a slice
element, a signal's content, a procedure's argument and result, a resource's
result, a shard's argument and signal, a snapshot and a captured value. The
descriptor SHALL be `?` followed by the letter of the scalar (`?b`, `?i`, `?f`,
`?t`); the wire value SHALL be `null` for nil and the scalar's own form
otherwise; the zero value SHALL be nil. A descriptor that holds `?` followed by
anything but `b`, `i`, `f` or `t` (also `??b`, `?[b]`, `?{}`, `?`, a signal
`s?b` as a value type) SHALL be refused. A value SHALL be refused with the
error of the plain scalar when it is of another type or out of range for the
scalar. Each decoded optional value SHALL be a pointer of its own, shared with
no other value, so that two equal elements never share a pointer. The server
SHALL refuse a named pointer type (`type P *int`) when it describes, encodes
and decodes, with `a named pointer type does not travel; use *int`; a pointer
to a pointer, a struct, a slice or an interface, a `*float32` and a pointer to a
sized integer (`*int64`, `*uint8`, `*int32`) SHALL have no descriptor, the
last naming `use int and convert`. The browser SHALL hold an optional value as
`null` or the scalar it holds for the plain type (an `int` as a BigInt), and a
struct decoded with one SHALL be frozen as any.

#### Scenario: The shared table
- **WHEN** the descriptors and the values of `browser/testdata/optionals.json` are parsed and decoded by the server and by the browser, among them `?b`, `?i`, `?f`, `?t`, `[?b]`, `{A:?i,B:[?f]}`, eight nested slices of `?i`, and the invalid `?`, `??b`, `?[b]`, `?{}`, `?s`, `?x`, `?bb`, `[?]`, `{A:?}`, `s?b`, `?p`; `null`, `true` and `"true"` for `?b`; `"9223372036854775808"`, `"1.5"`, `"007"` and `1` for `?i`; `"1.50"` and `1.5` for `?f`; `true` and `1` for `?t`
- **THEN** each descriptor is valid exactly as the table says on both sides, each value decodes exactly when the table says valid, `ValidValue` agrees with `DecodeValue`, and each valid value encodes back to the same text (`internal/render` `TestOptionalValuesShared`; `browser` `wire.optionals.test.mjs`: `the descriptors of the shared table parse exactly when valid`, `the values of the shared table decode exactly when valid, and encode back`)

#### Scenario: Encoding
- **WHEN** a struct of a `*bool`, `*int`, `*float64`, `*string` and `[]*int` is encoded all nil, with `false`, `0`, `0.0`, `""` and `[nil, -1]`, and with `true`, the largest `int`, `1.5` and `x`; and a nil `*bool`, a pointer to `true`, to negative zero and to `é` alone
- **THEN** the texts are `{"News":null,"Count":null,"Rate":null,"Note":null,"Picks":[]}`, `{"News":false,"Count":"0","Rate":"0","Note":"","Picks":[null,"-1"]}`, `{"News":true,"Count":"9223372036854775807","Rate":"1.5","Note":"x","Picks":[]}`, `null`, `true`, `"-0"` and `"é"`, and the struct's descriptor is `{News:?b,Count:?i,Rate:?f,Note:?t,Picks:[?i]}` (`internal/render` `TestOptionalValuesEncode`)

#### Scenario: Fresh pointers
- **WHEN** `["1","1",null,"1"]` is decoded as `[]*int` and one element is written through, and an object of optional fields is decoded twice
- **THEN** no two decoded pointers are equal, the write changes no other element, the `null` is nil, and the two decodes share none (`internal/render` `TestOptionalValuesDecodeFresh`)

#### Scenario: Types that are no optional value
- **WHEN** `**bool`, `*person` (a struct), `*[]int`, `*any`, `*int64`, `*float32`, a struct with a `*uint8` field and `[]**int` are described, and `*int32`
- **THEN** each has no descriptor, and the last error says `use int and convert` (`internal/render` `TestOptionalValuesRefusedTypes`; `internal/transpile` `TestOptionalDescriptors`: `*int64`, `*float32`, `**bool`, a pointer to a struct, a pointer to a slice and a named pointer type give no descriptor)

#### Scenario: A named pointer type
- **WHEN** `type optInt *int` is described, a `"1"` is decoded as it, `{"P":null}` is decoded as a struct with a field of it, and a value of it is encoded
- **THEN** each is refused, the description saying `a named pointer type does not travel; use *int` (`internal/render` `TestOptionalValuesNamedPointer`)

#### Scenario: Its descriptor in the translator
- **WHEN** `*bool`, `*int`, `*float64`, `*string`, a struct of the four, `[]*int` and `[]` of that struct are described
- **THEN** the descriptors are `?b`, `?i`, `?f`, `?t`, `{News:?b,Count:?i,Rate:?f,Note:?t}`, `[?i]` and `[{News:?b,Count:?i,Rate:?f,Note:?t}]` (`internal/transpile` `TestOptionalDescriptors`)

#### Scenario: A value in the browser
- **WHEN** the browser decodes `"-1"` as `?i` and `{A: null, B: "9223372036854775807"}` as `{A:?b,B:?i}`, and encodes `1` as `?i` and `undefined` as `?b`
- **THEN** the first is `-1n`, the second is a frozen object holding `null` and a BigInt, and the encodings throw `int expected` and `bool expected` (`browser` `wire.optionals.test.mjs`: `an optional int decodes to a BigInt, a struct of optionals comes out frozen`)
