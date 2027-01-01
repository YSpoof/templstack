# Tasks

- [x] 1.1 The warning at the first page, before the failures that follow from it, and the steps it names work (`cmd/templstack` `TestPagesWithoutRootFile`)
- [x] 1.2 Once for each topmost directory with a page, the exit status unchanged (`cmd/templstack` `TestPagesWithoutRootFileElsewhere`)
- [x] 1.3 A module is told by itself (`cmd/templstack` `TestOrphansOfAnInnerModule`)
- [x] 1.4 A mounted page needs no mark (`cmd/templstack` `TestMountedPageNeedsNoMark`)
- [x] 1.5 What is not warned of: components, no templates, an `app.templ` above, a marked method, a template that does not parse (`cmd/templstack` `TestNoWarningOfRootFile`, `TestMarkedMethodIsNoPage`, `TestOrphanThatDoesNotParse`)
- [x] 2.1 A link to nothing named `app.templ` is refused as any linked one (`cmd/templstack` `TestDanglingRootFileRefusedAlone`)
- [x] 3.1 The docs say so (`docs/dev.md`, `docs/routing.md`)
