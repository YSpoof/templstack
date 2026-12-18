# Tasks

- [x] 1.1 A custom property keeps its case in the Go render and in the generator's refusals (`rx` `TestStyleInjection`, `TestStylePropertyNames`; `internal/templgen` `TestErrors`, cases `toggles` and `togglestatic`)
- [x] 1.2 The shared table of names, in Go and in the browser (`internal/render` `TestSharedNames`, rows `styleProperties` of `browser/testdata/names.json`; `browser/test/shared.test.mjs` "styleProperties follow the shared table")
- [x] 1.3 The browser sets and checks the name with its case (`browser/test/runtime.safety.test.mjs`: "style property names are checked when bound", "custom properties keep their case: --cardId and --cardid are two")
- [x] 1.4 Server and browser render two names that differ by case alike, also when the block renders again (`internal/coherence/blocks` `TestSiblingSteps`, case `CustomProps`)
- [x] 2.1 A view places a shard of another package, with its options and one assigned in `init` (`internal/templgen` `TestShardForeign`, golden `testdata/shardforeign/shardforeign.golden`)
- [x] 2.2 The declaration that cannot be read stops the view naming the package (`TestShardForeign`, page `Built`)
- [x] 2.3 The guard test and the golden of a shard of a package behind middleware keep their meaning (`internal/templgen` `TestGuardedHandleWithoutMarker`)
- [x] 3.1 A row's key through the component's locals builds, and the block renders alike (`internal/coherence/blocks` `TestSiblingSteps`, case `LocalKeyRows`)
- [x] 3.2 A key read from a local made from state, or assigned again, stops the block with the message (`internal/templgen` `TestRowKeys`, golden `testdata/rowkeys/rowkeys.golden`, components `StateKeyState` and `TwiceKeyState`; `ChainKeyState` builds)
- [x] 4.1 `-explain=all` follows the arguments and children of a call that stops (`cmd/templstack` `TestExplainAllMarkedCallees`, golden `testdata/explainall_marked.golden`)
