## ADDED Requirements

### Requirement: Go package patterns name their directory
An argument of `templstack generate` that is `...` or ends in `/...` SHALL name
its directory, which stands for it and everything below it as a directory
alone does: `./...` and `...` SHALL be `.`, `dir/...` SHALL be `dir`, also with
`-explain`, `-explain=all` and `-mark`. `...` anywhere else in an argument SHALL
be wrong usage: exit status 2, a message that says what is accepted, nothing
generated. Arguments that overlap SHALL generate each package once.

#### Scenario: The whole module
- **WHEN** `templstack generate ./...` or `templstack generate ...` runs
- **THEN** it generates the same files, with the same messages and exit status, as `templstack generate .` and as no argument (`cmd/templstack` `TestGoPatternsAreTheirDirectory`, `TestGoPatternsWithFlags`)

#### Scenario: A directory and below
- **WHEN** `templstack generate internal/web/...` runs
- **THEN** it does what `templstack generate internal/web` does (`cmd/templstack` `TestGoPatternsAreTheirDirectory`)

#### Scenario: Overlapping arguments
- **WHEN** the arguments are `. a`, or `./... a/...`, and a template of `a` has an error
- **THEN** the error is reported once, as with `.` alone (`cmd/templstack` `TestOverlappingArgumentsGenerateOnce`)

#### Scenario: Another pattern
- **WHEN** an argument is `a...`, `a/.../b` or `.../a`
- **THEN** the exit status is 2, standard error names the argument, `dir/...` and the usage, and no file changes (`cmd/templstack` `TestOtherPatternsRefused`)
