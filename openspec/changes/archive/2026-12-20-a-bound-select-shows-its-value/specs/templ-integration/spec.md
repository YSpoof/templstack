## ADDED Requirements

### Requirement: OptionValue is a name of the dot import
`OptionValue` of package `rx` SHALL be exported and SHALL join the names the
dot import brings into a file, so a package that imports `rx` with a dot and
declares its own `OptionValue` fails generation as it does for any other name
of `rx`.

#### Scenario: Name collision on OptionValue
- **WHEN** a package that imports `. "github.com/yspoof/templstack/rx"` declares `func OptionValue() {}`
- **THEN** generation fails naming the declaration, `already declared through dot-import of package rx` (`internal/templgen` `TestErrors` case `collisionnames`; `rx` `TestExportedNames`)
