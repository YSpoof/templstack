# Tasks

- [x] 1 `{{ }}` statements through `transpile.Statements`; locals `let` or `const`; scopes (`TestBlocksCoherence` case `Statements`; `TestGolden/statements` cases `Counts`, `Across`, `Loops`, `Field`)
- [x] 2 The stops of statements with the translator's messages (`TestWarnings/statements`, `TestWarnings/blockstops`; `TestRowKeyAfterState`)
- [x] 3 Initializers scoped to their chain (`TestBlocksCoherence` case `Initializers`; `TestGolden/statements` case `Inits`; `TestWarnings/statements` the initializer stop)
- [x] 4 Loops over an int, with a condition, with three clauses; never a list of rows (`TestBlocksCoherence` case `Loops`; `TestGolden/statements` case `Counted`; `TestWarnings/statements`, `TestWarnings/blockstops` the range over a map)
- [x] 5 `class={ ... }` through `b.cls`; its stops (`TestBlocksCoherence` case `Classes`; `TestGolden/classes`; `TestWarnings/classes`, `TestWarnings/blockstops`, `TestWarnings/plainstate`)
- [x] 6 `style={ ... }` stops with what to write instead (`TestWarnings/blockstops`, `TestWarnings/plainstate`)
- [x] 7 `Keep` builds in a page's view and in a block (`TestDifferKeepNav` compares the kept nodes; `TestBlocksCoherence` case `Markers`)
- [x] 8 The analyses see statements: a field read in a statement, a read's assigned argument (`TestGolden/statements` case `Field`; `TestPageNavigation` pages `Assigned` and `Counted`)
- [x] 9 A page that writes nothing for its statement (the pinned views of `pageview_test.go`, page `Statement`)
- [x] 10 The verdict of a slash tree's page (`TestExamplesPageViews`, `TestExamplesExplainAll`)
- [x] 11 The construct table asks for `statement`, `initializer`, `loop` and `classExpr`, each with its coherence case (`TestBlockConstructsCovered`)
