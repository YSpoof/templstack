## MODIFIED Requirements

### Requirement: The unread-fields warning counts what the page renders
The warning that a view lists the read of a resource whose fields the page
never reads SHALL count the reads of what the page renders, not of what its
file reads: a field read only by a component marked `//templstack:server`, by a
component the page does not render, or by a Go function such a component calls
SHALL be named as read nowhere. A field a method the page calls reads, or a
component of another file the page renders reads, SHALL count as read. A
struct the page or a component it renders passes to a component counts the
fields that component reads, through the components it renders, when the
generator can read it (of the page's package or of another package of the
module); passed to anything else (a Go function, a component value, a component
of another module, a component marked `//templstack:server`, a shard
placement) it counts every field; a call of `rx`, `on` or `templ` counts
nothing. A field no one reads SHALL still be named. The
reads of a component a view lists count that component's function the same
way. The texts SHALL say `read nowhere by the page`, and `by that component` for
a component's.

#### Scenario: Five pages of one file set
- **WHEN** `GoFunc`, `Marked`, `Method`, `Shown` and `Whole` of `testdata/viewfields` list the reads of `rc`, `ra`, `rb`, `person` and `rd`
- **THEN** the warnings name `field C.Email` (read only by a Go function of a component the page does not render), `field A.Email` (by a marked component), `field B.Email` (a method reads `Name`), `fields Person.Email, Person.Secret`, and `field D.Email` (a component of another file reads `Name`), each as `the resource R is read by the view of page P, so its whole result reaches the browser on a navigation: ... read nowhere by the page; return a view type that holds only what the page shows` (`internal/templgen` `TestViewReadsCountThePageOnly`)

#### Scenario: Structs passed to components
- **WHEN** `Locals` passes the followed `local` whole to `label`, a component of its package that shows `Label`, and `Top` renders `topCard`, which passes the read of `top`, a `Card`, to `kit.ItemCard` (shows `Title`, and `Kind` through `Badge`)
- **THEN** the warnings name `field Local.Note` as read nowhere by the page, and `fields Card.ID, Card.Extra` as read nowhere by that component, and name no field of `Card` that `kit.ItemCard` or `kit.Badge` reads (`internal/templgen` `TestPassedReadsCountTheCallee`, pages `Locals`, `Top`)

### Requirement: A page's reads include the components it renders at page level
The `reads` of a page's view SHALL list, at its place in render order, the reads
of each component of the module that the page renders at page level (not in a
branch, a loop, the children of a component or a function literal), of its
package or of another, whose own reads are known before rendering by the rules of
a page's: a read at its top level with arguments that are its parameters, a
constant or a value a read's arguments may hold. The entry SHALL be the
component's reads function applied to the page's captures of the component's
hidden handles, the JavaScript of each argument a read uses (`undefined` for
the others) and `$q`; a component that a component renders at its top level
SHALL add its reads to that component's, transitively. A component that reads
nothing while rendering (`Pending()` alone) SHALL add none and leave the
navigation in the browser. A component of the page's package that reads a
resource of its package as a hidden handle SHALL join in the same way. A
component rendered in a branch, a row, children or a function literal of the
page, passed as a value to another component (`@Wrap(Header(id))`), or reading
in a branch of its own, or with an argument that depends on a read, SHALL keep
the page's navigation through the server, and `-explain` SHALL say so after
`server navigation: `: `reads R through C in a branch` (the reason of the
page's own reads, with `through C` naming the component), `renders C, which reads
R in a branch` (the component's own reason, at its place), `renders C, which
reads R with an argument that depends on the read of R`, `passes C, which reads
R, to another component as a value, which renders it where and as often as it
chooses`. A result whose fields neither the component's file nor the components it passes
the result to read SHALL warn once,
at the page, when the view lists the read: `the resource R is read at FILE:L:C by
a component that the view of page P renders, so its whole result reaches the
browser on a navigation: field T.F is read nowhere in that component's file;
return a view type that holds only what the page shows`.

#### Scenario: Components of the page's package and of another
- **WHEN** the page `Lifted(id int)` renders `Header(id)` (reads `Viewer` by `id`), `kit.Panel(id+1, "x")` (reads `cards` by its first parameter, not by the label, and renders `Badge`, which reads `badges` by a constant and its parameter) and `Pending()` (asks `Viewer.Pending()` only)
- **THEN** the page's reads function is `(c0, $q) => { return [...(Header's reads)(1, ((id) => id)(c0), $q), ...(Panel's reads)(2, 3, ((id) => $.add(id, 1n))(c0), undefined, $q)]; }`, Panel's holding Badge's reads at its place (`internal/templgen` `TestComponentReads`: `testdata/compreads/reads.js.golden`)

#### Scenario: A component of the page's package that reads its own resource
- **WHEN** the page `Feed` renders a component that reads `count`, a resource of its package
- **THEN** its verdict has no navigation reason, and its reads are `[...((v_count, $q) => { return [[v_count, []]]; })(0, $q)]` (`internal/templgen` `TestFormHandles`: `testdata/formhandles/formhandles.golden`)

#### Scenario: Reads only rendering finds
- **WHEN** the page `InBranch` renders `Header(id)` inside an `if` that reads a state, `OwnBranch` renders `HeaderBranch`, which reads `Viewer` in an `if` of its own, `Dependent` renders `HeaderDependent`, which reads `Viewer` by the result of another read, and `AsValue` renders `Wrap(Header(id))`
- **THEN** each page has a view and navigates through the server, its reads null and its reasons `reads Viewer through Header in a branch (at pages.templ:55:4)`, `renders HeaderBranch, which reads Viewer in a branch (at pages.templ:17:8)`, `renders HeaderDependent, which reads Viewer with an argument that depends on the read of Viewer (at pages.templ:24:7)` and `passes Header, which reads Viewer, to another component as a value, which renders it where and as often as it chooses (at pages.templ:77:8)` (`internal/templgen` `TestComponentReads`)

#### Scenario: Fields a component never reads
- **WHEN** `Lifted` lists the read of `cards` by `kit.Panel`, whose file never reads `Card.Secret`, and the file's `OwnBranch` follows `Viewer`, whose `Person.Email` the file never reads
- **THEN** the generator warns of `Card.Secret` at the page (`the resource cards is read at ...kit/kit.templ:6:10 by a component that the view of page Lifted renders ...`) and of `Person.Email` once, as followed (`the resource Viewer is followed by the browser ...`), and of nothing else: `Badge`'s result, a string, holds no field (`internal/templgen` `TestComponentReads`)

#### Scenario: Equal to the server's
- **WHEN** the case page `/compreads` renders `kit.Header(size.Get()*3, title, "unused")` (reads `greeting`, renders `Badge`), a component of its own package that reads `Rows` by its parameter, and `kit.Badge(7)`
- **THEN** the sets the view reads and its reads export lists equal the server's, in the server's order (`internal/coherence/pages` `TestPagesCoherence`, page `/compreads`)
