# Proposal

## Why

A branch was built without a change of its own. A `<select multiple>` with a
form's `Field` marked nothing after a failed submission and kept the
`selected` its author wrote, so a visitor who unselected an option saw it
selected again, and the next save sent what the visitor had not chosen. A
checkbox group, a single select and a text input already showed what was sent.

## What Changes

- `forms` ADDED "A form's multiple select shows what was sent": once the page
  shows an outcome of the form instance (a failure, `ui.Again`'s input), a
  multiple select with a form's `Field` and no binding selects each option whose
  value (or collapsed text, without a value) is among the texts the page shows for
  its field, none when none was sent; after `ui.Again` a slice's values count
  whether or not it was sent. The `selected` its author writes stays while no
  outcome shows, on a disabled option, in a select written disabled
  (`disabled` or `disabled?={ cond }` true), and for a sensitive field. The select's
  `disabled` is read only where an option writes `selected`, once, by the
  checkbox's rule, else generation fails. A multiple written by a condition and a
  `Bind`-bound multiple select are not marked; an option a child component
  makes is marked, and the `selected` written in the component stays; the server
  and the browser write the same markup.
- `forms` MODIFIED "Values written by Field", "Values written by Field after
  Again", "The author's selected in a form's select is its initial state": a
  multiple select no longer marks nothing; the rule moves to the new
  requirement; a slice shows after `ui.Again` whether or not it was sent.
- `forms` MODIFIED "The author's checked on a checkbox is its initial state":
  the refusals of `disabled` carry one reworded text shared by the checkbox, the
  option with `selected` and its multiple select.
- `client-reactivity` MODIFIED "The author writes no selected on a bound select"
  and "An option whose value the generator cannot follow": the refusals and the
  warning of an option say `a select with a binding or a form's Field`, and a
  `value` of another type names the way out.

## Impact

`internal/templgen/boundselect.go` (`selectKind`, `formMultiple`, `option`,
`boundContent`, `disabled`, `disabledOwner`, `markedSelect`),
`internal/templgen/implicit.go`, `internal/render/context.go` (`OpenMultiple`,
`Choose`, `Marking`, `Matched`, `BoundTexts`), `internal/render/form.go`
(`FieldTexts`, `Sensitive`), `rx/ref/option.go` (`OpenMultipleRef`,
`MultipleInitialRef`), `rx/ref/form.go` (`formBound`), `browser/blockRender.js`
(`openMultiple`, `chosen`, `multipleInitial`, `formBound`), `docs/formfields.md`,
`docs/forms.md`, `docs/bindings.md`. Specification only: no code is changed here.
