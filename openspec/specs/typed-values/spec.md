# typed-values Specification

## Purpose

Defines how a value of the reactive vocabulary travels between server and
browser, in the page, in procedure calls and in shard requests: its type
descriptor, its JSON form, and the strict decoding on both sides.

## Requirements

### Requirement: Type descriptors
Every value that travels SHALL be described by the same descriptor the
translator reports for a capture: `i`, `f`, `t`, `b` for `int`, `float64`,
`string`, `bool`; a slice as its element's descriptor in brackets; a struct
as `name:descriptor` per field, in declaration order, comma-separated, in
braces. Structs and slices SHALL nest at most eight levels.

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
an empty one) and a struct as an object holding exactly its fields under
their Go names.

#### Scenario: Large integer and special floats
- **WHEN** a struct with an `int` field `9007199254740993` and a `float64` field not-a-number travels from server to browser and back
- **THEN** both fields arrive unchanged on each side

#### Scenario: Negative zero
- **WHEN** the browser sends the `float64` negative zero
- **THEN** the server receives negative zero

### Requirement: Strings are well formed
A string SHALL travel as valid Unicode: the server SHALL replace bytes that
are not valid UTF-8 with U+FFFD, and the browser SHALL replace lone
surrogates with U+FFFD before sending.

#### Scenario: Lone surrogate from the browser
- **WHEN** a handler sends a string holding a lone surrogate to a procedure
- **THEN** the server receives U+FFFD in its place and accepts the request

### Requirement: Strict decoding
Each side SHALL decode a value only by its expected type and SHALL refuse a
JSON value of the wrong kind, `null`, an `int` outside 64 bits or not in
decimal form, a malformed number, and a struct with a missing, unknown or
repeated field. Struct fields MAY come in any order.

#### Scenario: Extra field
- **WHEN** the server receives an object with a field the struct does not have
- **THEN** the value is refused and the function does not run

#### Scenario: Number where a string is expected
- **WHEN** the browser decodes the JSON number `5` for an `int`
- **THEN** it refuses the value with an error

#### Scenario: Fields in another order
- **WHEN** the server receives `{"Tags":[],"Name":"a"}` for `User`
- **THEN** it decodes the struct with `Name` equal to `a` and empty `Tags`

### Requirement: Frozen values in the browser
Structs and slices decoded in the browser SHALL be frozen at every depth, so
code that tries to change one in place fails, and encoding SHALL read a value
without changing it.

#### Scenario: Change in place
- **WHEN** browser code assigns to a field of a decoded struct inside a slice
- **THEN** the assignment throws and the value is unchanged

### Requirement: Typed pairs and signal entries
A value that travels without a known type SHALL be written as the pair
`[TYPE, value]`, as a procedure result and a shard request's signal values
are, and a signal in a page's signal table, or inline in a marker of a
render without one, as `[id, TYPE, value]`. When the expression expects a signal of a given
type, an entry of another type SHALL be refused.

#### Scenario: Signal of the wrong type
- **WHEN** a page entry declares a signal as `i` where the expression expects `[t]`
- **THEN** the browser refuses the entry with an error

### Requirement: File fields do not travel
A field of type `*multipart.FileHeader`, `[]*multipart.FileHeader`,
`ui.StoredFile` or `[]ui.StoredFile` SHALL be left out of a struct's
descriptor, encoding and decoding, at any depth and for every struct, by one
predicate: the struct travels with its other fields, and a struct whose every
field is left out is the empty struct. The browser has no value for a file and
a form never gives one back. Decoding SHALL give a left-out field its zero
value, and an object that carries one SHALL be refused as strictly as any
unknown field (`unknown field "Cover"`). A sensitive field of the same struct
SHALL stay in the descriptor and travel blank, as before. A field left out
SHALL be left out at every depth: in a nested struct and in the elements of a
slice of structs.

#### Scenario: Descriptor, encoding and decoding
- **WHEN** a struct with `Title`, a sensitive `Secret`, a file field, a slice of them, a stored file field, a slice of them and a nested struct holding a stored file field is described, encoded for the browser and decoded back
- **THEN** the descriptor is `{Title:t,Secret:t,Album:{}}`, the encoding is `{"Title":"t","Secret":"","Album":{}}`, the decoding is the struct with `Title` alone, and an object that also carries `Cover` is refused with `unknown field "Cover"` (`internal/render` `TestLeftOutFieldsDoNotTravel`)

#### Scenario: Nested and in a slice
- **WHEN** a struct holding a file field and a stored file field two levels down, and a slice of structs whose elements hold a slice of files and a stored file field, is described, encoded and decoded
- **THEN** the descriptor is `{Name:t,Outer:{Inner:{Label:t}},Rows:[{Note:t}]}`, the encoding holds `Name`, `Label` and the `Note` of each row alone, and the decoding gives the value back with those fields (`internal/render` `TestLeftOutNestedFieldsDoNotTravel`)

#### Scenario: The decoder refuses a left-out field
- **WHEN** a value that carries a left-out field is decoded: a file two levels down, a stored file two levels down, a slice of files in a row, a stored file in the second row
- **THEN** each is refused with the path of the field, `field Outer: field Inner: unknown field "Photo"`, `field Outer: field Inner: unknown field "Back"`, `field Rows: element 0: unknown field "Files"` and `field Rows: element 1: unknown field "Cover"` (`internal/render` `TestLeftOutNestedFieldsDoNotTravel`)
