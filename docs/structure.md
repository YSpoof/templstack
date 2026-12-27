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

The comment, alone on the line before the structure, makes it no block:
rendered once, with no comments and no warning. The mark holds across comments
and blank lines that follow it. Inside a block, also through a component, a
component value or children the block renders, it keeps the whole outer block on
the server, with a warning, on a universal page an error (class `static`): move
the marked structure out of the outer one to have that follow its state. An
unmarked block inside the stopped one that reads state becomes a block of its
own, and its code is public. A page's view (`docs/pageviews.md`)
renders a marked structure outside its blocks in place, so its markup is in the
view's code. Use it for a value meant to stay as it was when the page loaded, or
for a long list that needs no second render. A reason may follow on the same line
(`//templstack:static the plan's prices`). A misspelt mark before a
structure is an error of generation, with a reason or without: white space after the colon or
the slashes or before the colon (`//templstack: static`, `// templstack:static`),
punctuation other than `-` or `_` right after the word (`//templstack:static: reason`),
or a block comment; as written it marks nothing, and the block's code would be
public. Three slips pass without a word, and the block's code is public: the
mark without its colon (`//templstack static`), in another letter case
(`//Templstack:static`), or with `-`, `_`, a letter or a digit right after the
word (`//templstack:static-reason`, `//templstack:staticx`). Each is a
comment, so check the spelling. Before a structure that reads no state
it warns `templstack:static stands before a block that reads no state: the mark only keeps this markup out of the blocks that render this component`,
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
registered. On a block, `//templstack:static` keeps it and the blocks around
it on the server; a page's view still renders it (above, "Opt-out"). A mark on a component does not make a page that calls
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

A body holds what the browser can render again: markup, expressions, control
flow, component calls of the module and the framework's markers. Anything else
stops the block, with a warning, or an error inside a universal page. The
tables of both: `docs/structurebodies.md`.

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
