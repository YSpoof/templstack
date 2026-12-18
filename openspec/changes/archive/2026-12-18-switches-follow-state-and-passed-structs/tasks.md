# Tasks

- [x] 1.1 A switch is a block when its tag or any case reads state, in a template, a row and a followed read: `internal/templgen` `TestGolden` (`testdata/golden/switchblocks`: `Tagged`, `Tagless`, `Some`, `Rows`, `Kind`, `Followed`), `TestBlockConstructsCovered` (the construct row `switch`)
- [x] 1.2 A tagged switch compares as Go's `==`, a struct tag field by field: `TestGolden` (`switchblocks` `Whole`, `Kind`), `internal/coherence/blocks` `TestSiblingSteps` (`SwitchWhole`, `SwitchKind`)
- [x] 1.3 The matching case follows the state, each case keeps a state of its own, in components and in a page view: `internal/coherence/blocks` `TestSiblingSteps` (`SwitchState`, `SwitchDerived`), `internal/coherence/pages` `TestPageSiblingSteps` (page `/switches`), `TestPagesCoherence`
- [x] 1.4 A `fallthrough` and a tag of type `any` stop with their messages: `internal/templgen` `TestWarnings` (`switchblocks`)
- [x] 2.1 A struct passed to a component of another package counts what that component and those it renders read, also a field of struct type: `internal/templgen` `TestPassedReadsCountTheCallee` (`testdata/passedfields`: `Cards`, `Tracks`, `Top`)
- [x] 2.2 A struct passed to a shard placement or a `//templstack:server` component counts every field: `TestPassedReadsCountTheCallee` (`Deals`, `Followed`)
- [x] 2.3 A struct passed to a component of the page's package counts what that component reads: `TestPassedReadsCountTheCallee` (`Locals`)
- [x] 2.4 A call of `rx`, `on` or `templ` counts nothing: `TestBindingsReadFields`
- [x] 3.1 `docs/structure.md`, `docs/resources.md`; `openspec validate --all`
