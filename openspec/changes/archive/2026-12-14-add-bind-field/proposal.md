# Proposal

## Why

`Bind` takes a signal of a scalar only. A dialog of six values keeps them in
a struct signal and writes one `on.Input` or `on.Change` handler per field to
copy each control's value into it. `BindAt` already binds a field of a row of
a slice signal; nothing binds a field of a struct signal.

## What Changes

- New `rx.BindField(s, "Field", options...)`: binds a form field, in both
  directions, to one field of the struct held by `s`. The sibling of
  `BindAt(rows, key, "Field")` without the row: the same field rule (an
  exported field the struct declares itself, of type `string`, `bool`,
  `int` or `float64` or a named type of one), elements, options (`Debounce`,
  `Lazy`) and parse rules as `Bind` for a signal of the field's type.
- A write sets the signal to a copy of the struct with that one field
  changed; the other fields keep their values and every reader of the
  signal runs once. The field follows the signal when anything else sets it.
- The server writes the field's `value` (or `checked`) from the struct, as
  `BindAt` does from the row.
- `templstack generate` rewrites `BindField` to `ref.BindFieldRef(ctx, ...)`
  (or `ref.BindFieldContentRef` where `Bind` writes the marker alone) and
  checks that the signal holds a struct and that a constant field name
  names a field `Bind` can bind; the render checks the rest.
- The marker `data-ts-model` gains the form `[SIGNAL, [FIELD]]`.
- `examples/fields` binds two fields of a struct signal.

Not in this change: a path through nested structs, embedded fields,
`BindGroup` of a field, a field of a derived value.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: field bindings (surface, write, server rendering,
  generation checks, helpers, marker, refused markers); the refusal of a
  foreign signal names `BindField` too.

## Impact

- Code: `rx/binding.go`, `rx/markers.go`, `rx/ref/bindat.go`, new
  `rx/ref/bindfield.go`, `internal/templgen/rewrite.go`,
  `internal/templgen/bindat.go`, `internal/templgen/implicit.go`,
  `browser/model.js`, `browser/keyedModel.js`.
- Tests: `rx/ref`, `rx` (exported names, unrewritten call), templgen golden
  and error cases, a node test of the browser module, a Chrome end-to-end
  test in `browser/e2e`, `examples/fields`.
- Docs: `docs/templates.md`, `docs/reactivity.md`, `docs/reference.md`,
  and wherever else `BindAt` is listed.
- No new dependency, no breaking change.
