# Tasks

- [x] 1.1 Warning for a declaration from state read in a block or binding the browser renders again (directly, through a call, through another local; `Get`, `Get(ctx)`, `Pending()`; a block, a loop, a binding; a component's own body): `TestStaleDeclarations`, `internal/templgen/testdata/staledecl` (`app.templ`, `staledecl.golden`)
- [x] 1.2 No warning for values read once, never used, in a handler, kept by `//templstack:static`, signals and derived values, the initial value of a signal: `TestStaleDeclarations` (`quiet.templ`)
- [x] 1.3 A component that only seeds a signal with the value does not warn, also through components of the module and of another package of it; one that shows it warns: `TestStaleDeclarations` (`seeds.templ`, `kit`)
- [x] 1.4 A block that stops holds nothing stale: `TestStaleDeclarations` (`stopped.templ`, `values.templ`)
- [x] 1.5 A declaration that is the argument of a read the browser follows warns: `TestComponentReads` (`testdata/compreads`)
- [x] 1.6 A value declared inside a block, or in the body of a component the block calls, follows: coherence step cases `BlockLocals`, `BlockLocalsCalled` (`TestBlocksCoherence`, `internal/coherence/blocks/steps_test.go`)
- [x] 2.1 `docs/reactivity.md`; `openspec validate --all --strict`
