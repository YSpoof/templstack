## MODIFIED Requirements

### Requirement: Explain lists every stop
`templstack generate -explain=all` SHALL print, for each route tree, each
page with its verdict as `-explain` does, and below it every stop of the page
(`CLASS  TEXT (at FILE:L:C)`, files from the working directory), the stops of
the body of each component of another file or package of the module that the
page calls following the call that names it, once, each with `in A > B`
naming the components that hold it, and the stops of the arguments and the
children of a call that stops (those of a `//templstack:server` component
too), for a page marked `//templstack:server` as for any other; a component of
another module SHALL not be
followed, a component written in Go SHALL be a stop of class `goComponent` and a
package that does not generate one of class `unresolved`. A page marked
`//templstack:server` SHALL list a stop of class `server` at its mark first,
followed by what its body holds. It SHALL then print `pages with a view: N of M;
marked: K (todo: T)` and, per class, `CLASS  on N pages`. With `-json` it SHALL
print one object per page: `tree`, `pattern`, `component`, `verdict`, `reason`
(the words after the page's mark) and `stops`, each stop with `class`, `text`,
`file`, `line`, `col`, `calls` and `under`. The classes include `callee`,
`goComponent`, `unresolved`, `guarded`, `stmt`, `classItem`, `styleExpr`,
`fail`, `paramType`, `float`, `doctype`, `unread`, `requestRead`, `ctxRead`, `rowState`
(state declared in a row whose element has no key or id) and `server`; a stop outside every class is `otherStop`.

#### Scenario: A page with stops of its own and of its callees
- **WHEN** `-explain=all` runs over a page with three stops that calls `widgets.Card`, which has two, and `Other`, which calls `widgets.Card` again
- **THEN** the page's own stops come in order, each `callee` stop is followed by the stops of the callee `in` its path, and `Card`'s are not repeated below `Other`

#### Scenario: Text and JSON
- **WHEN** `-explain=all` and `-explain=all -json` run over the page-view test trees
- **THEN** the output equals the pinned goldens

#### Scenario: The more specific class wins
- **WHEN** the text of each class row's stop is classed
- **THEN** it is classed as that row, so `rowState`, a row's own state, is no `declared`, which is broader (`internal/templgen` `TestStopClassRows`)

#### Scenario: Marked pages and reasons
- **WHEN** `-explain=all` and `-explain=all -json` run over a tree with marked pages
- **THEN** a marked page lists its `server` stop, the footer counts the marked pages, and each JSON object carries the page's `reason` (`cmd/templstack` `TestExplainUniversal`)

#### Scenario: A marked page's callees and a stopped call's children
- **WHEN** `-explain=all` runs over a page marked `//templstack:server` that calls `kit.Frame`, itself marked `//templstack:server`, with `@kit.Shell("a")` as its children, and over an unmarked page that calls `kit.Shell("b")`
- **THEN** the marked page lists its `server` stop, the stop of the call of `kit.Frame`, and the stops inside `kit.Shell` and the `Card` it calls, as the unmarked page lists them (`cmd/templstack` `TestExplainAllMarkedCallees`, golden `explainall_marked.golden`)

### Requirement: A shard declared in init is read among the init's statements
A page's view SHALL read the name and the options of a shard it places, of its
package or of another package of the module, and the name of a server event of
its package, from the declaration `var x = ui.NewShardN("name", F,
options...)`, or, for a declaration without a value, from the one assignment `x =
CALL` among the top-level statements of a `func init`, whatever other statements
the init holds. The name SHALL be a constant (a constant expression too), each
option a call of `ui.Live`, `ui.Debounce` or `ui.Every` with a constant duration,
in any order, and the view SHALL write the words in the order `debounce=MS`,
`every=MS`, `live`. The address of the variable, `&x`, SHALL not make the
declaration unreadable when it goes only to a parameter of type `ui.Refreshable`
of a function of package `ui` (`ui.Refreshes(&x)`, `ui.Invalidate(&x)`), or to
the registry of a package's generated forms file (`gen.RegisterHandles`), which
only read it. A shard whose declaration the generator cannot read SHALL
stop the view, class `shardDecl`: an assignment inside a structure of the init
(an `if`), by a function literal, an address handed to any other function, or
more than one assignment SHALL stop it with `places the shard X, whose declaration the generator cannot
read: declare it in its package as var X = ui.NewShardN("name",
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

#### Scenario: A shard of another package
- **WHEN** a page places `kit.Cards.Component("a")` and `kit.Cards.Defer("b", kit.Loading())`, `kit.Cards` declared in package kit with `ui.Debounce(300*time.Millisecond), ui.Live()`, and `kit.Panel.Lazy(nil)`, `kit.Panel` assigned in kit's `init`; and another page places `kit.Built.Component()`, made by a function
- **THEN** the first page has a view whose placements are `b.island("component", ["shardforeign.cards", "debounce=300", "live"], …)` and `b.island("lazy", "shardforeign.panel", [], null)`, and the second stops with `places the shard kit.Built, whose declaration the generator cannot read: declare it in its package as var Built = ui.NewShardN(…)` (`internal/templgen` `TestShardForeign`)
