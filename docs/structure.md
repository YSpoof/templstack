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
state inside a block's `for` is part of the outer function, and the whole
block renders again. A function that panics (an index out of range) leaves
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

Every change renders the whole block again, morphs it and binds every row's
markers anew; per-row updates are not built. Measured on the test machine,
shared with other jobs, a render again of the same rows with two handlers per
row (`TestManyRowsCost` in `examples/structure`, median of 20):

| Rows | CPU 1x | CPU 4x |
| --- | --- | --- |
| 100 | 3.5 ms | 15.3 ms |
| 1000 | 43.5 ms | 165.6 ms |

Under heavier load the same runs took up to 64 ms and 263 ms for 1000 rows.

Fine for tens to a few hundred rows; for longer lists, filter on the server
with a shard, or opt out. Every block also adds its function to the file's
table, about three times the size of its template text.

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
- **Tests**: `uitest`'s `Clean()` strips the block comments; test a block's
  view by rendering the component with the values that interest you: the
  browser writes the same markup for the same values.

## Left out

| Left out | Instead |
| --- | --- |
| A nested structure as a block of its own (finer updates) | part of the outer block |
| Per-row bindings (bind only the rows that changed) | the whole region is bound again |
| The constructs that stop a block | rendered once, with the warning |
| A test helper for renders in the browser | test the view with values in Go; a browser test |
