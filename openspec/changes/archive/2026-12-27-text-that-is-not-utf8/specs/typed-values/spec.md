## MODIFIED Requirements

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

## ADDED Requirements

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
