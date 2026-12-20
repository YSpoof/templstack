# Proposal

## Why

A shared row input, `RowField[R any](rows Signal[[]R], key int, field string)`
spreading `BindAt(rows, key, field)`, was refused: the generator checked the
row of a `BindAt` where the call stood, and a row of a type parameter has no
fields there. An application with several lists of rows wrote the same input
once for each row type.

## What Changes

- `BindAt` in a generic component builds over a `Signal[[]R]` with `R` a
  type parameter of the component, and a key of a type parameter `K ~int |
  ~string`: one browser form for every row type (the browser takes the
  field's kind from the signal's type when it runs).
- `templstack generate` checks each call by its row type, with `BindAt`'s
  messages prefixed by the call; the field's name is followed through
  components that pass it on, of any package; a name it cannot follow is
  checked when the template renders.
- The rows and the key must be the component's own parameters: read from a
  struct of options they stop the block with a message that names the form
  that works.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "Generic components" (the exception of `BindAt`);
  added "A generic component binds rows of its type parameter".
- `client-reactivity`: "Keyed binding checked before serving".

## Out of scope

`BindAt(...)` passed to a component as attributes (its form depends on the
element it is spread on). `BindField` over a struct of a type parameter.
