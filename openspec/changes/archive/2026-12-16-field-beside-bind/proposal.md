# Proposal

## Why

`Field` beside `Bind` on one control wrote `value` twice after a failed
document submission: `Field` the text sent, `Bind` the signal's value. And
after a 422 in place or a stay that keeps the values, the runtime emptied
every control of a sensitive field, also one written again while the
request was in flight (a challenge widget renewing its token, a visitor
who kept typing), which loses what was never sent.

## What Changes

- `Field` writes no `value` or `checked` on an element that has a binding
  (`Bind`, `BindAt`, `BindField`, `BindGroup`) or a reactive `Attr` or
  `Attrs` named `value` (a text-like input) or `checked`: the name and the
  aria attributes only, as beside the element's own.
- The runtime records what each control of a sensitive field holds as the
  submission's body is built, and empties only the controls that still
  hold it; a control added since is left too.

## Capabilities

### New Capabilities

### Modified Capabilities

- `forms`: "Sensitive fields are never given back" empties only what was
  submitted; new requirements "Field beside a binding" and "Sensitive
  controls written during a submission".

## Impact

- Code: `internal/templgen/forms.go`, `browser/form.js`.
- Tests: the generator's golden `formfields`, `internal/templgen/pagetest`,
  `browser/test/form.field.test.mjs`.
- Docs: `docs/formfields.md`, `docs/forms.md`.
