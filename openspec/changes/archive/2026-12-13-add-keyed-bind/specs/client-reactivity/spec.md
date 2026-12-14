## MODIFIED Requirements

### Requirement: Number binding
`{ Bind(signal)... }` on a `number` or `range` input, with a `Signal[int]` or
`Signal[float64]`, SHALL show the signal's text form and write the field's
value to the signal when it parses as the signal's type. Text that does not
parse SHALL leave the signal unchanged. With a `Signal[string]` the signal
SHALL hold the field's value as the browser reports it, `""` while the text
is not a number, and the field SHALL show the signal's text.

#### Scenario: Valid number
- **WHEN** a number input is bound to a `Signal[int]` and the user enters `42`
- **THEN** the signal holds `42`

#### Scenario: Invalid number text
- **WHEN** a number input is bound to a `Signal[int]` holding `42` and the field's value becomes `4.5` or empty
- **THEN** the signal still holds `42`

#### Scenario: Range moved
- **WHEN** a range input is bound to a `Signal[float64]` and the user moves it to `0.25`
- **THEN** the signal holds `0.25`

#### Scenario: Signal set by a handler
- **WHEN** a handler sets a bound `Signal[float64]` to `1.5`
- **THEN** the field shows `1.5`

#### Scenario: Number text in a string signal
- **WHEN** a number input is bound to a `Signal[string]` and the user enters `1e3`
- **THEN** the signal holds `1e3`, and once the field's value becomes empty because its text is no number, the signal holds `""`

### Requirement: Values of another render are refused
`Bind`, `BindAt` and `BindGroup` SHALL refuse a signal that belongs to
another render, and a derived value SHALL refuse to capture a signal of
another render. The refusal SHALL be an error naming the call.

#### Scenario: Signal kept from an earlier request
- **WHEN** a component calls `Bind(s)` with `s` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `Bind`

#### Scenario: Keyed binding of a signal kept from an earlier request
- **WHEN** a component calls `BindAt(rows, 1, "Price")` with `rows` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `BindAt`

#### Scenario: Derived value over a foreign signal
- **WHEN** `Derived(ctx, other.Get() + 1)` captures a signal of another render
- **THEN** the render fails with an error naming `Derived`

## ADDED Requirements

### Requirement: Keyed binding
`{ BindAt(rows, key, field, options...)... }` SHALL bind a form field in
both directions to the field named `field` of the row of `rows`, a signal
of a slice of structs, whose `Key` field equals `key`: what the user enters
SHALL be written to that row's field, and later changes of it SHALL show in
the field. It SHALL take the options of `Bind` with the same effect.

#### Scenario: Typing writes the row
- **WHEN** a text input is bound with `BindAt(rows, 2, "Note")`, `rows` holds the rows of keys 1 and 2, and the user types `ok`
- **THEN** `rows` holds the row of key 2 with `Note` `ok` and the row of key 1 unchanged

#### Scenario: Handler write shows
- **WHEN** a handler sets `rows` to a slice whose row of key 2 has `Note` `new`
- **THEN** the input bound with `BindAt(rows, 2, "Note")` shows `new`

#### Scenario: Debounced keyed binding
- **WHEN** a text input is bound with `BindAt(rows, 2, "Note", Debounce(300*time.Millisecond))` and the user types `abc` quickly
- **THEN** `rows` changes once, 300 ms after the last key

### Requirement: A row is found by its key
A keyed binding SHALL find its row by the `Key` field, at every read and
every write, never by its position. When several rows have the key, the
first SHALL count, on both sides. `Key` SHALL be an `int` or a `string`,
or a named type of one.

#### Scenario: Middle row removed
- **WHEN** inputs are bound to the rows of keys 1, 2 and 3, a handler removes the row of key 2 from `rows`, and the user types `9` in the input of key 3
- **THEN** the row of key 3 holds `9` and the row of key 1 is unchanged

#### Scenario: Repeated key
- **WHEN** `rows` holds two rows of key 1 and the user types in the input bound to key 1
- **THEN** the first of the two rows changes and the second does not

### Requirement: A missing key
A keyed binding whose key is in no row of the signal SHALL show the
field's zero value, and SHALL drop what the user enters, its waiting
writes and the reset of its form, without changing the signal. In
development mode the console SHALL hold one report per binding.

#### Scenario: Row removed while its input remains
- **WHEN** a handler removes the row of key 2 from `rows` and, before the input bound to key 2 leaves the page, the user types in it
- **THEN** `rows` does not change and no row of key 2 is added

#### Scenario: Server render of a missing key
- **WHEN** a page renders `<input { BindAt(rows, 5, "Price")... }/>` with no row of key 5 and `Price` a `string`
- **THEN** the input has `value=""`

### Requirement: Field types of a keyed binding
The bound field SHALL be a field of the row of type `string`, `bool`,
`int` or `float64`, or a named type of one, other than `Key`. The pairs of
field type and element, and the parse of a number, SHALL be those of
`Bind` for a signal of the field's type.

#### Scenario: Number field
- **WHEN** a number input is bound with `BindAt(rows, 1, "Quantity")`, `Quantity` an `int` holding `3`, and the field's value becomes `4.5`
- **THEN** the row's `Quantity` still holds `3`

#### Scenario: Checkbox field
- **WHEN** a checkbox is bound with `BindAt(rows, 1, "Done")`, `Done` a `bool` holding `false`, and the user clicks it
- **THEN** the row's `Done` holds `true`

#### Scenario: String field on a number input
- **WHEN** a number input is bound with `BindAt(rows, 1, "Price")`, `Price` a `string`, and the user enters `12.5`
- **THEN** the row's `Price` holds `12.5`

### Requirement: Server rendering of a keyed binding
The server SHALL write the bound field's state from the row in the signal:
`value` with the text form of the field, or `checked` for a true `bool`,
with the exceptions of `Bind` for elements that have no `value` or write
their own. The signal's value SHALL be what the field shows, also on a
page rendered again after a failed submission.

#### Scenario: Value from the row
- **WHEN** a page renders `<input type="number" { BindAt(rows, 1, "Price")... }/>` with the row of key 1 holding `Price` `2.5`
- **THEN** the input has `value="2.5"`

#### Scenario: Page rendered again after a failed submission
- **WHEN** a form's submission fails, the page renders again, and the template seeds `rows` from the form's values (`State(ctx, amountsOf(f.Values(initial).Items))`)
- **THEN** each bound input shows the value submitted for its row

### Requirement: A keyed write replaces one row
A write of a keyed binding SHALL set the signal to a new slice equal to the
old one with only that row's field changed; a write of the value the field
already holds SHALL change nothing. Every reader of the signal SHALL see
the new slice as after any `Set`. On a shard's own state the write SHALL
send no shard request, and the next request SHALL carry the new value.

#### Scenario: Total follows typing
- **WHEN** a shard renders rows of its own state `amounts` with inputs bound by `BindAt` and a reactive text of their total, and the user types a price
- **THEN** the total changes and no shard request is sent

#### Scenario: Values travel with the next request
- **WHEN** after typing that price the shard's argument changes
- **THEN** the shard request carries `amounts` with the typed price

### Requirement: Keyed binding checked before serving
`templstack generate` SHALL fail at the call when the first argument is not
a signal of a slice of structs, the row has no `Key` field of the key's
type, or a constant field name names no field of the row, names `Key`, or
a field of another type than `Bind` takes. At render the same checks
SHALL fail the render, naming `BindAt`, for what generation could not see.

#### Scenario: Misspelt field
- **WHEN** a template writes `{ BindAt(amounts, key, "Prize")... }` and the row type has no field `Prize`
- **THEN** generation fails with an error at the field name naming the row type

#### Scenario: Row without a key
- **WHEN** a template writes `{ BindAt(rows, 1, "Name")... }` and the row type has no field `Key`
- **THEN** generation fails with an error saying the row needs a `Key` field

#### Scenario: Field name from a variable
- **WHEN** a component calls `BindAt(rows, 1, name)` with `name` holding `Nope`, a field the row does not have
- **THEN** the render fails with an error naming `BindAt` and the field

### Requirement: Keyed binding in a Go helper
`BindAt` SHALL have forms for Go helpers in package
`github.com/yspoof/templstack/rx/ref`: `ref.BindAtRef(ctx, rows, key,
field, options...)` and `ref.BindAtContentRef` for the elements where
`Bind`'s helper is `ref.BindContentRef`. Unrewritten, `BindAt` SHALL fail
the render with a message that the call has to stand in a template.

#### Scenario: Keyed binding in a Go helper
- **WHEN** a Go helper returns `ref.BindAtRef(ctx, rows, 1, "Price")` for a spread on an input
- **THEN** the input is bound like one written with `BindAt`

### Requirement: The marker of a keyed binding
The marker of a keyed binding SHALL carry the signal as every binding
carries it, then the key in its text form and the field's name, and the
options of `Bind` after them. It SHALL NOT carry the row's position.

#### Scenario: Marker content
- **WHEN** a page renders `{ BindAt(rows, 3, "Price", Lazy)... }`
- **THEN** the marker holds the signal's entry, the key `3`, the field name `Price` and the option `lazy`, and no index

### Requirement: Keyed bindings the browser cannot apply are skipped
The browser SHALL skip a keyed binding, and report it in the console, when
the signal is not a slice of structs with a `Key` of type `int` or
`string`, the key does not read as that type, the field names no scalar
field other than `Key`, or the field's type has no binding to the element.

#### Scenario: Forged field name
- **WHEN** a marker of a keyed binding names a field that the signal's row type does not have
- **THEN** the binding is skipped and the console holds a report
