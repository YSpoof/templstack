# Tasks

- [x] 1 The comparison finds a changed text, a shifted block or marker reference, shifted state identities, another kept node and another title, and sets payloads aside (`internal/differ` `TestDifferCompare`)
- [x] 2 A field marker's capture differs by design, its path counts (`TestDifferCompare`: "field capture", "field path")
- [x] 3 A kept element's token is the render's it came with (`TestDifferKeptToken`)
- [x] 4 Every page that navigates is navigated in both modes and compared before and after one interaction (`examples/*` `TestDiffer*`, run with `TEMPLSTACK_DIFF=1 scripts/e2e.sh -run Differ`; `examples/slash` `TestDifferSlash`)
- [x] 5 An `ssr=false` page renders its view in both runs (`examples/page_modes` `TestDifferPageModes`)
- [x] 6 A page whose document load answers 404 is compared (`examples/statuses` `TestDifferStatuses`)
- [x] 7 The scout reads `pages.js` and checks the list names every page whose view it names (`scoutTree` in every `TestDiffer*`; the failing case: `TestDifferScoutUnlisted`)
- [x] 8 The known differences pass while they differ (`internal/differ/known.go`: `examples/streams`, `examples/refs`, `examples/live_layout` `TestDiffer*`; the failing cases: `TestDifferCheckRowFails`)
- [x] 9 The lists of every tree: `examples/fields` and `examples/leave_guard` at `/`
- [x] 10 A token is replaced only where tokens sit, a token-shaped word elsewhere is compared (`internal/differ` `TestDifferSetAside`)
- [x] 11 Each difference of two snapshots is found under its field, and a difference after the interaction is a defect of its own (`TestDifferSnapshotDifferences`, `TestDifferAfterInteraction`)
- [x] 12 A page that cannot be compared fails unless its entry has a `Skip`, a `Skip` on a page that can be compared fails, the report says so (`TestDifferSkipIsListed`)
- [x] 13 `Start` and `Visitor` of a tree; a start that does not answer 200 fails with its message (`TestDifferStart`; `examples/sessions` `TestDifferSessions`, `TestDifferSessionsAnonymous`; `examples/middleware` `TestDifferMiddleware`; `examples/listeners/lan` `TestDifferListenersLan`)
- [x] 14 A listed page that differs and one that is equal fail with their messages (`TestDifferCheckRowFails`), the scout fails for a view the list lacks (`TestDifferScoutUnlisted`)
- [x] 15 The run over the drift fixture fails naming the page, and the fixture is what the generator writes (`internal/differ` `TestDifferFailsOnADriftingPage`, `TestDriftTreeIsCurrent`)
- [x] 16 `scripts/e2e.sh` runs `internal/browsercases` and `internal/differ` (`scripts/e2e.sh`)
- [x] 17 An element's attributes compare in name order (`internal/differ` `TestDifferAttributeOrder`)
- [x] 18 A redirect within the site is compared where it lands (`internal/differ` `TestDifferLanding`, `TestDifferScoutFollowsRedirect`)
- [x] 19 The regions' files: a directory per tree, a name per page, no two alike (`internal/differ` `TestDifferRegionFileNames`, `TestDifferRegionFilesPerTree`)
- [x] 20 `differ.Patterns` lists the pages of a tree that need no address and no skip (`examples/rules` `TestDifferRules`, `examples/keep` `TestDifferKeep`)
- [x] 21 The known differences hold the islands that count their server renders: `runtime_events`, `keep` and `shard_options` (`internal/differ/known.go`: `examples/runtime_events`, `examples/keep`, `examples/shard_options` `TestDiffer*`)

