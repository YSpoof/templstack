# Spec Delta

## ADDED Requirements

### Requirement: A shard declared in init is read among the init's statements
A page's view SHALL read the name and the options of a shard of its package, and
the name of a server event, from the declaration `var x = ui.NewShardN("name", F,
options...)`, or, for a declaration without a value, from the one assignment `x =
CALL` among the top-level statements of a `func init`, whatever other statements
the init holds. The name SHALL be a constant (a constant expression too), each
option a call of `ui.Live`, `ui.Debounce` or `ui.Every` with a constant duration,
in any order, and the view SHALL write the words in the order `debounce=MS`,
`every=MS`, `live`. The address of the variable, `&x`, SHALL not make the
declaration unreadable when it goes only to a parameter of type `ui.Refreshable`
of a function of package `ui` (`ui.Refreshes(&x)`, `ui.Invalidate(&x)`),
which only reads it. A shard whose declaration the generator cannot read SHALL
stop the view, class `shardDecl`: an assignment inside a structure of the init
(an `if`), by a function literal, an address handed to any other function, or
more than one assignment SHALL stop it with `places the shard X, whose declaration the generator cannot
read: declare it in the page's package as var X = ui.NewShardN("name",
Component, options), each option a call of ui.Debounce, ui.Every or ui.Live with
constant durations`; a name that is not a constant with `places the shard X,
whose name the generator cannot read: EXPR is not a constant; give ui.NewShardN a
constant string`; an option that is not such a call with `places the shard X,
whose option the generator cannot read: EXPR; each option a call of ui.Debounce,
ui.Every or ui.Live with constant durations`. Each message SHALL end with the
place of the placement.

#### Scenario: Shards set in init among other statements
- **WHEN** a page places `list.Defer(nil)`, `list` assigned in an `init` after `count := 0; count++` with `ui.Live(), ui.Debounce(pause)` and a constant `listName`, and its address taken by a procedure's `ui.Refreshes(&list, &board)` and by `ui.Invalidate(&list)`, and another places `board.Component()`, set with `ui.Every(2*time.Second), ui.Debounce(pause)`
- **THEN** both pages have a view with no stop, whose placements are `b.island("defer", ["shardinit.list", "debounce=300", "live"], [], null)` and `b.island("component", ["shardinit.board", "debounce=300", "every=2000"], [], null)` (`internal/templgen` `TestShardInit`)

#### Scenario: A name or an option that is not a constant
- **WHEN** a page places a shard set in `init` with the name `nameOf(count)`, another with `ui.Debounce(delay)`, `delay` a variable, and another with an option `steady()` that a function makes
- **THEN** each view stops, class `shardDecl`, with the message of the name, or of the option naming `ui.Debounce(delay)` or `steady()`, at the placement (`internal/templgen` `TestShardInit`; for a `ui.Debounce` or `ui.Every` that is not constant, `TestShardDeclarations`)

#### Scenario: An assignment the generator cannot count on
- **WHEN** a page places a shard assigned inside an `if` of an `init`, one whose address `keep(&handed)` goes to a function of the package, and one assigned by a function literal held in a package variable
- **THEN** each view stops, class `shardDecl`, with the message of an unreadable declaration (`internal/templgen` `TestShardInit`)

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
chooses`. A result whose fields the component's file never reads SHALL warn once,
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

### Requirement: The island hint of a server-marked component of another package
A page that calls a component marked `//templstack:server` of another
package SHALL stop with the message of a server-marked component, whose island
hint spells what the caller's author can write: the shard is declared in the
component's own package, which renders it, under an exported name, and placed
from the caller by that handle: `place it as an island: declare it as a shard in
package kit: var ThreeShard = ui.NewShard3("kit.three", Three), and place it with
@kit.ThreeShard.Component(a, b, c)`, `ui.NewShard0` to `ui.NewShard3` by the
number of the component's parameters. A component with more than three
parameters SHALL keep the hint of the same package: `a shard of Wide with at most
three arguments (ui.NewShard0 to ui.NewShard3)`. The same-package hint SHALL be
unchanged.

#### Scenario: Another package's marked components
- **WHEN** the page `CallsThree` calls `kit.Three("x", 1, "y")` and `CallsWide` calls `kit.Wide("a", "b", "c", "d")`, both marked `//templstack:server` in `kit`
- **THEN** `CallsThree` stops with `calls kit.Three, which is marked //templstack:server, so the browser cannot render it; place it as an island: declare it as a shard in package kit: var ThreeShard = ui.NewShard3("kit.three", Three), and place it with @kit.ThreeShard.Component(a, b, c), or mark the page //templstack:server (at page.templ:9:3)`, and `CallsWide` with `... place it as an island: a shard of Wide with at most three arguments (ui.NewShard0 to ui.NewShard3), or mark the page //templstack:server (at page.templ:16:3)` (`internal/templgen` `TestServerMarkedForeignHint`)
