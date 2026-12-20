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
render.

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
