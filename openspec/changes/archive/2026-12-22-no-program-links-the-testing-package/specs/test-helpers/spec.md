## ADDED Requirements

### Requirement: A program links no package testing
None of the packages a program imports (`ui`, `ui/gen`, `rx`, `rx/ref`,
`rx/debug`, `on` and `format`) SHALL depend on Go's package `testing`, nor on a
package below it, so a program built from them links none of it; package
`uitest` SHALL import `testing`, and it is for tests alone. The framework SHALL
tell a test binary by the flags `go test` registers when the test binary's
main starts (the flag `test.v`), so the panics that a misuse of `ui.Invalidate`
and `ui.Emit` makes "in development mode and in a test binary" (capabilities
`live-shards` and `server-events`) SHALL stay as they are while tests run.

#### Scenario: The dependencies of a program
- **WHEN** the dependencies of the seven packages are listed with `go list -deps`
- **THEN** none is `testing` or a package below it, and the list holds at least 50 packages (`ui` `TestProductionLinksNoTesting`)

#### Scenario: A test binary is told
- **WHEN** a test of package `ui` asks whether the program is a test binary
- **THEN** the answer is yes (`ui` `TestProductionLinksNoTesting`, `TestLiveMisuseDevelopment`)
