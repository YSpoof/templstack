# Structure that follows state

An `if`, `for` or `switch` whose header reads state is rendered again in the
browser whenever that state changes, unless the line before it is
`//templstack:static`. The headers of an `if` are its conditions, each
`else if`'s included; those of a `switch` are its tag and every `case`
expression, so a tagless `switch { case v.Get() > 0: … }` follows state as
the `if` chain does. Its cases are tried in order, the first true one
renders, else `default`; a tag compares with Go's `==` (a struct field by
field). Its header and body must translate, every `{ expr }` in them
included, also one that reads no state: only outside any block and page view
does the server alone render such an expression (`docs/functions.md`,
"Functions of other packages"). They may hold: elements, text,
`{ expr }`, attributes, nested `if`/`for`/`switch`, `{{ x := expr }}`,
`{{ x := State(ctx, v) }}`, calls of components of the module (any file of
the package, or another package of the same `go.mod`) that follow the same
rules, and the framework's markers listed below. If anything in it
does not, the block is rendered once on the server, and the generator warns
with the construct and its position.

```templ
{{ query := State(ctx, "") }}
{{ pick := State(ctx, "") }}
<input type="search" { Bind(query)... }/>
<ul>
	for _, w := range matching(words, query.Get()) {
		<li data-templstack-key={ w.ID }>{ w.Text } <button { on.Click(func() { pick.Set(w.ID) })... }>pick</button></li>
	}
</ul>
```

The list follows `query` as the visitor types, with no request: the field
keeps its focus and caret, and each row's button acts on its own `w`. An
`if open.Get() { <section>...</section> }` makes its section in the browser
when `open` turns true, with content the server never wrote; a
`for _, id := range favs.Get()` over a `LocalStorage` signal shows the stored
list at once (`docs/storedstate.md`). `examples/structure` has all of them,
and 1000 rows at `/many`.

**Upgrading.** A structure over state that used to render once on the
server, with the warning "reads state but is rendered once on the server",
now follows its state in the browser. It publishes what its body reads: its
markup and constants go into the code of its file, which the browser loads,
and every value it reads from outside the block goes into the page (see
"What reaches the browser"). `//templstack:static` on the line before it
restores the old behaviour.

## How it works

Such a structure is a **block**. The server renders it exactly as templ
does, between two comments, `<!--ts% TOKEN REF PAYLOAD-->` and
`<!--/ts% TOKEN-->`; nothing else in the page changes. The generator
translates the whole block, header and body, into one JavaScript function of
the file's expression table, `REF`; `PAYLOAD` carries the values it reads
from outside the block, as any marker's. In the browser the server's markup
is bound as it is, and an effect runs the function: when what it read
changes, the new markup is morphed into the region and bound again, as a
shard's answer is (`docs/shards.md`), in the same microtask as the change,
once for several changes in one handler. Its body's effects, restarting
triggers and their `ui.After` timers end with the body, while a handler's run
and its timers belong to the page, as in a shard (`docs/shardstate.md`, "Updated
in place").

The browser's markup equals the server's for the same values, byte for
byte: the same escaping, `templ.URL` in URL attributes, `fmt`'s text of
numbers, the same white space. `internal/coherence/blocks` proves it for
every construct below with hostile text, every URL scheme rule and numbers
at their limits. In development, the first run also compares the browser's
markup with the server's and reports a difference once:
`templstack: block REF: the browser renders it differently from the server: ...`.

Only the outermost structure that reads state is a block: an `if` that reads
state inside a block's `for` is part of the outer function. A change runs
the whole function again, but the browser shows only what changed in the
rows of a list (below, "Rows rendered one by one"). A function that panics (an index out of range) leaves
the region as it is and reports `templstack: block REF not rendered again`.

## Opt-out

```templ
//templstack:static
if count.Get() > 3 {
	<p>You had more than 3 items when you arrived.</p>
}
```

The comment, alone on the line before the structure, keeps it rendered once
on the server: no comments, no warning, nothing inside it is a block. Use it
for a value meant to stay as it was when the page loaded, or for a long list
you want rendered on the server only. Before a structure that reads no state
it warns `templstack:static stands before a block that reads no state; remove it`,
and before no structure `templstack:static stands before no if, for or switch; remove it`.

## The universal rule

Every page of a route tree renders alike on the server (SSR) and in the
browser (CSR), or says it does not. `templstack generate` fails on a page
that is not universal and carries no `//templstack:server`, and writes
nothing for its route tree:

    posts/index.templ:7:1: page posts.Index is not universal: 2 constructs keep the browser from rendering it as the server does (listed below); rewrite them, or keep the page on the server with //templstack:server and the reason after it
    posts/index.templ:9:7: in page posts.Index: reads all, a package variable: the browser has no value for it; use a constant, a parameter or a resource [packageVar]
    posts/index.templ:12:3: in page posts.Index: calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server [fail]
    templstack: 1 pages are not universal; pages per class: fail 1, packageVar 1
    templstack: nothing was written for their route trees; templstack generate -explain=all lists every construct; templstack generate -mark writes //templstack:server todo: above each such page, so that the application builds and runs as before

Each page gets one line at its declaration and one per construct, at most
three (`-explain=all` lists every one), each with its class; after every
other problem, a summary by class, the components that keep the most pages
on the server (a call of a component whose body stops: class `callee`), and
the way out. The exit status is 1. `templstack dev` prints the same and
keeps the running application.

The rule judges pages only:

| What | Under the rule |
| --- | --- |
| a page whose view stops | an error of the page, each construct listed |
| a page function written in Go | an error: the generator cannot check it (`goPage`) |
| a component that stops, called by a universal page | an error of that page (`callee`) |
| a component marked `//templstack:server`, called by a universal page | an error of that page (`serverComponent`): place it as an island |
| a block that stops inside a universal page or a component it calls | an error of that page |
| a block that stops in a layout, an error page, a shard or a marked page | a warning, as before |
| a page whose only stops are defects of the view builder | a warning: `...; the page stays on the server until it is fixed` |
| `ssr=false` and `csr=false` pages, layouts, error pages, shards | exempt (their own checks apply) |

The way out is a mark, with the reason after it on the same line:

```templ
//templstack:page
//templstack:server reads the session; a view would publish the account
templ Account() {
```

`//templstack:server` on the page, or above its package clause for every
page of the package, keeps the page on the server: the runtime binds its
markers, a navigation to it goes through the server, no view is
registered. On a block, `//templstack:static` keeps the block on the server
(above, "Opt-out"). A mark on a component does not make a page that calls
it pass.

A mark must not outlive its reason. `templstack generate` warns when a
marked page has nothing left that keeps it on the server:
`//templstack:server todo: on page X is stale: ...; remove the mark` for
the migration word `todo:`, and `//templstack:server on page X keeps on the
server a page the browser renders as the server does: remove the mark, or
write the reason after it` for a mark without a reason; a mark above a
package clause, over all its pages, the same. A mark with another reason
is a choice and gets no warning.

`templstack generate -mark [directory...]` writes
`//templstack:server todo: CLASSES` above each page that breaks the rule,
after its other directives and with the file's line endings, prints
`marked FILE:LINE NAME: todo: CLASSES` for each, then generates again. A
marked page renders exactly as it rendered unmarked; what changes in the
generated files is the doc comment templ copies, the template positions
below the mark, and the fingerprint of the page's browser form, which a
marked template does not register (no block or view copies it). The
command edits nothing when another error stands, and a second run marks
nothing.
Remove each `todo:` mark as its page is rewritten: the stale warning says
when one may go.

## Rows

A row keeps its element across renders by morph's key rule: its
`data-templstack-key`, else its `id`, as in a shard. With unique keys, rows
match by key, keeping focus, caret, typed text and kept elements; without,
by position. The key stands on the loop body's one top-level element, the first
node after the `{{ }}` declarations: an `@Effect(…)` or an element before it
becomes the row, and a row that declares state (`State` in it or in a component
it calls) then stops the page (`rowState`); put the `@Effect` inside the keyed
element. The generator warns when a row holds a field, a button or a
binding but no key:

```
warning: this loop's rows have no data-templstack-key or id: when the list changes, rows are matched by position, so typed text and focus may move to another item
```

## Rows rendered one by one

The rows of a block's `for` are rendered again one by one when the loop is
a **list of rows**: it stands in the block's own body (not in a component
the block calls, nor inside another `for`), its row is one element, or one
call of a component of the package whose body is one element, after `{{ }}`
declarations, and templ writes no space after each row. Block rows (`<li>`,
`<tr>`, `<div>`, `<option>`) always qualify. Inline rows (`<a>`, `<span>`,
`<button>`) qualify only when nothing inline follows the loop in its parent:
templ writes a space after each such row when text or an inline element
comes after the loop, and those lists are rendered with the markup around
them. The server writes one comment pair around each list,
`<!--ts%r TOKEN -->` and `<!--/ts%r TOKEN-->`, nothing per row.

On each change the browser compares every row with its previous render, by
key. A row whose markup and captured values are the same keeps its element
and its bindings, untouched; a changed row is morphed in place and bound
anew; a new row is parsed, where its list stands (so rows in `<svg>` or
`<math>` stay in their namespace), and bound; a removed row's bindings stop
and its element goes; rows are moved into the new order. Captured values
compare by value for data (strings, numbers, structs, slices) and by
identity for anything else (a signal, a procedure, a shard, a form, a ref):
a handler capturing a field that changed but is not shown is bound anew.

A row bound anew keeps its `State`, and an `@Effect` in it starts from the
value it computes then: it runs when a signal it reads changed, also in the
same update, not because the row's data changed. Write a value computed from
the row's data as an expression where it is shown, not as a `State` that an
effect sets, nor as a `Derived` declared in the row: that is a new one at each
render, so the row would be bound anew every time (`docs/effects.md`).

When blocks render again the runtime dispatches `templstack:content` with
cause `block`, listing the rows added or changed (`docs/scripts.md`). Inside
templates, use a row's own `on.Mount` (once per new keyed row element) or
classes computed from state.

Key the rows: rows without a key are compared by position, so removing the
first renders every later row again in its place. A row with a `Bind`
writes the typed value into its markup, so the row the visitor typed into
counts as changed and is bound anew, that row alone.

Behaviour: a row whose markup and captured values are unchanged keeps its
bindings, so its `on.Visible` does not run again, its `on.Interval` keeps its
period, its `on.SizeChange` does not report again and the `ui.After` timers
of its effects keep running when another row changes; a row that changed is
bound anew, as the whole region was before.

The markup around the rows may change too: a count beside the list, a title,
a branch that adds an element. It is morphed alone, the rows left out, and
its own bindings are made anew, while the rows keep their fast path:

```templ
if len(items.Get()) >= 0 {
	<p>{ len(items.Get()) } left</p>
	<ul>
		for _, it := range items.Get() {
			<li data-templstack-key={ it.ID }>{ it.Text }</li>
		}
	</ul>
}
```

Adding or removing an item parses the count and the new row, nothing else.
A count written outside the block is cheaper still: it is a binding of its
own, which the block's render does not touch.

The whole region is rendered again, as before, when the number of lists
changes, when a list's comments do not stay around its rows (the element
holding a list becomes another, a `<ul>` an `<ol>`), when two lists change
places (an `if` whose branches swap the elements that hold them), when a
list's keys repeat, when a row other than a table's section (a `<tr>`, a
`<col>`) goes directly into a `<table>` (the page's parser adds a `<tbody>`
or a `<colgroup>`), when a morph fails, and from then on when the
parser moved a list's rows or a list stands inside an element kept whole
with `Keep`, reported once in development:
`templstack: block REF: a loop's rows are not where its markup puts them (a <tr> needs a <tbody>) or inside Keep; the block renders whole`.
The first change after the page loads is also whole when a value the block
reads changed during the page's bind (a control that corrected its value),
or when the block's first run waited for a resource, so that the server's
rows are never taken for the browser's. Any other
`for` is part of the markup around the rows.

## State in a body

`{{ n := State(ctx, 0) }}` may stand in a block's body. Each row, branch,
component call, component value and placement of children keeps its own
signal across renders, by the row's key within its loop, the branch of its
`if` or `switch`, and the place of the call: sibling ifs, lists whose rows
share keys and two calls of one component never share a state, so one that
leaves takes its state with it and the others keep theirs. Every `if`,
`switch`, loop and call site of a block has a scope name of its own that the
generator gives (`internal/templgen/blockjs.go`, `scope`). A loop that has no
key names its rows by their index. Reordered rows keep their state, a row that
leaves loses it, and coming back
it starts from its initial value.

A `State` inside a component passed as a value (`@ui.NotFound(counter(x))`, a
local, a parameter or a struct's field that holds one) keeps its own state per
written call too, also where another component gives the value on. In a loop it
follows the row's key where the row's element carries one: the element the row
starts with, or the one the component starts with that the row calls or gives
to `ui.NotFound` in the call itself. Anywhere else, a key that cannot be
computed from the component's parameters included, it follows the row's index,
without a warning, so a row that leaves hands its state to the next: key the
row's element (`<li data-templstack-key={ it.ID }>` around the call) to keep
each row's own.

A row that declares `State`, itself or in a component it calls, needs a key:
the row's element's, or, when the row is a component call, the key of the
element the component starts with (the component's `State` is kept by it),
which may read the component's parameters and the locals it declares from them
before that element (`{{ id := c.ID }}`), each assigned once.

A block in a shard's own template may not hold a `State` or a `Ref`, neither its
own nor in a component it calls, nor in one given as a value
(`@ui.NotFound(counter())` in that component): the server numbers a shard's
state in render order at each answer, while a block's follows its branches and
rows, so an answer after a branch closed or a row left would show another value.
The same holds for a block of a helper: a component of the package that only the
shard's template and other helpers of it call, each call passing one of the
shard's arguments on, as it is, at the same parameter. Declare the `State` in
the shard outside the block and pass the signal in.

A block of any other component the shard calls, one it gives no argument of its
own or one of another package, is not checked: it builds without a warning, and
its state can show another value after an answer. Keep `State` and `Ref` out of
blocks there too, or declare them in the shard and pass the signal in.

The first run adopts the signals the server's markers declared; state of a row
the browser made is not sent to the server, kept in a snapshot or carried by
`ui.RefreshPage`.

## What a body may hold

| Allowed | Coherence case |
| --- | --- |
| text, white space, HTML and Go comments | `Texts`, `Spaces` |
| elements, void or not, constant attributes (`class` normalised as templ does) | `Elements`, `ConstantAttributes` |
| `name={ expr }` of a string, int, float64 or bool (and types based on them) in templ's default or URL context | `Escaping`, `URLs`, `Numbers`, `Named` |
| `name?={ expr }` | `BoolAttributes` |
| conditional attributes | `BoolAttributes`, `CondAttrs` |
| `{ expr }` of a string, int, float64 or bool (and types based on them) | `Escaping`, `Numbers`, `Named` |
| `if`/`else if`/`else`, `switch` with `default`, `for` over a slice | `Branches`, `Switch`, `Rows` |
| a `switch` whose tag or any `case` reads state: tagless, over a `State`, a `Derived` or a resource read, a struct tag | `SwitchState`, `SwitchDerived`, `SwitchKind`, `SwitchWhole` |
| `{{ x := expr }}`, `{{ x := State(ctx, v) }}` in a keyed row or a branch | `Declarations`, `RowState`, `BranchState` |
| `{{ }}` statements that write the template's own locals: `=`, `op=`, `++`, `var`, `if`, `for`, `switch` | `Statements` |
| an `if` or a `switch` with an initializer | `Initializers` |
| `for` over an int, `for` with a condition, the three-clause `for` (never a list of rows: the whole block renders again) | `Loops` |
| `class={ ... }` of strings, `[]string`, `templ.KV(string, bool)` and `templ.Classes(...)` of those | `Classes` |
| `@component(args)` of the module (any file of the package, or another package of the same `go.mod`), not recursive, with no block of its own | `Components`, `OtherFileComponents`, `PackageComponents` |
| a call's children and `{ children... }` in a component, rendered zero, one or more times, forwarded, with state | `Children`, `ChildrenInRows`, `ChildrenTwice`, `ChildrenForwarded`, `ChildrenState` |
| a `templ.Component` made of a template of the module or `templ.NopComponent`: passed, declared, rendered with `@v` | `ComponentValues` |
| `{{ r := Ref(ctx) }}`, `{ r.Attr()... }` or `r.Attr()` passed to a parameter of type `templ.Attributer`, its methods in handlers | `Refs`, `RefRows`, `RefInComponent` |
| `{{ d := Derived(ctx, expr) }}` read by text, attributes and conditions | `DerivedValues` |
| a `templ.Attributes` literal with constant keys: spread, passed on, declared | `Spreads` |
| a generic component, its type argument inferred or explicit; a value of a type parameter's type only passed on; a `ui.Form[T]` read by `Error`, `Pending`, `Failed`, `Progress`, `Sent`, `Total` and spread by `Attrs`, `ErrorFor` (never `Values`; `Field` only on an input whose kind needs no field type) | `Generics` (and `PageGenericForms` in `internal/coherence/pages`, with its 422 renders) |
| reactive text, `Attr`, `Attrs`, reading state or not | `Markers`, `StaticAttrs` |
| handlers of package `on` with constant options, `on.Window`, `on.Document`, `on.Event` | `Markers`, `Events` |
| `on.Mount`, `on.Visible`, `on.SizeChange`, `on.Interval`, `@Effect`, `Keep` | `Markers` |
| `on.Leave` (with `on.BeforeFetch`), `on.Flash`, `on.Failure` | `Triggers` |
| `Class`, `Style` | `Toggles` |
| `Bind`, `BindGroup`, on any field, on `details` and a contenteditable element | `Binds` |
| the options of a bound select (`Bind`, `BindField`, `BindAt` in a keyed row), marked by the generator or by `OptionValue` in a component, a value no option holds, a duplicate; the content of an empty bound textarea | `BoundSelects` |
| handlers and triggers of package `on`, a ref's `Attr` and `Join` of attributes (nil parts, duplicate keys), passed to a component as `templ.Attributer` or `templ.Attributes`, `nil` for a map, spread by it | `AttrArgs` |
| a component reading a procedure, a stream, a form, a resource or a shard its own package declares (unexported too), or another package exports (`kit.Rename`), called from its package or another; a shard by the name its declaration gives it | `FormHandles`, `ShardHandles` |
| a function of the module, a function literal or a function parameter passed on, given to a component's parameter of a function type (`link func(page int) string`); never a capture of a block, a view's payload or a marker | `FuncArgs` |
| a struct of values and components written at a component's call (`@Modal(ModalOptions{Title: "t", Actions: Buttons()})`): every component field given; the callee renders `@o.Actions`, passes it or the whole struct on, reads its value fields | `StructComponents` (and `PageStructComponents` in `internal/coherence/pages`) |
| `BindField`, `BindAt`, on any field and on `details`, with `Lazy` or `Debounce`, in a keyed row, a key no row has | `FieldBinds`, `FieldBindRows` |
| `BindAt` in a generic component whose rows and key are its own parameters (`RowField[R any](rows Signal[[]R], key int, field string)`, the key generic too), one browser form for every row type, each call checked by its row type | `GenericRows` |
| `ConfirmLeave` whose message the translator translates (constants, parameters, locals; never state) | `Guards` |
| a form's `Attrs`, `Field` and `ErrorFor`, an instance (`{{ rf := f.At(k) }}`), a form passed to a component; `f.Error`, `f.Values`, `f.Pending` | `Forms` (and `FormsPage` in `internal/coherence/pages`, with its 422 renders) |
| `@ui.NotFound(c)` of a call of a component of the module, or of `nil` | `NotFound` |
| `@templ.Raw(s)` of a string the browser computes (a resource's field, a parameter, a constant, a function the translator translates) | `Raw` |
| a page's view only (`docs/pageviews.md`): `{{ x := State(ctx, v) }}` at page level | `PageState` in `internal/coherence/pages` |
| a page's view only: a block in the page or in a component of the module it calls | `PageBlocks`, `ComponentBlocks`, `PackageComponents` |
| a page's view only: a resource, a procedure or a shard (`Refresh` in a handler, `Pending`, `Failed`; reaching every instance of the shard on the page, the islands the view placed included), read in `{{ }}`, an expression or a handler | `PageResources`, `PageProcedures`, `PageShardHandles` |
| a page's view only: the page's parameters of type string, int, []string or *string | `PageParams` |
| a page's view only: `Query` and `QueryFlag` at page level (the first render starts from the destination URL's query) | `PageQuery` |
| a page's view only: `LocalStorage`, `SessionStorage`, `Memory` and `Snapshot` at page level (rendered with their initial, restored at the bind) | `PageStorage` |
| a page's view only: a shard placed with `Component`, `Defer` or `Lazy` outside blocks, declared in the page's package or another of the module with a constant name and options (`ui.Debounce`, `ui.Every`, `ui.Live`), its fallback `nil` or a component call | `PageIslands`, `PageForeignIslands` |
| a page's view only: `@ui.Head() { ... }` (here or in a component of any package of the module) with `title`, descriptive `meta` and `link` elements whose `name`/`property`/`itemprop`/`rel`/`as` are constants; `if`/`for`/`switch` that read no state among them | `PageHead`, `PageHeadTitle` |

The generator's construct table (`internal/templgen/blockcheck.go`) is this
list: the builder asks it for every construct it writes, and a test fails
when an allowed row has no coherence case.

Anything else stops the block. The warning names the first construct and
its place:

```
app.templ:12:3: warning: reads state but is rendered once on the server; the browser cannot render it again because its body places a shard (at app.templ:14:5); to render it again when the state changes, make the component a shard with ui.NewShard1 (or NewShard0 to NewShard3) and pass the signal as its argument
```

| Stops the block | Its body ... |
| --- | --- |
| a shard placed with `Component`, `Defer` or `Lazy` | places a shard inside a block, which renders again in the browser: place it at page level, inside an element that state hides (hidden?={ … }), and with Lazy it loads when first shown |
| a form's `Field` of any kind, or its `ErrorFor`, with a path that is no constant nor `f.Name` with constant rows and field (on a form with a concrete input type; a generic helper's `Field[T]` takes the path as a parameter, and its call passes a constant) | spreads f.Field(path) with a path the generator cannot follow: write a constant path, or f.Name with constant parts |
| a form's `Field` on a checkbox or radio whose value its field reads in another form (`on` for a bool, `01` for an int), whose value is of another type than its field, or of a float64 field | spreads f.Field("Agree") on a checkbox or radio whose value "on" its field reads as true: write value="true", ... |
| a form's spread on a form that is no variable | spreads the attributes of o.Form, which is no variable: ... |
| `ui.Head` (in a block or a component a block calls) | calls ui.Head inside a block, which renders again in the browser: call it at page level, outside an if, a for or a switch over state |
| `ui.Scripts`, `ui.Styles` (in a page or an error page: an ERROR at generation, also through a component it calls) | calls ui.Scripts, which belongs to the head of a layout or of the framework's document |
| another component of package `ui`, as `ui.Script` | calls ui.Script, a component of package ui the browser cannot render |
| `ui.Fail`, `ui.Redirect`, `ui.Moved` | calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server |
| `templ.Raw` of HTML the browser cannot compute, or with errors | writes templ.Raw of HTML the browser cannot compute (MESSAGE): return the HTML from a resource, or place it through a shard |
| a component marked `//templstack:server` | calls X, which is marked //templstack:server, so the browser cannot render it; place it as an island: var x = ui.NewShard1("pkg.x", X) and @x.Component(a), or mark the page //templstack:server |
| `ctx` other than as the first argument of a call of the framework's module | f(ctx) reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server |
| `ui.Request(ctx)`, `ui.Cookie(ctx, …)`, `ui.Flashed(ctx)`, `ui.Session(ctx)` and a value of the request (URL, query, header) | ui.Request(ctx).URL.Path reads the request: take the path from the page's parameters, the query from URL state (Query), cookies, headers, the session or the viewer from a resource; or mark the component //templstack:server |
| a `Derived` that reads no state, or outside `{{ d := Derived(ctx, expr) }}` | declares a derived value that reads no state: write {{ x := expr }}; declares a derived value |
| `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`, `Memory`, `Snapshot` declared inside | declares Query inside a block, which renders again in the browser: declare it at page level |
| `s.Peek()` outside a function literal (in markup outside every block too: an ERROR at generation) | s.Peek() reads the value without following it, which a {{ }} statement outside every block (a State's seed, a value computed once) and a function literal (a handler, an Effect's function) are for; in markup and inside a block, which the browser renders again from what they read, read it with Get |
| `State` or `Ref` in a block of a shard's template or of a helper of it (also in a component the block calls, or in a component value one of them makes: calls X, whose body declares state inside a shard), or in a row without a key | declares state inside a shard; ... in a row whose element has no data-templstack-key or id |
| a component of another module (another `go.mod`, the framework's packages) | calls X, a component of another module |
| a component of another package of the module whose package does not generate | calls X, whose package does not generate: ERROR |
| a component of another package behind middleware the block's package is not behind | calls X, whose expressions are behind the middleware of P, which does not run for every page of this package (views: which is not the code group of the page's view) |
| a component written in Go, recursive, or with a block of its own; children of a component value, of a marker or of a function of `ui` | calls X, a component written in Go; calls X with children; ... |
| a `templ.Component` from outside the block or the view, or one made in Go; a component value used other than spread, rendered or passed on | passes c, a templ.Component from outside the block or the view: make the component value inside it; renders X, a component written in Go: make it a template, or place it through a shard; uses v, a value the browser holds as markup, other than by spreading or rendering it, or passing it on |
| in a generic component, a value of a type parameter's type read other than passed on | reads v of type T, which holds a type parameter: a generic component may only pass such values on to a component |
| in a generic component, `BindAt` whose rows or key are read from a struct (`o.Rows`) instead of being its own parameters | binds rows by o.Rows of type Options[R], which holds a type parameter: a generic component's BindAt takes the rows and the key as its own parameters |
| in a generic component, a `ui.Form[T]` read other than by `Error`, `ErrorFor`, `Pending`, `Failed`, `Attrs`, `Progress`, `Sent`, `Total`, or `Reset` and `Cancel` in a handler | reads f of type ui.Form[T], which holds a type parameter: a generic component may only read Error, ErrorFor, Pending, Failed, Attrs, Progress, Sent and Total of such a form, call Reset and Cancel in a handler, and pass it on to a component |
| a component of another file or package whose own body stops | calls X, whose body CONSTRUCT (at PLACE): the callee's own stop, PLACE from the module's root |
| a component whose float product would need a conversion in its Go | calls X, which multiplies floating-point values: a block does not change the Go of a component |
| `SET.URL(name)` of a `ui.Files` set with a name that is not a constant (a constant name renders: docs/files.md) | has an expression the browser cannot run: assets.Static.URL(post.Image): the file's name is not a constant: return the URL from the resource (Static.URL(name) in the resource's function), or write the constant name |
| a value that is not state holding a struct with an exported field the block never reads | reads X, whose fields ... the block does not show; they would be written into the page: ... |
| a block inside `<svg>` or `<math>` (a `foreignObject`'s HTML content is fine) | is inside <svg>, whose markup the browser cannot render again there |
| `{! c }`; `{ children... }` of a block or a page; `templ.GetChildren` | passes a templ.Component; renders { children... }; calls templ.GetChildren: write { children... } where the children go |
| `<script>`, `<style>` in any case, `<!DOCTYPE>` | writes a <script> element; ... |
| `Class={ ... }` or another case of the name | writes Class={ ... }: write the name class in lower case |
| a class item of another type: a named string type, a map, `templ.Class`, a `templ.KeyValue` that is no `templ.KV(...)` call | writes class item X of type T: what to write instead |
| `style={ ... }` | writes style={ ... }, which is removed: write { Style("STATIC", "property", value)... } (reactive or not), a constant style="…", or a class |
| a computed attribute name; a spread of attributes a Go function makes (`{ links.Download()... }`), or of `templ.Attributes` from outside the block or the view; a literal's key that is not a constant name, or in the event, style, srcset, srcdoc or animation context; a literal's value other than string, int, float64, bool, `templ.SafeURL`, `templ.KV(string, bool)` or nil | computes an attribute name; spreads links.Download(), attributes a Go function makes: write the templ.Attributes literal in the template; passes m, attributes the browser cannot write: ...; uses m, attributes from outside the block or the view: ...; spreads templ.Attributes with the key ... |
| attributes that may hold a handler or a trigger (a parameter, `Join` of one) used inside a `for` loop they were not made in, or made into a component value | uses a inside a for loop, attributes made outside it ...; makes a component value of X with attributes that may hold a handler ... |
| a `templ.Component` in a field of a struct that is no parameter or local holding a struct built at a call (`@box.Body` of a package variable) | renders box.Body, a templ.Component in a field of a struct, which the browser cannot hold: pass the component as the children of the call, or as an argument of its own |
| a struct holding components passed to a component other than as a literal at the call, one that leaves a component field out, or with an embedded or unexported field, or a value field of a type the browser cannot hold | passes opts, a struct holding components, which the browser builds only at the call: write the struct literal in the call, as kit.ModalOptions{...}; builds kit.ModalOptions without Actions, a component it holds: give every component field at the call; ... |
| in a generic component, `f.Field(path)` of a `ui.Form[T]` on an input whose kind depends on the field's type | spreads f.Field(name) of ui.Form[T], a form whose type holds a type parameter: the input's kind depends on the field's type, which a generic component does not know; spread the field in a component of the form's own type |
| a handle a component reads, where the block's Go hides its name by a local | calls X, which reads save, a handle its package declares, which a variable of the same name hides here: rename one of them |
| an attribute in templ's event, srcdoc, srcset or animation context | writes an attribute in the srcdoc context |
| a `{{ }}` statement, an initializer or a loop the translator rejects (a range over a map, a string, a channel or a function) | has a {{ }} statement / an initializer / a for loop the browser cannot run: its message |
| a type switch; `fallthrough` | has a ... |
| `{ v }` of a type with a `String` or `Error` method | writes { v }, which templ writes with T.String: write { v.String() }, or format it in the resource |
| `{ v }` of another type | writes { v }, whose type T has no text the browser writes as fmt does |
| handler options, an option or a binding option the browser cannot write; `ConfirmLeave` whose message the translator cannot translate | uses X; uses ConfirmLeave with a message the browser cannot compute (ITS MESSAGE): write the message from constants and parameters, or compute it in the resource |
| an expression the translator rejects | has an expression the browser cannot run: its message |

The stop for a call of a `//templstack:server` component of another
package says to declare the shard in the component's own package, under an
exported name, and to place it from the caller by that handle:
`declare it as a shard in package kit: var ThreeShard =
ui.NewShard3("kit.three", Three), and place it with
@kit.ThreeShard.Component(a, b, c)`. A component of the caller's package
keeps the short hint above; one of more than three parameters is told that
no shard takes them.

`{{ }}` statements, `if` and `switch` with an initializer, the three-clause
`for`, `for cond` and `for range n` follow `docs/expressions.md`, "Statements
in templates": a local a statement declares or assigns is the block's, scoped
as Go scopes it. A loop other than a range over a slice is never a list of
rows: when what it reads changes, the whole block renders again. A `range`
over a map, a string, a channel or a function stops the block with the
translator's message.

templ's formatter (`templ fmt`) writes a `{{ }}` that holds a block statement
(`if`, `for`, `switch` with braces) over several lines, and one with `;`
between statements differently each time: write one statement per `{{ }}`,
and an `if` or a `for` inside `{{ }}` over several lines as `templ fmt`
prints it.

A callee's own stop is named with its place in the callee's file, and
recursion across files is named along the calls:

```
list.templ:22:5: warning: reads state but is rendered once on the server; the browser cannot render it again because its body calls greet, whose body has an expression the browser cannot run: parameter ctx of viewer of type context.Context is not supported in a reactive expression (at rows.templ:17:7); ...
list.templ:30:5: warning: ... because its body calls ping, whose body calls pong, whose body calls ping, which calls itself (at list.templ:38:4); ...
```

A callee of the same file still names its stop bare.

Inside a shard, a block that does not build keeps the shard's warning
(`docs/shards.md`), with the construct inserted before its hint.

### Field bindings and the leave guard in the browser

The builder writes `BindField` and `BindAt` as `b.bindField(FORM, signal,
field, option)` and `b.bindAt(FORM, rows, key, field, option)`: FORM is
`field` (value, or checked for a bool field), `content` (the marker alone:
a textarea, a select, an input that writes its own value or checked) or
`open` (a `details` element); the option is `""`, `lazy` or `debounce:N`.
`ConfirmLeave(condition, message)` is `b.guard(REF, captures, message)`,
the message computed in the browser: it reads no state (the rewrite's rule),
so it equals the server's. `on.Leave`, `on.Flash` and `on.Failure` are
`b.on("t", NAME, REF, captures)` as the other triggers. The module
`blockMarkers.js` that holds the first three loads only with generated code
that calls them (`ui/assets.go` `builderImports`).

## What reaches the browser

A block publishes two things:

- **Its code**, in the expression table of its file, which the browser loads
  as it loads any expression: the markup and the constants of its body, of
  every branch and of the components it calls, also of a branch the server
  did not show. A component of another file or package that a block or a
  view calls is copied into the caller file's table (its markup, every
  branch, reaches whoever loads that table); its browser function is built
  in its own package, and its markers and blocks stay entries of its own
  file's table, `"KEYA.N"`, which the server writes too. Nothing of a
  component is written where no block or view calls it.
- **Its captures**, in its start comment: every value the body reads from
  outside the block, whole, also while the branch that reads it is closed
  or the rows that read it are filtered out. A struct read only through its
  fields travels as those fields (`user.Name` alone sends the name,
  `docs/expressions.md`); a slice is ranged whole, so it travels with every
  element.

The code is a function of the browser's builder `b` (`browser/blockRender.js`),
which also has `b.cls(pairs)` for `class={ ... }`, `b.classes(names,
toggles)` and `b.styles(css, props)` for `Class` and `Style`, `b.ref()` and
`b.refAttr(r)` for an element reference and its attribute, and
`b.derived(REF, captures)` for a `Derived`. A component whose tree writes `{ children... }` takes `ch`, the
children's function, as its last parameter and writes them with
`o += ch(b)`; a call passes its children built with the caller's builder,
`(b) => { let o = ""; ...; return o; }`, or `(b) => ""`. Children of a
component that never writes them are not built: they show and publish
nothing. A component value is such a function:
`((a0) => (b) => b.component(REF, a0))(ARG)`, its arguments evaluated where
it is made. A `templ.Attributes` literal is its attribute text, compiled at
generation, its keys sorted by their bytes. A generic component has one
function for every type argument.

What children read counts as the caller's: they are written inside the
caller's function. A view whose children read a resource navigates through
the server: the component renders them where and as often as it chooses.

A value in state (`todos.Get()` over `State`, `LocalStorage`, ...) is in the
page anyway, by your declaration. Any other value is your data, of which only
what the server rendered was public before. So a block stops, with a
warning, when a capture that is not state holds, at any depth, a struct with
an exported field the block never reads. Only a field selector reads a
field: `x.Field` (also through parentheses, indexes, range variables and
local aliases) in the block, in the components of the module it calls (in
any file; a callee of another package counts by field name,
`PKGPATH.Type.Field`), and in
the bodies of the functions of the package it calls, followed through their
own calls; a function of another package reads nothing, and a field of an
unnamed struct read only by a callee of another package counts as unread
(the block stops). A struct used whole
reads every field only when the block's own value is handed to a call inside
a handler or an `Effect` function of the block (`picked.Set(u)`,
`save.Call(u)`, `Append(list.Get(), u)`): your explicit act of giving the
value to state or to the server. The handed value must be a capture of the
block that is not state, or a range variable or local alias bound from one,
also through parentheses, indexes and fields (`save.Call(u.Address)` hands
the address, not the user). A state value or a call's result handed there
(`picked.Set(me.Get())`), a builtin (`len(users)`), an `Effect`'s computed
expression, passing a list to a helper, comparing or assigning a struct
read nothing. Reads are counted per field of a struct type, not per value:
`admin.Email` shown once marks `Email` as shown for every `User` the block
captures, and a value handed in a handler marks its type's fields as shown
for every capture of that type.

```
warning: ... the browser cannot render it again because its body reads users, whose fields User.Email, User.Admin the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static (at app.templ:10:21); ...
```

A procedure (`ui.ProcN`, a stream) or a resource passed by name to a
component is passed as the handle, a capture of the block: the component may
call it in handlers and read `Get`, `Pending`, `Failed`. A resource passed
whole still makes the page's view navigate through the server ("passes R on
whole").

Range a view type that holds only what the block shows (`examples/structure`
`word`), keep the value in state knowingly, or opt out. A struct with an
unexported or tagged field cannot travel at all: the translator refuses it,
and the block stops. A body that reads the server (the request, the session,
a function the translator cannot run) stops the block. Read nothing in a
block's body that the visitor must not see (`docs/security.md`).

## Cost

A change runs the block's function over every row, then parses, morphs and
binds only the rows that changed or are new (section "Rows rendered one by
one"). Measured on the test machine, shared with other jobs, `/many` with
two handlers per row (`TestManyRowsCost` in `examples/structure`, median of
20 clicks, from the click to the end of its task, the handler's own work
included; before: every change rendered the whole region again):

| Change, 1000 rows | CPU 1x before | CPU 1x | CPU 4x before | CPU 4x |
| --- | --- | --- | --- | --- |
| the same rows again | 62 ms | 4 ms | 247 ms | 13 ms |
| one row edited | 68 ms | 6 ms | 298 ms | 26 ms |
| a row added | 62 ms | 5 ms | 258 ms | 21 ms |
| a row removed | 58 ms | 4 ms | 240 ms | 19 ms |
| half the rows filtered out | 45 ms | 9 ms | 202 ms | 40 ms |
| the order reversed | 90 ms | 13 ms | 440 ms | 51 ms |
| a row added, a count beside the rows | 133 ms | 9 ms | 575 ms | 35 ms |
| a row removed, a count beside the rows | 116 ms | 5 ms | 544 ms | 22 ms |

For 100 rows every change takes 1 to 2 ms at full speed, 3 to 6 ms with the
CPU four times slower (single runs on the loaded machine reach several
times that). The rest of the time of a change is the function over every
row, the order of the rows and what the handler itself computes. The rows
with a count beside them were measured on a busier machine than the others:
their "before" is the whole region rendered again for the count. Every
block also adds
its function to the file's table, about three times the size of its
template text.

## With the rest

- **Shards**: a block inside a shard is part of the shard's content; the
  shard's answer replaces the region and the new block binds. A shard placed
  inside a block is not supported.
- **Resources**: a header or body that reads a resource
  (`res.Get(ctx, ...)`) makes a block too: it renders again from the
  resource's result when the arguments change or `cx.Refresh` names it, and
  keeps its region, silently, while a set waits (`docs/resources.md`).
- **Stored state**: a block that reads a storage signal renders the stored
  value on its first run, in the bind's task, before `data-templstack-stored`
  is set (`docs/storedstate.md`).
- **Navigation, `ui.RefreshPage`, snapshots**: the new page binds its blocks;
  values set after the bind (carried input, a restored snapshot) render them
  again.
- **`Keep`, focus**: honoured inside a block's region as in a shard.
- **SVG and MathML**: the browser parses a block's markup again as HTML, so
  the generator refuses a block under `<svg>` or `<math>`; one that a
  component brings there is bound as the server wrote it, not rendered again,
  and reported in the console.
- **No JavaScript**: the server's first render, as always.
- **Tests**: `uitest`'s `Clean()` strips the block and row-list comments; test a block's
  view by rendering the component with the values that interest you: the
  browser writes the same markup for the same values.

## Left out

| Left out | Instead |
| --- | --- |
| A nested structure as a block of its own (finer updates) | part of the outer block |
| Rows of several nodes, inline rows with spaces, loops in components, rows of shard answers rendered one by one | rendered with the markup around them |
| The constructs that stop a block | rendered once, with the warning |
| A test helper for renders in the browser | test the view with values in Go; a browser test |
