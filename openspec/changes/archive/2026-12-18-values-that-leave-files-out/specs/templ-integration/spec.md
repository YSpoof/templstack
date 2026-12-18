## ADDED Requirements

### Requirement: A component's signature change generates in one run
A component whose signature changes with its callers, in its own package and in
another, a parameter type renamed and a component removed with its call, SHALL
generate in one run from the templates, whatever the generated files on disk
still declare: every package is checked with the Go generated in memory, and a
package generated earlier in the run is what later ones import. A second run
SHALL change nothing. A call in hand-written Go that the change breaks SHALL
stay an error at its own line, and nothing is written for the package that
holds it.

#### Scenario: Signatures change with their callers
- **WHEN** a tree with a page that calls a component of its package and three of package `kit` has generated files on disk, then `kit`'s `Badge` takes a second parameter, `Tag`'s parameter type is renamed, `Gone` is removed with its call and the page's package's `Card` takes a second parameter, and `generate` runs twice
- **THEN** the first run succeeds with `kit/badge_templ.go` declaring `func Badge(label string, n int)`, and the second changes no file (`cmd/templstack` `TestSignatureChangeGeneratesInOneRun`)

#### Scenario: Hand-written Go broken by the change
- **WHEN** hand-written Go in the page's package calls `kit.Badge("c")` and `Badge` then takes a second parameter
- **THEN** `generate` exits 1 with `a/use.go:5:26: not enough arguments in call to kit.Badge` and the have and want lists, package `kit` is written and the page's package is not (`cmd/templstack` `TestSignatureChangeBreaksHandWrittenGo`)
