## MODIFIED Requirements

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
