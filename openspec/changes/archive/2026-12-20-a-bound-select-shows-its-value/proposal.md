# Proposal

## Why

A `<select>` bound with `Bind` showed nothing of its value on the server: the
author wrote `selected` on the option that held it, and a template whose
`selected` disagreed with the signal painted the wrong option until the
runtime started, or for good without script. A form's select and textarea
after a failed submission showed neither the option sent nor the text sent.

## What Changes

- **BREAKING** A `<select>` bound with `Bind`, `BindAt` or `BindField` marks
  its first option that holds the bound value `selected`, on the server and
  in a browser render alike (byte for byte). An option with a `value`
  attribute is compared as written, one without by its text stripped and
  collapsed as HTML does, a number by the binding's text form. No match marks
  none, and at the page's start the browser leaves such a select and its
  signal alone.
- The generator rewrites the options it sees inside the select, through `if`,
  `for`, `switch` and `<optgroup>`. A component that makes options writes
  `{ OptionValue(v)... }` (`rx`, joins the dot-import name-collision list).
- **BREAKING** An author's own `selected` (plain, `selected?=`, in a
  conditional attribute) on an option of such a select is a generation error.
  In a select without a binding it is untouched.
- An option with no `value` whose content is not constant text or an
  expression safe to evaluate twice is a generation error; a reactive
  `value={ sig.Get() }` outside a block warns.
- A bound `<textarea>` whose template leaves it empty gets the bound value as
  its content, on both sides.
- `f.Field` on a select or textarea shows what a failed submission sent, also
  without script; the author's `selected` on such a select is the initial
  state, off once something was sent.
- Limits: options of a block nested in the select are not marked; options
  that arrive later are not re-selected.

## Impact

- Specs: `client-reactivity`, `browser-runtime`, `forms`, `templ-integration`.
- Code: `internal/templgen/boundselect.go`, `rx/ref/option.go`,
  `rx/binding.go`, `browser/model.js`, `internal/render`, `docs/bindings.md`,
  `docs/formfields.md`.
- Templates written before remove every `selected` from the options of a
  bound select.
