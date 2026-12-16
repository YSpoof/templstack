## MODIFIED Requirements

### Requirement: Expression code of a tree
A tree's handler SHALL serve as `/_templstack/exprs.js` the tables of the
template files whose package belongs to the tree and is behind no
middleware, and those of packages of no tree that the root package imports,
directly or through other packages, in any module. A table of a package that
the root does not import, and one of another tree's package, SHALL never be
served.

#### Scenario: Two trees
- **WHEN** `web/admin/panel.templ` and `lan/page.templ` both hold reactive expressions, and `GET /_templstack/exprs.js` reaches `lan.Handler()`
- **THEN** it holds the table of `lan/page.templ` and not that of `web/admin/panel.templ`

#### Scenario: Library of one tree
- **WHEN** `desktopkit`, in no tree, holds reactive expressions and only the packages of `web` import it
- **THEN** the `exprs.js` of `web` holds its table and that of `lan` does not

#### Scenario: Library of another module imported by one tree
- **WHEN** `example.org/kit/desktopkit`, a package of another module with reactive expressions, is imported only by packages of `web`
- **THEN** the `exprs.js` of `web` holds its table and that of `lan` does not, and a page of `lan` rendering its components fails

#### Scenario: Library of both trees
- **WHEN** `components`, in no tree, is imported by both trees
- **THEN** the `exprs.js` of each holds its table

#### Scenario: Library attached to another tree
- **WHEN** `lan` imports `features/share`, which `web` attaches
- **THEN** the `exprs.js` of `lan` does not hold its tables, and a page of `lan` rendering its components fails

#### Scenario: Package behind middleware
- **WHEN** `web/admin` has middleware and `web/admin/panel.templ` holds reactive expressions
- **THEN** the `exprs.js` of `web` does not hold its table, and the code module of `web/admin` does

### Requirement: Build value without the program digest
When the executable cannot be hashed and the program has two or more route
trees, or a tree serves a code module (guarded-code), the program SHALL log
once, at warning level, that the build value then covers only files and can
confirm a guess of another tree's page list or expressions, or of a guarded
section's code.

#### Scenario: Digest unavailable
- **WHEN** a program of trees `web` and `lan` cannot read its executable and computes its build value
- **THEN** one warning says so; with one tree, only the existing warning is logged

#### Scenario: Digest unavailable with guarded code
- **WHEN** a program of one tree whose `admin` directory has middleware and holds reactive expressions cannot read its executable
- **THEN** the same warning is logged once
