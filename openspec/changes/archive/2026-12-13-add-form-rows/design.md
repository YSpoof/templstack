# Design

## Decisions taken

The project owner approved all three, and the specs are written on them.

1. **Wire name: `Items.0.Description`.** Dots only, the index a segment of
   its own. Refused:
   - `Items[0].Description`: it adds a second separator and a segment form
     `Name[N]` to parse on both sides.
   - `Items.Description` given once per row: an unchecked checkbox, a
     disabled control or an empty select sends nothing, so the values after
     it move to the wrong row. Also, an error key would match no control
     name, which breaks the focus rule and the clearing of an error on edit.
2. **One level, at most 1000 rows.** A row holds `string`, `int`, `float64`,
   `bool` and named types of those. A struct, a slice, a file field or no
   field in a row panics at start. Rows in rows, structs in rows and files in
   rows are deferred: they need two indexes in the grammar, a wider `Name`,
   and a per-row upload rule.
3. **No gaps.** The indexes of a row field in a submission run from 0
   without a break, else 400; the slice holds one row per distinct index.
   Taken after a security review, instead of filling gaps with zero rows
   under a bound of the highest index below the pair count. Why: it is
   simpler (one rule, no pair count carried into the decoder), no made-up
   row ever reaches the function, and the rows are bounded by the distinct
   names the body sends. The cost: every row must send a field, which the
   hidden key every row carries does; a row of only unchecked checkboxes
   without a key is a gap (400) when a row follows it, and is dropped when
   it is the last. A page without JavaScript writes every name again from
   the input it shows, so a removal in the middle leaves no gap.

## Context

See `proposal.md` for the motivation. What shapes the approach:

- `render.FormFields` (`internal/render/formvalues.go:76`) walks the input
  type at start into `map[path]FormField` and refuses slices of structs
  (`:106-112`). `DecodeForm` looks every body name up in that map with no
  grammar check (`:154-164`), sets it with `FieldByIndex` (`:173`), and
  makes every absent slice empty by walking all map entries (`:178-182`).
  `fieldErrors` (`ui/form.go:189`) also looks keys up directly.
- Error keys: `ValidFieldPath` (`formvalues.go:47`, used only by the test of
  the shared table) and `isErrorKey` (`browser/form.js:19`).
- A number that does not parse is a field error, and the function does not
  run (`forms` "Typed numbers that do not parse").
- A redirect wins over any returned error (`ui/formserve.go:154`). The
  runtime leaves a submit to the browser when the submitter has
  `formmethod` (`browser/form.js:68`), and ignores `formnovalidate`.
- The generator treats any non-struct field as a leaf
  (`internal/templgen/forms.go:136-140`), so a slice of structs is a leaf
  there today.
- A shard rendered again is morphed in place. Rows keyed by
  `data-templstack-key` keep their elements, and a control the visitor
  changed keeps its value (`docs/shards.md`, "Updated in place"). A handler
  may loop over a slice and build a new one with `Append`
  (`docs/expressions.md`, "Structs and slices").
- Field components (`examples/fieldcomponent`, on branch
  `orch/gaps/components`, not yet on `main`) take the form and the field's
  name as parameters, may be generic (`templ Field[T any](f ui.Form[T],
  ...)`), and read `f.Error(name)` themselves.
- Build order: `add-form-stay-flash-reset`, `add-file-uploads`,
  `add-test-helpers`, then this change. Every MODIFIED requirement is
  written on the text after all three:
  - `forms` "Fields map to the input struct" and `expression-translation`
    "Form state in expressions" take the text of `add-file-uploads`.
  - "Declaring a form", "Failure answers without JavaScript", "Other errors
    fail closed", "Reading errors and values" and "Form placement is checked
    at generation" are changed by none of the three. They are copied from
    `openspec/specs/forms/spec.md`.
  - From `add-file-uploads`: `decodePairs` (its decision 4) hosts row
    decoding, so the text values of rows work in a multipart form too, and
    file fields are `nil` in `f.Values` after a failure.
  - From `add-form-stay-flash-reset`, as decided by the owner: `cx.Stay()`
    resets the form's controls, `cx.Stay(ui.KeepValues)` keeps them, and
    `f.Reset()` clears the errors only.
  - From `add-test-helpers`: `uitest.Submit` and `FormErrors()`. The tests
    of this change need `FormErrors()` to give an empty non-nil map for
    `{"errors":{}}`. That is what decoding `{}` into a map gives, and a test
    of `examples/formrows` pins it.
  - `add-tree-handler` makes isolation of trees the default. Forms keep one
    program-wide registry, so `Name`'s lookup by form name is not affected.

## Goals / Non-Goals

**Goals:**

- Rows that work with no JavaScript, added and removed by submit buttons.
- An error per field of a row, with focus, under the same rules as other
  fields.
- Names that the generator checks, readable in reactive expressions.
- Work bounded by the size of the request.
- Nothing changes for a form without rows.

**Non-Goals:**

- A list rendered in the browser by the framework: rows in place are a
  shard.
- An error on a whole row (`Items.1`) or on the row slice (`Items`). A
  form-level error (`""`) or an error on a row's field covers them.
- A `form:"name"` struct tag. Nothing here depends on it, and nothing
  prevents it: a row's name is built from the names of the row field and of
  the leaf, whatever rule gives them, and the index segment stays separate.

## Decisions

### 1. Grammar of a field path

```
path  = ident { "." ident } [ "." index "." ident { "." ident } ]
ident = [A-Z][A-Za-z0-9_]*
index = "0" | [1-9][0-9]*      with a value below the row limit
```

- At most 8 identifiers and 256 bytes. One grammar for body names and error
  keys, on both sides: `ValidFieldPath` in Go and `isErrorKey` in
  `browser/form.js`.
- The row limit lives in one place on each side, both pinned by the shared
  table: `render.FormRows` (1000) and `formLimits.rows`. The digits rule has
  no length of its own; the value is compared with the limit.
- An index starts with a digit and an identifier does not, so a path splits
  into identifiers and at most one index without ambiguity.

### 2. Rows have a table of their own

- `FormFields` keeps returning `map[string]FormField`. A row field is one
  entry of a new kind, `rows`, under its own path (`Items`). Its leaves live
  in a map inside that entry, keyed by the leaf's name (`Price`), with index
  paths relative to the row's struct. No entry of the outer map is reached
  through a slice, so the empty-slice loop (`:178-182`) stays safe: a `rows`
  entry gets an empty slice, as a scalar slice does.
- `LookupField(fields, name) (FormField, row int, ok bool)` is the only
  lookup by name, used by `decodePairs`, the multipart decoder, `fieldErrors`
  and `Name`:
  1. A name that fails the grammar is not found. This refuses
     `Items.#.Price`, which a body can send as `Items.%23.Price`.
  2. A name without an index must be an entry that is not `rows`, so
     `Items` alone is not found.
  3. A name with an index must have a `rows` entry before the index and one
     of its leaves after it.
- At start, `collectFields` refuses, naming the form and the field:
  - a struct, a slice or a file field in a row, and a row without fields;
  - a row whose longest leaf name, with the index `999` inserted, is over
    256 bytes. Otherwise a row path that fits for low indexes would turn
    into a 400 from some row on.
  Paths without rows are not checked for length, as today, so no existing
  form changes.
- The row code goes to the new `internal/render/formrows.go`, so neither file
  nears 800 lines with `add-file-uploads` in.

### 3. Decoding of rows

- `decodePairs` makes two passes. The first looks every name up and
  collects the indexes of each row field. `rowCount` (`formrows.go`) then
  refuses indexes that do not run from 0 without a gap (decision taken 3),
  and the slices are made with one row per index. The second pass sets the
  leaves.
- The row limit of 1000 bounds the grammar and `Name`; the pairs of a body
  (1000) bound the rows sent: a row of a key and three fields takes 4
  pairs, so a form has at most about 249 rows (fewer with other fields).
  The docs state it.
- Every honest row sends at least one pair: the docs and the example give
  every row a hidden `Key` field, which also keys the row in a shard
  (decision 7).
- "A scalar given twice" works per full name, and a number that does not
  parse is a field error under the full name `Items.1.Quantity`. An absent
  row slice is made empty, not nil.

### 4. Errors of a row's field

- `fieldErrors` looks keys up with `LookupField`. `Items.1.Quantity` is
  accepted. `Items`, `Items.0`, `Items.Quantity`, `Items.#.Quantity` and
  `Customer.0.Name` are not (logged 500).
- The check is by type only. An `Invalid` for a row that was not sent is
  accepted and shows nowhere. The docs say to name rows that exist.
- Besides the key grammar, the runtime is unchanged. The 422 body, the focus
  rule and the clearing of an error on edit compare names with keys as they
  are.

### 5. `f.Name` writes the names

```go
func (f Form[T]) Name(rows string, i int, field string) string
```

```templ
for i, item := range v.Items {
	<input type="hidden" name={ order.Name("Items", i, "Key") } value={ Format(item.Key) }/>
	@Field(order, order.Name("Items", i, "Description"), "Description", item.Description)
	<input name={ order.Name("Items", i, "Price") } value={ Format(item.Price) }/>
	<span>{ order.Error(order.Name("Items", i, "Price")) }</span>
}
```

- Generation: a constant `rows` must be a row field of `T`, and a constant
  `field` a field of its row (`Order: the row of "Items" has no field
  "Prize"`). A constant `f.Error` argument may name a row's field with its
  index. `Items`, `Items.0` and `Items.Price` are refused, the last with
  the hint `a row's field takes its index, as in "Items.0.Price"`.
  `fieldPaths` learns rows for both checks.
- Server: `Name` looks the form up (`lookupForm`) and panics, naming the
  form, for an index outside 0 to 999 or a path that is no row's field. A
  panic fails the render (a logged 500).
- Browser: `Name` translates to the name built by string concatenation,
  `rows + "." + i + "." + field`, so `{ order.Error(order.Name("Items", i,
  "Price")) }` is one line. The constant parts are checked at generation,
  and the server's render of the same expression runs the run-time checks.
  A coherence case checks that both sides give the same text. Alternative:
  refuse `Name` in expressions, as `Values` is. Refused: it makes the most
  natural line fail.
- `Name` needs no render context and is not rewritten by the generator.
- A field component works unchanged in the row loop: the caller passes
  `order.Name(...)` as its name. Its `f.Error(name)` captures the form and
  the name, as for any field.

### 6. `ui.Again` shows the form again, without JavaScript

```go
func Again[T any](in T) error
```

```go
type Item struct {
	Key         int // hidden, from 1: keys the row, and makes it send a pair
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
	// validate and save
})
```

- An `Again` error carries the value. `fieldErrors` accepts it beside
  `Invalid` errors in an `errors.Join` tree and keeps the first `Again`.
  `serveForm` puts its value, with file fields cleared, in the outcome as
  the input to show (`add-file-uploads` removes the files before the page
  renders). A type other than `T` is a logged 500. `ref.FormValues` is
  unchanged.
- Document: the failure answer, 422, the page rendered with that input and
  the joined errors. The server writes every name again, so the indexes run
  from 0 to N-1.
- Why 422 and not 200: one status for every render that shows an outcome
  (`formStatus`).
- With `cx.Redirect` before it: the redirect wins, as it wins over every
  error today (`ui/formserve.go:154`). With `cx.Stay()` or
  `cx.Stay(ui.KeepValues)`: the failure, since a stay does not shape a
  failure. Both are tested.
- Remove by key, not by index: the index of a row changes when another row
  is removed.
- The buttons "Add a row" and "Remove" carry `formnovalidate`. Otherwise a
  `required` field left empty in a new row would stop the browser from
  posting them. The runtime ignores that attribute.
- Alternatives refused:
  - A redirect with the draft stored in the session: forms need no
    session, and storage is the application's.
  - `ui.Invalid("", "")`: it reads as an error with an empty message.
  - The template adds the row from `v.Add`: the removal logic would then
    live in the template.

### 7. Rows in place, with JavaScript

The framework adds nothing. The page renders its rows in a shard over a
signal of rows (`lines := State(ctx, v.Items)`), each row
`<tr data-templstack-key={ Format(item.Key) }>`. The same submit buttons
take a click handler with `on.Prevent`, so without the runtime they still
post (decision 6):

```go
// "Remove" of the row whose key is key: by key, so a second click before
// the shard's answer removes the right row.
func() {
	kept := []Item{}
	for _, it := range lines.Get() {
		if it.Key != key {
			kept = Append(kept, it)
		}
	}
	lines.Set(kept)
	order.Reset()
}
```

- "Add a row" appends a row whose key is one above the highest. Every
  submit button, "Save" and the default one included, has
  `disabled?={ order.Pending() || orderRows.Pending() }`. A 422 under way
  would bring errors keyed by the indexes it was sent with, so no row moves
  while one is pending; and until the shard answers, a removed row is still
  in the form, so Save or Enter would post it (a disabled default button
  stops implicit submission). The shard renders its rows clamped to
  `ui.FormRows`: its argument is the visitor's.
- `order.Reset()` clears the errors on a removal, because their keys name
  the old indexes. An addition appends at the end and moves nothing.
- The morph keeps every kept row's element and what was typed. The server
  writes the names again, so a removal renumbers the indexes.
- A page that does not handle the buttons in place gives them
  `formmethod="post"`. The runtime then leaves the submit to the browser
  (`browser/form.js:68`), which posts the document and gets the 422 page
  with the row added.
- Without either, the runtime would receive the 422 `{"errors":{}}`, clear
  the errors, and show no row. To keep that trap visible, the server logs a
  warning naming the form when it answers a runtime submission with an
  `Again` alone. This needs no runtime code. Alternative: the runtime loads
  the page that an "again" answer describes. Refused: that needs a second
  POST, and so a second run of the function.
- After a stay in place, `cx.Stay()` resets the controls but the shard keeps
  its rows. The page sets its rows signal in a handler of the event the
  function emits, and the example does that.

### 8. Numbers that do not parse

A row holding a number that does not parse stops the function. Without
JavaScript, "Add a row" and "Remove" then come back with that field's
error and change nothing, even when the visitor wanted to remove that very
row. The example keeps typed `int` and `float64` fields in its rows with
`<input type="number">`. A browser sends such an input empty when its text
is not a number (value sanitization), and empty decodes to 0, so a visitor
of a current browser does not meet the case. Only a crafted body or a text
input does.

- The docs say so, a server test (`uitest.Submit`) pins it, and an
  end-to-end case shows that letters typed into a number input do not block
  "Remove".
- Alternative: `string` fields parsed in the function. Refused: every
  application would write number parsing again, and the framework's typed
  decoding is the point of the example.

### 9. Values and absent rows

- `f.Values(initial)` after a failure gives the decoded rows (a number that
  did not parse as 0, other fields as sent), or the
  input `ui.Again` gave with file fields cleared. On a GET it gives
  `initial`.
- An absent row slice is empty, not nil. A page that shows one row at least
  adds it in the template.

### 10. Enter saves, and Tab is unchanged

A text field submits the form on Enter through its default button: the
first submit button in tree order (HTML, "implicit submission"). The form
starts with a submit button without a name, before every other control:

```html
<button type="submit" class="visually-hidden" tabindex="-1" aria-hidden="true"></button>
```

- It sends no name, so the function sees neither `Add` nor `Remove` and
  saves. "Save", the visible button, also has no name.
- It is moved off-screen, not hidden with `display:none` or `hidden`:
  implicit submission uses the default button only when its activation can
  run, and engines have differed on buttons not rendered. `tabindex="-1"`
  and `aria-hidden` keep it out of the Tab order and away from screen
  readers.
- Relies on implicit submission as Chrome, Firefox and Safari implement it.
  The end-to-end test checks it in Chrome only.
- Alternative: "Save" first in tree order. Refused: it would come first in
  the Tab order and in a screen reader's reading.

### 11. Shared table

`browser/testdata/forms.json`:

- `limits.rows`: 1000. `formLimits` gains `rows`, because the node test
  compares the two objects whole.
- `errorKeys`:
  - valid: `Items.0.Description`, `Items.999.Price`, `Order.Items.12.Price`,
    `A.B.C.D.E.F.G.0.H`;
  - invalid: `Items.0`, `0.Items`, `Items.01.Price`, `Items.1000.Price`,
    `0.Items.0.Price`, `Items.0.Price.0`, `Items.5.A.5` (an index only
    between two names, positional on both sides), a key with an index at
    257 bytes (valid at 256),
    `Items.-1.Price`, `Items.0.1.Price`, `Items..0.Price`, `Items.#.Price`,
    `A.B.C.D.E.F.G.H.0.I`.
- Answers:
  - `shown again`: runtime 422 with `{"errors":{}}`, reaction errors `{}`;
    document 422 with the page.
  - `row error`: runtime 422 with the key `Items.1.Quantity`.
  - client only: `two indexes` (`"server": false`, `malformed response`).
  - The case name `again` is taken (the redirect to the page itself).

## Compatibility

Nothing changes for a form without rows:

- Grammar: every old valid path is made of identifiers only, which the new
  grammar accepts unchanged. An old invalid path becomes valid only with
  exactly one index between two identifiers. The pinned invalid keys of
  `forms.json` have none (`1Email` is no index), so they stay invalid.
- Server: `LookupField` finds a name with an index only through a `rows`
  entry, which a form without rows lacks. Such a name stays a 400 in a body,
  a logged 500 in `Invalid`, and an error at generation in a constant
  `f.Error`. A name that fails the grammar was never a map key, so the new
  first check changes no answer.
- Start: only types that panicked before are accepted now. The name-length
  check covers rows only.
- Runtime: a server without rows never sends an index. A server of another
  build is met only after the 412 reload.
- `ui.Again`, `f.Name`: new names. An existing call changes nothing.

## Risks / Trade-offs

- [Indexes shift on a removal in place] → Remove by key, `f.Reset()`, and
  buttons disabled while pending (decision 7).
- [A page forgets to handle the buttons in place] → `formmethod="post"` in
  the docs, and the server's warning (decision 7).
- [A number that does not parse blocks the buttons] → Number inputs, the
  docs, tests (decision 8).
- [Rows of only checkboxes without a key] → Such a row is a gap (400) when
  a row follows it, so the docs require a hidden key per row.
- [A shard's rows come from the visitor] → Clamp them to `ui.FormRows`
  before rendering, and disable every submit button while the shard is
  pending (decision 7).
- [An error for a row that was not sent] → It shows nowhere. Documented.
- [`ui.Again` is a 422] → Monitoring counts it as a client error.
  Documented.
- [Reload after a row added without JavaScript] → The browser asks to post
  again. `Again` saves nothing, so the repeat is harmless.
- [Off-screen default button] → Relies on implicit submission in all
  engines; only Chrome is tested end to end.
- [Field components on a branch] → `examples/fieldcomponent` is on
  `orch/gaps/components`. Task 5.1 needs it merged first.

## Migration Plan

Additive. Templates that use `f.Name` or a row's error key need `templstack
generate`. Rollback: remove the row field, and the names of its rows are a
400 again.
