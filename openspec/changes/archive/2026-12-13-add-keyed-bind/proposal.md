# Proposal

## Why

`Bind` takes a signal of a scalar only, so an input of a row rendered from
a slice signal cannot be bound to its field. `examples/formrows` writes an
`on.Input` handler per input and the helpers `put` and `drop` to keep a
signal of the rows' amounts, and still renders each input's `value` from
the form, not from the signal. Every list of rows with a live value pays
the same.

## What Changes

- New `rx.BindAt(rows, key, "Field", options...)`: binds a form field, in
  both directions, to one field of the row of a slice signal whose `Key`
  field equals `key`. The same elements, options (`Debounce`, `Lazy`) and
  parse rules as `Bind`, by the field's type.
- A row is found by its `Key` field, never by its index: a binding follows
  its item when rows are added, removed or renumbered. The first row with
  the key counts. A key absent from the slice shows the field's zero value,
  and a write to it is dropped.
- A write replaces that one row in a new slice and sets the signal; the
  signal's other readers run as after any `Set`. On a shard's own state,
  typing sends no shard request; the values travel with the shard's next
  request, as all its state does.
- The server writes the field's `value` (or `checked`) from the row in the
  signal. After a failed submission the input shows the signal's value;
  the page seeds the signal from the form's values.
- `templstack generate` rewrites `BindAt` to `ref.BindAtRef(ctx, ...)` (or
  `ref.BindAtContentRef` where `Bind` writes the marker alone) and checks a
  constant field name against the row type, `Key` and its type, and the
  field's type; the render checks the rest.
- `Bind` (and `BindAt`) of a `string` to a `number` or `range` input: the
  signal holds the field's text as the browser reports it, `""` while it
  is not a number. This lets a total parse what the form will submit
  (`rx.ParseDecimal`), with no float.
- The marker `data-ts-model` gains the form `[SIGNAL, KEY, FIELD]`: the
  signal by its entry (by identity once `add-signal-table` lands), the key
  and the field name in the marker.
- `examples/formrows` binds its quantity and price inputs: the handlers,
  `put` and `drop` go; 428 lines become 380 with `add-parse-decimal`.

Not in this change: rows in rows (nested slices), maps, radio groups
(`BindGroup` by key), a field of a struct inside a row, reordering rows.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: keyed bindings (surface, row identity, missing key,
  field types, server rendering, generation checks, writes, helpers,
  marker, refused markers); `Bind` of a string to a number input; the
  refusal of a foreign signal names `BindAt` too.

## Impact

- Code: `rx/binding.go`, `rx/ref/bind.go` (or a new `rx/ref/bindat.go`),
  `internal/templgen/rewrite.go`, new `internal/templgen/bindat.go`,
  `browser/model.js`, new `browser/keyedModel.js`.
- Tests: `rx/ref` tests, `rx/exported_test.go`, templgen golden and error
  cases, new `browser/testdata/keyedbind.json`, new node test
  `browser/runtime.keyedmodel.test.mjs`, `examples/formrows` unit and
  end-to-end tests.
- Docs: `docs/templates.md`, `docs/reactivity.md`, `docs/forms.md`,
  `docs/shards.md`, `docs/reference.md`.
- Builds after `add-parse-decimal` (the example uses it). Independent of
  `add-signal-table` in format; whichever lands second adapts the payload
  decode of `browser/model.js`.
- No new dependency, no breaking change.
