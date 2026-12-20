# Proposal

## Why

Two branches merged with no change of their own, and the second replaced part
of what an archived change wrote
(`2026-12-20-a-pages-state-survives-a-render-key-navigation`):

- Forms: a form's `<select>` marked the option of the text sent only for fields
  of a text type, took the author's `selected` away after any failed submission,
  lost a textarea's first line break, hid a zero value after `ui.Again`, and
  would have echoed a password through another control written for the same
  field.
- The kept `State` of a render-key navigation was all-or-nothing: one `State`
  that came or went voided every other, and a value could land on another
  `State` (a note's text in a search). The rule is now the invariant that a
  value moves only from a `State` to itself, judged position by position.

## What Changes

- `forms` MODIFIED "Values written by Field" (the option holding the text sent,
  as sent, whatever the field's Go type; the author's `selected` gives way only
  when a text was sent for that field; a textarea's leading line break),
  "Values written by Field after Again" (a field sent shows its value, zero
  included, in a text input, a select and a checkbox or radio; a field not sent
  shows nothing for the zero value), "The outcome of a failed submission in the
  page's table" (the texts after `ui.Again`), "The author's selected in a form's
  select is its initial state" (a field not sent keeps it, a sent text no option
  holds marks none); ADDED "A password field is written as no other control that
  shows what was sent" (a panic naming the form and the field).
- `client-reactivity` MODIFIED "Initial content of text areas and selects": a
  bound value that starts with a line break is written with one more line feed
  in front, on both sides.
- `page-rendering` ADDED "The table echoes the request's values, and cannot be
  broken out of": a render key's value and a request-seeded `State` are written,
  escaped, in the page's signal table (`docs/security.md`, "What reaches the
  browser").
- `url-state` MODIFIED "A navigation that changes a render key keeps the page's
  State", whole: each position of the list of `State` is judged alone (both
  entries keepable, the same id, type and site, none of the new entry's keys
  changed), a list of another length voids no other position (the earlier
  "nothing is kept when the lists differ" is gone); a `State` is keepable only
  when it stands directly in a template's body with the template's own `ctx`,
  not under an `if`, `else`, `for`, `switch` or type switch at any call depth,
  every use of it is one the browser follows (the earlier documented limit
  became this rule), its seed is constant or keyed and its type a wire type; the
  site hashes the package's import path, the template and the call's order; a
  shard in the new region asks once only when its argument's kept value differs
  from what the region rendered, a deferred or lazy instance does not ask on its
  first run; the development note names the `State` whose place moved.

## Impact

Forms: `rx/ref/form.go`, `rx/ref/option.go`, `internal/render/form.go`,
`internal/render/formoutcome.go`, `ui/formserve.go`,
`internal/templgen/blockform.go`, `browser/blockRender.js`, `docs/formfields.md`,
`docs/bindings.md`, `docs/security.md`. Kept `State`:
`internal/templgen/statekeys.go`, `internal/templgen/renderkeys.go`,
`rx/ref/seedkeys.go`, `internal/render/table.go`, `browser/regionState.js`,
`browser/runtime.js`, `docs/urlstate.md`. No other change to the code: this
change only writes down what is built.
