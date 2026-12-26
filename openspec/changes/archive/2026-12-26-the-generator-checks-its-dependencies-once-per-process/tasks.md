## 1. Checked dependencies are reused

Tests are in `internal/gosrc/shared_test.go`.

- [x] 1.1 A second loader checks no dependency again and both results see one copy of each type (`TestSharedImports`)
- [x] 1.2 A package of the main module is read by every load, from disk or as provided (`TestSharedKeepsNoModulePackage`)
- [x] 1.3 An include filter or provided files keep a package and its importers private (`TestSharedNotForChangedFiles`)
- [x] 1.4 Another build context has its own packages (`TestSharedByBuildContext`)
- [x] 1.5 A failing import is an error for each load and does not stop a later one (`TestSharedErrors`)
- [x] 1.6 Loads in parallel check each package once (`TestSharedInParallel`)
- [x] 1.7 A package a file was unreadable for is not kept (`TestSharedNotWithoutAFile`)
- [x] 1.8 A failed import is tried once in a load (`TestSharedFailsOnce`)

## 2. Docs

- [x] 2.1 `docs/dev.md`: what a running `dev` does not see: no test, read against the code
