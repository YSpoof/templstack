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

### Requirement: Captures are limited to transferable types
A capture SHALL have one of the types `bool`, `int`, `float64` or `string`, a
struct or slice type accepted as a value type by the reactive expression
vocabulary, `rx.Signal[T]` or `rx.Computed[T]` of a value type, a procedure
`ui.Proc0` to `ui.Proc3` or stream `ui.Stream0` to `ui.Stream3`, a shard
`ui.Shard0` to `ui.Shard3`, an `ElementRef`, a `Form[T]`, or a named type
of the value types. A capture of any other type, including a function, SHALL
be rejected. A constant SHALL NOT be a capture.

#### Scenario: Function capture rejected
- **WHEN** an expression calls a function variable declared outside the expression
- **THEN** the expression is rejected and the message names the variable

#### Scenario: Constant not captured
- **WHEN** `n + limit` is translated with `limit` a constant declared outside
- **THEN** the capture list holds only `n`

#### Scenario: Struct capture
- **WHEN** an expression reads `profile.Name` with `profile` a struct declared outside
- **THEN** the capture list holds `profile.Name`, a string

#### Scenario: Struct used as a value
- **WHEN** an expression passes `profile`, a struct declared outside, to a function
- **THEN** the capture list holds `profile`

#### Scenario: Shard capture
- **WHEN** a handler calls `results.Refresh()` with `results` a `ui.Shard1[rx.Signal[string]]` of the package
- **THEN** the capture list holds `results`

### Requirement: Field paths are captured on their own
When an expression reads exported fields selected by value from a struct
variable declared outside it and does not use the variable itself as a
value, each such field path SHALL be one capture of the field's type, once
per expression. A struct that can be captured as a whole and that the
expression also uses as a value SHALL be captured whole, once, with no
capture of its paths. Each expression decides on its own.

#### Scenario: Form and name of an options struct
- **WHEN** `o.Form.Error(o.Name) != ""` is translated with `o` a struct declared outside holding a `ui.Form[T]` and a `string` field `Name`
- **THEN** the captures are `o.Form`, a form, then `o.Name`, a string, and the output is `(o_Form, o_Name) => (o_Form.error(o_Name) !== "")`

#### Scenario: Same path twice, two variables
- **WHEN** an expression reads `opts.Name` twice and `other.Form` once, `opts` and `other` both such structs
- **THEN** `opts.Name` is one capture and `other.Form` another

#### Scenario: Signal path in a handler
- **WHEN** `func() { o.Value.Set("") }` is translated with `o.Value` a `rx.Signal[string]` field of such a struct
- **THEN** the capture is `o.Value`, a signal, and the handler sets it

#### Scenario: Fields of a struct that can be captured whole
- **WHEN** `size.Width + size.Height` is translated with `size` a struct of value fields declared outside
- **THEN** the captures are `size.Width` and `size.Height`, two `int`s

#### Scenario: Nested path and sub-struct
- **WHEN** an expression reads `r.Owner.Name` and another compares `r.Owner == s.Owner`, `Owner` a struct field
- **THEN** the first captures `r.Owner.Name`, a string, and the second `r.Owner` and `s.Owner`, structs

#### Scenario: Struct captured whole
- **WHEN** `sameSize(size, other)` is translated with `size` and `other` structs of value fields declared outside and `sameSize` a function of the package
- **THEN** the capture list holds `size` and `other`, as before

#### Scenario: Loop variable read by a field
- **WHEN** `func() { pick.Set(r.ID) }` is translated with `r` the variable of a `for` over rows of eight fields
- **THEN** the captures are `pick` and `r.ID`, an `int`, and the marker of each row carries the id, not the row

#### Scenario: Struct used whole and by fields
- **WHEN** an expression passes `row` to a function and reads `row.ID`
- **THEN** the capture list holds `row` once, and no path of it

#### Scenario: Field of a struct holding a value that cannot travel
- **WHEN** an expression reads `s.ID` of a struct `s` that also holds a `time.Time`
- **THEN** the capture is `s.ID`, and an expression that uses `s` itself as a value is rejected

#### Scenario: Same result on both sides
- **WHEN** a coherence case reads value fields, a nested struct and a slice index through field paths of a struct with an unexported field
- **THEN** Go and JavaScript give the same value or the same panic for each input
