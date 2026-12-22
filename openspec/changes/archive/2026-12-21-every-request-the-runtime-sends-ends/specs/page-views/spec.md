## MODIFIED Requirements

### Requirement: Islands in a view the browser renders
A shard placed in a view the browser renders SHALL write the shard's comments
as the server's placement does: `<!--ts# TOKEN NAME 0.N WORDS PAYLOAD-->`,
the instance `0.N` in render order, the placement's word (`Component` as
`defer`, with no content, which the runtime loads after the bind; `Defer`
and `Lazy` with the fallback the view renders), the words of the handle
(`live` as `live=0`, the browser holding no generation), the payload of the
arguments as the server's writer encodes it (a signal as `[ID, TYPE, VALUE]`,
its binding after), the fallback's markup with its markers as the view's, and
the end comment; its fallbacks SHALL take the identities of the region in
render order. A kind other than `component`, `defer` or `lazy`, an empty name,
a word the runtime's reader refuses, a slice or a derived value as argument
SHALL throw. An island inside a block, or in a render without a page view's
slots, SHALL throw: the generator will stop such a page. After the bind the
runtime SHALL load the islands as it loads the server's deferred shards: one
shard request per `Component` and `Defer`, none for `Lazy` until its fallback
comes near the viewport, each carrying the instance the view numbered and its
arguments; a failed load SHALL keep the fallback and set `Failed()`. A live
island SHALL be listed by the page's live connection with generation 0, a
refresh frame SHALL ask for exactly one shard request, and an open frame
without a refresh frame none. The development checks (on the first load and
after a view navigation) SHALL compare the islands' comments, without tokens,
generations and the form of signal entries, skipping a `Component`'s body; the words of the comment stand in it, a shard's `limit=MS` among them, so a limit that the two renders write differently, or one writes and the other not, is a difference.
`browser/testdata/islands.json` pins the comments against the server's render
(`rx/ref` `TestIslandsTwins`).

#### Scenario: Every case of the table
- **WHEN** the views written by hand for `islands.json` render in the browser
- **THEN** each has a case and writes what the server's placement writes

#### Scenario: Identities in render order
- **WHEN** a view places three islands that declare state
- **THEN** their fallbacks' signals are `"0:0"`, `"0:1"`, `"0:2"`

#### Scenario: A live island
- **WHEN** a view places `["app.cards", "every=5000", "live"]` with `Lazy`
- **THEN** it writes `<!--ts# T app.cards 0.1 lazy every=5000 live=0 []--><!--/ts# T-->`

#### Scenario: A fallback with markers
- **WHEN** a `Defer` fallback holds a reactive text of a state of the view
- **THEN** it renders the marker as the view's, payloads aside, as the server's

#### Scenario: Islands that throw
- **WHEN** an island is placed inside a block, outside a page view's slots, with a kind `later`, an empty name, the word `later` or `every=5`, a slice, or a derived value
- **THEN** it throws, naming the block, the kind, the name, the word, `every`, the slice or the derived value

#### Scenario: Islands after a navigation
- **WHEN** a view with a `Component`, a `Defer` and a `Lazy` is navigated to
- **THEN** one shard request is made for each of the first two, none for the third until it is seen, each with its instance and arguments, and a failed one keeps its fallback and sets `Failed()`

#### Scenario: A live island of a browser render
- **WHEN** the page's live connection opens, and the server answers with a refresh frame for the island, or with an open frame only
- **THEN** the island is listed with generation 0, and exactly one shard request follows the refresh frame and none the open frame

#### Scenario: The checks
- **WHEN** the server's first load and the browser's render are compared, where the islands agree and where a fallback differs
- **THEN** the check is silent in the first case and reports in the second, a `Component`'s content and the empty `defer` being one

#### Scenario: A time limit that differs
- **WHEN** the islands of the two renders are compared with `limit=300` on both, with `limit=300` against `limit=0`, and with `limit=300` against none
- **THEN** only the first pair is equal, and the compared text keeps the word (`<!--ts# app.cards 0.1 defer every=5000 limit=300 []-->`) (`browser` `blockIsland.check.test.mjs`: `islandsAside keeps a shard's time limit: a limit the two renders write differently is a difference`)

### Requirement: Shard placements in a view
A page that places a shard at page level with `Component`, `Defer` or
`Lazy`, itself or through components of another package that pass the
placement's arguments on, SHALL have a view that writes `b.island(KIND, HANDLE, [ARGS],
FALLBACK)`: KIND `component`, `defer` or `lazy`; HANDLE the shard's name
alone, or `[NAME, WORDS…]` with the words of its declaration in the order
`debounce=MS`, `every=MS`, `limit=MS`, `live`, read from `var x = ui.NewShardN("name",
F, options…)` of the page's package or of another package of the module
(`@pkg.X.Component(…)`, X exported; a shard of a package behind middleware
that guards code, placed where that middleware does not run for the page,
SHALL stop the view with class `guardedCode`, as ui refuses the placement;
reading its handle SHALL not), or from the one assignment of `x` in a
`func init` for a shard whose component places it, each option a call of
`ui.Live`, `ui.Debounce`, `ui.Every` or `ui.TimeLimit` with a constant duration; ARGS the
placement's arguments; FALLBACK `null` for `nil` and for `Component`, which
has none, or a function that writes the call of a component of the module
the view can render, of the page's package or another. The browser SHALL
number the instances and load the islands after the render, one shard
request each. A placement inside a block (`places a shard inside a block,
which renders again in the browser: place it at page level, inside an element that state hides (hidden?={ … }), and with Lazy it loads when first shown`), a shard whose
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
- **THEN** `-explain` says `SSR: places a shard inside a block, which renders again in the browser: place it at page level, inside an element that state hides (hidden?={ … }), and with Lazy it loads when first shown`

#### Scenario: A shard shown by state
- **WHEN** a page places `files.Lazy(args, Spinner())` at page level inside `<div hidden?={ tab.Get() != "files" }>`
- **THEN** the view equals the server's for the tab at its start and the attribute follows the state; at run time the island loads when the wrapper is first shown, once, and stays mounted when hidden again (`internal/coherence/pages` `TestPagesCoherence`, `TestPageSiblingSteps`; `browser/test/runtime.lazyHidden.test.mjs`)

#### Scenario: A fallback that is a value
- **WHEN** a page places `later.Defer(spinner)`, `spinner` a `templ.Component` variable
- **THEN** `-explain` says `SSR: places a shard whose fallback is not nil or a call of a component: write nil or @Component(args) there`

#### Scenario: Children
- **WHEN** a template places `@later.Component() { <p>lost</p> }` or `@later.Defer(nil) { <p>lost</p> }`
- **THEN** generation fails at each placement with `an island takes no children: its content is rendered by the server for each request; pass values as arguments`

#### Scenario: A shard placed through two components of another package
- **WHEN** a page passes `n.Get()` to `kit.RelayPlace`, which passes it on to `kit.Place`, which places `base.Spot`, a shard of a third package
- **THEN** the view places the shard, with no warning (`internal/templgen` `TestNestedCallee`, page `Spots`: `pages_templ.go.golden` places `nestedcallee.spot`)

### Requirement: A shard declared in init is read among the init's statements
A page's view SHALL read the name and the options of a shard it places, of its
package or of another package of the module, and the name of a server event of
its package, from the declaration `var x = ui.NewShardN("name", F,
options...)`, or, for a declaration without a value, from the one assignment `x =
CALL` among the top-level statements of a `func init`, whatever other statements
the init holds. The name SHALL be a constant (a constant expression too), each
option a call of `ui.Live`, `ui.Debounce`, `ui.Every` or `ui.TimeLimit` with a constant duration,
in any order, and the view SHALL write the words in the order `debounce=MS`,
`every=MS`, `limit=MS` (`limit=0` for `ui.NoLimit`), `live`. The address of the variable, `&x`, SHALL not make the
declaration unreadable when it goes only to a parameter of type `ui.Refreshable`
of a function of package `ui` (`ui.Refreshes(&x)`, `ui.Invalidate(&x)`), or to
the registry of a package's generated forms file (`gen.RegisterHandles`), which
only read it. A shard whose declaration the generator cannot read SHALL
stop the view, class `shardDecl`: an assignment inside a structure of the init
(an `if`), by a function literal, an address handed to any other function, or
more than one assignment SHALL stop it with `places the shard X, whose declaration the generator cannot
read: declare it in its package as var X = ui.NewShardN("name",
Component, options), each option a call of ui.Debounce, ui.Every, ui.TimeLimit or ui.Live with
constant durations`; a name that is not a constant with `places the shard X,
whose name the generator cannot read: EXPR is not a constant; give ui.NewShardN a
constant string`; an option that is not such a call with `places the shard X,
whose option the generator cannot read: EXPR; each option a call of ui.Debounce,
ui.Every, ui.TimeLimit or ui.Live with constant durations`. Each message SHALL end with the
place of the placement.

#### Scenario: Shards set in init among other statements
- **WHEN** a page places `list.Defer(nil)`, `list` assigned in an `init` after `count := 0; count++` with `ui.Live(), ui.Debounce(pause)` and a constant `listName`, and its address taken by a procedure's `ui.Refreshes(&list, &board)` and by `ui.Invalidate(&list)`, and another places `board.Component()`, set with `ui.Every(2*time.Second), ui.Debounce(pause)`
- **THEN** both pages have a view with no stop, whose placements are `b.island("defer", ["shardinit.list", "debounce=300", "live"], [], null)` and `b.island("component", ["shardinit.board", "debounce=300", "every=2000"], [], null)` (`internal/templgen` `TestShardInit`)

#### Scenario: A name or an option that is not a constant
- **WHEN** a page places a shard set in `init` with the name `nameOf(count)`, another with `ui.Debounce(delay)`, another with `ui.TimeLimit(delay)`, `delay` a variable, and another with an option `steady()` that a function makes
- **THEN** each view stops, class `shardDecl`, with the message of the name, or of the option naming `ui.Debounce(delay)`, `ui.TimeLimit(delay)` or `steady()`, at the placement (`internal/templgen` `TestShardInit`; for a `ui.Debounce` or `ui.Every` that is not constant, `TestShardDeclarations`)

#### Scenario: An assignment the generator cannot count on
- **WHEN** a page places a shard assigned inside an `if` of an `init`, one whose address `keep(&handed)` goes to a function of the package, and one assigned by a function literal held in a package variable
- **THEN** each view stops, class `shardDecl`, with the message of an unreadable declaration (`internal/templgen` `TestShardInit`)

#### Scenario: A shard of another package
- **WHEN** a page places `kit.Cards.Component("a")` and `kit.Cards.Defer("b", kit.Loading())`, `kit.Cards` declared in package kit with `ui.Debounce(300*time.Millisecond), ui.Live()`, and `kit.Panel.Lazy(nil)`, `kit.Panel` assigned in kit's `init`; and another page places `kit.Built.Component()`, made by a function
- **THEN** the first page has a view whose placements are `b.island("component", ["shardforeign.cards", "debounce=300", "live"], …)` and `b.island("lazy", "shardforeign.panel", [], null)`, and the second stops with `places the shard kit.Built, whose declaration the generator cannot read: declare it in its package as var Built = ui.NewShardN(…)` (`internal/templgen` `TestShardForeign`)

#### Scenario: A time limit in a declaration
- **WHEN** a page places `limited.Defer(nil)` declared in `init` with `ui.Live(), ui.TimeLimit(pause), ui.Every(2*time.Second)`, `pause` a constant of 300 ms, and `lifted.Defer(nil)` with `ui.TimeLimit(ui.NoLimit)`
- **THEN** the views have no stop and place `b.island("defer", ["shardinit.limited", "every=2000", "limit=300", "live"], [], null)` and `b.island("defer", ["shardinit.lifted", "limit=0"], [], null)` (`internal/templgen` `TestShardInit`)
