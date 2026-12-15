# Design

## Context

`ref.ClassRef` and `ref.StyleRef` write the element's whole `class` or
`style` attribute, then markers; the browser toggles names in that one
attribute. HTML keeps the first of two attributes of one name, so a second
`class` from another spread would either be dropped or replace the one the
markers manage. The generator refused every non-marker spread beside
`Class`/`Style` (reactivity.go `foreignSpreads`) because it could not see
what a parameter or variable holds.

## Goals / Non-Goals

**Goals:** accept a forwarded `templ.Attributer` beside `Class`/`Style`;
fail the render, with a fix, when it carries the managed attribute.

**Non-Goals:** merging a forwarded `class` into `Class`; passing `Class` or
`Style` to a component; any change to the ref warning.

## Decisions

- **Wrap the spread in generated code.** The generator turns `{ attrs... }`
  on such an element into
  `templstackref.Beside("button", attrs, "class")` (one name per managed
  attribute). `Beside` returns a `templ.Attributer` whose `Items` reads the
  value's items when templ renders the spread and panics on a managed name,
  as `rx.Join` does for two refs. Reading at `Items` keeps the deferred
  markers lazy: a value never spread is never read. Alternative: a method on
  templ's runtime or a check in the component's caller; neither sees the
  element.
- **Two insertions, not a replacement.** The wrapper is two zero-width
  edits around the spread's Go expression, so marker calls inside it
  (`Join(on.Click(...), attrs)`) keep their own edits. They are put first in
  the edit list, so a stable sort applies them before an edit at the same
  offset.
- **Literals are checked at generation.** A `templ.Attributes` literal whose
  names are all constants is checked there and not wrapped; a literal with a
  computed name is wrapped like any other value. Markers are never wrapped.
- **Strict key check.** Any item named the managed attribute fails, also
  one templ would skip (a false bool): the rule is about what the value
  holds, which keeps it predictable.

## Risks / Trade-offs

- [A component that worked by accident is now accepted and fails later, at
  render] → the message names the element, the attribute and the fix, and
  the render test path is the one the application already runs.
