# Structure that follows state

An `if`, `for` or `switch` whose header reads state is rendered again in the
browser whenever that state changes, unless the line before it is
`//templstack:static`. Its header and body must translate: elements, text,
`{ expr }`, attributes, nested `if`/`for`/`switch`, `{{ x := expr }}`,
`{{ x := State(ctx, v) }}`, calls of components of the same file that follow
the same rules, and the framework's markers listed below. If anything in it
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
and its timers belong to the page, as in a shard (`docs/shards.md`, "Updated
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

## Rows

A row keeps its element across renders by morph's key rule: its
`data-templstack-key`, else its `id`, as in a shard. With unique keys, rows
match by key, keeping focus, caret, typed text and kept elements; without,
by position. The generator warns when a row holds a field, a button or a
binding but no key:

```
warning: this loop's rows have no data-templstack-key or id: when the list changes, rows are matched by position, so typed text and focus may move to another item
```

## Rows rendered one by one

The rows of a block's `for` are rendered again one by one when the loop is
a **list of rows**: it stands in the block's own body (not in a component
the block calls, nor inside another `for`), its row is one element, or one
call of a component of the file whose body is one element, after `{{ }}`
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

`{{ n := State(ctx, 0) }}` may stand in a block's body. Each row and branch
keeps its own signal across renders, by the row's key and the branch:
reordered rows keep their state, a row that leaves loses it, and coming back
it starts from its initial value. A row with `State` needs a key: the row's
element's, or, when the row is a component call, the key of the element the
component starts with (the component's `State` is kept by it). A block
inside a shard may not declare `State` (a shard's request sends its state
back by order, which rows the browser reorders would break). The first run
adopts the signals the server's markers declared; state of a row the browser
made is not sent to the server, kept in a snapshot or carried by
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
| `{{ x := expr }}`, `{{ x := State(ctx, v) }}` in a keyed row or a branch | `Declarations`, `RowState`, `BranchState` |
| `@component(args)` of the same file, without children, not generic or recursive, with no block of its own | `Components` |
| reactive text, `Attr`, `Attrs`, reading state or not | `Markers`, `StaticAttrs` |
| handlers of package `on` with constant options, `on.Window`, `on.Document`, `on.Event` | `Markers`, `Events` |
| `on.Mount`, `on.Visible`, `on.SizeChange`, `on.Interval`, `@Effect`, `Keep` | `Markers` |
| `Class`, `Style` | `Toggles` |
| `Bind`, `BindGroup`, on any field, on `details` and a contenteditable element | `Binds` |
| a page's view only (`docs/pageviews.md`): `{{ x := State(ctx, v) }}` at page level | `PageState` in `internal/coherence/pages` |
| a page's view only: a block in the page or in a component of the file it calls | `PageBlocks`, `ComponentBlocks` |
| a page's view only: a resource or procedure, read in `{{ }}`, an expression or a handler | `PageResources`, `PageProcedures` |
| a page's view only: the page's parameters of type string, int or []string | `PageParams` |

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
| a shard placed with `Component`, `Defer` or `Lazy` | places a shard |
| a form's `Attrs`, `Field`, `ErrorFor` | spreads a form's attributes |
| `ui.Head`, `ui.Scripts`, `ui.Styles` | calls ui.Head |
| `ui.Fail`, `ui.Redirect`, `ui.Moved`, `ui.NotFound` | calls ui.Fail: move the decision into a resource (cx.Fail, cx.Redirect) |
| `Derived`, `Ref`, `Query`, `LocalStorage`, `SessionStorage`, `Snapshot` declared inside | declares a derived value, an element reference, ... |
| an element reference's `.Attr()` | places an element reference |
| `State` inside a shard (also in a component the block calls), or in a row without a key | declares state inside a shard; ... in a row whose element has no data-templstack-key or id |
| a component of another package or file, with children, generic, recursive, or with a block of its own | calls X, a component of another package; ... |
| a component whose float product would need a conversion in its Go | calls X, which multiplies floating-point values: a block does not change the Go of a component |
| a value that is not state holding a struct with an exported field the block never reads | reads X, whose fields ... the block does not show; they would be written into the page: ... |
| a block inside `<svg>` or `<math>` (a `foreignObject`'s HTML content is fine) | is inside <svg>, whose markup the browser cannot render again there |
| `{! c }`, `{ children... }` | passes a templ.Component; renders { children... } |
| `<script>`, `<style>` in any case, `<!DOCTYPE>` | writes a <script> element; ... |
| `class={ ... }`, `style={ ... }` | writes class={ ... } (use `Class` and `Style`) |
| a computed attribute name, a spread of `templ.Attributes` or `Join` | computes an attribute name; spreads templ.Attributes |
| an attribute in templ's event, srcdoc, srcset or animation context | writes an attribute in the srcdoc context |
| `{{ }}` other than one declaration; `for` other than a range over a slice; an initial statement; a type switch; `fallthrough` | has a ... |
| `{ v }` of a type with a `String` or `Error` method, or another type | writes { v }, whose type T has no text the browser writes as fmt does |
| `BindAt`, `BindField`, `ConfirmLeave`, `on.Leave`, `on.Flash`, `on.Failure` | uses X |
| an expression the translator rejects | has an expression the browser cannot run: its message |

Inside a shard, a block that does not build keeps the shard's warning
(`docs/shards.md`), with the construct inserted before its hint.

## What reaches the browser

A block publishes two things:

- **Its code**, in the expression table of its file, which the browser loads
  as it loads any expression: the markup and the constants of its body, of
  every branch and of the components it calls, also of a branch the server
  did not show.
- **Its captures**, in its start comment: every value the body reads from
  outside the block, whole, also while the branch that reads it is closed
  or the rows that read it are filtered out. A struct read only through its
  fields travels as those fields (`user.Name` alone sends the name,
  `docs/expressions.md`); a slice is ranged whole, so it travels with every
  element.

A value in state (`todos.Get()` over `State`, `LocalStorage`, ...) is in the
page anyway, by your declaration. Any other value is your data, of which only
what the server rendered was public before. So a block stops, with a
warning, when a capture that is not state holds, at any depth, a struct with
an exported field the block never reads. Only a field selector reads a
field: `x.Field` (also through parentheses, indexes, range variables and
local aliases) in the block, in the components of the file it calls, and in
the bodies of the functions of the package it calls, followed through their
own calls; a function of another package reads nothing. A struct used whole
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
