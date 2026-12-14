# Proposal

## Why

A service order holds item rows, each with a description, a quantity and a
price, and the application posts them as one form. Forms take no slice of
structs today (`add-forms` deferred it), so the application writes
`items[0].description` by hand, which the decoder refuses, and gets no error
per field of a row.

## What Changes

- A form's input struct may hold a slice of structs: its rows. A row's field
  is named `Items.0.Description` in the body: the Go field names, with the row
  index as a segment between them. Rows work without JavaScript.
- Row `N` takes the values named with `N`. The indexes of a row field run
  from 0 without a gap, else the submission is a 400, and the slice holds
  one row per index sent. An absent slice is empty. Indexes run from 0 to
  999, without leading zeros. Each row carries a hidden key field, so that
  it always sends a pair.
- One level: a row holds scalars and named scalars only. These panic at
  start: a row holding a struct, a slice, a file field or rows, and a row
  whose names would exceed 256 bytes.
- Errors name a row's field by its path: `ui.Invalid("Items.1.Quantity",
  "must be positive")` and `f.Error("Items.1.Quantity")`. The focus rule finds
  the control of that name. The error key form gains one index segment on
  both sides (**wire contract change**; nothing changes for a form without
  rows).
- `f.Name("Items", i, "Description")` gives the name of a row's field, on the
  server and in reactive expressions. The generator checks its constant
  parts, and those of `f.Error`.
- `ui.Again(in)` shows the form again as a failure, with the input the
  function gives and no other error. Submit buttons use it to add or remove a
  row without JavaScript.
- With JavaScript an application renders its rows in a shard over a signal of
  keyed rows. The framework adds nothing for that beyond the above.
- A new example, `examples/formrows`: a service order using the shared field
  components in its rows.

Not in this change: rows inside rows; structs, slices or files in a row; a
`form:"name"` struct tag; an error on a whole row or on the row slice.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `forms`:
  - the field rule accepts rows; decoding of row names, without gaps;
  - the error key form; errors and values of rows;
  - the generator's check of row paths; `f.Name`;
  - showing the form again with `ui.Again`.
- `expression-translation`: `f.Name(...)` translates to the same name in
  reactive expressions and handlers.

## Impact

- Code:
  - `internal/render` (`formvalues.go`, new `formrows.go`)
  - `ui` (`form.go`, `formserve.go`)
  - `internal/templgen/forms.go`, `internal/transpile/form.go`
  - `browser/form.js`, the shared table `browser/testdata/forms.json`
  - new `examples/formrows`
- Docs: `docs/forms.md`, `docs/expressions.md`, `docs/templates.md`,
  `docs/reference.md`.
- Built after `add-form-stay-flash-reset`, `add-file-uploads` and
  `add-test-helpers`, which edit the same files and requirements or provide
  the test client. This change is written on their text. The example also
  needs `examples/fieldcomponent` on `main`.
- Compatibility: additive. The runtime and the server must be of the same
  build to exchange row keys, which the build check already ensures.
