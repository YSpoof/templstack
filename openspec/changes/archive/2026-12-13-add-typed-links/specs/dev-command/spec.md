# Spec Delta

## MODIFIED Requirements

### Requirement: Ignored files and directories
No rebuild SHALL be caused by a path outside the current directory, anything
below a directory named `testdata`, `node_modules` or `vendor` or starting
with `.` or `_` (so also `.templstack/`), a file name starting with `.`, `_` or
`#`, a `_test.go` file, or a generated file (`_templ.go`, `routes_templstack.go`,
`links_templstack.go`).

#### Scenario: Editor backup file
- **WHEN** an editor writes `#page.templ#` or `.page.templ.swp` beside `page.templ`
- **THEN** nothing is rebuilt

#### Scenario: Test file
- **WHEN** `page_test.go` is saved with a change
- **THEN** nothing is rebuilt

#### Scenario: Built program written
- **WHEN** the command writes `.templstack/dev/app`
- **THEN** that write does not cause a rebuild

#### Scenario: Links file written
- **WHEN** generation writes `links/links_templstack.go`
- **THEN** that write does not cause a rebuild
