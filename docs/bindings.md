# Bindings and field components

For someone who has read `docs/templates.md`. A form field binds to a signal
in both directions: this page covers the bindings of package `rx` (`Bind`,
`BindGroup`, `BindAt`, `BindField`) and the shared components that render a
form's fields. The form itself is in `docs/forms.md`, the names and types of
its fields in `docs/formfields.md`.

## Shared field components

A component that renders every field of a form takes the form, an id, the
field's name and the value, and reads the error itself
(`examples/field_component/field.templ`):

```templ
templ Field(f ui.Form[SignUp], id, name, label, value string) {
	{{ eid := fieldID(id, name) }}
	<p class="field">
		<label for={ eid }>{ label }</label>
		<input id={ eid } name={ name } value={ value } { Class("input", "input-error", f.Error(name) != "")... } aria-invalid={ If(f.Error(name) != "", "true", "false") } aria-describedby={ eid + "-error" }/>
		<span id={ eid + "-error" } class="error" hidden?={ f.Error(name) == "" }>{ f.Error(name) }</span>
	</p>
}
```

`fieldID` is a Go function of the package that returns the id, or the name
for an empty id. The component declares a local, `eid`, instead of writing
its parameter (`{{ id = ... }}` stops a view: `writes parameter id: declare a
local`), and calls a function of the package, since `cmp.Or` does not
translate (`docs/expressions.md`).

Called as `@Field(signUp, "", "Email", "Email", v.Email)`, with `v` from
`signUp.Values(...)`; a nested field is named by its path,
`@Field(signUp, "signup-city", "Address.City", "City", v.Address.City)`. Each
expression that reads `f.Error(name)` captures the form and the name, so the
error text, the class and `aria-invalid` follow each submission in place, and
the server renders them for a failure without JavaScript. A generic
component, `templ Field[T any](f ui.Form[T], name string)`, works too.

In a row loop the component takes the row's field name from `f.Name`
(`examples/form_rows/app.templ`, `docs/formrows.md` "Rows"); its `f.Error(name)`
then follows the error of that row's field, on the server and in place. Its
id comes from the row's key, which stays when rows are renumbered:

```templ
for i, key := range keys.Get() {
	{{ item := itemAt(v.Items, i, key) }}
	@Field(order, "item-"+Format(key)+"-description", order.Name("Items", i, "Description"), "Description", item.Description)
}
```

- Write `aria-invalid` with its value, `"true"` or `"false"`, so a screen
  reader hears the error ("ARIA states take a value" in `docs/templates.md`).
- `aria-describedby` names the error element, which is always there, hidden
  while it is empty.
- The id defaults to the field's name. A page that renders one name twice,
  in two forms or a list, passes ids of its own: element ids, and with them
  the label's `for` and the `aria-describedby` link, must be unique.
- `{ f.Field(name)... }` on the input and `{ f.ErrorFor(name)... }` on the
  error element write the name, the value a failure gives back and the two
  aria attributes, set only while there is an error, with an id unique to
  the form, its instance and the field (`docs/formfields.md`). The input
  then takes no `name`, `aria-invalid` or `aria-describedby` of its own,
  and the error element no `id`. A component that takes the value as a
  parameter, as an edit form's, keeps `value={ value }`, which `Field`
  leaves alone.

The other controls take the same shape; only the element and how the value
comes back after a failure differ (`invalid` stands for
`If(f.Error(name) != "", "true", "false")`):

```templ
// A textarea: its content is the value. Bound and left empty, the binding
// writes the value as its content.
<textarea id={ eid } name={ name } { Bind(value)... } { Class("input", "input-error", f.Error(name) != "")... } aria-invalid={ invalid } aria-describedby={ eid + "-error" }></textarea>
// A select: unbound, the option equal to the value is selected.
<select id={ eid } name={ name } { Class(...)... } aria-invalid={ invalid } aria-describedby={ eid + "-error" }>
	for _, c := range choices {
		<option value={ c } selected?={ c == value }>{ c }</option>
	}
</select>
// A checkbox: checked from a bool.
<input type="checkbox" id={ eid } name={ name } checked?={ checked } { Class(...)... } aria-invalid={ invalid } aria-describedby={ eid + "-error" }/>
```

A bound select (`Signal[string]`, the binding marks the option that holds
the value; write no `selected` there) and a bound checkbox (`Signal[bool]`,
`checked` written by `Bind`, unless the checkbox writes its own) bind as in
"Form fields" below.

The plain options may also come in one struct, as `OptionsField` in the
same file; the form and the bound signal stay parameters of their own, as
in `examples/field_component`, whose page the browser renders.

```templ
type FieldOptions struct {
	ID    string // "" for the name
	Name  string
	Label string
}

templ OptionsField(f ui.Form[SignUp], o FieldOptions, value Signal[string]) {
	{{ eid := fieldID(o.ID, o.Name) }}
	<input id={ eid } name={ o.Name } { Bind(value)... } { Class("input", "input-error", f.Error(o.Name) != "")... } aria-invalid={ If(f.Error(o.Name) != "", "true", "false") } aria-describedby={ eid + "-error" }/>
	<span id={ eid + "-error" } class="error" hidden?={ f.Error(o.Name) == "" }>{ f.Error(o.Name) }</span>
}
```

Called as `@OptionsField(signUp, FieldOptions{Name: "Email", Label:
"Email"}, email)`. Each expression captures the field paths it reads,
`o.Name`, `o.Label` ("Field paths" in `docs/expressions.md`). A struct that
holds a form or a signal is no value the browser can build: in a page the
browser renders, the call that builds it stops the view.

- Still refused: a path through a pointer (`o *FieldOptions`: pass the struct
  by value), a field of a function result, and a field of a variable of
  another package.
- A name that is a parameter or a field is not checked at generation, as a
  constant `f.Error("Emial")` is: a name the form does not have shows no
  error.
- A handler is not a value to keep: pass it to the component as an argument
  (`docs/templates.md`, "Handlers and refs passed to a component"), or write
  it in the component on the signal or form it received,
  `<button { on.Click(func() { value.Set("") })... }>`.
- `Class` and `Style` stay a direct spread on the component's own element.

## Form fields

`{ Bind(signal)... }`, spread into a field, binds it to a signal in both
directions. The browser picks the binding by the element and the signal's type:
a text input, textarea or select with a `Signal[string]`, a checkbox with a
`Signal[bool]`, a number or range input with a `Signal[int]` or
`Signal[float64]`, a `<details>` with a `Signal[bool]` (its open state). Number
text that does not parse leaves the signal unchanged.
A number or range input also binds a `Signal[string]`, which holds the text the
browser reports, `""` while it is not a number: what the form will submit, for
`rx.ParseDecimal` to read (`docs/functions.md`). When the control corrects what
is written to it (a range input moves a value into `min`, `max` and `step`, and
the empty text becomes its default), the signal follows what it shows, unless
it shows an optimistic value. The server writes `value` (the text form) or `checked`; on a textarea, a select
or an input that writes its own `value`, no `value` attribute, and on a checkbox
that writes its own `checked`, no second one. A `value` or `checked` inside a
conditional attribute, or written `checked?={ ... }`, is not the field's own.
A Go helper cannot see the element: on those it returns `ref.BindContentRef`
instead of `ref.BindRef`, and on a `<details>` it wraps the binding in
`ref.OpenRef`. `BindGroup(signal, value)` binds a radio button to a
`Signal[string]`; it writes the button's `value` and `checked`, and
generation refuses a `value` or `checked` attribute written on the element
beside it, also a conditional or `?=` one; a spread (`{ attrs... }`, and a
reactive attribute, which becomes one) is not checked. From `examples/fields/app.templ`:

```templ
{{ name := State(ctx, "Ada") }}
{{ note := State(ctx, initialNote) }}
<input type="text" class="name" { Bind(name)... }/>
<textarea class="note" { Bind(note)... }>{ initialNote }</textarea>
<input type="checkbox" class="news" { Bind(news)... }/>
<input type="number" class="age" { Bind(age)... }/>
<input type="range" class="volume" min="0" max="1" step="0.25" { Bind(volume)... }/>
<select class="color" { Bind(color)... }>
	for _, c := range []string{"red", "green", "blue"} {
		<option value={ c }>{ c }</option>
	}
</select>
```

A number control corrects a value to fit it, and the signal follows what it
shows: an `<input type="range">` clamps the signal bound to it to its `min`
and `max` and rounds it to its `step` (`browser/model.js`), also a value
another control set and the value the page renders with. A second control
bound to the same signal, a number field, say, cannot hold a value outside
the range: bind it to a signal of its own when the server is to refuse such
a value.

On a `<details>` the server writes `open` while the signal is true, and the
signal follows every toggle, whoever made it: the visitor, the browser closing
the others of a `name` group, a script, a handler's `Set` (`examples/toggles`).
Give each `<details>` of a `name` group its own signal: with one shared signal
the browser's closing of the others writes false back, and the group ends
closed. `BindField` and `BindAt` bind it to a `bool` field the same way. The
generator refuses another type there, and `Lazy` and `Debounce`. Prefer it to
`open?={ more.Get() }`: a one-way attribute is written again at every render
and closes a panel the visitor opened, while a bound one keeps what the visitor
chose, and still lets code close it (`more.Set(false)`) or open it when a field
inside shows an error (`more.Set(true)`). Do not also set the signal in a click
handler on the `<summary>`: the click already toggles the element.

```templ
<details { Bind(more)... }>
	<summary>Advanced</summary>
	<button type="button" { on.Click(func() { more.Set(false) })... }>close</button>
</details>
```

A script of your own that writes a bound field (an input mask, a custom select
over a hidden `<select>`) sets the property and dispatches the event the
binding listens for: `input` or `change` after setting `value` on a text input,
textarea or select; `input` on a number or range input; `change` after setting
`checked` on a checkbox or radio button; nothing after setting `open` on a
`<details>`, whose `toggle` the browser fires. With `Lazy` the signal waits for
`change`; with `Debounce`, `input` writes after the delay and `change` at once
(both wait for a pointer held on another element, `docs/handleroptions.md`).
A write from the signal into the field sets the property and dispatches no
event, and there is no hook for a script to observe it (the runtime events
`templstack:shard` and `templstack:error`, `docs/runtimeevents.md`, do not
report it): a script that must
reformat after a signal change sees only the changes it is told about, such
as an application event a handler dispatches with `Dispatch` beside its `Set`
(`docs/handlers.md`). `browser/test/runtime.model.script.test.mjs` checks each
case.

`Bind(q, Debounce(300*time.Millisecond))` and `Bind(q, Lazy)` make the write
to the signal wait while the field shows the typing
(`docs/handleroptions.md`).

### A bound select or textarea

A `<select>` whose value the framework knows marks its first option that
holds the value `selected`, on the server and in the browser alike, so the
first paint and a page without script show it: one bound by `Bind`, `BindAt`
or `BindField`, and one with a form's `f.Field` after a failed submission,
which shows what the visitor sent. Write plain options; the generator marks
every option it sees inside the select, also inside `if`, `for`, `switch`,
an `<optgroup>` and the children given to a component:

```templ
<select { Bind(color)... }>
	<option value="">Choose…</option>
	for _, c := range colors {
		<option value={ c }>{ c }</option>
	}
	<option>other</option>
</select>
```

- An option's value is its `value` attribute, `value="text"` or `value={ v }`
  of a `string` or an `int` (or a type based on one), compared as written:
  HTML strips no space from a `value`. Without one, its text, stripped and
  collapsed as HTML does: one text, or one `{ v }` that calls nothing (a
  variable, a field, a constant, an operator such as `prefix + c.Name`, an
  index, `*p`, a conversion to a basic type), which is evaluated twice, for
  the mark and as text. A call there (`{ label(c) }`) is refused: write
  `{{ t := label(c) }}` before the option and `{ t }`, or `value={ label(c) }`.
  An option with other content and no `value` is refused at generation.
- Write no `selected` on an option of a select bound by `Bind`, `BindAt` or
  `BindField`, plain, `selected?={ … }` or inside a conditional attribute:
  generation refuses it (`remove selected from this option: the binding of
  its select marks the option whose value the select holds`). A select
  without a binding keeps the `selected` you write.
- A select with `f.Field` keeps the `selected` its options write, the form's
  initial value (an edit form's) or a placeholder, unless an earlier option
  holds the text a failed submission sent for its field. The option that
  holds it, as sent, is selected, whatever the field's type (a `bool`
  field's `<option value="false">` when `false` was sent); yours on an
  option after it gives way, yours on an option before it stays, and the
  browser shows the last selected option of a select (also after
  `form.reset()`), so a second submission sends what the visitor picked. A
  field the submission did not send keeps yours: a placeholder,
  `<option disabled selected>Choose…</option>`, which the browser leaves out
  of the form's data, still shows after a failure on another field. A text
  sent that no option holds (an option removed since the page loaded, or a
  forged request) keeps yours too: the placeholder shows, never the first
  enabled option, which a second submission would send unseen. Your
  `selected` goes last among the option's attributes in what the generator
  writes. A binding does not take a `<select multiple>` (see below), so a
  bound one marks nothing: its options keep the `selected` they write. A
  `<select multiple>` with `f.Field` and no binding follows the form's rule
  (`docs/formfields.md`, "Writing a control"): after a failure the options
  sent are selected. After `ui.Again` the field's value counts as sent
  when the submission sent the field, the zero value too (`false`, `0`),
  and a single select's field it did not send keeps yours; a multiple
  select's slice is the function's, sent or not. Options a block
  inside the select renders (an `if` or a `for` over state there) are the
  exception: after a failed submission they show the author's initial
  option, not the one sent; put the whole select inside the block, or keep
  the options outside a block.
- Two options of one value: the first is marked, on both sides.
- Options that a block inside the select renders, an `if` or a `for` over
  state there, are not marked: the browser renders that block again alone,
  where it does not see the select. When the page starts, the binding shows
  the value. Options in a shard inside the select are marked in the page's
  first render only.
- When such a block or shard renders again, the select shows the option of
  the signal's value, whatever the options' `selected` marks say: a signal
  that holds `"c"` selects `"c"` as soon as it is among the options.
- With `Bind` and with `value={ … }` alone, a select whose signal takes a
  value no option holds shows what the server's page shows for it: the last
  option its author marked `selected`, else the first enabled one, not in a
  disabled `<optgroup>` either (a list box, `size` above 1, shows none then).
  The mark a binding writes on the option of its value is not the author's.
  It does so in place of an option the visitor chose too. The signal keeps its
  value, and its option shows as it arrives. When the page starts, and while
  the value is the same, also as a block or shard renders the select again, an
  option the browser restored or the visitor chose stays; without one, the
  select follows its options: `qwen` once `[a]` became `[qwen, a]`. So the
  server's mark for its own value does not show where the browser stores
  another, no option's.
- The option the signal's value showed, also one chosen in a select with
  `Bind`, is no such choice: where a render gives it another value, the
  select shows the server's option.
- Where a component or a spread writes `selected` of its own on an option of a
  select with `Bind`, on an option whose value the signal also held as the
  select itself was last rendered, that mark counts as the binding's.
- A form sends the option shown, not the signal's value, and nothing for a
  list box that shows none. Where the signal may hold a value no option has,
  give "nothing chosen" an option of its own, a value the signal can hold:
  `<option value="">Choose…</option>` first, and `""` in the signal.
- `value={ … }` alone writes no signal: another option the visitor chose stays
  while it is there, until the signal changes.
- A `value={ … }` that reads state outside a block is written once, with a
  warning; to follow the state, render the options in a block inside the
  select, a `for` over the signal's list.
- The generator sees the attributes written on an option, not those a
  spread brings: do not put `selected` in a spread (`{ attrs... }`) on an
  option of a bound select or of a form's select.
- Options a component makes stand where the generator cannot see them: the
  component writes `{ OptionValue(v)... }` on each, which writes `value`, and
  `selected` when the nearest bound select around it holds `v`; outside a
  bound select it writes the value alone. A component called inside a
  select in a page the browser renders marks them the same way.

```templ
templ ColorOptions(colors []string) {
	for _, c := range colors {
		<option { OptionValue(c)... }>{ c }</option>
	}
}
```

A bound `<textarea>` whose template leaves it empty (or white space only)
gets the bound value as its content, once, as text; the binding keeps the
field current from there. Content you write stays yours, whole: the
generator writes one line feed before it, on the server and in the
browser, which the HTML parser drops after `<textarea>`, so content that
starts with a line break keeps it (a textarea with `f.Field` too; one with
neither is plain templ, where the parser drops a leading line break of
yours). Reactive text is
not allowed between a textarea's tags, so do not read the signal there. A
`<select multiple>` cannot be bound. In a keyed row:

```templ
for _, row := range rows.Get() {
	<select { BindAt(rows, row.Key, "Kind")... }>
		<option>book</option>
		<option>film</option>
	</select>
	<textarea { BindAt(rows, row.Key, "Note")... }></textarea>
}
```

Templates written before: remove every `selected` and `selected?={ … }` from
the options of a bound select, and the content of a bound textarea that
only repeated the bound value, if you like.

### A field of a row, by key

A list of rows is a signal of a slice of structs. `BindAt(rows, key, "Field")`
binds a field to one field of the row whose `Key` field equals `key`:

```templ
for _, row := range rows.Get() {
	<input type="number" step="0.01" { BindAt(rows, row.Key, "Price")... }/>
	<input type="checkbox" { BindAt(rows, row.Key, "Done")... }/>
}
```

- The row is found by its `Key`, never by its position, so the binding stays
  on its row when rows are added, removed or renumbered. The first row with
  the key counts. `Key` is an `int` or a `string` (or a named type of one) and
  `key` has the same type: `BindAt(rows, ID(1), "Price")` for `Key ID`.
- The field is a field of the row of type `string`, `bool`, `int` or `float64`,
  or a named type of one, other than `Key`; an embedded field, and a field
  promoted from one, is not bound. The elements, the options (`Lazy`,
  `Debounce`) and the parse rules are those of `Bind` for a signal of the
  field's type, with the pairs above (`string` on a number or range input
  too).
- A write replaces that one row in a new slice and sets the signal, so every
  reader of the signal runs as after any `Set`. A key that no row has shows the
  field's zero value, and what is written to it is dropped: the browser's
  console says so once in development mode. Keep a row per key in the signal.
- The server writes `value` (or `checked`) from the row in the signal; on a
  select or a textarea nothing but the binding ("A bound select or textarea"
  above). The
  marker `data-ts-model` holds the signal, the key and the field's name:
  `[SIGNAL, KEY, FIELD]`. Write no `value` of your own on an input bound this
  way: the generator would write the marker alone and two sources would
  disagree.
- `templstack generate` checks the call: the first argument is a signal of a
  slice of structs, the row has a `Key` of the key's type, and a constant field
  name is a field of the row, not `Key`, of a type `Bind` takes. A field named
  by a variable is checked when the template renders, as `f.Name` is. A Go
  helper calls `ref.BindAtRef(ctx, rows, key, field)`, or
  `ref.BindAtContentRef` for a textarea, a select, an input that writes its own
  `value` and a checkbox that writes its own `checked`.

`examples/form_rows` binds the quantity and the price of each row this way
(`docs/formrows.md`, "Rows").

A row input shared by lists of several row types is a component generic
over the row, which takes the signal, the key and the field's name as its
own parameters:

```templ
templ RowField[R any](rows Signal[[]R], key int, field string) {
	<input { BindAt(rows, key, field)... }/>
}

@RowField(lines, l.Key, "Note")
@RowField(items, it.Key, "Price")
```

- The component has one browser form for every row type: the browser takes
  the field's kind from the signal's type when it runs.
- `templstack generate` checks each call by its row type, with the messages
  above, prefixed by the call: `RowField(lines, l.Key, "Nope"): Line has no
  field "Nope"`; on `<details>` the field is a bool. A key generic too,
  `key K` with `K ~int | ~string`, is checked the same way. A constant
  `"Key"` written in the generic component is an error there, once.
- It follows the field's name from calls in `.templ` files, through calls
  by name of generic components of the same package or of another package
  of the same module (or one the same `templstack generate` run generates),
  where the name is a constant, `f.Name(...)` with constant parts, a field
  of a struct literal, or a parameter or a field of one, at most eight
  fields deep. Everything else is checked when the template renders, the
  same check as for a variable field: a component of another module, a
  method of a generic type, a component held in a variable, a call from a
  `.go` file, a name computed at run time. The server's render panics,
  naming the field (`rx.BindAt: app.Line has no field "Nope"`): the
  visitor's request gets a 500 with the error page, and the message is
  logged.
- The rows and the key are parameters of the component itself: read from a
  struct of options (`o.Rows`) they stop the block (`binds rows by o.Rows
  ... takes the rows and the key as its own parameters`), and a struct that
  holds a signal does not reach the browser in any case.
- `BindAt(...)` itself passed to a component as attributes is a generation
  error: its form depends on the element it is spread on. Spread it on the
  element inside the component, and pass the component the rows, the key
  and the field's name.

### A field of a struct

A dialog of several values keeps them in one signal of a struct.
`BindField(s, "Field")` binds a field to one field of the struct `s` holds,
with no handler per field:

```templ
{{ car := State(ctx, Car{Model: "Golf", Year: 2020}) }}
<input type="text" { BindField(car, "Model")... }/>
<input type="number" { BindField(car, "Year", Lazy)... }/>
<p>{ car.Get().Model } { car.Get().Year }</p>
```

- The field is one the struct declares itself, of type `string`, `bool`, `int`
  or `float64` or a named type of one, as for `BindAt`. The elements, the
  options and the parse rules are those of `Bind` for a signal of the field's
  type.
- A write sets the signal to a copy of the struct with that one field
  changed: the other fields keep their values and every reader of the signal
  runs once. The form field shows the signal's value when anything else sets
  it.
- The server writes `value` (or `checked`) from the struct; the marker holds
  the signal and the field's name in a list: `[SIGNAL, [FIELD]]`.
- `templstack generate` checks that the signal holds a struct and that a
  constant field name is a field it binds, with `BindAt`'s messages, naming
  `BindField`. A Go
  helper calls `ref.BindFieldRef(ctx, s, field)`, or `ref.BindFieldContentRef`
  where `Bind`'s helper is `ref.BindContentRef`.

`examples/fields` binds two fields of a `Car` signal this way.
