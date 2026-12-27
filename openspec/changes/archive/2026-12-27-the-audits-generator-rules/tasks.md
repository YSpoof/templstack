## 1. Blocks and views

Tests are in `internal/templgen`.

- [x] 1.1 `@` of a callee that is no declared function stops as `passes a templ.Component` (`TestBlockCallOfAValue`)
- [x] 1.2 A range that assigns variables declared before it stops (`TestBlockRangeAssigns`)
- [x] 1.3 `templ.KV` with the results of one call stops (`TestBlockResultsAsArguments`)
- [x] 1.4 A binding's option is `rx.Lazy` or `rx.Debounce` of a constant (`TestBlockBindOptions`, `TestBlockBindOptionForms`)
- [x] 1.5 A `<template>` with `shadowrootmode` stops (`TestDeclaredShadowRootStops`)
- [x] 1.6 A computed attribute name stops (`TestBlockComputedAttributeNames`)
- [x] 1.7 A constant row key is decoded (`TestBlockConstantRowKeyDecoded`)
- [x] 1.8 `//templstack:static` with a reason, across comments, and its misspellings (`TestStaticMarkSpellings`, `TestStaticMarkAcrossComments`)
- [x] 1.9 A marked block inside a block stops it; a view renders it in place (`TestStaticMarkNested`, `TestStaticMarkBeside`, `TestStaticMarkInView`, `TestStaticMarkInBlockOfView`)

## 2. Errors of generation, marks and generated files

- [x] 2.1 A marker or `State` fed by one call is an error at its place (`TestArgumentsFromOneCall`, `TestSeedOfQueryFromOneCall`, `TestBlockResultsAsArguments`)
- [x] 2.2 Binding options the server refuses (`TestBindingOptionsRefused`)
- [x] 2.3 A page and a server mark, as written and misspelled (`TestPageDirectiveSpelling`, `TestServerDirectiveSpelling`, `TestDirectivesAsTheRouteTreeReadsThem`)
- [x] 2.4 A hand-written `routes_templstack.go` below a root is read as Go (`TestReadOnceHandWrittenRouteFile`)
- [x] 2.5 An empty or CR LF `forms_templstack.go` is generated (`TestOwnFilesWithCRLFOrEmpty`)

## 3. Translation

Tests are in `internal/transpile` unless named.

- [x] 3.1 A `:=` beside a blank in a loop's initializer (`TestStatementsRunMore`, `BlankInit`)
- [x] 3.2 A promoted method's field is captured under the rule of every capture (`TestRejected`, `testdata/rejected/methods.go`; `TestPromotedSized`)
- [x] 3.3 A constant of the build target is refused (`TestTargetConstant`, `TestEveryTargetConstant`, `TestTargetConstantFiles`, `TestTargetConstantUndottedModule`)
- [x] 3.4 The same in the generator (`internal/templgen` `TestTargetConstantRenderedOnce`, `TestTargetConstantInBlock`, `TestTargetConstantReactive`)
- [x] 3.5 The constants the generator folds (`internal/templgen` `TestTargetConstantFolded`, `TestTargetConstantOutsideBlock`, `TestTargetConstantFoldedInView`, `TestTargetConstantInHandle`)
- [x] 3.6 The server's Go holds no value of a build-target constant (`TestTargetConstantInServerGo`)

## 4. The document cut and the test client

- [x] 4.1 An `svg` or a `math` is read as markup (`internal/render` `TestForeignContent`, `TestForeignContentDeep`; `ui/uitest` `TestSVGTitleIsMarkup`)
- [x] 4.2 The script elements of the runtime the page runs (`internal/render` `TestPageTokenOfDisagreeingScripts`, `TestRuntimeScripts`; `ui/uitest` `TestConflictingTokensBindNothing`, `TestShownOfReadsTheRuntimesOwnURL`)
