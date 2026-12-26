## MODIFIED Requirements

### Requirement: A package outside the run is generated in memory
A run that does not generate the package of a component a block calls SHALL
generate that package in memory, as a run over both packages does, and
compare its files with those on disk; the result SHALL be what a run over
both gives. When a file on disk differs from what the package's templates
generate, the run SHALL fail the file with `calls NAME: FILE is not what its
template generates now: generate both packages in one run, as templstack
generate ./...`, because the program compiles the files on disk. A package
that does not generate SHALL stop the block with `calls X, whose package does
not generate: ERROR`.

The refusal of a file that differs SHALL be raised only where the block renders a
call of that package. Looking through the calls written in a block for a `State`
or an `Effect` in a component value SHALL raise none, so a block that stops before
it renders a component of that package SHALL only warn.

#### Scenario: Only the package of the page
- **WHEN** `templstack generate` runs over `page` alone, whose `kit` is generated on disk
- **THEN** the page's file and warnings equal those of a run over `kit` and `page`

#### Scenario: A package whose files are stale
- **WHEN** `kit_templ.go` on disk was generated before `kit.templ` changed and only the page's package is generated
- **THEN** the run fails with the refusal naming `kit_templ.go`

#### Scenario: The files of a package on disk
- **WHEN** `kit` is generated
- **THEN** `kit_templ.go` and `forms_templstack.go` equal the pinned files

#### Scenario: A block that stops before the stale package
- **WHEN** a block passes a component of a package with stale files to a shard's `Lazy`, so that it stops as a block that places a shard, and another block renders that component through `ui.NotFound`, as a call or a local
- **THEN** the first only warns that it places a shard, and the second fails with the refusal naming `kit_templ.go` (`internal/templgen` `TestForeignStaleValue`)
