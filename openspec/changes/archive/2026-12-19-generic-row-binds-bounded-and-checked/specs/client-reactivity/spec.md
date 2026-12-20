## MODIFIED Requirements

### Requirement: Keyed binding checked before serving
`templstack generate` SHALL fail at the call when the first argument is not
a signal of a slice of structs, the row has no `Key` field of the key's
type, or a constant field name names no field of the row, names `Key`, or
a field of another type than `Bind` takes. At render the same checks
SHALL fail the render, naming `BindAt`, for what generation could not see.
For a `BindAt` in a generic component over a row of its type parameter
(`RowField[R any](rows Signal[[]R], key int, field string)`), generation
SHALL make the same checks at EACH CALL of the component, with the row's
type the call gives it, with the same messages prefixed by the call
(`RowField(lines, l.Key, "Nope"): Line has no field "Nope"`): at a call of
a component that passes the rows on, of its package or of another, at the
constant field written at the call or in the component, and at the key of a
key type parameter. A field name the generator cannot follow is left to the
render (`reactive-structure`, "A generic component binds rows of its type
parameter"). EVERY fault of a call SHALL be reported (two bad constants of one
component at one call: both). A constant `"Key"` written in a generic
component is wrong for every row: it SHALL be reported once, at the
component, also with no caller, and not at each call.

#### Scenario: Misspelt field
- **WHEN** a template writes `{ BindAt(amounts, key, "Prize")... }` and the row type has no field `Prize`
- **THEN** generation fails with an error at the field name naming the row type

#### Scenario: Row without a key
- **WHEN** a template writes `{ BindAt(rows, 1, "Name")... }` and the row type has no field `Key`
- **THEN** generation fails with an error saying the row needs a `Key` field

#### Scenario: Field name from a variable
- **WHEN** a component calls `BindAt(rows, 1, name)` with `name` holding `Nope`, a field the row does not have
- **THEN** the render fails with an error naming `BindAt` and the field

#### Scenario: A call of a generic component, a misspelt field
- **WHEN** a template calls `@RowField(rows, 1, "Nope")`, `RowField` binding `BindAt(rows, key, col)` and `Row` having no field `Nope`
- **THEN** generation fails with an error at the field name: `RowField(rows, 1, "Nope"): Row has no field "Nope"` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A call of a generic component, the key and a field of another type
- **WHEN** a template calls `@RowField(rows, 1, "Key")` and `@RowField(rows, 1, "Tags")`, `Tags` a `[]string`
- **THEN** generation fails at each field name with the messages of `BindAt` prefixed by the call: that the `Key` field cannot be bound, and that field `"Tags"` of `Row` has type `[]string` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A call of a generic component that passes the field on
- **WHEN** `Twice` passes its rows and its field on to `RowField` and a template calls `@Twice(rows, 1, "Nope")`
- **THEN** generation fails with `Twice(rows, 1, "Nope"): Row has no field "Nope"` at the field name (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A call whose rows are not a slice of structs or have no usable key
- **WHEN** a template calls `@RowField(keyless, 1, "Note")` with rows with no `Key`, `@RowField(texts, 1, "Note")` with a `Signal[[]string]`, and `@RowField(tags, 1, "Done")` with rows whose `Key` is a `string`
- **THEN** generation fails at each call with the message of `BindAt` prefixed by the call (`Keyless needs a Key field of type int to be bound by key`, `BindAt binds a field of a row: pass a signal of a slice of structs, not Signal[[]string]`, `Tag: the Key field has type string, so the key must have type string, not int`) (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A constant field in the generic component
- **WHEN** `Fixed[R any](rows Signal[[]R], key int)` spreads `BindAt(rows, key, "Missing")` and a template calls `@Fixed(rows, 1)` with rows that have no field `Missing`
- **THEN** generation fails at the call with `Fixed(rows, 1): Row has no field "Missing"` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A call with the rows in options
- **WHEN** a template calls `@OptionField(Options[string, Row]{Rows: rows, Key: 1}, "Nope")`, `OptionField` binding `BindAt(o.Rows, o.Key, col)`
- **THEN** generation fails at the field name with `OptionField(Options[string, Row]{…}, "Nope"): Row has no field "Nope"` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: Two faults of one call
- **WHEN** `Pair[R any]` spreads `BindAt(rows, key, "Missing")` and `BindAt(rows, key, "Gone")` and a template calls `@Pair(rows, 1)`
- **THEN** generation fails at the call with both `Pair(rows, 1): Row has no field "Gone"` and `Pair(rows, 1): Row has no field "Missing"` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A constant Key in the component
- **WHEN** `KeyField[R any]` spreads `BindAt(rows, key, "Key")` and a template calls it, and `KeyPass[R any]`, which no template calls, passes `"Key"` on to `RowField(rows, key, "Key")`
- **THEN** generation fails once at the `"Key"` in `KeyField` with `the Key field cannot be bound: writing it would move the binding to another row`, not at its call, and once at the call in `KeyPass` with the same message prefixed by `RowField(rows, key, "Key")` (`internal/templgen` `TestErrors`, case `genericbindat`)

### Requirement: Details binding refusals
The generator SHALL refuse, at the marker, `Bind` on a `<details>` with a
signal that is not of a boolean type, and `BindField` or `BindAt` there with
a constant field name whose field is not a boolean. It SHALL refuse the
options `Lazy` and `Debounce` on a `<details>`. For a `BindAt` in a generic
component over rows of its type parameter, spread on a `<details>`, the
generator SHALL make the same check at EACH CALL of the component, with the
message of the non-generic bind prefixed by the call: for a constant field
given at the call, passed on through a component, or written in the
component.

#### Scenario: String signal on details
- **WHEN** a template writes `<details { Bind(title)... }>` with `title` a `Signal[string]`
- **THEN** generation fails with `Bind on <details> takes a bool signal: its open state`

#### Scenario: Options on details
- **WHEN** a template writes `<details { Bind(open, Lazy)... }>`
- **THEN** generation fails, saying a details element writes its signal on each toggle


#### Scenario: A generic row bind on details with a field that is no bool
- **WHEN** `Open[R any]` spreads `BindAt(rows, key, f)` on a `<details>` and a template calls `@Open(rows, 1, "Note")`, `@OpenTwice(rows, 1, "Note")` (which passes the field on to `Open`) and `@OpenNote(rows, 1)` (which spreads `BindAt(rows, key, "Note")` on its `<details>`), `Note` a string
- **THEN** generation fails at each call with `BindAt on <details> takes a bool field: its open state` prefixed by the call, as `Open(rows, 1, "Note"): ...`, and `@Open(rows, 1, "Done")` with `Done` a bool builds (`internal/templgen` `TestErrors`, case `genericbindat`)
