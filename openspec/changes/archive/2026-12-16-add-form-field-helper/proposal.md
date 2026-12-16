# Proposal

## Why

Every control of a form repeats the same hand-written attributes: its
`name`, the value kept from a failed submission, and, for accessibility,
`aria-invalid` and `aria-describedby` pointing at the error's element. They
are easy to get wrong, and nothing stops a template from writing a password
back into the page after a failed submission.

## What Changes

- `f.Field(path)`, spread on an `<input>`, `<select>` or `<textarea>`,
  writes the control's `name`, the value kept from a failed submission
  (`value` for a text-like input, `checked` for a checkbox or radio whose
  own value matches), and, while the field has an error, `aria-invalid="true"`
  and `aria-describedby` naming its error element. In the browser both
  aria attributes follow the form's errors in place.
- `f.ErrorFor(path)`, spread on the element that shows the field's error,
  writes its `id`: unique in the page for each form, instance and path.
- `templstack generate` checks both: a constant path names a field, `Field`
  stands on a form control that has no `name`, `aria-invalid` or
  `aria-describedby` of its own, `ErrorFor` on an element without `id`.
- `ui.Sensitive(paths...)`, an option of `ui.NewForm`, names fields that
  are never given back: `f.Values` gives them zeroed after a failure,
  `Field` writes no value for them, and the runtime empties their controls
  after an answer in place that keeps the controls (422, `cx.Stay(ui.KeepValues)`).
  A path that is no field, given twice, a file field or a row's field panics
  at start, naming the form.
- The explicit style (`name="X" value={ v.X }`) keeps working unchanged.

## Capabilities

### New Capabilities

### Modified Capabilities

- `forms`: field attributes written by `Field`, error element ids by
  `ErrorFor`, both following errors in place; sensitive fields cleared on
  every path that gives submitted values back; `Values` and the rewritten
  methods extended accordingly.

## Impact

- `ui`: `Form.Field`, `Form.ErrorFor`, `Sensitive`; `FormOption` gains the
  sensitive paths.
- `rx/ref`: `FormField`; `FormRef`'s marker carries the sensitive paths.
- `internal/render`: the field's shown value, the error id, the sensitive
  mark and clearing.
- `internal/templgen`: rewrite of `Field`, checks of `Field` and `ErrorFor`.
- Browser runtime: `form.js` binds the field marker `data-ts-field` and
  empties sensitive controls; `bind.js` dispatches the new marker.
- Docs: `docs/forms.md`, `docs/templates.md`; example `examples/forms`.
