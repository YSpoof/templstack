## ADDED Requirements

### Requirement: Dependencies are type-checked once per process
When the generator has type-checked, for what it exports, a package of the
standard library or of the module cache, it SHALL NOT check that package
again in a later load of the same process that has the same build context
(operating system, architecture, compiler, install suffix, build, tool and
release tags, cgo, the Go tree and its version) and whose resolution of the
package's imports gives the same packages. The process keeps one result for a
package and build context: a load whose resolution gives other packages
checks it anew and MAY replace that result. A package of the main module or of
any other directory outside the Go tree's sources and the module cache, one
given through an overlay, and one of whose files an include filter leaves one
out SHALL be checked anew by each load, and so SHALL every package that imports
such a one. A package that failed to check SHALL NOT be kept. A package one of
whose files could not be read SHALL NOT be kept for later loads. An import that
failed SHALL be tried once in a load, however many packages import it. With a
Go tree that has no `VERSION` file nothing is reused. A process that has kept a
package, such as a long-running `templstack dev`, does not see a file of it
edited in place inside the module cache or the Go tree until it ends, while it
does see a dependency upgraded to another version, which has another directory.
What the generator writes SHALL be the same with and without the reuse.

#### Scenario: A second load of the same dependencies
- **WHEN** one load imports packages of the standard library and of the module cache, and a later one, of another directory, imports only packages the first one checked
- **THEN** the later load checks none of them again, and in each result every package has one copy of each type, with positions in its source files

#### Scenario: A package of the main module changes on disk
- **WHEN** a package of the main module is changed on disk between two loads that import it
- **THEN** the second load checks it again and sees the change

#### Scenario: Files provided for a package of the main module
- **WHEN** one load is given other files for an imported package of the main module
- **THEN** that load sees those files, and a load without them sees the files on disk

#### Scenario: A standard library package changed for one load
- **WHEN** an include filter leaves out a file of `errors`, or files are provided for it, in one load that imports `errors` and `io`
- **THEN** that load sees the change and checks `io`, which imports `errors`, again, and other loads see the unchanged `errors`, whether they ran before it or run after it

#### Scenario: Another build context
- **WHEN** a load for Windows follows, on another system, a load for that system that imports `path/filepath`
- **THEN** `filepath.Separator` is the Windows one in the second load

#### Scenario: A dependency that does not check
- **WHEN** the files provided for `errors` do not type-check, and a package imports `io`, which imports `errors`
- **THEN** each load given those files reports the error, and a later load without them succeeds

#### Scenario: A file that cannot be read for a moment
- **WHEN** a file of a standard library package cannot be read during a first load, as a link that leads nowhere or for lack of permission, and can be read again for a second and a third load
- **THEN** the second load checks the package again and sees the file's declarations, and the third reuses it

#### Scenario: An import that fails in one load
- **WHEN** files provided for `errors` do not type-check, and one load imports `bufio`, several of whose dependencies import `errors`
- **THEN** the load reports the error without looking up any import's directory a second time, and the same loader's next load, with the ordinary files, succeeds

#### Scenario: Loads at the same time
- **WHEN** several loads that need the same dependencies run at once
- **THEN** each dependency is checked once
