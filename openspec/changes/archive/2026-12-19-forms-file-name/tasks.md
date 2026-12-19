# Tasks

- [x] 1.1 An application generated with the old name moves in one run: old generated files gone, also where no forms file is written, new ones written, a hand-written old file kept, the tree builds, a second run changes no byte; the old file never reaches the type checks (`cmd/templstack` `TestOldFormsFileRemoved`)
- [x] 1.2 A hand-written `forms_templstack.go` is refused where the generator writes one, kept elsewhere; a generated one where none is written goes; the development loop ignores the name (`cmd/templstack` `TestFormsFileName`, `internal/dev` `TestIgnoreFunc`, `TestIgnoredChangesDoNothing`)
- [x] 1.3 Committed trees and goldens hold the new name only (`cmd/templstack` `TestCommittedCodeIsCurrent`, `TestFixtureRootsComplete`, `internal/templgen` goldens)
- [x] 2.1 `docs/reference.md`, `docs/dev.md`, `docs/migration.md`, `docs/pageviews.md`
