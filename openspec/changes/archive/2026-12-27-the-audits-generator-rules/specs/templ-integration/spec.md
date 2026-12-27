## MODIFIED Requirements

### Requirement: Binding options
`Bind` SHALL take the options `Lazy` and `Debounce(d)` of type `BindOption`
of package `rx`, at most one of them. On a `<select>` and on a `<details>`
the generator SHALL refuse them. `ref.BindRef` SHALL take the same options
and fail the render for an invalid duration or two options.

Generation SHALL fail at the call of `Bind`, `BindAt` or `BindField`, as
`rx.NAME: ` and the server's words, for options written there that the server
refuses at every render: more than one (`a binding takes one option, Lazy or
Debounce`); any on a signal or a field known to be a bool (`a checkbox or
details element writes its signal at once; Lazy and Debounce apply to text and
number fields`); and a single `Debounce` of a constant below 1ms, above an hour
or of no whole number of milliseconds, or `BindOption{}` (`binding options
"..." are not lazy or debounce:MS`). A single variable or function result, and
a slice `opts...`, which the generated code passes on, SHALL be accepted: the
server judges them.

#### Scenario: Debounced search field
- **WHEN** a template writes `<input type="search" { Bind(q, Debounce(300*time.Millisecond))... }/>`
- **THEN** generation succeeds and the marker reads `[SIGNAL] debounce:300`

#### Scenario: Options on a select
- **WHEN** a template writes `<select { Bind(size, Lazy)... }>`
- **THEN** generation fails, saying a select writes its signal on each choice

#### Scenario: Options on a details
- **WHEN** a template writes `<details { Bind(more, Lazy)... }>`
- **THEN** generation fails, saying a details element writes its signal on each toggle

#### Scenario: Options the server would refuse
- **WHEN** a template writes `Bind(s, Lazy, Lazy)`, `BindField(f, field, Lazy, own)`, `BindAt(rows, 1, "Done", Lazy)`, `Bind(on, own)` with `on` a bool, `Bind(s, Debounce(2*time.Hour))` or `Bind(s, BindOption{})`
- **THEN** generation fails at the call with the server's words (`internal/templgen` `TestBindingOptionsRefused`)

#### Scenario: Options left to the server
- **WHEN** a template writes `Bind(s, own)`, `Bind(s, pick())`, `Bind(s, Debounce(wait))`, `Bind(s, all...)` or `BindField(f, field, own)`
- **THEN** generation succeeds, the slice passed on as `all...` (`TestBindingOptionsRefused`)

### Requirement: A value read once is not warned where the browser renders nothing
The browser renders nothing of a `csr=false` page again. Generation SHALL NOT
make the three warnings of a value read once (a form's state given to a
component, capability `forms`; a resource read given to a component, capability
`resources`; a declaration from state that the browser does not follow) in the
functions of a package whose markup the browser never renders: a page marked
`csr=false`, and an unexported function that is no page, layout or error page
and that such a page places, directly or through others of these, where every
use of that page or function in the package is a call in one of these functions
(a component placing itself, or a cycle of components, included when a
`csr=false` page places it). The calls of the generated route handler, which
renders a page as itself, are no uses; a hand-written file of the same name is
Go as any other. A component that no `csr=false` page of the package places, in
a cycle of components that place only each other too, one used as a value, a
method component and what it places, a shard's function, what a shard's literal
calls, a component that a layout or an error page also places, a layout, an
error page and every exported function that is no page SHALL keep the warnings.
A generic component is one function whatever its type arguments. Only the uses
in the package are seen: a `csr=false` page that another package places, or
mounts with `ui.Page`, on a page with the runtime is not detected, and gets
none of them.

Where one of the three warnings is made in a component, a layout or a
`csr=false` page that other markup places, its text SHALL end with `; nothing
to do where every page that shows it is marked csr=false (WHY)`, WHY being
`no form is submitted in place there` for a form's state and `the browser
renders nothing again there` for the two others. In a page not marked
`csr=false` and in an error page the text SHALL have no such clause.

#### Scenario: A csr=false page
- **WHEN** a page marked `csr=false`, placed by no other markup, gives `form.Error("")` and `posts.Get(ctx, 1)` to a component and reads in an `if` a value declared from `form.Error("")`
- **THEN** generation gives no warning; the same page without the mark gets the three, without the clause (`internal/templgen` `TestReadOnceOnPages`)

#### Scenario: A csr=false page that another page places
- **WHEN** a page with the runtime places that `csr=false` page, or the same markup is a layout
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceOnPages`)

#### Scenario: An error page
- **WHEN** the same markup is in an error page, or in an unexported error page that only a `csr=false` page places
- **THEN** the three warnings are made without the clause (`TestReadOnceOnPages`, `TestReadOnceInComponents`)

#### Scenario: An unexported component of a csr=false page
- **WHEN** the markup is an unexported component that a `csr=false` page places, directly, through another unexported component, with the component also placing itself, or in a cycle with another
- **THEN** generation gives no warning (`TestReadOnceInComponents`)

#### Scenario: A component that may be shown with the runtime
- **WHEN** the unexported component is also placed by a page with the runtime or by an exported component, is placed nowhere, is also used as a value, or the component is exported
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceInComponents`)

#### Scenario: Components that only place each other
- **WHEN** no page places the unexported component that holds the markup, and it places only itself, or it and another place only each other, beside a `csr=false` page
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceInComponents`)

#### Scenario: A method component
- **WHEN** the markup is a method component, or an unexported component that a `csr=false` page places and a method component places too
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceSharedComponents`)

#### Scenario: A generic component
- **WHEN** a `csr=false` page places a generic unexported component with an `int` and with a `string`, or with an `int` while a page with the runtime places it with a `string`
- **THEN** the first gets no warning and the second the three, each ending with its clause (`TestReadOnceSharedComponents`)

#### Scenario: A shard's component
- **WHEN** an unexported component that a `csr=false` page places is also the function of a `ui.NewShard0`, or is called in the function literal given to one
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceSharedComponents`)

#### Scenario: A component shared with a layout or an error page
- **WHEN** an unexported component that a `csr=false` page places is also placed by a layout or by an error page
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceSharedComponents`)

#### Scenario: A hand-written file named as the routes file
- **WHEN** a package that is no root of a route tree holds a hand-written `routes_templstack.go`, without the generator's header, with a function that calls an unexported component that a `csr=false` page places
- **THEN** the generator reads the file as any Go file: the three warnings are made, each ending with its clause (`TestReadOnceHandWrittenRouteFile`)

#### Scenario: The route handler
- **WHEN** a route tree has an unexported `csr=false` page, which the generated route handler calls, placing an unexported component that gives `form.Error("Name")` to another
- **THEN** `templstack generate` prints nothing; without the mark it prints the warning (`cmd/templstack` `TestNoReadOnceWarningWithoutRuntime`)

## ADDED Requirements

### Requirement: A marker's arguments are written in its call
A marker of package `rx` or `on` (also inside `on.Window`) and a declaration
with `Query`, `QueryFlag`, `Snapshot`, `LocalStorage`, `SessionStorage` or
`Memory`, anywhere in a `.templ` file, its Go functions included, and a
`State` or `LiveState` in a template's body, at any depth, SHALL have its
arguments written in the call: the generator reads them by their place. One
fed there by the results of one call, as `Derived(pair(ctx))` or
`State(pair(ctx))`, SHALL be an error of generation at its place: `NAME takes
its arguments written in the call, where templstack generate reads them: not
from one call that returns them all, as EXPR`. The generator SHALL NOT fail on
it. The calls of a `.go` file, a `State` or `LiveState` in a Go function of a
`.templ` file, and `If` SHALL be no error.

#### Scenario: A marker fed by one call
- **WHEN** a template, a page or not, writes `Derived`, `Attr`, `Attrs`, `Effect`, `Class`, `Style`, `ConfirmLeave`, `Keep`, `Bind`, `BindGroup`, `BindAt`, `BindField`, `on.Click`, `on.Interval`, `on.Visible`, `on.Window(on.KeyDown(...))`, `Query`, `QueryFlag`, `Snapshot`, `LocalStorage`, `SessionStorage` or `Memory` with the results of one call, also inside a block
- **THEN** generation fails with `NAME takes its arguments written in the call` (`internal/templgen` `TestArgumentsFromOneCall`)

#### Scenario: State fed by one call
- **WHEN** a template writes `State(pair(ctx))` or `LiveState(pair(ctx))`, in its body or inside a block
- **THEN** generation fails at the call (`internal/templgen` `TestArgumentsFromOneCall`, `TestBlockResultsAsArguments`, `TestSeedOfQueryFromOneCall`)

#### Scenario: If fed by one call
- **WHEN** a block writes `If(chosen())`
- **THEN** generation succeeds (`TestArgumentsFromOneCall`: `If`)

#### Scenario: Outside a template's body
- **WHEN** a Go function of a `.templ` file, or of a `.go` file, holds `State`, `LiveState` or a marker or declaration fed by one call
- **THEN** generation fails only for a marker or a declaration of URL state, a snapshot or a storage signal in the `.templ` file (`internal/templgen` `TestArgumentsFromOneCall`)

### Requirement: What the generator does with a mark it reads
The generator SHALL take a line comment as `//templstack:page` or
`//templstack:server` when the word stands directly after the colon and ends at
white space: a template so marked is a page, and a page marked
`//templstack:server`, with or without a reason, has no view in the generated
code, which is public. A longer word SHALL be no mark. A comment that misspells
a mark is judged by the rule of its spelling (capability `routing`, "A mark
that would mark nothing is an error").

#### Scenario: A page mark
- **WHEN** a template is marked `//templstack:page`, also with a space or a tab and `root` after it, or `//templstack:pagex`
- **THEN** the first ones are pages, whose read of live state is not warned of, and the last is not (`internal/templgen` `TestPageDirectiveSpelling`)

#### Scenario: A server mark
- **WHEN** a page is marked `//templstack:server`, also with a tab and a reason, or has the mark above its package clause, or is marked `//templstack:serverx`
- **THEN** only the last gets a view in the generated code (`internal/templgen` `TestServerDirectiveSpelling`)
