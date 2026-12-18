# Tasks

- [x] 1 A page that calls `ui.Head` has a view; the view's head blocks (`internal/templgen` `TestPageViewSources`, case `Headed`, `Titled` of `testdata/pageviews/views.js.golden`; `cmd/templstack` `TestExplain`: `/head`, `/{q}`; `internal/coherence/pages` `TestPagesCoherence`: `/head`, `/headtitle`)
- [x] 2 The key of each element, computed at generation (`TestHeadKeyTwin`, `TestDescriptiveNamesTwin`)
- [x] 3 What the server refuses stops the view: a stylesheet, `http-equiv`, a key that is not a constant, a reactive value, a call inside a block (`cmd/templstack` `TestExplain`: `/headsheet`, `/headequiv`, `/headkey`, `/headreactive`, `/headblock`; `internal/templgen` `TestWarnings`, the `ui.Head` rows)
- [x] 4 A read in the children of `ui.Head` is a page-level read (`TestExplain`: `/{q}` with its note and no navigation through the server; `TestPagesCoherence`: `/headtitle`, reads listed)
- [x] 5 URL state at page level: the view, its reads with `$q` (`TestPageViewSources`, case `QueryPage`; `TestExplain`: `/query`; `TestPagesCoherence`: `/query` with its five URLs)
- [x] 6 Storage signals and snapshots at page level (`TestPageViewSources`, case `QueryPage`; `TestPagesCoherence`: `/storage`)
- [x] 7 A declaration inside a block stops the page (`TestExplain`: `/queryblock`; `TestWarnings`, the `LocalStorage` row)
- [x] 8 A shard placement at page level (`TestPageViewSources`, case `Shard`; `TestExplain`: `/shard`; `TestPagesCoherence`: `/islands`)
- [x] 9 A placement inside a block, or with a fallback that is not nil or a component call, stops the page (`TestExplain`: `/shardblock`, `/shardfallback`; `TestWarnings`, the `places a shard` row)
- [x] 10 Children of a placement are an error (`internal/templgen` `TestErrors`, case `islandchildren`)
- [x] 11 The browser the views run in: heads, islands and URL state (`browser/test/viewHead.navigate.test.mjs`, `blockIsland.test.mjs`, `blockIsland.state.test.mjs`, `blockIsland.parts.test.mjs`; `rx/ref` `TestIslandsTwins`)
