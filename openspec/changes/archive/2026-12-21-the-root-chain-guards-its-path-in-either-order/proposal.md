# Proposal

## Why

One branch was built without a change of its own.

- A tree whose root package is named `main` registers its middleware chain under
  the key `main`, and its tree under both `main` and its import path. Go
  initialises the generated chain variable and the generated tree variable in an
  order that the variables they read decide, and that depends on file names. Only
  one order guarded what the root creates by its import path: a test binary
  names a root package `main` by its import path, so in the other order the
  procedures, forms, resources and expression tables of the root's own code
  were served with no middleware at all (found in `examples/gate`, whose
  `store.go` sorts after `routes_templstack.go`).

## What Changes

- `guarded-code` ADDED "The chain of a root named main guards its import path":
  the chain registered as `main` also guards the root's import path, whichever
  of the chain and the tree registers first. In either order an item created
  by the root's own code named by its import path, by code of a package below
  the root that has no chain of its own, or by frames that name both `main` and
  the path is behind the root's chain, and the root's table is in its code
  module, not in `exprs.js`.

## Impact

`ui/middleware.go` (`guards.mainPath`, `mainRoot`, `aliasMain`, `register`,
`addChain`, `chainFor`), `docs/middleware.md` ("A test binary names a root
package `main` by its import path"). Specification only: no code is changed
here.
