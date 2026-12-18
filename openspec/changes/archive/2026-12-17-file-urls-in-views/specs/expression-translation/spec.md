# Spec Delta

## ADDED Requirements

### Requirement: The URL of a file of a set
`SET.URL(NAME)`, `SET` a package-level variable of type `*ui.FileSet` (of the
package or of another, `assets.Static`) and `NAME` a constant string, SHALL be
translated as `$.file(ID)`: no capture, not reactive, also inside a text
(`"url(" + $.file(ID) + ")"`). ID SHALL be 16 hexadecimal digits of a SHA-256
over the variable's package path and name and the file's name, so it depends on
those alone, is the same for the same pair and differs for another package, set
variable or file; it names no package in the browser's code. The translator
SHALL refuse a name that is not a constant (`static.URL(fileName): the file's
name is not a constant: return the URL from the resource (static.URL(name) in
the resource's function), or write the constant name`), the call inside the body
of a called function (`in function logo: calling static.URL inside a called
function: write it in the template`), and a set that is no package variable
(`calling local.URL is not supported in a reactive expression`).

#### Scenario: A constant name
- **WHEN** `static.URL("logo.png")`, `Static.URL("app.css")` of another package, a constant name with a space and `"url(" + static.URL("x.svg") + ")"` are translated
- **THEN** each gives `() => $.file("ID")` with no capture and not reactive, the text keeping its concatenation (`internal/transpile` `TestFileURL`)

#### Scenario: The identity
- **WHEN** identities are made for two packages with a set variable of one name, two variables of one package, two names, and one pair twice
- **THEN** each differs from the others, is 16 digits long, and the same pair gives the same identity (`internal/transpile` `TestFileID`)

#### Scenario: The refusals
- **WHEN** an expression calls `static.URL(fileName)`, `logo()` whose body calls `static.URL("logo.png")`, and `local.URL("a.png")` of a parameter
- **THEN** each is rejected with its message above (`internal/transpile` `TestRejected`)
