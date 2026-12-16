## ADDED Requirements

### Requirement: Warning of ignored output
After a successful run, `templstack generate` SHALL print one warning naming
the ignore rule (`FILE:LINE:PATTERN`) when git ignores generated files. It
SHALL print nothing without git on `PATH`, outside a work tree, or on any
git error, and SHALL NOT fail for it.

#### Scenario: Ignored output
- **WHEN** the project's `.gitignore` holds `*_templ.go` and `generate` succeeds
- **THEN** standard error holds one warning that names `.gitignore:1:*_templ.go`

#### Scenario: Output not ignored
- **WHEN** git ignores none of the generated files
- **THEN** standard error is empty

#### Scenario: No git
- **WHEN** git is not on `PATH`
- **THEN** standard error is empty and the status is 0
