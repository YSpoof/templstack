## MODIFIED Requirements

### Requirement: Stale generated files
A generated file whose template is gone SHALL be removed. A file whose name
ends in `_templ.go` without the generator's header SHALL be kept, unless it is
empty, as a crash leaves one: an empty one without its template SHALL stop no
run and SHALL be removed.

#### Scenario: Template deleted
- **WHEN** `extra.templ` is deleted and the command runs
- **THEN** `extra_templ.go` is removed and a hand-written `keep_templ.go` stays

#### Scenario: Empty file without its template
- **WHEN** an empty `gone_templ.go` stands in the root, a package of components, the links package and a plain package that another imports, and the command runs
- **THEN** the run succeeds, writes what it wrote before and removes each of them (`cmd/templstack` `TestEmptyFilesStopNoRun`)

### Requirement: Stray generated-looking files are ordinary Go
A file whose name ends in `_templ.go` SHALL be treated as ordinary Go when no
`.templ` file of the same name stands beside it and it does not start with the
generator's header and is not empty. Such a file SHALL be neither rewritten
nor deleted.

#### Scenario: Hand-written file with the suffix
- **WHEN** a package holds `helpers_templ.go` without the header and no `helpers.templ`
- **THEN** the command type-checks it with the package and leaves it unchanged
