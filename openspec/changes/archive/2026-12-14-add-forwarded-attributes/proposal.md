# Proposal

## Why

A handler, a trigger and an element reference's `Attr()` can only be spread
directly on an element, so a shared `Button` or `Dialog` component cannot take
`on.Click`, `on.Close` or a ref from its caller. An application reported that
every dialog writes its own `<dialog>` and every busy button its own
`<button>` for that reason; the larger frameworks let a component take
`onClick` or `ref` props.

## What Changes

- A handler of package `on` (also inside `on.Window` and `on.Document`), a
  trigger, and a ref's `Attr()` are accepted, besides a direct spread on an
  element, as a direct argument of a component call,
  `@Button(on.Click(func() { ... }), "Add")`, and as a direct argument of
  `Join` when that `Join` is itself a direct argument of a component call or a
  direct spread.
- New function `rx.Join(parts ...templ.Attributer) templ.Attributer`: the
  attributes of every part in order; a nil part adds nothing; two element
  references among the parts fail the render. `rx.Attrs` is taken (reactive
  attribute pairs), and neither rx nor templ has a function that combines
  attribute lists.
- The component side needs nothing new: a parameter of type
  `templ.Attributer` spread with `{ attrs... }`.
- Everything else stays refused where it is today, with the existing messages
  extended by the new place: a variable, a field, a return value, a slice.
  `Bind`, `BindGroup`, `BindAt`, `BindField`, a form's attributes,
  `ConfirmLeave`, `Keep`, `Class` and `Style` stay refused as arguments.
- Docs: `docs/templates.md` states the new rule; the components example gains
  a `Button` and a `Dialog`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: where a handler, a trigger and a ref's `Attr()` may
  stand; the new `Join`; what a forwarded marker does at render time and in
  the browser.

## Impact

- `internal/templgen`: placement checks of handlers, wrappers, triggers and
  refs (handlers.go, triggers.go, refs.go, rewrite.go).
- `rx`: new `Join` (one more name of the dot import).
- Generated output of existing templates: unchanged.
- Docs: `docs/templates.md`, `docs/reference.md` (the name list).
- Example: `examples/components`, with a Chrome end-to-end test.
