# Proposal

## Why

A block or a view that bound a field with `BindField` or `BindAt`, guarded
the page with `ConfirmLeave`, or spread `on.Leave`, `on.Flash` or `on.Failure`
stayed on the server: the generator stopped at each, though the browser's
builder wrote them (`blockMarkers.js`). And a `csr=false` page was checked
only in its own package: a component of another package that uses
`on.Click`, or a Go function that makes a handler, put a handler on a page
that loads no runtime, where it silently never runs.

## What Changes

- The generator writes `BindField` and `BindAt` (the field, content and open
  forms, with `Lazy` or `Debounce`, in keyed rows), `ConfirmLeave` and the
  triggers `on.Leave`, `on.Flash` and `on.Failure` in a block and in a view,
  so the browser renders them as the server does. The one stop that remains is
  a `ConfirmLeave` whose message the browser cannot compute, with a message
  that says what to write instead.
- A module of generated code that calls them imports `blockMarkers.js` (the
  sentence that the generator does not write these calls yet goes).
- A `csr=false` page follows its calls into components of other packages of the
  module, through components of the same package and of a third one: a
  construct of the runtime anywhere in the chain is an error at the call in
  the page, naming the construct and its place.
- A `csr=false` page refuses what the check cannot look into: a shard whose
  declaration it cannot read (built by a call, its options spread), a call of
  a Go function that returns a component, attributes, a handler or a type of
  package `rx`, and a component of another module or of a package that does
  not generate. A function that returns a plain value, and `templ.Raw`, pass.

## Capabilities

### Modified Capabilities

- `reactive-structure`: field bindings, the leave guard and the triggers in a
  block.
- `page-views`: the same in a view.
- `browser-runtime`: the marker module is imported by generated code.
- `page-modes`: the `csr=false` check across packages.

## Out of scope

Layouts of a `csr=false` page, which are still not checked.
