# Tasks

- [x] 1.1 Field bindings in a block, every control kind, `Lazy`, `Debounce`, a field named by a local: `internal/coherence/blocks` `TestBlocksCoherence` case `FieldBinds`; `internal/templgen` `TestGolden` (`golden/blockmarkers`)
- [x] 1.2 `BindAt` in keyed rows, by an `int` and by a `string` key, and a key no row has: `TestBlocksCoherence` case `FieldBindRows`; `TestGolden` (`golden/blockmarkers`)
- [x] 1.3 `ConfirmLeave` with a translated message, in rows too: `TestBlocksCoherence` case `Guards`; `TestGolden` (`golden/blockmarkers`)
- [x] 1.4 `on.Leave`, `on.Leave` with `on.BeforeFetch`, `on.Flash`, `on.Failure`: `TestBlocksCoherence` case `Triggers`; `TestGolden` (`golden/blockmarkers`)
- [x] 1.5 The stop of a `ConfirmLeave` message the browser cannot compute: `internal/templgen` `TestWarnings` (`golden/blockstops`, line 151)
- [x] 2.1 The markers page's view equals the server's page: `internal/coherence/pages` `TestPagesCoherence` (path `/markers`)
- [x] 2.2 The view module imports `blockMarkers.js` once, only where it writes the calls: `TestMarkersModuleLoadsWithItsView`
- [x] 3.1 A `csr=false` page follows its calls into other packages and through a third: `internal/templgen` `TestNoRuntimeAcrossPackages` (`testdata/nojsforeign`)
- [x] 3.2 A Go function that returns a component is refused, `templ.Raw` passes: `TestNoRuntimeAcrossPackages` (`kit.Badge`, `templ.Raw`)
- [x] 3.3 A shard whose declaration cannot be read, Go functions returning a signal, attributes, a handler or a component are refused, a plain value passes: `TestNoRuntimeHiddenConstructs` (`testdata/nojshidden`)
- [x] 3.4 A Go function that returns a `templ.ComponentFunc` or a pointer to a named type with a `Render` method is refused as one that returns `templ.Component`, a template called by name passes: `internal/templgen` `TestNoRuntimeGoCallsConcrete` (`testdata/nojsgocalls`)
- [x] 4.1 `examples/universal` pages the browser renders (build tag `e2e`): `TestPagesTheBrowserRenders`, `TestListInTheBrowser`, `TestDifferUniversal`
- [x] 4.2 `openspec validate markers-and-csr-false-across-packages`
