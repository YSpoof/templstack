## ADDED Requirements

### Requirement: Generated code that names an unregistered file stops the program at start
A view or an expression table that names a file of a set no package registered
(the code of another program) SHALL stop the program at start-up: `Assets` SHALL
check the registered code when a tree's `Handler` builds its parts and panic,
naming the view's page or the table, the file's identity and `templstack generate
./...`, so no request meets the panic of the module's text. Code registered after
start-up keeps the text's own panic.

#### Scenario: A view and a table
- **WHEN** a view registered for `uiFileTest.Stray` names the file `f11e0000000000aa`, then a table `f11e00aa` names it, and `Assets()` builds
- **THEN** each panics with a message that names the page or the table, the file and `templstack generate ./...`; with them forgotten `Assets()` does not panic (`ui` `TestUnregisteredFileStopsAtStart`)

### Requirement: A handle is registered once
`gen.RegisterHandles` SHALL panic, naming the name, `ui/gen: RegisterHandles: NAME is
registered twice`, when a name is registered again with another variable, so code
outside a package cannot put its own procedure or form in the place of the
package's, which the blocks and views of other packages read through `gen.Handle`.
The same variable registered again SHALL be kept.

#### Scenario: Twice
- **WHEN** a name is registered with a variable, again with the same, and again with another
- **THEN** the second is kept, the third panics with the message above, and `gen.Handle` gives the first (`ui/gen` `TestRegisterHandlesTwice`)
