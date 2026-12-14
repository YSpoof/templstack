# Design

## Decisions taken

The owner took each of the open points as recommended.

1. **The key field is the fixed name `Key`.** `docs/forms.md` already tells
   every row to carry a hidden key field, and `examples/formrows` names it
   `Key`; one argument fewer on every call. Refused: `BindAt(rows, "ID", id,
   "Price")`, a second string per call for a choice made once per row type.
2. **A write to a key that no row has is dropped; a read shows the zero
   value.** Refused: adding `R{Key: key, Field: v}`, which resurrects removed
   rows (below).
3. **A `string` field binds to number and range inputs, for `Bind` as well as
   `BindAt`**: one table of field type and input type pairs for both; needed
   by the example (decision 5).
4. **The example completes the values to the keys in the shard's render**
   (`{{ amounts.Set(amountsFor(keys.Get(), amounts.Get())) }}`), relying on
   the rule of `docs/shards.md` that a value the server renders for the
   shard's own state wins over the one sent, unless the browser changed it
   meanwhile. Task 1.1 proved it before anything else was built: it held.
5. **A field name given by a variable is allowed and checked when the
   template renders**, as `f.Name` is (a component taking the field's name).
   Refused: constants only.

## Context

See `proposal.md` for the motivation. Current state:

- `rx.Bind[T ~string | ~bool | ~int | ~float64](s Signal[T], options
  ...BindOption)` (`rx/binding.go`); generated to `ref.BindRef` or
  `ref.BindContentRef` (`rx/ref/bind.go`), which write `value` (or
  `checked`) and the marker `data-ts-model="TOKEN [SIGNAL] OPTIONS"`;
  `BindGroup` writes `[SIGNAL, VALUE]`. The generator picks the content
  form on a `textarea`, a `select` or an element that writes its own
  `value`/`checked` (`internal/templgen/rewrite.go`, `bindKind`).
- `browser/model.js`: `bindModel` decodes the payload, refuses a
  non-scalar signal, picks a model by element and type code (`modelFor`):
  text (`t` with text inputs, `textarea`, `select`), checkbox (`b`),
  number (`i`/`f` with `number`/`range`, unparsable text leaves the signal
  alone). The models use the signal's `get`, `value`, `set` and its
  optimistic layers (`clearLayers`, `hasLayers`); `followReset` reads the
  field a task after a form reset; waiting writes flush on `change`,
  before a handler, on submit, and on dispose while connected.
- `browser/reactive.js`: `set` compares by content (`sameValue`,
  canonical JSON) and notifies every subscriber; there are no per-field
  subscriptions.
- Values travel typed (`internal/render/values.go`): a struct is an object
  of its Go field names; an `int` a decimal string. A plain capture in a
  payload is its scalar entry (`ScalarEntry`).
- The generator already checks constant field names: `f.Name(rows, i,
  field)` and `f.Error(path)` against the form's input type
  (`internal/templgen/forms.go`, `formRowName`, `formField`).
- Shards (`docs/shards.md`): state made inside a shard is sent with each
  request; only a change of an argument asks for a render. In the new
  content, the server's value for a signal of the shard's scope wins
  unless the browser changed it meanwhile; then the shard asks once more
  (`decodeSignal` in `browser/wire.js`).
- Forms: after `cx.Stay()` the runtime resets the controls, dispatches the
  events, and bound fields write their reset value a task later
  (`docs/forms.md`, "Staying on the page").
- `add-signal-table` moves signal values out of markers: a marker then
  refers to a signal as `[id]`.

## Goals / Non-Goals

**Goals:** bind a row's field by key, two-way, with `Bind`'s elements,
options and parse rules; no new concept beside "a binding"; the example's
hand-written plumbing gone.

**Non-Goals:** nested rows, maps, radio groups by key, a struct field
inside a row, reordering, per-row signals, a writable view of a signal
usable outside bindings.

## Decisions

1. **Surface: `BindAt`.**

   ```go
   // rx/binding.go
   func BindAt[R any, K ~int | ~string](rows Signal[[]R], key K, field string, options ...BindOption) templ.Attributer
   // rx/ref (generated forms, and for Go helpers)
   func BindAtRef[R any, K ~int | ~string](ctx context.Context, rows rx.Signal[[]R], key K, field string, options ...rx.BindOption) templ.Attributer
   func BindAtContentRef[R any, K ~int | ~string](ctx context.Context, rows rx.Signal[[]R], key K, field string, options ...rx.BindOption) templ.Attributer
   ```

   Same concept as `Bind` (a binding), same options, same element rules;
   the field name is a string, checked against the row type at generation
   when constant, as `f.Name` checks a row's field, and at render always.
   Refused:
   - `Bind(rows, i, "Price")`, by index: Go has no overloading, so it is a
     second function anyway, and an index follows the position (decision
     2).
   - A typed accessor, `BindField(rows, key, func(r *Row) *string { return
     &r.Price })`: pointers are outside the vocabulary; the server would
     have to find the field by calling the function on a probe and
     comparing addresses. Too clever for one string it replaces.
   - A derived writable signal, `At(rows, key).Field("Price")` returning a
     `Signal[string]`: it generalizes (`Get`, `Set`, `Bind` anywhere), but
     it is a second kind of signal through every capture site (markers,
     shard state, the signal table, the translator's `Get`/`Set`), and a Go
     method cannot have type parameters, so the field's type would be a
     type argument written by hand (`Field[string](...)`). One new
     function over a new kind of signal.

2. **Identity: the `Key` field.** A row is the first element whose `Key`
   equals `key`, looked up at every read and every write, on both sides.
   An index would follow the position: after "Remove" in place, until the
   shard answers, the inputs of later rows would show and write their
   neighbor's values. `Key` is an `int` or a `string` (or a named type of
   one), the key argument of the same type; a float (`NaN`) or a bool make
   poor keys. The DOM row stays keyed by `data-templstack-key`, as today.

3. **Types.** The field is `string`, `bool`, `int` or `float64` (or named
   of one), not `Key` (writing it would move the binding to another row).
   Pairs and parsing are `Bind`'s for a signal of the field's type
   (decision 5 adds `string` with `number`/`range`): `int`/`float64` with
   a number or range input, unparsable text leaves the field unchanged;
   `bool` with a checkbox; `string` with text inputs, `textarea`, `select`,
   and number or range inputs.

4. **A missing key: shown as the zero value, writes dropped.** A row
   absent from the slice shows `""`, `0` or unchecked, and every write is
   dropped: typed text, a waiting write flushed on dispose, a reset's read.
   In development the console notes it once per binding. Why not add the
   row: three paths write after a row's removal: the reset after a save
   (the event handler empties the values, then each old input writes its
   reset value a task later), the dispose flush of a debounced field, and
   typing in a removed row before the shard answers. Each would add an
   orphan row, which counts against the row bound and comes back when
   "Add" reuses the key (`nextKey` reuses the highest key once it is
   removed). The cost: the values must hold a row per key before typing,
   which the author keeps (decision 7 shows how).

5. **`string` on a number input, for `Bind` too.** The field's value as the
   browser reports it is exactly what the form submits: a valid
   floating-point number or `""`. A total that parses that text with
   `rx.ParseDecimal` agrees with the saved total by construction. A
   `float64` field would read it through a float in the browser. The model
   is the text model (`value` property, `input` and `change`); a value the
   input cannot show or moves (`"abc"` on a number input, `""` or `"150"`
   on a range input) shows what the browser makes of it, and the signal
   follows it, as the number model's does, unless an optimistic layer is open.

6. **A write replaces one row.** The browser builds a view per (signal,
   key, field), shared by the bindings of that triple:
   - `get`/`value`: the field of the first row with the key, read through
     the slice signal's `get`/`value` (so a layer shows), or the zero value;
   - `set(v)`: from the slice's `value()`, the first row with the key; none:
     dropped (decision 4); equal field: nothing; else a new array with a
     new object for that row, every other element shared, then the slice
     signal's `set`;
   - layers (`clearLayers`, `hasLayers`) act on the slice signal.

   The models of `model.js` take the view as they take a signal; the
   `followers` and `clicking` maps key on the view.

   Cost: every reader of the slice runs on each keystroke. With 50 rows in
   the example that is about 100 bindings (each a lookup of 50 rows), 50
   line totals (each a lookup) and one total (50 lookups of 50): about
   10 000 comparisons, plus two canonical JSON texts of about 3 KB in
   `sameValue`. Well under a millisecond; rows are bounded (`maxRows`, and
   1000 by `ui.FormRows`). Fine-grained signals per row are refused: they
   need identities per row that survive shard renders and a wire form for
   them, for a cost that does not show. The end-to-end test logs the time
   from input to total for 50 rows (task 4.3), without a threshold.

   Server: the server never writes through a binding; `BindAtRef` reads
   the row (reflection: the first element whose `Key` field equals `key`)
   and writes `value` with `render.Format` of the field, or `checked`;
   the zero value for a missing key.

7. **Shards.** A keyed binding works on any signal of the render, so also
   on a shard's own state; typing writes that state, which is no argument,
   so no request; the next request carries it. The example keeps the
   documented shape: the keys are the shard's argument (structure), the
   amounts its own state (values). Because the page's "Add a row" cannot
   reach the shard's state and writes to a missing key are dropped, the
   shard completes the values to the keys on each server render:

   ```templ
   {{ amounts.Set(amountsFor(keys.Get(), amounts.Get())) }}
   ```

   before any marker captures `amounts`. The new content declares that
   value, which wins over the one sent (`decodeSignal`); if the user typed
   meanwhile, the browser's value stays and the shard asks once more,
   which completes it again. A new row's inputs exist only in that new
   content, so they always find their key. "Remove" no longer drops the
   amount: totals walk the keys, "Add" is disabled while the shard is
   pending, and the answer's completion drops it.

8. **Forms.** Inputs keep their `name` (`order.Name("Items", i,
   "Price")`) for the submission; the binding is the live value only. The
   binding writes `value`, so the signal wins: write no `value` of your
   own (the generator would then write the marker alone and two sources
   would disagree). The page seeds the signal from the form's values, so
   after a failed submission (no JavaScript, or `ui.Again`) the inputs
   show what was submitted: `State(ctx, amountsOf(order.Values(fresh()).Items))`.
   With the runtime a 422 changes no field and no signal. A number that
   went through the `float64` field comes back in its text form (`1.50`
   shows `1.5`), as today.

9. **The marker.** `data-ts-model="TOKEN [SIGNAL, KEY, FIELD] OPTIONS"`:
   three members, so it is told from `[SIGNAL]` and from `BindGroup`'s
   `[SIGNAL, VALUE]` by length. `KEY` is the key's scalar entry (an `int`
   as a decimal string, a `string` as itself), read by the type of the
   row's `Key` from the signal's descriptor; `FIELD` the Go field name.
   `SIGNAL` is whatever a signal entry is: the inline `[id, TYPE, value]`
   today, `[id]` once `add-signal-table` lands; the key and the field stay
   in the marker. The browser checks: the type is a slice of structs, `Key`
   is `i` or `t`, `KEY` decodes as it (an `int` in the 64-bit range),
   `FIELD` names a scalar field other than `Key`, the pair has a model;
   otherwise it skips and reports (the values stay out of the console).

10. **Generator.** `BindAt` joins `bindKind` with forms `BindAtRef` and
    `BindAtContentRef`; the content form follows `Bind`'s rule, with
    `checked` for a `bool` field. A new `internal/templgen/bindat.go`
    checks, from the types: the first argument is `rx.Signal[[]R]` with
    `R` a struct; `R` has a `Key` field whose type is the key's type; a
    constant field names an exported field of `R` other than `Key`, of a
    bindable type. Messages name the row type, as `formRowName` does:
    `Amount has no field "Prize"`, `Row needs a Key field of type int to
    be bound by key`.

## The example before and after

`examples/formrows` in the `push-int` line, measured with both changes
(scratch copies in `.templstack/plan-rows/`):

| File | Before | After |
| --- | --- | --- |
| `app.templ` | 146 | 135 |
| `order.go` | 282 | 245 |
| Both | 428 | 380 |

`add-parse-decimal` alone takes `order.go` to 255 (`cents`, 27 lines).
This change removes `put` (10), `drop` (11), two handler bodies (8) and
their comment lines, and adds `amountsFor` (10) and the completion line.

`app.templ`, a row's inputs, before:

```templ
<input type="number" step="1" id={ id + "-quantity" } name={ quantity } value={ Format(item.Quantity) } { Class("input", "input-error", order.Error(quantity) != "")... } aria-invalid={ If(order.Error(quantity) != "", "true", "false") } aria-describedby={ id + "-quantity-error" } { on.Input(func(e Event) {
	a := amountOf(amounts.Get(), key)
	a.Quantity = e.Value()
	amounts.Set(put(amounts.Get(), a))
})... }/>
...
<input type="number" step="0.01" id={ id + "-price" } name={ order.Name("Items", i, "Price") } value={ Format(item.Price) } aria-invalid={ ... } { on.Input(func(e Event) {
	a := amountOf(amounts.Get(), key)
	a.Price = e.Value()
	amounts.Set(put(amounts.Get(), a))
})... }/>
...
keys.Set(without(keys.Get(), key))
amounts.Set(drop(amounts.Get(), key))
order.Reset()
```

After:

```templ
} else {
	{{ amounts.Set(amountsFor(keys.Get(), amounts.Get())) }}
	...
	<input type="number" step="1" id={ id + "-quantity" } name={ quantity } { BindAt(amounts, key, "Quantity")... } { Class("input", "input-error", order.Error(quantity) != "")... } aria-invalid={ If(order.Error(quantity) != "", "true", "false") } aria-describedby={ id + "-quantity-error" }/>
	...
	<input type="number" step="0.01" id={ id + "-price" } name={ order.Name("Items", i, "Price") } { BindAt(amounts, key, "Price")... } aria-invalid={ ... }/>
	...
	keys.Set(without(keys.Get(), key))
	order.Reset()
```

`order.go`, before: `Amount{Key int; Quantity, Price string}`, `amountsOf`,
`amountOf`, `put`, `drop`, `cents` (25 lines), `lineCents` with `cents`,
`money`, `totalText`, the check `!cents(rx.Format(it.Price)).OK`.

After: `put`, `drop` and `cents` gone; new

```go
// amountsFor returns an amount per key, in the keys' order: the one amounts
// holds, or an empty one for a row added in place. It runs on the server.
func amountsFor(keys []int, amounts []Amount) []Amount {
	out := make([]Amount, len(keys))
	for i, k := range keys {
		out[i] = amountOf(amounts, k)
	}
	return out
}

func lineCents(a Amount) int { return rx.ParseInt(a.Quantity).Value * rx.ParseDecimal(a.Price, 2).Value }
```

and the check `!rx.ParseDecimal(rx.Format(it.Price), 2).OK`. `Amount`
keeps `string` fields: they hold what the form will submit (decision 5).
`amountsOf`, `amountOf`, `money`, `totalText`, `nextKey`, `without`,
`itemAt` (for `Description`, still a field component) and `rowIDs` stay.

## Risks / Trade-offs

- [A row added without its values entry types into nothing] → the
  development console report (decision 4); the docs' rows section and the
  example complete the values in the shard's render.
- [Task 1.1 finds that a `Set` in a shard's render does not reach the
  browser] → the example falls back to adding the entry where the key is
  added inside the shard (the saved handler) and to a page-level event for
  "Add a row"; the change's surface does not move.
- [A typed key whose type differs from `Key`'s, an `int` constant against a
  named key type] → the generator names both types.
- [Two bindings of the same row field on one page] → they share the view
  (decision 6), as two `Bind` of one signal share its followers.

## Migration Plan

Additive; `string` on a `number` input was skipped and reported before and
now binds. A package with its own top-level `BindAt` that imports `rx`
with a dot no longer compiles; rename it.
