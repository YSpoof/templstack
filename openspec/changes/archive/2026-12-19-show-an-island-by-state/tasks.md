# Tasks

- [x] 1.1 A `Lazy` island with a fallback element behind a reactive `hidden` sends nothing at bind, loads once when shown, keeps its content when hidden and shown again, and stays subscribed to its arguments while hidden; `Defer` loads at bind; `Lazy` without a fallback element loads at once; toggling `hidden` neither renders again nor disposes it (`browser/test/runtime.lazyHidden.test.mjs`; the layout engine's half, a Chrome case: `browser/e2e` `TestLazyShardBehindHiddenInRealTime`)
- [x] 2.1 The server's and the view's bytes agree for the wrapper at each tab, and the block beside it follows the state (`internal/coherence/pages` `TestPagesCoherence`, `TestPageSiblingSteps`, page `/islandhidden`)
- [x] 3.1 The stop of a shard inside a block says what to write (`internal/templgen` `TestWarnings`, case `blockstops`, the goldens of `cmd/templstack` `TestExplain`)
- [x] 4 `docs/`: the recipe in `migrationrecipes.md`, the note in `pageviews.md`, the stop table of `structure.md`
