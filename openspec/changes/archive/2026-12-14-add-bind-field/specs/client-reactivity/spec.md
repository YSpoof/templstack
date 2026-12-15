## MODIFIED Requirements

### Requirement: Values of another render are refused
`Bind`, `BindAt`, `BindField` and `BindGroup` SHALL refuse a signal that
belongs to another render, and a derived value SHALL refuse to capture a
signal of another render. The refusal SHALL be an error naming the call.

#### Scenario: Signal kept from an earlier request
- **WHEN** a component calls `Bind(s)` with `s` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `Bind`

#### Scenario: Keyed binding of a signal kept from an earlier request
- **WHEN** a component calls `BindAt(rows, 1, "Price")` with `rows` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `BindAt`

#### Scenario: Field binding of a signal kept from an earlier request
- **WHEN** a component calls `BindField(car, "Model")` with `car` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `BindField`

#### Scenario: Derived value over a foreign signal
- **WHEN** `Derived(ctx, other.Get() + 1)` captures a signal of another render
- **THEN** the render fails with an error naming `Derived`

## ADDED Requirements

### Requirement: Field binding
`{ BindField(s, field, options...)... }` SHALL bind a form field in both
directions to the field named `field` of the struct held by `s`: what the
user enters SHALL be written to that field, and later changes of the
signal SHALL show in the form field. It SHALL work wherever `BindAt` works:
on a page's signal, a signal inside a shard, a shard's state and a signal
passed to a component.

#### Scenario: Typing writes the field
- **WHEN** a text input is bound with `BindField(car, "Model")`, `car` holds `{Model: "Golf", Year: 2020}`, and the user types `Polo`
- **THEN** `car` holds `{Model: "Polo", Year: 2020}`

#### Scenario: Handler write shows
- **WHEN** a handler sets `car` to a struct whose `Model` is `Up`
- **THEN** the input bound with `BindField(car, "Model")` shows `Up`

### Requirement: Field types of a field binding
The bound field SHALL be an exported field that the struct declares itself,
not an embedded one nor one promoted from it, of type `string`, `bool`,
`int` or `float64`, or a named type of one. The pairs of field type and
element, the parse of a number and the options SHALL be those of `Bind` for
a signal of the field's type.

#### Scenario: Number field of a struct
- **WHEN** a number input is bound with `BindField(car, "Year")`, `Year` an `int` holding `2020`, and the field's value becomes `20.5`
- **THEN** `Year` still holds `2020`

#### Scenario: Checkbox field of a struct
- **WHEN** a checkbox is bound with `BindField(car, "Used")`, `Used` a `bool` holding `false`, and the user clicks it
- **THEN** `Used` holds `true`

### Requirement: A field write replaces the struct
A write of a field binding SHALL set the signal to a copy of its struct
with only that field changed; a write of the value the field already holds
SHALL change nothing. Every reader of the signal SHALL see the new struct
as after any `Set`, once per write.

#### Scenario: Two fields of one signal
- **WHEN** two inputs are bound to `Model` and `Year` of `car`, a text reads `car`, and the user types in each
- **THEN** `car` holds both typed values, the text shows them, and a shard that takes `car` as its argument is rendered again once per write

### Requirement: Server rendering of a field binding
The server SHALL write the bound field's state from the struct in the
signal: `value` with the text form of the field, or `checked` for a true
`bool`, with the exceptions of `Bind` for elements that have no `value` or
write their own.

#### Scenario: Value from the struct
- **WHEN** a page renders `<input type="number" { BindField(car, "Year")... }/>` with `car` holding `Year` `2020`
- **THEN** the input has `value="2020"`

### Requirement: Field binding checked before serving
`templstack generate` SHALL fail at the call when the signal does not hold
a struct, or a constant field name names no field of the struct or a field
of another type than `Bind` takes, with `BindAt`'s messages, naming
`BindField`. At render the same checks SHALL fail the render, naming
`BindField`, for what generation could not see.

#### Scenario: Misspelt field of a struct
- **WHEN** a template writes `{ BindField(car, "Modle")... }` and the struct has no field `Modle`
- **THEN** generation fails with an error at the field name naming the struct type

#### Scenario: Signal of a scalar
- **WHEN** a template writes `{ BindField(name, "Model")... }` with `name` a `Signal[string]`
- **THEN** generation fails with an error saying that `BindField` needs a signal of a struct

#### Scenario: Struct field name from a variable
- **WHEN** a component calls `BindField(car, name)` with `name` holding `Nope`, a field the struct does not have
- **THEN** the render fails with an error naming `BindField` and the field

### Requirement: Field binding in a Go helper
`BindField` SHALL have forms for Go helpers in package
`github.com/yspoof/templstack/rx/ref`: `ref.BindFieldRef(ctx, s, field,
options...)` and `ref.BindFieldContentRef` for the elements where `Bind`'s
helper is `ref.BindContentRef`. Unrewritten, `BindField` SHALL fail the
render with a message that the call has to stand in a template.

#### Scenario: Field binding in a Go helper
- **WHEN** a Go helper returns `ref.BindFieldRef(ctx, car, "Model")` for a spread on an input
- **THEN** the input is bound like one written with `BindField`

### Requirement: The marker of a field binding
The marker of a field binding SHALL carry the signal as every binding
carries it, then the field's name in a list of one, and the options of
`Bind` after them: `[SIGNAL, [FIELD]] OPTIONS`, a form no other binding
has.

#### Scenario: Field marker content
- **WHEN** a page renders `{ BindField(car, "Model", Lazy)... }`
- **THEN** the marker holds the signal's entry, the list `["Model"]` and the option `lazy`

### Requirement: Field bindings the browser cannot apply are skipped
The browser SHALL skip a field binding, and report it in the console
without the field's name, when the signal does not hold a struct, the list
does not hold one string, the field names no scalar field of the struct,
or the field's type has no binding to the element.

#### Scenario: Forged struct field name
- **WHEN** a marker of a field binding names a field that the signal's struct does not have
- **THEN** the binding is skipped and the console holds a report
