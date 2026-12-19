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

#### Scenario: Only the package of the page
- **WHEN** `templstack generate` runs over `page` alone, whose `kit` is generated on disk
- **THEN** the page's file and warnings equal those of a run over `kit` and `page`

#### Scenario: A package whose files are stale
- **WHEN** `kit_templ.go` on disk was generated before `kit.templ` changed and only the page's package is generated
- **THEN** the run fails with the refusal naming `kit_templ.go`

#### Scenario: The files of a package on disk
- **WHEN** `kit` is generated
- **THEN** `kit_templ.go` and `forms_templstack.go` equal the pinned files

### Requirement: Forms fingerprints checked at start-up
Each generated package that is not a command SHALL register, in
`forms_templstack.go`, the fingerprint of the browser forms of its
components that build, by qualified name, through `RegisterForms`. A file
that copied the form of a component of another package SHALL register, with
`RegisterUses`, the fingerprint it copied, and the program SHALL panic at
start-up, when the component's fingerprint is another or none, with
`ui/gen: RegisterUses: the blocks and views of FILE were generated against
PKGPATH.Component as it was then, and PKGPATH.Component has changed or is not
generated: generate both packages in one run (templstack generate ./...)`,
FILE being the file of the caller. The fingerprint SHALL change with the
markup of a component the file copied, and SHALL NOT change with that of a
component no block or view copied, or with the body of a component that has no
form.

The file SHALL start with templ's header. A hand-written file of that name,
without the header, where the generator writes one SHALL be refused, not
overwritten; elsewhere it SHALL stay, and a generated one SHALL be removed.
The file was named `templstack_forms_templ.go` before, a name templ's own
command deletes as the output of a missing template: a run SHALL remove a
file of the old name that starts with templ's header and has no template, in
every package it walks, and SHALL read neither it nor a generated
`forms_templstack.go` in its type checks, so one run moves an application to
the new name.

#### Scenario: A component whose markup changed
- **WHEN** `kit.Badge`'s markup changes and `kit` alone is generated again
- **THEN** the fingerprint of `kit.Badge` differs from the one `page`'s file registered, and the start-up check refuses it

#### Scenario: A component copied by a stopped block, or with no form
- **WHEN** the markup of `kit.PersonName`, copied by a stopped block, or the body of `kit.Greet`, which has no form, changes and `kit` alone is generated again
- **THEN** no fingerprint `page` registered is refused

#### Scenario: Everything generated again
- **WHEN** both packages are generated again in one run
- **THEN** every fingerprint passes

#### Scenario: The start-up check
- **WHEN** `RegisterUses` registers a form whose fingerprint differs from the one `RegisterForms` registered, or whose component registered none
- **THEN** it panics with `ui/gen: RegisterUses: ... generate both packages in one run (templstack generate ./...)`; a form as copied, and a change of another component, pass

#### Scenario: An application generated with the old name
- **WHEN** each package with forms holds `templstack_forms_templ.go` with templ's header, one of them naming code the program no longer has, a package without templates holds one too, another holds a hand-written file of that name, and `templstack generate` runs once
- **THEN** it succeeds, every generated old file is gone, `forms_templstack.go` stands in each package with forms, the hand-written file is unchanged, the tree builds, and a second run changes no byte (`cmd/templstack` `TestOldFormsFileRemoved`)

#### Scenario: A hand-written forms_templstack.go
- **WHEN** a package with forms holds a hand-written `forms_templstack.go`, another package without templates holds one, and a third holds a generated one
- **THEN** the run refuses the first at `forms_templstack.go:1:1: the generator writes forms_templstack.go here, ...`, keeps the second and removes the third (`cmd/templstack` `TestFormsFileName`)

### Requirement: A handle of another package travels by its registered name
A block or a view of one package that calls a component of another package that
reads a handle its own package declares SHALL pass it as `templstackui.Handle("PKGPATH.name")` (package
`ui/gen`), PKGPATH the import path of the component's package: the generated
`forms_templstack.go` of that package SHALL call
`templstackui.RegisterHandles` from `init` with every handle the forms of its
components read, by qualified name, so that an unexported handle needs no
import. `Handle` SHALL panic with `ui/gen: Handle: NAME is not registered:
generate both packages in one run (templstack generate ./...)` for a name no
package registered.

#### Scenario: An unexported procedure of another package
- **WHEN** a block calls `kit.Shout(s)`, which reads `kit`'s unexported procedure `shout`
- **THEN** the block passes `templstackui.Handle("PKGPATH.shout")`, `kit`'s forms file registers it, and the browser's markup equals the server's

#### Scenario: The generated Go
- **WHEN** the tree `testdata/formhandles` is generated and the root's files are type-checked
- **THEN** they have no error, and the root's blocks and view pass `kit`'s handles by `Handle`
