# typed-values Specification

## Purpose

Defines how a value of the reactive vocabulary travels between server and
browser, in the page, in procedure calls and in shard requests: its type
descriptor, its JSON form, and the strict decoding on both sides.

## Requirements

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

### Requirement: Strings are well formed
A string SHALL travel as valid Unicode. The server SHALL refuse a value that
holds a string that is not valid UTF-8, in no field, element or optional value,
wherever it sends the value for the browser to compute with: a signal, a
captured local, a derived value, a storage or snapshot value, the initial value
of URL state, a shard's arguments and state, a resource's arguments and result,
a procedure's result and a stream's value. The browser would read U+FFFD where
the server computes on the bytes. The error SHALL be matched by one sentinel,
SHALL name the place and `ui.ValidText`, and SHALL NOT hold the text:
`value[1].Name holds text that is not valid UTF-8: the browser would read
another text; pass it through ui.ValidText where it enters`, after what names
the value (`capture 0: signal 0: `, `derived value 1: `, `argument 2: `,
`signal 2: its initial value`). Text of a field that never travels, a file's
name among them, SHALL NOT be checked, and U+FFFD itself is text. The browser
SHALL replace lone surrogates with U+FFFD before sending.

#### Scenario: Lone surrogate from the browser
- **WHEN** a handler sends a string holding a lone surrogate to a procedure
- **THEN** the server receives U+FFFD in its place and accepts the request

#### Scenario: A string anywhere in a value
- **WHEN** a value holds the byte `0xff` in a string, a named string type, behind a `*string`, in a slice's element, a nested slice or a field of a struct in a slice, and is encoded alone, as a typed value, a resource's result, a storage signature, resource arguments and a payload
- **THEN** each is refused with the error that names its place (`value[1].Name`, `argument 2: value[0]`, `capture 1: value`) and holds neither the text nor U+FFFD, while a file's name that is not UTF-8 and the text U+FFFD are no error (`internal/render` `TestInvalidTextIsNoValue`)

#### Scenario: A signal, a derived value and an initial value of URL state
- **WHEN** a payload captures a signal, a derived value and a signal whose URL-state binding holds an initial value, each with such text, with and without a signal table
- **THEN** each is refused naming the signal or derived value, and the table records nothing of it (`internal/render` `TestInvalidTextOfASignal`)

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

### Requirement: Text that does not travel as a value is shown with U+FFFD
Text that is not valid UTF-8 and that the browser does not compute with SHALL
NOT fail what writes it. Text only shown, in the content or an attribute, a
resource read the browser does not follow, and a read on a `csr=false` page,
which carries no table, SHALL be shown with U+FFFD for each ill-formed
sequence. The detail of an event (`cx.Emit`, `ui.Emit`) and the message of
`rx.ConfirmLeave`, which the browser alone reads, SHALL be sent with U+FFFD.
The exception is a value a marker captures on a `csr=false` page: the marker's
payload travels there although the table does not, so it SHALL still be
refused, as a value of a type that cannot travel is.

#### Scenario: Shown text beside a refused capture
- **WHEN** a marker shows a state made from such text and captures a plain argument, and another captures the state or the bytes
- **THEN** the first is written with U+FFFD in the shown text and in the attribute, and each capture fails with the error of text that is not UTF-8 (`rx` `TestInvalidUTF8`)

#### Scenario: A read of the server alone and a csr=false page
- **WHEN** a page shows the result of a resource that returns such text, read by Go alone, and a `csr=false` page shows one a consumer reads
- **THEN** each answers 200 with U+FFFD in its place and no failure is told (`ui` `TestInvalidTextThatDoesNotTravelIsShown`)

#### Scenario: A capture on a csr=false page
- **WHEN** a marker on a `csr=false` page captures a string that is not valid UTF-8
- **THEN** the answer is 500 and the hook is told once with kind `page` and an error naming `capture 0: value` (`ui` `TestInvalidTextThatDoesNotTravelIsShown`)

#### Scenario: An event's detail and a leave guard's message
- **WHEN** `ui.Emit` is given the detail `"a\xffb"`, and `ConfirmLeave` is rendered with a message holding the byte `0xff`
- **THEN** each is sent with U+FFFD in its place and nothing fails (`ui` `TestEmitDetail`; `rx/ref` `TestConfirmLeaveMessageWithInvalidUTF8`)

### Requirement: Making text valid
`ui.ValidText(s)` SHALL return `s` with what is not valid UTF-8 replaced as the
browser's UTF-8 decoder reads it: one U+FFFD for each maximal part of a
sequence and one for each other stray byte. Valid text SHALL be returned as it
is.

#### Scenario: What a decoder reads
- **WHEN** `ui.ValidText` is given a cut sequence, stray continuation bytes, a surrogate half, an overlong form, a value beyond U+10FFFF, and valid text with U+FFFD and NUL
- **THEN** each ill-formed part becomes the U+FFFD characters a browser's decoder reads and the valid text is unchanged (`ui` `TestValidText`, `ExampleValidText`)
