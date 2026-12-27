## MODIFIED Requirements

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
overwritten; elsewhere it SHALL stay, and a generated or an empty one SHALL be
removed. An empty file, and one whose header line ends in CR LF, as a checkout
may leave it, SHALL count as generated: where the generator writes one it
SHALL be written over, not refused, and a stale one with CR LF SHALL be
removed. The file was named `templstack_forms_templ.go` before, a name templ's
own command deletes as the output of a missing template: a run SHALL remove a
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
- **THEN** the run refuses the first at `forms_templstack.go:1:1: the generator writes forms_templstack.go here, ...`, keeps the second and removes the third, as it removes an empty one in a package without forms (`cmd/templstack` `TestFormsFileName`)

#### Scenario: A file checked out with CR LF, or left empty
- **WHEN** the generated files of a tree, `forms_templstack.go` of a package among them, have their line breaks turned into CR LF, or are emptied, and the tree is generated again
- **THEN** no file is refused as hand-written and each is written as before (`internal/templgen` `TestOwnFilesWithCRLFOrEmpty`)
