# Spec Delta

## MODIFIED Requirements

### Requirement: Procedures behind middleware
A procedure created by code of a package of a route tree, or of a package
attached to a directory (`//templstack:attach`), SHALL be served behind the
middleware chain of that directory, whatever its name and however the creating
code reaches `ui.NewProcN` (directly, through a wrapper function, or from a
function literal). A procedure created only by code outside those packages
SHALL have no middleware; where it is served at all is `tree-isolation`'s.

#### Scenario: Procedure in a guarded directory
- **WHEN** `admin/procs.go` declares `var Ban = ui.NewProc1("admin.ban", ban)` and a signed-out visitor calls it
- **THEN** the middleware of `admin` answers and `ban` does not run

#### Scenario: Created through a wrapper
- **WHEN** `admin` creates a procedure with `shared.Register("admin.purge", fn)`, a function of a package outside the tree that calls `ui.NewProc1`
- **THEN** the procedure is served behind the middleware of `admin`

#### Scenario: Name not a literal
- **WHEN** `admin` creates a procedure whose name is built from a constant and a variable
- **THEN** the procedure is served behind the middleware of `admin`

#### Scenario: Second mount of the browser files
- **WHEN** a program of a route tree also mounts `ui.Assets()` at `/_templstack/` on its own mux and a call to `admin.ban` arrives there
- **THEN** the response is 404 and neither the middleware of `admin` nor `ban` runs

#### Scenario: Procedure outside the tree
- **WHEN** package `shared`, outside the route tree and attached by no directory, declares a procedure at package level
- **THEN** a call through the tree's handler answers 404; in a program without route trees, calls reach it without middleware

#### Scenario: Procedure of an attached package
- **WHEN** `admin` attaches `features/ban`, whose `procs.go` declares procedure `ban.user`, and a signed-out visitor calls it
- **THEN** the middleware of `admin` answers and the function does not run
