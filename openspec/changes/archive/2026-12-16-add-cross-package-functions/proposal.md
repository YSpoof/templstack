# Proposal

## Why

A reactive expression, a handler and the functions they call may call a
function of their own package only. Helpers every page needs, such as input
masks and a validator (`masks.CPF`, `masks.Phone`, `masks.Valid`), must
then be copied into each page package: one application kept five copies.

## What Changes

- An expression, a handler or a called function may call an exported
  package-level function of another package of the same module (the module
  of the page package's `go.mod`), under the rules of a function of its own
  package: signature, purity, recursion, build constraints. That function may
  in turn call functions of any package of the module.
- Still refused, with the messages of today: the standard library beyond
  the mapped calls, packages of other modules (workspace siblings included),
  the framework's own packages beyond the mapped calls, methods, function
  values.
- The function is translated into each expression that reaches it, as a
  local one is, under the name `pkg$Name` (such as `masks$CPF`).
- Messages name a function of another package qualified (`masks.CPF`); a
  rejection in its body prints the place relative to the module's root.
- The loader type-checks such a package again with its function bodies, only
  when a translated call reaches it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `reactive-expressions`: calls of functions of other packages of the
  module.
- `expression-translation`: their naming in the output, the reach of the
  rule, the messages and positions.

## Impact

- Code: `internal/gosrc` (`Loader.Source`), `internal/transpile`
  (`Sources` option, cross-package callees), `internal/templgen` (the
  resolver, positions relative to the module), `internal/coherence` (a
  helper package case).
- Example `examples/sharedfuncs`; docs `docs/functions.md`,
  `docs/expressions.md`.
- Generated output of existing pages is unchanged. No new dependency.
