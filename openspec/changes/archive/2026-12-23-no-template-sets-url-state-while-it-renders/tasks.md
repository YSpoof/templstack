## 1. The generator

- [x] 1.1 A `Set` of URL state in a statement, a block, a loop or a component's children is refused in a universal page, a `//templstack:server` page, a layout and an error page, for `Query`, `QueryFlag` and a handle's `Use`, also chained or through an alias with `SetOptimistic` (`internal/templgen` `TestErrors` case `urlstateset`: `testdata/errors/urlstateset/page.templ`, `layout.templ`)
- [x] 1.2 A literal the render calls is refused with the call that runs it, a literal kept for a handler is not (`TestErrors` case `urlstateset`: `Runs`)
- [x] 1.3 A key is followed through the parameters of components and of a shard, naming where it is declared (`TestErrors` case `urlstateset`: `Given`, `shard.templ`)
- [x] 1.4 Handlers, an `Effect` and a `Set` of a `State` are not refused (`TestErrors` case `urlstateset`: `Allowed`, `plainly`, `lone`)
- [x] 1.5 The render-key case whose literal set URL state during the render sets a `State` instead, and `c9` is still a render key (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/uses.templ`: `Called`)
- [x] 1.6 A Go function that sets its parameter and a field of a local struct are followed (`TestErrors` case `urlstateset`: `Calls`, `Fields`)
- [x] 1.7 A shard that sets its own argument, of any kind, is refused (`TestErrors` case `urlstateset`: `Counter`, `inside`, `inline`)
- [x] 1.8 An exported component that sets its parameter warns (`TestRenderSetWarnings`)
- [x] 1.9 A function is read once and the place named is the same on every run (`TestRenderSetReadsAFunctionOnce`, `TestErrors` case `urlstatesetdeep`)

## 2. The server

- [x] 2.1 `Set` of URL state panics with the key and the ways out, however the key is declared, and the value stays the address's (`rx` `TestQuerySetWhileRenderingPanics`)
- [x] 2.2 A `State` and a `Snapshot` are still set while rendering (`rx` `TestStateSetWhileRendering`)
- [x] 2.3 A shard's argument is not set while the shard renders, in a page, in its request and deferred (`rx` `TestShardArgumentSetWhileRenderingPanics`, `ui` `TestShardSetsItsArgument`, `TestShardReadsItsURLState`)
- [x] 2.4 The frame digest counts whole a `State` and live state the server set; URL state's case is gone (`ui` `TestFrameDigestCountsASetCapture`, `TestFrameDigestCountsLiveStateSet`)
- [x] 2.5 A shard's arguments are released after a panic a parent recovers (`ui` `TestShardArgumentReleasedAfterAPanic`)

## 3. Docs

- [x] 3.1 `docs/expressions.md` ("Statements in templates"), `docs/shards.md` ("A shard does not set its arguments"), `docs/urlstate.md`: no test, read against the code
