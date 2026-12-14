# Proposal

## Why

The user wants the browser side to feel like Svelte 5 and Solid 2 while the
HTML keeps coming from the server: values derived from other values, effects,
class and style toggles, bindings for every kind of form field, and state
that tells the page a server call is under way or failed. Today a page has
signals, reactive text and attributes, event handlers and one two-way text
input.

## What Changes

- Derived values: `total := Derived(ctx, price.Get() * float64(qty.Get()))`,
  read with `total.Get()`, computed again only when what it read changed.
- Effects in two phases, as in Solid 2: `@Effect(query.Get(), func(q string)
  { ... })`. The first argument is watched; the function runs in the browser
  with its new value after it changes. It may call procedures.
- Class and style toggles: `{ Class("card", "active", open.Get())... }` and
  `{ Style("", "width", Format(pct.Get()) + "%")... }` change one class or
  one style property without rewriting the attribute.
- `Bind(signal)` replaces `Model` and works for text fields, text areas,
  selects, checkboxes, number and range inputs; `BindGroup(signal, value)`
  for radio buttons.
- Procedures get `Pending()` and `Failed()`, readable in any reactive
  expression, so a button can disable itself while its call runs and a
  message can show when it failed.

Not in this change: lists and conditionals rendered in the browser (a later
phase, decided "hybrid, later"), optimistic updates, transitions, stores with
per-field reactivity. Signals holding structs and slices are the separate
change `add-composite-values`.

## Capabilities

### New Capabilities

- `client-reactivity`: derived values, effects, class and style toggles,
  form bindings, and pending and failure state of server calls.

### Modified Capabilities

- `reactive-expressions`: derived values are readable like signals; a root
  function literal may take one value parameter when it is the second
  argument of `Effect`; `Pending()` and `Failed()` on a procedure.
- `browser-runtime`: computed values, user effects, the new binding kinds.

## Impact

- Code: `rx` (new names), the generator's post-pass (new markers),
  `internal/transpile` (the three additions above), `browser/` (built first,
  against the formats in the design), the example application.
- Public API: `Derived`, `Effect`, `Class`, `Style`, `Bind`, `BindGroup` in
  `rx`; `Pending` and `Failed` on procedure types. `Model` is removed.
