## ADDED Requirements

### Requirement: A page's view calls components of other packages
A page's view SHALL call a component of another package of the module and be
built as if the component were in the page's file, its blocks written by
reference into the table of its own package, the stops of "A component of
another package that stops keeps the block on the server" applying to it:
the page then has no view, naming the stop. The view SHALL be written only
when the tables the component refers to are in the view's own code group or
in none.

#### Scenario: A page that calls kit.Row
- **WHEN** the page `Home` calls `kit.Row("home")`
- **THEN** it has a view, and the browser's render equals the server's

#### Scenario: Components with state, a block and a handle
- **WHEN** a page calls `kit.Panel` twice, a component with state, a handler and a block of its own, and `kit.Fav(Rename)`
- **THEN** the page has a view and the browser's render equals the server's

#### Scenario: A guarded callee
- **WHEN** a public page calls a component whose tables are behind middleware that is not the page's code group
- **THEN** the page has no view

### Requirement: Explain lists the components
After the route trees, `templstack generate -explain` SHALL print a section
per package generated, `components of PACKAGE`, one line per component,
sorted by name: `NAME  browser`, `NAME  browser (views only: has a block)`
for a component that renders a block of its own, or `NAME  server: STOP (at
PLACE)`, then `components rendered in the browser: N of M`.

#### Scenario: Two packages
- **WHEN** `-explain` runs over `kit` and `page`
- **THEN** `Badge`, `Fav`, `PersonCard`, `PersonName`, `Row` are `browser`, `Greet` is `server:` with its stop, `Names` is `browser (views only: has a block)` and `Favs` is `server:` with the variable it reads, as the pinned golden has

### Requirement: Explain lists every stop
`templstack generate -explain=all` SHALL print, for each route tree, each
page with its verdict as `-explain` does, and below it every stop of the page
(`CLASS  TEXT (at FILE:L:C)`, files from the working directory), the stops of
the body of each component of another file or package of the module that the
page calls following the call that names it, once, each with `in A > B`
naming the components that hold it; a component of another module SHALL not be
followed, a component written in Go SHALL be a stop of class `goComponent` and a
package that does not generate one of class `unresolved`. It SHALL then print
`pages with a view: N of M` and, per class, `CLASS  on N pages`. With `-json`
it SHALL print one object per page: `tree`, `pattern`, `component`, `verdict`
and `stops`, each stop with `class`, `text`, `file`, `line`, `col`, `calls`
and `under`. The classes include `callee`, `goComponent`, `unresolved`,
`guarded`, `stmt`, `classItem`, `styleExpr`, `fail`, `paramType`, `float`,
`doctype`, `unread`, `requestRead` and `ctxRead`; a stop outside every class
is `otherStop`.

#### Scenario: A page with stops of its own and of its callees
- **WHEN** `-explain=all` runs over a page with three stops that calls `widgets.Card`, which has two, and `Other`, which calls `widgets.Card` again
- **THEN** the page's own stops come in order, each `callee` stop is followed by the stops of the callee `in` its path, and `Card`'s are not repeated below `Other`

#### Scenario: Text and JSON
- **WHEN** `-explain=all` and `-explain=all -json` run over the page-view test trees
- **THEN** the output equals the pinned goldens
