# Tasks

## 1. A key declared twice fails generation

- [x] 1.1 Two declarations of one constant key, declared or written where used, of `Query` and `QueryFlag`, or of `Snapshot`, fail generation at the second, naming both places and the way out (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `Declared`, `Inline`, `Mixed`, `Kinds`, `Snapshots`)
- [x] 1.2 A second declaration through a template of the package it renders there fails too, also one of another file, a generic one, an argument evaluated before its callee, and templates that render each other (`TestKeyDeclaredTwice`: `Called`, `CalledAfter`, `Deep`, `Far`, `Generic`, `Argument`, `Cycle`)
- [x] 1.3 Different keys, a `Query` and a `Snapshot` of one key, storage signals and one key in each branch of an `if` or `switch` are not refused (`TestKeyDeclaredTwice`: `DifferentKeys`, `KindsApart`, `Stored`, `Branches`)
- [x] 1.4 The scan stops at `@ui.Redirect`, `@ui.Moved`, `@ui.Fail` or a callee that ends so; it does not stop at `@ui.NotFound` or an end inside an `if` (`TestKeyDeclaredTwice`: `Early`, `EarlyFail`, `EarlyMoved`, `EarlyCallee`, `NotFoundGoesOn`, `EarlyIf`)

## 2. A repeated declaration stops the view

- [x] 2.1 A declared `Query` in a loop's body and a declared `Snapshot` in a component's children stop the view with the repeated stop (`internal/templgen` `TestInlinePageSignalPositions`, `testdata/inlinequerypos/inlinequerypos.golden`: `DeclaredInLoop`, `DeclaredInChildren`)
- [x] 2.2 A declaration in an `if` and `else` keeps the view; a storage signal in a loop keeps it (`TestInlinePageSignalPositions`: `DeclaredInIf`, `DeclaredStoredInLoop`)
- [x] 2.3 A session storage signal, a memory signal and a snapshot written where used are declared by the view, and a component's own body is its own place (`internal/templgen` `TestInlinePageSignals`, `testdata/inlinequery/inlinequery.golden`: `Kept`, `OwnPlace`)

## 3. Docs

- [x] 3.1 `docs/urlstate.md` (the paragraph on keys) and `docs/pageviews.md` (the declared signal in a loop or children) say it (no test)
