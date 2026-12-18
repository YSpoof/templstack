# Spec Delta

## ADDED Requirements

### Requirement: Files that generated browser code names
Generated code that writes `SET.URL("name")` SHALL register each pair at start-up
(`ui/gen` `RegisterFile(id, set, name, at)`), where `at` is the template
position, and the registration SHALL panic, naming `at`, for a file the set does
not have (`app.templ:9:2: ui.Files("/filetest/").URL("missing.png"): no such file
in the set`) and for a name the set refuses (`a segment starts with a dot`), in
production and in development, and for a set still `nil` (`ui/gen: RegisterFile:
at: the set of "logo.png" is nil at package initialization: create it where its
variable is declared (var Static = ui.Files(...)) to name its files in the
browser, or return the URL from a resource`) and for an identity that names
another file (`ui/gen: RegisterFile: at: the identity ID of "app.css" names
another file already: two packages of one name declare sets under one variable
name; rename one`); the same pair registered again SHALL not panic. The server
SHALL write the addresses, as the set's `URL` gives them in production and in
development, into each module of generated code that names files, before the
code runs, `export default ($.files({"ID": "/static/HASH/logo.png"}), VALUE);`:
the expression table `exprs.js`, a view's module, and a guarded package's code
module. A module SHALL list the files its own code names, sorted by identity, and
no other file of the set, and a file only a guarded package's code names SHALL be
in that package's code module and not in `exprs.js`, which any visitor fetches.
A module whose code names no file SHALL be served unchanged, also when a string
of the code holds the text of the call. An identity no package registered SHALL
panic when the module is written: `the generated code names the file ID, which no
package registered: generate every package in one run (templstack generate ./...)`.

#### Scenario: Registration checks the file
- **WHEN** a pair names a missing file, a name with a leading dot, an identity of another file, a set that is `nil`, and the same pair twice
- **THEN** each of the first four panics with its message and the template's position, the last does not (`ui` `TestRegisterFile`)

#### Scenario: The expression table
- **WHEN** two expressions name `logo.png` and `a b/c.webp` and `logo.png`, in production and in development
- **THEN** `exprs.js` writes `$.files` with those two identities and their addresses, `app.css` of the same set not listed, and the address of the name with a space escaped (`ui` `TestFilesInModules`)

#### Scenario: Code that names none, and an unknown identity
- **WHEN** a table's code holds a string with the text of the call, and another table names an identity no package registered
- **THEN** the first is served unchanged and the second panics with `which no package registered` (`ui` `TestFilesInModules`)

#### Scenario: A view's module
- **WHEN** a view's source names a file
- **THEN** its module exports `($.files({"ID": ADDRESS}), SOURCE)` (`ui` `TestFilesInViewModule`)

#### Scenario: A guarded package
- **WHEN** a guarded package's code names one file and the root package's code another
- **THEN** the guarded package's code module holds the first and `exprs.js` the second alone (`ui` `TestFilesOfGuardedCode`)

#### Scenario: The browser's table
- **WHEN** modules call `$.files` and the code calls `$.file`
- **THEN** the identity gives the address registered, a later address of an identity replaces an earlier, and an identity no module registered throws `the file ID is not registered` (`browser/test/exprFiles.test.mjs`)
