# Proposal

## Why

One branch (`orch/form4/build`) was built without a change of its own, after the
change `2026-12-21-a-reshown-control-shows-what-was-sent`, and it changes rules
that change wrote into `forms`.

- A checkbox with `checked` and `Field` read its `disabled` only after it had
  split `checked` off the attributes, so `if locked { checked disabled }` passed
  and the box counted as enabled: after a failed submission it showed disabled
  and unchecked.
- The condition of `disabled?={ cond }` is evaluated twice, and the earlier rule
  allowed a variable, a field or a constant: templates that generated before
  (`!s.Editable`, `a || b`, `n == 0`, `*p`) were refused, with an error that did
  not name the way out for a call.
- A hidden input over a `bool` with a bare `value` or `value=""` sent `""`, no
  bool, on every submission, and was accepted. The error for a computed value did
  not say how to write one.

## What Changes

- `forms` MODIFIED "The author's checked on a checkbox is its initial state":
  `disabled` is read over all the attributes of the checkbox, so a `disabled`
  beside `checked` in a conditional is refused; the condition of
  `disabled?={ cond }` is any expression that calls nothing (constants,
  identifiers, selectors, unary and binary operators, indexes, a dereference, a
  conversion to a basic type, over such operands), and a call, a receive or a
  function literal is refused with a message that names the way out:
  `{{ ro := can(ctx, "edit") }}` before the element and `disabled?={ ro }`.
- `forms` MODIFIED "Field and ErrorFor are checked at generation": a hidden input
  over a `bool` with a bare `value` or `value=""` is refused like one with none;
  one inside an `if`, `else` included, stays refused; the message names
  `value={ strconv.FormatBool(x) }` for a computed value.

## Impact

`internal/templgen/boundselect.go` (`disabled`, `twiceSafe`),
`internal/templgen/forms.go`, `docs/formfields.md`. Specification only: no code is
changed here.
