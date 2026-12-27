## MODIFIED Requirements

### Requirement: Links file written with the tree
The command SHALL write `links_templstack.go` with the tree's handler, both or
neither, check the packages that import the links package against the new
file, and leave the previous file unchanged when the tree has an error. It
SHALL remove a `links_templstack.go` that starts with the generator's header,
or is empty, from a directory of the run that is no longer the tree's links
package, and SHALL keep a file of that name that is not empty and has no
header.

#### Scenario: Fresh clone
- **WHEN** a page imports the links package and calls a link, and no generated file exists yet
- **THEN** one run of `templstack generate` succeeds and writes `links_templstack.go`

#### Scenario: Directive removed
- **WHEN** the directive is removed from `links/links.go` and generation runs
- **THEN** `links/links_templstack.go` is removed

#### Scenario: Hand-written file of that name
- **WHEN** a directory without the directive holds a `links_templstack.go` without the header
- **THEN** generation keeps it

#### Scenario: An empty file of that name
- **WHEN** an empty `links_templstack.go` stands in a directory of the run that is not the links package
- **THEN** generation removes it (`cmd/templstack` `TestEmptyFilesStopNoRun`)

### Requirement: A hand-written file at a name the generator writes is refused
The generator owns a name where it writes the file: `routes_templstack.go` in
a tree's root, `links_templstack.go` in the links package, and
`styles_templstack.css` and `styles_templstack.go` in a root with
`styles/app.css`. Elsewhere a file of that name that is not empty is the
application's. At such a place a regular file that is not empty and does not
start with the generator's header, its line break not counted, or that cannot
be read, and a directory, SHALL be refused with an error that names it before
the package is generated, and nothing of its route tree SHALL be written.

An empty file at any of these names, or at `forms_templstack.go`, SHALL NOT be
read as Go, and the run SHALL write over it where it writes that file, and
SHALL remove it where it writes none. The generator SHALL pass over a file at
such a name only when it has the generator's header or is empty; otherwise it
SHALL read it as any Go file, its marks included. A generated file whose line
breaks are CR LF SHALL count as the generator's: it is written again, and
removed when it is stale. A named pipe or a device there SHALL be replaced by
the generated file (templ-integration, "Only a regular file is read at a
generated file's name"). A file the generator rewrites SHALL keep the mode of
a regular file standing at the name itself; a link there SHALL NOT pass a mode
on.

#### Scenario: A hand-written file
- **WHEN** a file without the header stands at one of the four names where the generator writes it
- **THEN** the run exits 1 with `NAME:1:1: the generator writes NAME here: rename this file`, the file is unchanged and nothing of the tree is written (`cmd/templstack` `TestHandWrittenNotOverwritten`)

#### Scenario: A file that cannot be read
- **WHEN** `routes_templstack.go` has mode 000
- **THEN** the run exits 1 saying it cannot read the file, which is neither replaced nor changed, and nothing is written (`cmd/templstack` `TestUnreadableNotOverwritten`)

#### Scenario: A directory
- **WHEN** a directory stands at `routes_templstack.go` or `styles_templstack.css`
- **THEN** the run exits 1 with `the generator writes NAME here, where a directory stands: rename or remove it` and no file of the tree is written (`cmd/templstack` `TestDirectoryAtGeneratedNameRefused`)

#### Scenario: An empty file
- **WHEN** `routes_templstack.go` and `styles_templstack.css` are empty
- **THEN** both are generated (`cmd/templstack` `TestEmptyFileAtGeneratedNameWritten`)

#### Scenario: CR LF line breaks
- **WHEN** a checkout turned the line breaks of the generated files into CR LF
- **THEN** they are still the generator's and are written again (`cmd/templstack` `TestGeneratedWithCRLFWrittenAgain`)

#### Scenario: A link to a device
- **WHEN** `routes_templstack.go` is a link to `/dev/null`
- **THEN** it is replaced by a regular file with the mode of a new one (`cmd/templstack` `TestLinkedGeneratedFileModeNotKept`)

#### Scenario: Empty or CR LF files of a tree
- **WHEN** the route handler, the links file, a package's forms file and a `_templ.go` file are empty or have CR LF line breaks
- **THEN** the next run takes none for hand-written Go and writes each as it was (`internal/templgen` `TestOwnFilesWithCRLFOrEmpty`, `TestHeaderWithoutLineBreak`)

#### Scenario: Empty files where none is written
- **WHEN** empty files stand at `styles_templstack.go` and, in a package of components, at `links_templstack.go` and `routes_templstack.go`
- **THEN** generation succeeds (`internal/templgen` `TestEmptyOwnFilesNotRead`)

#### Scenario: A stale file with CR LF
- **WHEN** a tree no longer has its root template or links directive and the generated files have CR LF line breaks
- **THEN** they are removed, and a hand-written file of one of those names stays (`cmd/templstack` `TestStaleWithCRLFRemoved`)

#### Scenario: A hand-written file at the route handler's name below a root
- **WHEN** `admin/routes_templstack.go` marks a guard, hand-written, with the header, empty, or behind a build tag
- **THEN** the handler calls the guard of the hand-written one and of neither the generated nor the empty one, and the tagged one is an error (`internal/templgen` `TestHandWrittenFileAtTheHandlersName`)

#### Scenario: Empty files at every name, in every directory
- **WHEN** an empty file stands at each generated name in the root, a package of components, the links package, a plain package and its importer, and the command runs
- **THEN** the run succeeds, each file it writes is as before and no other of the empty files is left (`cmd/templstack` `TestEmptyFilesStopNoRun`)
