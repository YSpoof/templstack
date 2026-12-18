# Proposal

## Why

A block (an `if`, `for` or `switch` that reads state) and a page's view
stopped at every component the browser could not call: one with children, a
component value, an element reference, a derived value, a spread of
attributes, a generic component, a stream handle. Each stop kept the block on
the server and the page on server navigation. The goal is a template that
renders alike on both sides, so the generator now writes them.

## What Changes

- A call with children (`@card(s) { ... }`) builds: the children are written
  with the caller's builder and handed to the callee, whose form takes them
  as its last parameter when its tree writes `{ children... }`. Children of a
  callee that never writes them are not built and stop nothing.
- A component value (a call of a template used as a `templ.Component`,
  `templ.NopComponent`, a parameter or local that holds one) is a builder
  function; `@v`, passing it and declaring it build.
- `Ref` and its `.Attr()`, and `Derived`, build in blocks and views; a
  `Derived` that reads no state stops.
- `templ.Attributes` literals with constant keys are compiled at generation
  to the text templ writes; attributes as values (locals, parameters, passed
  on, spread) build; the rest stops with its reason.
- Streams are handles in a view, as resources and procedures are.
- Generic components build with one form for any type argument, inferred or
  explicit, of the package or of another; a body that reads a value of a type
  parameter's type stops every call.
- Stops that name their rewrite: `templ.GetChildren`, a type switch, a
  `fallthrough`, `{ v }` of a type with a `String()` or `Error()` method.

## Capabilities

### Modified Capabilities

- `reactive-structure`: added requirements for children, component values,
  `Ref` and `Derived`, attribute values, generic components and the stops.
- `page-views`: added requirements for streams and for reads in children.

## Out of scope

Children of a component value (a stop), a component written in Go, a block
inside a callee, a recursive component, a `templ.Attributes` map or
`Join` (stops), and the framework-specific forms of children (`{ children... }`
of a block or a page's own).
