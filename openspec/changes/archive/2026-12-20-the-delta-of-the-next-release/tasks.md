# Tasks

- [x] 1.1 A start whose walk throws half way marks the links it bound and, later, a shard answer's (`browser/test/runtime.startThrows.test.mjs` "a start whose walk throws on a marker: the links bound and a later shard answer's are marked")
- [x] 1.2 A marking that fails after a failed start is logged, and the start's own error is thrown (`browser/test/runtime.startThrows.test.mjs` "a start that throws, then fails to mark its links: the start's error is thrown, the marking's logged")
- [x] 2.1 A literal given to `on.*` by name is not a read, and one a statement also calls is (`internal/templgen` `TestRenderKeyUses`, `testdata/renderkeys/uses.templ`: `Called`, rows `c8` and `c9`; `renderkeys.golden`)
- [x] 2.2 An effect that awaits and then calls `ui.Go` during a back takes over; page and address agree on the Go's destination, the entry reached is not written (`browser/test/navigate.waitingWriteLateGo.test.mjs` "history: back while an effect of the typed text awaits, then calls ui.Go: ...", "api: ...")
- [x] 2.3 The traversal's `then` runs in a `finally` whatever dropping the write does: stated, with no test of its own (listed as untested in the report)
- [x] 3.1 A waiting change a ride takes is sent when the ride's entry fails to show, also in a view transition, or the answer carries no entry (`browser/test/shard.rideCover.test.mjs` "a waiting change a call takes as its ride is sent when its entry fails to show", "... in a view transition", "... when the answer carries no entry")
- [x] 3.2 A second ride that takes over a covering ride and fails to show sends the covered values (`browser/test/shard.rideCover.test.mjs` "a second call's ride that takes over a covering ride and fails to show sends the covered values")
- [x] 3.3 A request under way that the ride aborts is covered by the ride: stated, with no test of its own (listed as untested in the report)
- [x] 4.1 A constant option `value` is decoded by the attribute rule: `&copy=2` and `&copy2` stay, `&copy;` and `&copy ` decode (`internal/templgen` `TestBoundSelectAttrValue`)
- [x] 4.2 Server mark, browser block and control agree on such a value (`internal/templgen` `TestGolden` case `boundselect`, the option `legacy`; `internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects`, the value `?a=1&copy=2&b`)
- [x] 4.3 The limit of a block nested in a form's select: stated, with no test of its own (listed as untested in the report)
