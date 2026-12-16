## MODIFIED Requirements

### Requirement: Code split by middleware group
A tree's tables SHALL be grouped by the innermost directory at or above the
table's package whose middleware guards code (its group): every middleware
but one marked `publiccode`. A package below it without middleware of its
own is in that group. Tables of no group SHALL be in `exprs.js`. The tables
of each group SHALL be one code module, served at
`/_templstack/runtime-HASH/code-ID.js`, ID the first 24 hexadecimal digits of
the SHA-256 of the group's package path.

#### Scenario: One guarded section
- **WHEN** `admin` has middleware, and the root and `admin` hold reactive expressions
- **THEN** `exprs.js` holds the root's table, and the module of `admin` holds the table of `admin` and not the root's

#### Scenario: Nested groups
- **WHEN** the root has middleware, `account` has middleware and `account/admin` has middleware
- **THEN** the root's, `account`'s and `account/admin`'s tables are in three modules, and `exprs.js` holds none of them

#### Scenario: Package below a group
- **WHEN** `admin` has middleware and `admin/users` has none of its own
- **THEN** the tables of both are in the module of `admin`

#### Scenario: Chain registered after the table
- **WHEN** a table registered before its package's chain, and `exprs.js` was served meanwhile
- **THEN** the next `exprs.js` no longer holds it, and its module does

#### Scenario: Tree without middleware
- **WHEN** no directory of a tree has middleware
- **THEN** `exprs.js` holds every table it held before, byte for byte, and no code module exists

#### Scenario: Public-code root
- **WHEN** the root's middleware is marked `publiccode` and `kit` below it has none of its own
- **THEN** `exprs.js` holds the root's and `kit`'s tables, byte for byte as without the root's middleware, and no module of the root exists

#### Scenario: Guard below a public-code root
- **WHEN** the root's middleware is marked `publiccode` and `members` has middleware
- **THEN** the module of `members` holds its table and is served through the root's middleware and that of `members`

#### Scenario: Page of a public-code root
- **WHEN** a page of a `publiccode` root that uses only the root's tables loads as a document
- **THEN** its table names no module and its head preloads none

## ADDED Requirements

### Requirement: Code request recognition
`ui.CodeRequest(r)` SHALL be true exactly for a GET or HEAD whose path is a
code module's address as the handler serves it, a name of no module
included, by the test the handler routes with.

#### Scenario: Module address
- **WHEN** a GET or HEAD of `/_templstack/runtime-HASH/code-ID.js` is asked about
- **THEN** it is true

#### Scenario: Other framework paths
- **WHEN** a runtime file, `exprs.js`, `pages.js`, a call, a shard, a stream, the live path, the worker, the stylesheet, a form post, or another method on a module address is asked about
- **THEN** it is false

### Requirement: What a middleware sees of a code request
A middleware SHALL see a code request with the module's path, no path
value, and the pattern the request arrived with, never a page's.

#### Scenario: Handler as the server's handler
- **WHEN** a module of `members` is requested from `Handler()` directly
- **THEN** the root's middleware sees `r.Pattern` empty, the module's path and `ui.CodeRequest` true

#### Scenario: Handler below an outer mux
- **WHEN** an outer mux routes `/` to `Handler()`
- **THEN** the middleware sees `r.Pattern` `/`
