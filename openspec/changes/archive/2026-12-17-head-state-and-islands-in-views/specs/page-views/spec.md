## MODIFIED Requirements

### Requirement: The page check
The generator SHALL give a page a view only when the page has a page
region, parameters of type `string`, `int` or `[]string`, no
`//templstack:server`, and a body that follows the rules of a block plus
page-level state, blocks of its own and reads of resources and procedures,
and, at page level outside every block, calls of `ui.Head`, `Query`,
`QueryFlag`, `LocalStorage`, `SessionStorage` and `Snapshot`, and shards
placed with `Component`, `Defer` or `Lazy`; otherwise it SHALL name the
first construct that stops it.

#### Scenario: A qualifying page
- **WHEN** a page with a layout reads a resource of its package in a `for` and declares `State`
- **THEN** the page has a view

#### Scenario: Live state counts as state
- **WHEN** a qualifying page declares `LiveState` instead of `State`
- **THEN** the page still has a view

#### Scenario: A resource of another package
- **WHEN** a page reads `shared.Items.Get(ctx)`, a resource of another package
- **THEN** the page has a view, as with an alias of it in its own package

#### Scenario: Each stop has its text
- **WHEN** a page has no layout, takes a `*string`, reads a package variable, holds a form or a stream, or multiplies floating-point values
- **THEN** its verdict is `server:` with that construct's text and place

#### Scenario: A defect of the builder
- **WHEN** the view builder panics on a page
- **THEN** that page stops with `the view builder failed here (a defect: please report)` and generation goes on

#### Scenario: Decisions in a template
- **WHEN** a page or a block calls `ui.Fail`, `ui.Redirect`, `ui.Moved` or `ui.NotFound`
- **THEN** the stop says `calls ui.Fail: move the decision into a resource (cx.Fail, cx.Redirect)`, naming the function

## ADDED Requirements

### Requirement: ui.Head in a view
A page that calls `ui.Head` at page level, in its own body or in a component
its view calls, SHALL have a view that writes each call's child elements
(`title`, `meta`, `link`) with the builder's own writers into one list of
`[KEY, HTML]` per call and hands it to the render context with
`b.headBlock(hd)`, writing nothing where the call stands; what the children
write between their elements goes nowhere. An `if`, a `for` or a `switch`
among the children that reads no state, and a declaration, SHALL be written
as anywhere. KEY SHALL be computed at generation as the server's `tag.key`
gives it: `title`; `meta ` and the first of `name`, `property` and
`itemprop` trimmed and in lower case, or `meta`; `link ` and the tokens of
`rel` in lower case joined by one space. `browser/testdata/headmerge.json`
SHALL pin the key for the generator and the browser, and the generator's
descriptive meta names and prefixes SHALL be the server's.

#### Scenario: A page with a head
- **WHEN** a page calls `ui.Head` with a title, a `link rel="Icon  shortcut"`, a `meta property="og:title"` whose content is a variable, and a `meta` under an `if` that reads no state
- **THEN** the page has a view that pushes `["title", …]`, `["link icon shortcut", …]`, `["meta og:title", …]` and, under the `if`, `["meta robots", …]` to one list, and ends the call with `b.headBlock(hd)`

#### Scenario: Components that set the title
- **WHEN** a page calls a component of its package and one of another package whose body is a `ui.Head`
- **THEN** each is called as a component of the view and writes its own block

#### Scenario: The key table
- **WHEN** the keys of `headmerge.json` are computed by the generator
- **THEN** each equals the server's, and the descriptive names and prefixes equal `ui/head.go`'s

#### Scenario: The view's head equals the server's
- **WHEN** the case pages `/head` and `/headtitle` render on the server and their views render in the browser
- **THEN** the head region merged from the frame document's two parts and the view's blocks equals the server's

### Requirement: What ui.Head refuses at generation
The generator SHALL stop the page's view where the server would refuse the
call or would have the head change at run time, with the text after `calls
ui.Head` as follows. A child element other than `title`, `meta` and `link`
(`it may hold only title, descriptive meta and link elements that load no
stylesheet`), an element that counts toward the head digest (`<link
rel="stylesheet">`, `<link as="style">`, a `<link>` with an `on` attribute,
`<meta http-equiv>`, a `<meta>` without `name`, `property` or `itemprop` or
with one that does not only describe the page), the value of `name`,
`property`, `itemprop`, `http-equiv`, `rel` or `as` that is not a constant
(`whose NAME is not a constant: write it as a constant, which decides the
element's key`) or holds a character reference, a reactive value among the
children or in an attribute (`with a reactive value, which the head does not
update; pass a plain value`), text, a call of a component, a spread or a
conditional attribute among the children, and `ui.Head` inside a block
(`inside a block, which renders again in the browser: call it at page level,
outside an if, a for or a switch over state`) SHALL each stop the view.

#### Scenario: A stylesheet
- **WHEN** a page calls `ui.Head` with `<link rel="stylesheet" href="/app.css"/>`
- **THEN** `-explain` says `server: calls ui.Head with <link rel="stylesheet">, which counts toward the head digest, so pages would load as documents; put it in the layout's head`, with its place

#### Scenario: An http-equiv
- **WHEN** a page calls `ui.Head` with `<meta http-equiv="refresh" content="5"/>`
- **THEN** `-explain` says `server: calls ui.Head with <meta http-equiv>, which counts toward the head digest, so pages would load as documents; put it in the layout's head`

#### Scenario: A key that is not a constant
- **WHEN** a page calls `ui.Head` with `<meta name={ q } content="x"/>`
- **THEN** `-explain` says `server: calls ui.Head with <meta name> whose name is not a constant: write it as a constant, which decides the element's key`

#### Scenario: A reactive value
- **WHEN** a page calls `ui.Head` with `<meta name="description" content={ n.Get() }/>`, `n` a state
- **THEN** `-explain` says `server: calls ui.Head with a reactive value, which the head does not update; pass a plain value`

#### Scenario: Inside a block
- **WHEN** a page calls `ui.Head` inside an `if` that reads a state
- **THEN** `-explain` says `server: calls ui.Head inside a block, which renders again in the browser: call it at page level, outside an if, a for or a switch over state`, and the block warning names the same stop

### Requirement: A read in the children of ui.Head is a page-level read
A read of a resource written in the children of a call of `ui.Head` SHALL be
a read of the page's first render, unlike a read in the children of another
component: the view's reads SHALL list it, the page SHALL navigate in the
browser, and `-explain` SHALL give the page the note of a read the view makes.

#### Scenario: A title from a read
- **WHEN** a page's `ui.Head` holds `{{ rows := listRows.Get(ctx, q) }}` and `<title>{ rows[0].Title }</title>`
- **THEN** the page has a view that navigates in the browser, its reads list `listRows` for `q`, and `-explain` adds the note `the view reads listRows`

#### Scenario: The reads equal the server's
- **WHEN** the case page `/headtitle` reads a resource inside `ui.Head`
- **THEN** the reads its module lists, in order, equal the server's

### Requirement: URL state, storage signals and snapshots in a view
A page that declares `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`
or `Snapshot` at page level SHALL have a view that declares each as a page
state with its binding: `$.query(b, KEY, TYPE, INITIAL)`, `$.queryFlag(b,
KEY)`, `b.stored("l" or "t", KEY, TYPE, INITIAL)` and `b.snapshot(KEY, TYPE,
INITIAL)`. A storage key MAY be an expression; a `Query` or `QueryFlag` key
SHALL be a constant. The view's reads SHALL take the URL's query as `$q` and
a state in them SHALL start from it for URL state, from its initial for the
others, so a read whose argument is URL state stays known before rendering.
The browser renders the initial of a storage signal and a snapshot and
restores them at the bind. A declaration inside a block, which renders
again in the browser, SHALL stop the page's view (`declares NAME inside a
block, which renders again in the browser: declare it at page level`).

#### Scenario: A page with each kind
- **WHEN** a page declares `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`, `Snapshot` and a `SessionStorage` under the key `"seen:"+id`
- **THEN** the page has a view that declares `$.query`, `$.queryFlag`, `b.stored("l", …)`, `b.stored("t", …)`, `b.snapshot` and a `b.stored` whose key is the expression

#### Scenario: A read of URL state
- **WHEN** a page reads `listRows.Get(ctx, q.Get())`, `q` a `Query`
- **THEN** its reads function takes `$q`, starts `q` from the query and lists the read, and the page navigates in the browser

#### Scenario: The view starts from the URL
- **WHEN** the case page `/query` is requested with `q=go+lang&n=7&f=-0.25&on=true&all`, with hostile values (`n=9223372036854775807`, `f=1e400`, `on=1`), with a repeated `a;b` and `NaN`, and with a BOM-led key and `%ZZ`
- **THEN** the view's region, identities and reads equal the server's for each URL

#### Scenario: Storage and snapshots
- **WHEN** the case page `/storage` declares a storage signal of each kind and a snapshot
- **THEN** the view renders their initial values, as the server does, and its reads equal the server's

#### Scenario: Inside a block
- **WHEN** a page declares `Query` inside an `if` that reads a state
- **THEN** `-explain` says `server: declares Query inside a block, which renders again in the browser: declare it at page level`; the same holds for `QueryFlag`, `LocalStorage`, `SessionStorage` and `Snapshot`

### Requirement: Shard placements in a view
A page that places a shard at page level with `Component`, `Defer` or
`Lazy` SHALL have a view that writes `b.island(KIND, HANDLE, [ARGS],
FALLBACK)`: KIND `component`, `defer` or `lazy`; HANDLE the shard's name
alone, or `[NAME, WORDS…]` with the words of its declaration in the order
`debounce=MS`, `every=MS`, `live`, read from `var x = ui.NewShardN("name",
F, options…)` of the page's package, or from the one assignment of `x` in a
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
- **THEN** `-explain` says `server: places a shard inside a block, which renders again in the browser: place it at page level`

#### Scenario: A fallback that is a value
- **WHEN** a page places `later.Defer(spinner)`, `spinner` a `templ.Component` variable
- **THEN** `-explain` says `server: places a shard whose fallback is not nil or a call of a component: write nil or @Component(args) there`

#### Scenario: Children
- **WHEN** a template places `@later.Component() { <p>lost</p> }` or `@later.Defer(nil) { <p>lost</p> }`
- **THEN** generation fails at each placement with `an island takes no children: its content is rendered by the server for each request; pass values as arguments`
