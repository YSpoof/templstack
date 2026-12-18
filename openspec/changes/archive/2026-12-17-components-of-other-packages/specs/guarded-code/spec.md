## ADDED Requirements

### Requirement: Blocks and views of other packages' components behind middleware
A block that renders a component of another package whose tables are behind
middleware that guards code, when the block's package is not under that
middleware for every page, SHALL stay rendered once on the server, with a
warning that names the middleware (`calls kit.Counter, whose expressions are
behind the middleware of P, which does not run for every page of this
package`) and the place of the call; the file of such a block SHALL register
no table of the guarded package, only the fingerprint of forms that refer to
no table. A page's view that calls such a component SHALL stop, with `which is
not the code group of the page's view`, unless the page is in the guard's
code group. A block that renders a component of another package SHALL check,
where it opens, that the request may load each of the tables of that package
it uses, and fail as a guarded shard does when it may not, wherever its
branches stand.

#### Scenario: A block behind the guard
- **WHEN** `admin/page`'s block renders `admin/kit.Counter` and `admin` is behind middleware that guards code
- **THEN** the block builds and `RegisterUses` registers `kit`'s table

#### Scenario: A public block that calls a guarded component
- **WHEN** a public package's block calls `kit.Counter` of `admin`, and another block of it calls `kit.Plain`, which refers to no table
- **THEN** the first stays on the server with the warning, the second builds, the file has one block and its `RegisterUses` names no table of `admin`

#### Scenario: A view of a public page
- **WHEN** a public page's view calls `kit.Counter` of `admin`
- **THEN** the page has no view and its verdict says the middleware is not the code group of the page's view, while `admin/page.Board` has a view

#### Scenario: A block opens behind a middleware the request did not pass
- **WHEN** a block renders a component whose table is behind middleware that refused the request
- **THEN** the block fails with `rx: block ... renders components of another package: behind the middleware of ...`
