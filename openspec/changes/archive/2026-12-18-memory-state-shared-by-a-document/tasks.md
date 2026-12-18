# Tasks

- [x] 1.1 `Memory` declares a signal of binding `m` with the storage key rule, types and limits; declarations of one key that disagree panic; `Set` during a render panics; its keys are not the storage kinds' (`rx` `TestMemoryDeclarations`, `TestExportedNames`; `internal/render` `TestSharedOptions`)
- [x] 1.2 A shard placed with `Component` refuses a Memory argument (`ui` `TestShardStorageArgument`)
- [x] 2.1 A page's view declares it with `b.stored("m", ...)`, at page level, in a component it calls, under a computed key, read by a block and a `Derived`, set by a handler; inside a block it stops the page (`internal/templgen` `TestMemoryViews`)
- [x] 2.2 A constant key outside the rule is an error; a csr=false page refuses it; the name collides like rx's others (`internal/templgen` `TestMemoryKeyRule`, `TestNoRuntimeRefused`, `TestCollisionNames`)
- [x] 3.1 One signal per key for the document: a layout's and a page's declarations are one, another key and a sessionStorage key of the name are others, a page of another type reads its initial (`browser/test/memoryState.test.mjs`)
- [x] 3.2 It survives a view navigation, a region the server answers and a body swap after a frame mismatch, showing the current value at the swap; a document load starts from initial; no storage is touched (`browser/test/memoryState.test.mjs`)
- [x] 3.3 The development check after a view navigation reports nothing for a page whose value differs from initial (`browser/test/memoryState.test.mjs`)
- [x] 3.4 `b.stored` takes kind `m` (`browser/test/blockIsland.parts.test.mjs`); the shared binding table holds it (`browser/test/shared.test.mjs`)
- [x] 4.1 A page and its layout declaring one key: the view renders the server's bytes (`internal/coherence/pages` `TestPagesCoherence`, `/player/tracks`)
- [x] 4.2 Set in the browser, a block renders as the server renders it with that value as initial (`internal/coherence/blocks` `TestSiblingSteps`, `MemoryRows`)
- [ ] 5.1 Chrome: the layout's button sets it; a navigation in place shows it from the first paint; a reload starts from initial (`examples/stored` `TestMemoryInTheBrowser`, written, not run)
