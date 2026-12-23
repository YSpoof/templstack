# Forms: rows

A slice of structs in a form's input: rows posted together, added and removed.
The form itself, and each section named here but not held, is in `docs/forms.md`.

## Rows

For rows that each submit alone, see "One form, many instances".

A slice of structs holds rows: the items of an order, each with a
description, a quantity and a price, posted as one form. It works without
JavaScript, and each field of a row takes its own error.

```go
// examples/form_rows/order.go
type Item struct {
	Key         int // hidden: keys the row, and makes it send a pair
	Description string
	Quantity    int
	Price       float64
}

type Order struct {
	Customer string
	Items    []Item
	Add      bool // the button "Add a row"
	Remove   int  // the button "Remove" of a row sends its Key; 0 is none
}
```

- A row's field is named with the row's index between the names:
  `Items.0.Description`, `Order.Items.12.Price` for rows in a nested struct.
  An index runs from 0 to 999, in decimal, without leading zeros; any other
  name of a row field is a 400 before the function runs: `Items.01.Price`,
  `Items.1000.Price`, `Items.Price`, `Items` alone, an index after a field
  that holds no rows (`Customer.0.Name`).
- Write the names with `f.Name(rows, i, field)`: `order.Name("Items", i,
  "Price")` is `Items.2.Price` for `i` 2, in the page the server renders and
  in reactive expressions and handlers, where it is the same text built in
  the browser. `templstack generate` checks constant parts: `Order: the row
  of "Items" has no field "Prize"`. On the server an index outside 0 to 999,
  or a path that is no row's field, panics, naming the form (a render
  failure: a logged 500).
- One level: a row holds `string`, `int`, `float64` and `bool` fields,
  named types of them, and `*bool`, `*int` and `*float64` fields
  (`docs/formfields.md`, "A choice that must be made"). A struct, a slice (rows in a row), a file field, or
  no field in a row, and a row whose longest name with the index 999 is over
  256 bytes, panics at start, naming the form and the field. A row field may
  stand in a nested struct, its row's struct counting as one of the 8
  levels.
- The indexes of a row field run from 0 without a gap, else the
  submission is a 400 before the function runs: `Items.0` and `Items.2`
  without `Items.1` is refused, and so is `Items.999` alone. The slice holds
  one row per index sent, in index order, so every row the function gets
  was named in the body. An absent row slice is empty, not nil: a page that
  shows one row at least adds it (`order.Values(Order{Items: []Item{{Key:
  1}}})`). A field of one row given twice is a 400; a value that does not
  parse (a number, a bool) is a field error under its full name,
  `Items.1.Quantity`.
- Every row must send at least one field: give each a hidden key field. An
  unchecked checkbox, a disabled control or an empty select sends nothing,
  so a row of only those, without a key, is a gap when another row follows
  it (a 400), and is dropped when it is the last. A page without
  JavaScript renders every name again from the input it shows, so a row
  removed in the middle leaves no gap. The rows are bounded by the names a
  body holds: at most 1000 pairs, so a key and three fields per row make
  about 249 rows, fewer with other fields.
- A page or shard answer writes the form's errors once, in its signal table,
  whatever the number of rows; each control's markers name the form.
- Errors name a row's field by its path: `ui.Invalid("Items.1.Quantity",
  "must be positive")`, `order.Error(order.Name("Items", i, "Quantity"))`.
  `Invalid` of the row field (`Items`), a row (`Items.1`) or a row's field
  without its index (`Items.Quantity`) is a logged 500. The check is by type
  only: an error for a row that was not sent shows nowhere, so name rows
  that exist. The runtime's 422 carries the key as it is, focus moves to the
  control of that name, and an edit of it clears that error, as for any
  field.
- Rows are not files: rows of text beside a file field at the top level are
  a multipart form like any other.
- `ui.FormRows` is the row limit, 1000: `Name` panics for the index 1000,
  which fails the render (a logged 500). The rows argument of a shard and
  its state come from the visitor, up to 100000 elements each, so bound them
  before every use, rendering and totals alike: `examples/form_rows` refuses
  more than its 50 rows, in the keys or in the amounts, and an amount's
  text over 64 bytes, with `ui.Fail(http.StatusBadRequest)` before anything
  else. Each signal's value is written once per answer, in its signal
  table, so the answer grows with the rows: its shard answers 50 rows in
  136 KB, and 1000 rows (`ui.FormRows`) in 2.7 MB and some 0.15 s.

### Adding and removing rows: `ui.Again`

`ui.Again(in)` returned by the function shows the form again with the input
`in`: a failure, 422, the page rendered with `f.Values` giving `in` (its file
fields cleared) and the errors of the `ui.Invalid` joined to it, none when
alone. The buttons "Add a row" and "Remove" post the form, and the function
changes the rows. What the function puts in `in` is shown to the submitter
and travels to their browser whole, also a field no control shows, but for
sensitive and file fields (member `o`, "What a refused form writes back"):
put nothing there the visitor may not see, such as a record loaded to fill
it:

```go
// examples/form_rows/order.go
var order = ui.NewForm("formrows.order", func(cx *ui.Cx, in Order) error {
	switch {
	case in.Add:
		if len(in.Items) >= maxRows {
			return errors.Join(ui.Again(in), ui.Invalid("", "An order holds at most 50 rows."))
		}
		in.Items = append(in.Items, Item{Key: nextKey(in.Items)})
		return ui.Again(in)
	case in.Remove > 0:
		in.Items = slices.DeleteFunc(in.Items, func(it Item) bool { return it.Key == in.Remove })
		return ui.Again(in)
	}
	// check and save, as any form
})
```

```templ
// examples/form_rows/app.templ
{{ v := order.Values(fresh()) }}
{{ ids := rowIDs(keys.Get()) }} // "item-" and the key, unique
for i, key := range keys.Get() {
	{{ id := ids[i] }}
	{{ item := itemAt(v.Items, i, key) }} // the row shown again, or an empty one
	<tr data-templstack-key={ Format(key) }>
		<td>
			<input type="hidden" name={ order.Name("Items", i, "Key") } value={ Format(key) }/>
			@Field(order, id+"-description", order.Name("Items", i, "Description"), "Description", item.Description)
		</td>
		...
		<td><button type="submit" name="Remove" value={ Format(key) } formnovalidate>Remove</button></td>
	</tr>
}
```

- The server writes every name again, so the indexes run from 0 to N-1
  whatever was removed. Remove by key, not by index: the index of a row
  changes when another one goes.
- Give the buttons `formnovalidate`: a `required` field left empty in a new
  row would stop the browser from posting them. Cap "Add" in the function.
- Of several `Again` the first wins; one of another type than the form's
  input is a logged 500. `cx.Redirect` wins over it, as over any error.
  `cx.Stay()` and `cx.Stay(ui.KeepValues)` do not change it: the answer is
  the failure.
- It is a 422, the status of every render that shows an outcome: monitoring
  counts it as a client error. A reload asks to post again; `Again` saves
  nothing, so the repeat is harmless.
- A number that does not parse stops the function, so "Add" and "Remove"
  come back with that field's error and change nothing. Use `<input
  type="number">` for numbers in rows: a browser sends it empty when its
  text is no number, which decodes to 0, so only a crafted body or a text
  input meets the case.
- Enter in a text field submits through the form's default button, the
  first submit button in tree order. Put one without a name first, moved
  off-screen (not `display:none` or `hidden`, which engines may skip), out
  of the Tab order and away from screen readers, so Enter saves and never
  adds a row; "Save" has no name either:

  ```html
  <button type="submit" class="visually-hidden" tabindex="-1" aria-hidden="true"></button>
  ```

  This relies on implicit submission as Chrome, Firefox and Safari implement
  it; `examples/form_rows` checks it in Chrome.
