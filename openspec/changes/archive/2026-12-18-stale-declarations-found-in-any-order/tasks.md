# Tasks

- [x] 1.1 A plain identifier beside the state read, in either order, as one argument of several, in parentheses and under a unary operator: each of five declarations warns once: `internal/templgen` `TestStaleDeclarations` (`testdata/staledecl/order.templ`, `staledecl.golden`)
- [x] 1.2 One warning at the declaration for a value read in two blocks and a binding: `TestStaleDeclarationReads` (`testdata/staleuses`, `Many`)
- [x] 1.3 A chain of values names the state read at the head; a value read only to declare the next does not warn: `TestStaleDeclarationReads` (`Chain`, `ChainMiddle`)
- [x] 2.1 A component of another module and a method component stop the block, with no stale warning for the local; `Seed` of the module builds; a value read in a block that builds warns: `TestStaleDeclarationsUnreadableCallees` (`testdata/staledeclmod`)
- [x] 3.1 `docs/reactivity.md`; `openspec validate --all --strict`
