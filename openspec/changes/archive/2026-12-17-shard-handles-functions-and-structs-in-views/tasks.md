# Tasks

- [x] 1.1 A view and a component's form hold shard handles by the shard's name, an init-assigned shard by the name of its assignment, a shard passed to a component, a block reading one (`internal/templgen` `TestShardHandles`; `internal/coherence/blocks` `TestBlocksCoherence` cases `ShardHandles`; `internal/coherence/pages` `TestPagesCoherence` page `/shardhandles`)
- [x] 1.2 A shard whose declaration the generator cannot read stops the view (`TestShardHandles`: the verdict of `Wrapped`)
- [x] 2.1 Function values as component arguments: a function of the module, a literal over page-level values, a parameter passed on, called by the component's form in a loop (`internal/templgen` `TestFuncArgs`; `internal/coherence/blocks` `TestBlocksCoherence` cases `FuncArgs`; `internal/coherence/pages` `TestPagesCoherence` pages `/funcargs`, `/funcargs?page=4`)
- [x] 2.2 A function value a block would capture stops the view (`TestFuncArgs`: the verdict of `Toggled`)
- [x] 3.1 A `csr=false` page refuses component values and attributes it cannot check, and passes what it can (`internal/templgen` `TestNoRuntimeValues`, `TestNoRuntimeValuesRead`)
- [x] 3.2 A component value of any type that implements `templ.Component` is refused as the interface is: a `templ.ComponentFunc` variable, a pointer-receiver type, a field of a concrete type (`internal/templgen` `TestNoRuntimeFuncValue`, `TestNoRuntimeConcreteValues`)
- [x] 4.1 A component reads another package's exported handle, passed through an import of the callers' own; a guarded callee stays refused (`internal/templgen` `TestForeignHandles`; `internal/coherence/pages` `TestPagesCoherence` page `/foreignhandles`)
- [x] 5.1 A struct of components built at a call: rendered, passed on, whole or in parts (`internal/templgen` `TestStructComponents`; `internal/coherence/blocks` `TestBlocksCoherence` cases `StructComponents`; `internal/coherence/pages` `TestPagesCoherence` page `/structs`)
- [x] 5.2 Its stops: a part left out, a struct built in a variable, a callee that compares a part with nil (`TestStructComponents`: the verdicts of `Missing`, `Variable`, `Checked`)
- [x] 5.3 The zero of a value type fills a value field left out (`internal/transpile` `TestZeroValue`)
- [x] 6.1 Constant paths of `BindField` and `BindAt` read the fields (`internal/templgen` `TestBindingsReadFields`)
- [x] 7.1 A generic component reads and spreads a `ui.Form[T]`'s state; `Field` and `Values` stop (`internal/templgen` `TestGenericForms`; `internal/coherence/pages` `TestPagesCoherence` page `/genericforms` and its two failed submissions)
- [x] 8.1 Documentation: `docs/pageviews.md`, `docs/structure.md`, `docs/values.md`, `docs/reference.md`
