# Proposal

## Why

A block or a page's view could call only a component of its own file: a
call of a component of another file of the same package kept the block on
the server (`calls elsewhere, a component of another file`) and the page
without a view. Real applications split their components across files, so
most blocks and views stayed server-only for a reason that has nothing to do
with the browser.

## What Changes

- The generator rewrites a package in phases over all its files (markers,
  blocks, pages, assembly) and builds a component once, in its own file, as
  a form copied into the table of each caller's file.
- A block or a page's view calls a component of any file of its package and
  builds as if the component were in the caller's file.
- A callee of another file that stops names its stop and place in the
  caller's warning (`calls X, whose body <stop>`); a component written in Go
  stops (`calls X, a component written in Go`).
- A recursion across files stops, naming the cycle.
- The publicity check ("A block publishes only what it reads") follows the
  components and package functions in every file of the package.
- A signal passed to a component works in a block; a procedure passed to a
  component keeps the block on the server.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "The rule and its constructs"; added requirements
  for components of other files, their stops, and the publicity check.
- `page-views`: a page's view calls components of other files (added
  requirement).

## Out of scope

Components of other packages (still a stop), a component with children,
generic components, and components written in Go.
