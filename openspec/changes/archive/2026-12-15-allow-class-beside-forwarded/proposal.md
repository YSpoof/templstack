# Proposal

## Why

A component cannot spread its caller's handlers on an element that has
`Class` or `Style`: generation refuses every spread beside them that is not
a marker call, because it could carry a `class` or `style` attribute of its
own. A shared busy button, `<button { Class("btn", "btn-busy", busy.Get())... } { attrs... }>`
taking the caller's `on.Click` through a `templ.Attributer` parameter, is
refused, although the documentation shows forwarding through such a
parameter.

## What Changes

- `Class` and `Style` are accepted on an element that also spreads a value
  whose attribute names the generator cannot see: a component parameter, a
  variable, a call of the application.
- That check moves to render time: the render fails when the spread's
  attributes carry `class` beside `Class` or `style` beside `Style` (names
  compared case-insensitively), with a message naming the element, the
  attribute and the fix.
- A `templ.Attributes` literal spread beside `Class` or `Style` keeps a
  generate-time error when one of its constant names is the managed
  attribute; one without such a name is accepted.
- An element with neither `Class` nor `Style` is not checked and its
  generated code is unchanged.
- Unchanged: `Class` and `Style` stay refused as component arguments and in
  `Join`; the warning for a ref beside another spread stays.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: the requirement "Class and Style spread alone"
  accepts forwarded values beside `Class` and `Style`; a new requirement
  checks those values at render.

## Impact

- internal/templgen/reactivity.go: the spread check beside `Class`/`Style`
  and the wrapper it emits.
- rx/ref: a new generated form that checks a spread's attribute names at
  render. No new public API in package `rx`.
- Tests: generator goldens and error cases, render tests in
  internal/templgen/pagetest, the Chrome test of examples/components.
- docs/templates.md, "Handlers and refs passed to a component".
