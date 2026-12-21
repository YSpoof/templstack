# Proposal

## Why

Two branches were built without a change of their own, after the change
`2026-12-20-forms-say-what-was-not-chosen` and the change
`2026-12-21-every-query-is-followed`.

- Forms (`orch/form3/build`). A control the visitor sees again after a failed
  submission showed the author's value over what was sent: a radio the author
  checked stayed checked beside the radio sent, and the browser shows the last,
  so a second save sent what the visitor had not chosen; a checkbox the visitor
  unchecked came back checked. A hidden input over a `bool` without a value
  sent `""` on every submission, no bool, on a control nobody sees. A universal
  page that read a pointer input through `f.Values` already failed generation,
  but the earlier specification said its view "stops", and the error did not
  name the way out that works.
- Addresses (`orch/keys2/build`). A navigation to the same pairs in another
  order replaced the entry under the History driver and pushed one under the
  Navigation API: decisions about entries compared decoded pairs, as what is
  fetched does. A warning at a signal parameter that two keys were given to
  could not say which key's call it told of.

## What Changes

- `forms` MODIFIED "Values written by Field" (a hidden input: the text sent when
  not empty, its own value kept; the author's `checked` on a radio or checkbox
  is an initial state; what an element with a binding gets), "Values written by
  Field after Again" (a hidden input, a checkbox as the input holds it, a radio
  keeps the author's for a field not sent or nil), "Field and ErrorFor are
  checked at generation" (a hidden input over a `bool` writes its `value`
  always: `value="true"`, `value="false"` or `value={ expr }`; over a `*bool`
  it may go without), "The author's selected in a form's select is its initial
  state" (a `<select multiple>` is tested: not marked), "A choice that must be
  made" (a universal page that reads a pointer input fails generation with
  three ways out, in place of "stops").
- `forms` ADDED "The author's checked on a radio is its initial state" (written
  while nothing was sent for the field; once one was sent only the radio that
  holds it is checked, none for a text no radio holds) and "The author's checked
  on a checkbox is its initial state" (written while the page shows no outcome
  of the form instance; then as sent, also after `ui.Again`; a box written
  `disabled` keeps it; the condition of `disabled?={ … }` is a variable, a field
  or a constant; a `disabled` in an `if` is refused).
- `client-reactivity` MODIFIED "Initial content of text areas and selects": a
  bound textarea morphed in place keeps what the visitor typed, and the line
  feed written in front is never part of a value.
- `url-state` MODIFIED "Render keys" (a `Query` declared in a block stops it,
  asserted; an inline `Query` whose key is no constant fails generation),
  "The generator warns of a Set of a render key" and "The generator warns of a
  field bound to a render key" (a warning at a parameter says `(given at
  FILE:LINE:COL)`; a parameter given only `State`s warns nothing) and "Query
  pairs are compared by key" (an entry is its address's text: what decides
  fetching compares decoded pairs by key, what decides entries and the notes
  compares the text).

## Impact

`internal/templgen/forms.go`, `boundselect.go`, `implicit.go`,
`renderkeyrewrite.go`, `internal/render/context.go`, `form.go`,
`rx/ref/option.go`, `form.go`, `internal/transpile/formvalues.go`,
`browser/blockRender.js`, `browser/urlState.js`, `browser/navigateHistory.js`,
`browser/navigatePage.js`, `docs/formfields.md`, `docs/migrationrecipes.md`.
Specification only: no code is changed here.
