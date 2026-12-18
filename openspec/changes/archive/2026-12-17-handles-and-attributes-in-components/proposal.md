# Proposal

## Why

A component that called a procedure, read a stream or a resource, or wrote a
form of its own package kept every block and view that called it on the
server: the browser's form of the component had no way to reach the handle,
a package variable the caller may not even name (unexported, of another
package). A component that spread attributes it was given
(`<dialog { Join(own.Attr(), attrs)... }>`) did the same, since the browser
could not write a handler a caller made. Both are everyday component shapes.

## What Changes

- A component that reads a procedure, a stream, a resource or a form of its
  own package takes it as a hidden parameter of its browser form, after the
  builder; every caller passes it. A block or a view of the same package
  captures the variable by name; one of another package takes it through a
  registry the component's package fills at start-up
  (`templstackui.Handle("PKGPATH.name")`, `RegisterHandles`), so an
  unexported handle needs no import.
- A view that renders a component reading a resource this way navigates
  through the server (the reads of the page's function do not list it);
  one that reaches a form this way is answered only where the form's package
  placed it.
- A caller's local that hides the handle's name stops the block or the view
  with a message that names both; a callee behind middleware that guards
  code is refused as before.
- A form's fingerprint covers the handles its callers pass.
- Handlers and triggers of package `on`, a ref's `Attr()` and `Join` of these
  are passed to a component as `templ.Attributer` or `templ.Attributes`; the
  handler is the caller's. Stops: used in a `for` loop they were not made in,
  made into a component value, spread from a Go function's result.
  `BindField`, `BindAt` and `ConfirmLeave` passed to a component are an
  error at generation.
- A `templ.Component` in a field of a struct stops with a message that names
  the rewrite.

## Capabilities

### Modified Capabilities

- `reactive-structure`: handles a component reads, hidden handles by name and
  by registry, the shadowed name, the fingerprint; attributes passed to a
  component and their stops; `Attributes as values` (a `Join` spread
  builds); a component in a struct's field.
- `page-views`: a view whose component reads a resource of its package.
- `page-modes`: a `csr=false` page and the handles of the components it
  calls.

## Out of scope

Attributes a Go function makes (a stop, with its rewrite); a map from outside
the block; handles of another module.
