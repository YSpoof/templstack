## MODIFIED Requirements

### Requirement: The rule and its constructs
A block's header and body SHALL be made only of the constructs of the
generator's construct table (docs/structure.md lists them). Anything else
SHALL keep the structure rendered once on the server, and generation SHALL
warn at the structure with the first construct that stops it and its
position.

#### Scenario: Allowed constructs
- **WHEN** a body holds elements, text, `{ expr }`, attributes, nested `if`, `for` over a slice and `switch`, `{{ x := expr }}`, a call of a component of the same package, and a handler of package `on`
- **THEN** the structure is a block

#### Scenario: A shard placed in a body
- **WHEN** a page writes `if open.Get() { @results.Component(q) }`
- **THEN** generation warns `reads state but is rendered once on the server; the browser cannot render it again because its body places a shard (at FILE:L:C)` followed by the shard hint, and the structure is rendered once

#### Scenario: A script in a body
- **WHEN** a body holds a `<script>` element
- **THEN** generation warns that its body writes a `<script>` element

## ADDED Requirements

### Requirement: A block calls the components of its package
A block SHALL call a component of any file of its package and build as if
the component were written in the block's own file: the component's markers
and blocks stay entries of its own file's table, its function is copied into
the table of the file that calls it, and the browser SHALL write the markup
the server writes. A component that calls a component of a third file SHALL
build the same way. A signal given to such a component as an argument SHALL
be read and written there by the browser as on the server.

#### Scenario: Plain values across three files
- **WHEN** a block calls `otherLabel(s)` and `otherPair(s, "b")`, which calls `thirdLabel` of a third file
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: Keyed rows with state and a handler
- **WHEN** a block's rows are `@otherRow(x)`, a component of another file with state of its own and a handler
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: A signal handed to a component
- **WHEN** a block passes its signal `name` to `otherSignal(name)` of another file, whose handler writes it and whose text reads it
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: As if in one file
- **WHEN** the components of `list.templ`, `rows.templ` and `label.templ` are written into one file instead
- **THEN** that file's table is the tables of `rows.templ` and `list.templ` joined, and its view is `list.templ`'s, references aside

#### Scenario: Names and Contacts
- **WHEN** the block `Names` of `list.templ` ranges `names` calling `row`, of `rows.templ`, which calls `label`, of `label.templ`
- **THEN** the golden output of the package equals the generator's, and a second generation is identical

### Requirement: A callee of another file that stops is named
A block that calls a component of another file whose body would stop a
block SHALL stop, and the warning SHALL read `calls X, whose body STOP (at
FILE:L:C)` with STOP the callee's own stop and the place that of the
construct in the callee's file. A stop reached through several components
SHALL name each in turn. A call of a component written in Go SHALL stop with
`calls X, a component written in Go`. A procedure given to a component
SHALL stop the block, as the translator takes a procedure only to call it.
A stopped block SHALL be rendered once by the server, with no block comment.

#### Scenario: A callee that writes a class
- **WHEN** a block calls `elsewhere` of `other.templ`, whose body writes `class={ "elsewhere" }`
- **THEN** the warning reads `calls elsewhere, whose body writes class={ ... } (at other.templ:4:5)`

#### Scenario: A callee that reads ctx
- **WHEN** a block calls `greet` of `rows.templ`, which reads `viewer(ctx)`
- **THEN** the warning names `greet`, its own stop and `rows.templ:17:7`

#### Scenario: A component written in Go
- **WHEN** a block calls `written()`, a Go function that returns a `templ.Component`
- **THEN** the warning reads `calls written, a component written in Go (at stops.templ:314:4)`

#### Scenario: A stopped block stays on the server
- **WHEN** a block calls a component of another file that reads `ctx`, or gives it a procedure
- **THEN** the server's page holds no block comment

### Requirement: Recursion across files stops
A block that calls a component that calls itself through components of any
files SHALL stop, naming each component of the cycle: `calls A, whose body
calls B, whose body calls A, which calls itself`. The place SHALL be the
call that closes the cycle.

#### Scenario: A cycle through two files
- **WHEN** a block calls `ping` of `rows.templ`, which calls `pong` of `list.templ`, which calls `ping`
- **THEN** the warning reads `calls ping, whose body calls pong, whose body calls ping, which calls itself (at list.templ:38:4)`

#### Scenario: Recursion in one file
- **WHEN** a block calls `rec`, which calls itself
- **THEN** the warning reads `calls rec, which calls itself`

### Requirement: The publicity check follows the components of every file
The check of "A block publishes only what it reads" SHALL count a field
selector in a component the block calls, and in a package function that
component calls, in any file of the package.

#### Scenario: A component of another file shows only the name
- **WHEN** a block ranges `people`, not state, and passes each to `personName`, of another file, which shows only `p.Name`
- **THEN** generation warns that the block reads `people`, whose field `Person.Email` the block does not show, and the page holds no email

#### Scenario: A component of another file shows every field
- **WHEN** the same block passes each person to `personCard`, which shows `p.Name` and `p.Email`
- **THEN** the block builds

### Requirement: Results do not depend on the order of the files
The generated output of a package SHALL not depend on the order in which its
files are read, and a warning SHALL name the same stop and place whichever
file a component is written in.

#### Scenario: A file renamed to sort last
- **WHEN** `list.templ` is renamed `zlist.templ`
- **THEN** the tables, the view and the warnings of every file are the same, the file's name aside
