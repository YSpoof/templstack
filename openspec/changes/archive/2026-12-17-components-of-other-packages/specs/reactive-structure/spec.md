## ADDED Requirements

### Requirement: A block calls the components of other packages of its module
A block SHALL call `pkg.Component(args)`, a component of another package of
the block's module (the framework's own packages count when the module is the
framework's), without children, not generic, and build with the form the
component's package built: the component's markers and blocks stay entries of
its own package's table, its function is copied into the table of the file
that calls it, and the browser SHALL write the markup the server writes. The
file of a block that renders a component of another package SHALL register
the tables it uses by table entry, each with a fingerprint of its source. A
block SHALL NOT render a component that renders a block of its own; the
component's page view alone does.

#### Scenario: Plain values and state across packages
- **WHEN** a block calls `kit.Label(s)` and `kit.Counter(s)`, a component with state and a handler, of another package
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: Keyed rows of a component of another package
- **WHEN** a block's keyed rows are `@kit.Row(n)` and the page's file generated after `kit`
- **THEN** the block builds, the form of `Row` is copied into the page's table, and the file registers `kit`'s table as used with its fingerprint

#### Scenario: A component that is static
- **WHEN** a block calls `kit.Badge("new")`, which refers to no table
- **THEN** the block builds and uses no table of `kit`

### Requirement: A component of another package that stops keeps the block on the server
A component of another module (another `go.mod`, the framework's packages
outside the framework's own module, `templ.Raw`), one written in Go and a
generic one SHALL stop the block, warning `calls X, a component of another
module`, `calls X, a component written in Go` or `calls X, a generic
component`. A callee of another package whose own body stops SHALL stop the
block, and the warning SHALL name the callee, its stop and the place of the
stop from the module's root: `calls kit.Greet, whose body STOP (at
PATH/kit.templ:L:C)`.

#### Scenario: A callee that reads ctx
- **WHEN** a block calls `kit.Greet`, which reads `viewer(ctx)`
- **THEN** generation warns `calls kit.Greet, whose body has an expression the browser cannot run: ... (at internal/templgen/testdata/foreign/kit/kit.templ:30:7)` and the block is rendered once on the server

#### Scenario: A component written in Go
- **WHEN** a block calls `kit.GoBadge`, a component written in Go
- **THEN** generation warns `calls kit.GoBadge, a component written in Go (at page.templ:44:4)` and the block stays on the server

#### Scenario: A component of another module
- **WHEN** a block calls `templ.Raw`
- **THEN** generation warns `calls templ.Raw, a component of another module`

### Requirement: Handles passed to a component
A procedure, a stream or a resource named as an argument of a component of
the block's own package or of another package SHALL be passed as the
component's handle, a capture of the block, which the component calls in its
handlers and reads with `Get`, `Pending` or `Failed`; any other argument is
translated as an expression.

#### Scenario: A procedure given to a component of another package
- **WHEN** a block calls `kit.Fav(Rename, out)`, which calls the procedure in its handler
- **THEN** the block builds and the browser's markup equals the server's

### Requirement: The publicity check follows structs into other packages
A struct that a block hands to a component of another package SHALL count its
fields as read by the callee's own reads, by name (`PKGPATH.Type.Field`), the
types of one package's check not being those of another's. A field read by
no component or function the block reaches SHALL keep the block on the
server with the warning of "A block publishes only what it reads"; a function
of another package reads nothing.

#### Scenario: A callee that reads every field
- **WHEN** a block passes each `kit.Person` of its rows to `kit.Card`, which shows the name and the email
- **THEN** the block builds, and the browser's markup equals the server's

#### Scenario: A callee that shows one field
- **WHEN** a block shows `kit.PersonName(p)`, which shows the name only, for each person of a slice whose type has an `Email`
- **THEN** generation warns that the block reads `people`, whose field `Person.Email` it does not show, and the page holds no email and no block comment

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
- **THEN** `kit_templ.go` and `templstack_forms_templ.go` equal the pinned files

### Requirement: Forms fingerprints checked at start-up
Each generated package that is not a command SHALL register, in
`templstack_forms_templ.go` (no template may be named
`templstack_forms.templ`), the fingerprint of the browser forms of its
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
