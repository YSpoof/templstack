## ADDED Requirements

### Requirement: A guarded package's component is copied into no view or block its middleware does not guard
The markup of a component is code of its package, with markers or without. A
page's view or a block that calls a component of another package whose code
middleware guards SHALL stop unless that middleware runs for every request that
loads it: a view served through a group at or below the guard, a block of a
package served at or below it. The stop SHALL have its own class, `guardedCode`,
and read `calls kit.Plain of the package P/admin/kit, whose code is behind the
middleware of P/admin, which does not guard the view of this page: its markup
would be public; mark the page //templstack:server REASON to render it on the
server only, move the component to a package outside that middleware, or put
this package behind it`; for a block the warning says `which does not run for
every page of this package: its markup would be public`. A page behind the same
middleware, and one behind a guard nested below it, SHALL keep its view; a page
whose view is not served through the component's guard (one below it) SHALL
stop. The server SHALL render the component anywhere, as before. A block of a
component marked `//templstack:server` SHALL stay a block, its markup in the
file's table, and no registration SHALL hold the component's own static markup.

#### Scenario: A public page and a static guarded component
- **WHEN** `public.Static` calls `kit.Plain` of `admin/kit`, which has no marker, `admin/page.Same` and `admin/inner.Nested` call it, and `admin/page.Below` calls `ikit.Inner` of `admin/inner/ikit`
- **THEN** `public.Static` has no view and its stop, class `guardedCode`, is the text above; `admin/page.Same` and `admin/inner.Nested` have views that hold the component's markup; `admin/page.Below` stops by the middleware of `admin/inner` (`internal/templgen` `TestOpenGuardedStaticComponentInPublicView`)

#### Scenario: A marked component's block
- **WHEN** a component of `admin/kit` is marked `//templstack:server` and has an `if` whose header reads state
- **THEN** the file's table holds the block's script, and no registration holds the component's static markup (`internal/templgen` `TestOpenMarkedComponentBlockInTable`)

### Requirement: A guarded component's handle read without a marker is refused outside the guard
A component of a package behind middleware that guards code, which reads a
handle of its package where a variable is declared (a resource read, with no
marker and so no entry in its file's table), SHALL be refused where the guard
does not run, as one whose read is a marker is: a page outside the guard SHALL
have no view, directly (`kit.Profile`) and through a component that renders it
(`kit.Card`), with `calls kit.Profile, whose expressions are behind the
middleware of P/admin, which is not the code group of the page's view`, and a
block there SHALL stay on the server with the warning of "Blocks and views of
other packages' components behind middleware".

#### Scenario: A resource read in a guarded component
- **WHEN** `public.Reads` calls `kit.Profile`, `public.Through` calls `kit.Card`, which renders it, `public.Static` calls `kit.Plain`, and a block of `teaser.templ` calls `kit.Profile`
- **THEN** the three pages have no view, with the stop above for the first two and, for `Static`, a stop that starts `calls kit.Plain of the package P/admin/kit, whose code is behind the middleware of P/admin`, and the generator prints one warning, `teaser.templ:12:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Profile, whose expressions are behind the middleware of P/admin, which does not run for every page of this package` (`internal/templgen` `TestGuardedHandleWithoutMarker`)

## MODIFIED Requirements

### Requirement: Blocks and views of other packages' components behind middleware
A block that renders a component of another package whose code is behind
middleware that guards code, when the block's package is not under that
middleware for every page, SHALL stay rendered once on the server, with a
warning that names the middleware (`calls kit.Counter, whose expressions are
behind the middleware of P, which does not run for every page of this
package`, and for a component that refers to no table, `calls kit.Plain of the
package K, whose code is behind the middleware of P, which does not run for every
page of this package: its markup would be public`) and the place of the call;
the file of such a block SHALL have no `RegisterUses` for the guarded package. A page's view that calls such a component SHALL stop, with `which is
not the code group of the page's view` (a component with tables) or the
`guardedCode` stop (a component without), unless the page is in the guard's code
group. A block that renders a component of another package SHALL check, where it
opens, that the request may load each of the tables of that package it uses, and
fail as a guarded shard does when it may not, wherever its branches stand.

#### Scenario: A block behind the guard
- **WHEN** `admin/page`'s block renders `admin/kit.Counter` and `admin` is behind middleware that guards code
- **THEN** the block builds and `RegisterUses` registers `kit`'s table

#### Scenario: A public block that calls a guarded component
- **WHEN** a public package's block calls `kit.Counter` of `admin`, and another block of it calls `kit.Plain`, which refers to no table
- **THEN** both stay on the server, each with its warning, the file has no block and no `RegisterUses`, and no public page fails (`internal/templgen` `TestForeignGuarded`)

#### Scenario: A view of a public page
- **WHEN** a public page's view calls `kit.Counter` of `admin`
- **THEN** the page has no view and its verdict says the middleware is not the code group of the page's view, while `admin/page.Board` has a view

#### Scenario: A block opens behind a middleware the request did not pass
- **WHEN** a block renders a component whose table is behind middleware that refused the request
- **THEN** the block fails with `rx: block ... renders components of another package: behind the middleware of ...`
