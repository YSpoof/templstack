## MODIFIED Requirements

### Requirement: Stale stylesheet files removed
When the entry file is gone, generation SHALL remove `styles_templstack.css`
and `styles_templstack.go` of the root when each starts with its generated
header or is empty, and SHALL keep a file of that name that is not empty and
has no header. An empty file of one of those names in a directory that gets no
stylesheet SHALL be removed.

#### Scenario: Entry removed
- **WHEN** `styles/app.css` is deleted and `templstack generate` runs
- **THEN** both generated files are removed

#### Scenario: Hand-written file with the name
- **WHEN** the root holds a hand-written `styles_templstack.css` without the header and no entry file
- **THEN** generation keeps it

#### Scenario: Empty files where no stylesheet is written
- **WHEN** empty files of both names stand in directories of a tree below its root, and the command runs
- **THEN** they are removed (`cmd/templstack` `TestEmptyFilesStopNoRun`)
