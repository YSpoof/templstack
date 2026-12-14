## MODIFIED Requirements

### Requirement: Captured names become parameters
The output SHALL be one JavaScript function expression. Each variable the Go
expression uses but does not declare is a capture, but for a variable whose
fields are captured one by one as field paths. The function SHALL take
one parameter per capture, in the order of first use, and return the value of
the Go expression. The translator SHALL return the list of captures in that
same order, each with its Go expression and type.

#### Scenario: Two captures
- **WHEN** `count.Get() + step` is translated, where `count` and `step` are declared outside the expression
- **THEN** the output is a function of two parameters, and the capture list is `count`, then `step`

#### Scenario: No captures
- **WHEN** `1 + 2` is translated
- **THEN** the output is a function of no parameters that returns the `int` value `3`

#### Scenario: Capture used twice
- **WHEN** `n * n` is translated with `n` declared outside
- **THEN** the capture list holds `n` once

#### Scenario: Function literal as the expression
- **WHEN** `func() { count.Set(0) }` is translated with `count` declared outside
- **THEN** calling the output with a signal returns a function, and calling that function sets the signal to `0`

## ADDED Requirements

### Requirement: Field paths are captured on their own
When an expression reads exported fields selected by value from a variable
declared outside it, as `o.Form` or `o.Inner.Name`, and the variable's struct
type cannot be captured as a whole, each such field path SHALL be one capture
of the field's type, once per expression. A struct that can be captured as a
whole SHALL still be captured whole, with unchanged output.

#### Scenario: Form and name of an options struct
- **WHEN** `o.Form.Error(o.Name) != ""` is translated with `o` a struct declared outside holding a `ui.Form[T]` and a `string` field `Name`
- **THEN** the captures are `o.Form`, a form, then `o.Name`, a string, and the output is `(o_Form, o_Name) => (o_Form.error(o_Name) !== "")`

#### Scenario: Same path twice, two variables
- **WHEN** an expression reads `opts.Name` twice and `other.Form` once, `opts` and `other` both such structs
- **THEN** `opts.Name` is one capture and `other.Form` another

#### Scenario: Signal path in a handler
- **WHEN** `func() { o.Value.Set("") }` is translated with `o.Value` a `rx.Signal[string]` field of such a struct
- **THEN** the capture is `o.Value`, a signal, and the handler sets it

#### Scenario: Struct captured whole
- **WHEN** `size.Width + size.Height` is translated with `size` a struct of value fields declared outside
- **THEN** the capture list holds `size` alone, as before

#### Scenario: Same result on both sides
- **WHEN** a coherence case reads value fields, a nested struct and a slice index through field paths of a struct with an unexported field
- **THEN** Go and JavaScript give the same value or the same panic for each input

### Requirement: Field paths that cannot be captured are rejected
A field path through a pointer, a field selection from anything but a
variable of the package, and a path whose own type cannot be captured SHALL
be rejected
with a message that names the path, and for its type the field that keeps it
from being captured, and says what to pass instead.

#### Scenario: Path through a pointer
- **WHEN** an expression reads `o.Form.Error(o.Name)` with `o` a `*FieldOptions`
- **THEN** it is rejected with `reading o.Form through a pointer is not supported in a reactive expression; pass the struct by value, or the field itself as a parameter`

#### Scenario: Path of a type that cannot be captured
- **WHEN** an expression compares `opts.Nested`, a struct holding a form, used as a value
- **THEN** it is rejected with a message that starts `capturing opts.Nested of type` and names `the field Form of type ui.Form[...]`

#### Scenario: Field of a function result
- **WHEN** an expression reads `options().Form.Error("Email")`
- **THEN** it is rejected with `reading options().Form, which is no field path of a variable, is not supported in a reactive expression; read it from a parameter or a variable, as o.Form`

#### Scenario: Field of a variable of another package
- **WHEN** an expression reads `procpkg.Opts.Form.Error(procpkg.Opts.Name)` with `procpkg.Opts` a struct holding a form
- **THEN** it is rejected with `reading procpkg.Opts.Form, a field of a variable of another package, is not supported in a reactive expression; pass it as a parameter or read it through a variable of this package`
