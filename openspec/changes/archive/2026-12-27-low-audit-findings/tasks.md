## 1. Browser

- [x] 1.1 A row name's index outside 0 to 999 panics in the browser as on the server: `internal/transpile` `TestFormNameRun`, `TestCompositeSources`
- [x] 1.2 `recover.js` reads the document's members from its prototypes: `browser/test/recover.test.mjs` (`an element named X hides nothing from the recovery`)

## 2. Generator

- [x] 2.1 A constant value is read as the browser decodes it: `internal/templgen/pagetest` `TestOwnValueWithReferences`; `internal/templgen` `TestOwnValueWithReferencesInBlock`
- [x] 2.2 So is an input's `type`: `internal/templgen/pagetest` `TestOwnInitialsWithReferences`, `TestOwnValueWithReferences`
- [x] 2.3 A password path of the build target is registered, its values withheld: `internal/templgen` `TestTargetConstantInPasswordPath`
- [x] 2.4 One note for that cause, naming `ui.Sensitive`: `internal/templgen` `TestTargetConstantInPasswordPath`, `TestLiteralTypesOfOtherBuilds`

## 3. Command

- [x] 3.1 An empty `_templ.go` without its template stops no run and is removed: `cmd/templstack` `TestEmptyFilesStopNoRun`
- [x] 3.2 An empty file at a generated name where none is written is removed: `cmd/templstack` `TestEmptyFilesStopNoRun`, `TestFormsFileName`
