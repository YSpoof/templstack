# Proposal

## Why

A field of a row that a template writes as a password input is a secret in
every row, whatever control another template writes it with, and the page
after a failed submission must show a control of a sensitive field the same
on the server and in the browser. These rules were built with no change of
their own, and the specs still say that the runtime empties such a control.
No behaviour is changed here.

## What Changes

- `forms` ADDED "A row's password field is sensitive in every row":
  `FormOutcome.Sensitive(path)` is true exactly where the outcome refuses the
  path's text, a row's field at any valid index; the form's list of sensitive
  fields, in its descriptor and its marker, names a row's field once, without
  its index (`Users.Pin`).
- `forms` ADDED "A control's name is matched against the sensitive list
  without its row's index": the browser's `rowless` is the server's for every
  path of a shared table, a control of such a field is sensitive in every row,
  and a select or multiple select of it marks nothing.
- `forms` ADDED "A control of a sensitive field shows what its author wrote
  after a 422": on the server's page and in place, each kind of control shows
  its author's state, never what was sent; a control a signal writes is
  emptied with its signal, a radio group is one control, a checkbox written
  with `Field` is unchecked after a 422 only, a hidden input is emptied.
- `forms` MODIFIED "Sensitive fields are never given back", "A password input
  is never given back", "Password inputs of method components and of controls
  shown as text" (the runtime gives back what the author wrote, not an empty
  control; after a stay the same, a `Field` checkbox with its author's
  `checked`), "A form's multiple select shows what was sent" (a row's sensitive
  field marks nothing) and "Descriptors of the forms of a page in its table"
  (the list names a row's field without its index).

## Impact

Specification only: no code, no docs, no tests are changed here.
