## 1. A shard's block refuses a State hidden in a component value

Generator tests are in `internal/templgen`, the proof in `browser/test`
`runtime.shardBlockState.test.mjs`.

- [x] 1.1 What a `State` in a shard's block does over the shard's answer (Node "a State in a shard's block keeps its value over an answer while the block shows what the server rendered", "known: ... shows an old value after its branch closed and opened", "known: ... starts again when the server never rendered its branch", "known: ... takes the value of a removed row before it", rows keyed by their element's id)
- [x] 1.2 A block of a shard stops for a `State` or a `Ref` hidden in a component it calls, of the package or of another, given to `ui.NotFound`, given on, held in a struct or a local, or in the body of a value (`TestHiddenStateInShards`, the cases whose warning names the called component; `TestHiddenStateStopsNothing` "a shard")
- [x] 1.3 A value the block makes itself is refused with the plain warning (`TestHiddenStateInShards` "a State seen in the block's value")
- [x] 1.4 Component values without a `State`, and the parameters that take them, stop nothing (`TestHiddenStateInShards`, the cases "no State ...")
- [x] 1.5 Outside a shard none of these stops (`TestHiddenStateInShards`, every case in the page's own block; `TestHiddenStateStopsNothing` "a row", "a page")
- [x] 1.6 A component of a package with stale files raises that error, not this stop (`TestHiddenStateOfStalePackage`)
- [x] 1.7 Known limit: a block of a component the shard merely calls, of the package or of another, builds without a warning; one of a helper given an argument stops (`TestHiddenStateUnderShardUnseen`)

## 2. Docs

- [x] 2.1 `docs/structure.md`: no test, read against the code
