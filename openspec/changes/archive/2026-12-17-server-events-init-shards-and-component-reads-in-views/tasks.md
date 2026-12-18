# Tasks

- [x] 1.1 A server event's handle as the event of a window handler in a view and a block: markers with `server`, the name read from a constant, a declaration or an init (`internal/templgen` `TestServerEventHandles`)
- [x] 1.2 A handle whose name cannot be read stops the view, class `eventName` (`TestServerEventHandles`: the verdicts of `Made` and `Elsewhere`)
- [x] 1.3 The coherence cases: page `/serverevents`, block cases `ServerEvents` (`internal/coherence/pages` `TestPagesCoherence`; `internal/coherence/blocks` `TestBlocksCoherence`)
- [x] 1.4 A navigation the browser renders lists the event on the live connection (`browser/test/navigate.viewEvent.test.mjs`: "a view navigation to a page that listens to another server event ...")
- [x] 2.1 A shard declared in init is read among the init's top-level statements, its address read by `ui.Refreshes` and `ui.Invalidate` (`internal/templgen` `TestShardInit`: `Listed`, `Board`)
- [x] 2.2 The stop names the name or the option it cannot read (`TestShardInit`: `Named`, `Slowly`, `Optioned`; `TestShardDeclarations`: `Slow`, `Ticking`)
- [x] 2.3 An assignment in a structure of the init, a handed address or a literal stops the view (`TestShardInit`: `Nested`, `Handed`, `Late`)
- [x] 3.1 The reads of a component rendered at page level join the page's reads, transitively, across packages (`internal/templgen` `TestComponentReads`: `Lifted`, `testdata/compreads/reads.js.golden`; `TestFormHandles` golden of `Feed`; `internal/coherence/pages` `TestPagesCoherence` page `/compreads`)
- [x] 3.2 Reads only rendering finds keep the navigation through the server, with the reason (`TestComponentReads`: `InBranch`, `OwnBranch`, `Dependent`, `AsValue`)
- [x] 3.3 A read a view lists warns of the fields its component's file never reads, once for a followed read (`TestComponentReads`: the two warnings)
- [x] 4.1 The island hint of a server-marked component of another package (`internal/templgen` `TestServerMarkedForeignHint`)
- [x] 5.1 The examples that stopped for a server event's handle (`examples/live` `Inbox`: `the view builder failed here: <nil> not a String`) or a shard set in init (`examples/refresh` `Todos`) have a view now (`cmd/templstack` `TestExamplesPageViews` and `TestExamplesExplainAll`, the goldens `examples_views.golden`, `examples_explainall.golden`)
