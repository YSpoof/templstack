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
module, also when it passes the struct on to a second component, of its own
package or of a third); passed to anything else (a Go function, a component value, a component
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

#### Scenario: A struct handed whole to a callee the generator cannot read
- **WHEN** a page hands a resource's result to a Go function of another package, to a component value and to a component of a package that does not generate, and a control page reads its title and hands it to nobody
- **THEN** the first three warn of no unread field, and the control warns `field Control.Body is read nowhere in this file` (`internal/templgen` `TestPassedWholeToUnreadableCallees`)

#### Scenario: A struct handed whole to a component of another module
- **WHEN** a page hands `widgets.Item` whole to `widgets.Card`, a component written in Go of another module, and another page reads only the title of its own `Local`
- **THEN** the first page warns of no field and the second warns `field Local.Body is read nowhere in this file` (`internal/templgen` `TestPassedWholeToAnotherModule`)

#### Scenario: Fields read two components deep in another package
- **WHEN** a page passes a resource's `base.Item` to `kit.Relay`, of another package, which passes it on to `kit.ShowNote` of its package, which shows `Note`, and to `base.Show` of a third package, which shows `Title`, and `Item` has a field `Extra` that no component shows
- **THEN** the only warning is `field Item.Extra is read nowhere by the page`, none for `Title` or `Note` (`internal/templgen` `TestNestedCallee`, page `Items`)

### Requirement: Shard placements in a view
A page that places a shard at page level with `Component`, `Defer` or
`Lazy`, itself or through components of another package that pass the
placement's arguments on, SHALL have a view that writes `b.island(KIND, HANDLE, [ARGS],
FALLBACK)`: KIND `component`, `defer` or `lazy`; HANDLE the shard's name
alone, or `[NAME, WORDS…]` with the words of its declaration in the order
`debounce=MS`, `every=MS`, `live`, read from `var x = ui.NewShardN("name",
F, options…)` of the page's package or of another package of the module
(`@pkg.X.Component(…)`, X exported; a shard of a package behind middleware
that guards code, placed where that middleware does not run for the page,
SHALL stop the view with class `guardedCode`, as ui refuses the placement;
reading its handle SHALL not), or from the one assignment of `x` in a
`func init` for a shard whose component places it, each option a call of
`ui.Live`, `ui.Debounce` or `ui.Every` with a constant duration; ARGS the
placement's arguments; FALLBACK `null` for `nil` and for `Component`, which
has none, or a function that writes the call of a component of the module
the view can render, of the page's package or another. The browser SHALL
number the instances and load the islands after the render, one shard
request each. A placement inside a block (`places a shard inside a block,
which renders again in the browser: place it at page level`), a shard whose
declaration the generator cannot read, and a fallback that is not `nil` or a
call of a component (`places a shard whose fallback is not nil or a call of
a component: write nil or @Component(args) there`) SHALL stop the page's
view. Children of a placement, in any template, SHALL be an error: `an island
takes no children: its content is rendered by the server for each request;
pass values as arguments`.

#### Scenario: Each placement
- **WHEN** a page places `later.Component()`, `initLater.Component()` (set in `func init`), `results.Defer(q, nil)` and, in an `if` that is constant, `results.Lazy(q, Loading("results"))`, `results` declared with `ui.Live()`, `ui.Debounce(300ms)` and `ui.Every(2s)`
- **THEN** the view writes `b.island("component", "pageviews.later", [], null)`, the same for `initLater`, `b.island("defer", ["pageviews.results", "debounce=300", "every=2000", "live"], [q], null)` and a lazy island whose fallback calls the component

#### Scenario: Islands equal the server's
- **WHEN** the case page `/islands` places shards at page level, in a `div` and in a `for`, with words, a signal argument and fallbacks of its package and of another
- **THEN** the view's region, with the instances numbered as the server numbers them, equals the server's, a `Component`'s content aside

#### Scenario: In a block
- **WHEN** a page places a shard inside an `if` that reads a state
- **THEN** `-explain` says `SSR: places a shard inside a block, which renders again in the browser: place it at page level`

#### Scenario: A fallback that is a value
- **WHEN** a page places `later.Defer(spinner)`, `spinner` a `templ.Component` variable
- **THEN** `-explain` says `SSR: places a shard whose fallback is not nil or a call of a component: write nil or @Component(args) there`

#### Scenario: Children
- **WHEN** a template places `@later.Component() { <p>lost</p> }` or `@later.Defer(nil) { <p>lost</p> }`
- **THEN** generation fails at each placement with `an island takes no children: its content is rendered by the server for each request; pass values as arguments`

#### Scenario: A shard placed through two components of another package
- **WHEN** a page passes `n.Get()` to `kit.RelayPlace`, which passes it on to `kit.Place`, which places `base.Spot`, a shard of a third package
- **THEN** the view places the shard, with no warning (`internal/templgen` `TestNestedCallee`, page `Spots`: `pages_templ.go.golden` places `nestedcallee.spot`)
