# Tasks

- [x] 1.1 A generic helper's path parameter, through two levels of helpers, a helper of another package, a field of an options struct, a select and `f.Name` with rows, is resolved at the call and the view builds (`internal/templgen` `TestHelperPaths`: the summaries of `errorOf`, `twice`, `throughKit`, `optionsError`, `selectOf`, and the verdict of `Good`)
- [x] 1.2 A constant path the form's input lacks is a generation error naming the call, in the order of the files (`internal/templgen` `TestHelperPaths`: the six errors of `bad.templ`)
- [x] 1.3 A path the generator cannot follow, a helper of a concrete form passing its parameter on, and a helper that assigns its path stop the view (`internal/templgen` `TestHelperPaths`: the verdicts of `Computed`, `Concrete`, `Assigned`)
- [x] 1.4 A block builds when it passes a constant or `f.Name` with constant parts to a generic helper and stops when it passes `name` (`internal/templgen` `TestBlockFormPaths`: the cases `@genericError(Signups, "Email")`, `@genericError(Signups, Signups.Name(…))`, `@genericSelect(Signups, "Email")` build; `@genericError(Signups, name)`, `@genericSelect(Signups, name)` stop)
- [x] 1.5 The markup of the helpers' blocks is the server's, at each address and with 0 and 2 rows (`internal/coherence/blocks` `TestHelperPathsCoherence`)
- [x] 2.1 A pager whose links are `templ.URL(link(p))` of a function value's result builds in a block, writes the server's bytes for every text and hostile link, and refuses at least one (`internal/coherence/blocks` `TestURLPagerCoherence`)
- [x] 2.2 The same pager in a page's view, with hostile links and in a block over the URL state, equals the server's render at `/urlpager` and `/urlpager?page=3` (`internal/coherence/pages` `TestPagesCoherence`)
