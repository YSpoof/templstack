# Reactivity

For someone who knows Svelte or Solid, and templ. The server renders every
page. The browser keeps the text, attributes, classes and styles up to date
from signals. Structure (`if`, `for`) is rendered in the browser when it reads
state: see the last section. Write the code with `import . "github.com/yspoof/templstack/rx"`; see
`docs/templates.md` for the basics (state, reactive text, attributes, event
handlers). The examples here come from `examples/counter`, `toggles`, `effects`, `lists` and
`internal/templgen/testdata`.
One page to run: `examples/counter` (a derived value; `examples/README.md` lists the others).

| Idea | Svelte | Solid | Here |
| --- | --- | --- | --- |
| state | `$state(0)` | `createSignal(0)` | `State(ctx, 0)`, `Get()`, `Set(v)` |
| derived | `$derived(a * b)` | `createMemo(() => a() * b())` | `Derived(ctx, a.Get() * b.Get())` |
| effect | `$effect(() => ...)` | `createEffect(() => ...)` | `@Effect(value, func(v T) { ... })` |
| toggles | `class:on={c}`, `style:width` | `classList`, `style` | `Class(...)`, `Style(...)` |
| two-way | `bind:value` | none | `Bind(signal)` |
| server data | `query(fn)` (SvelteKit) | `createResource` | `res.Get(ctx, args...)`, `docs/resources.md` |

Reads are explicit (`Get()`), as in Solid. `Peek()` reads the same value
untracked (Solid's `untrack`, Svelte's `untrack`): in the browser it
subscribes nothing, and `templstack generate` counts it as no use of a key
of URL state, so `{{ shown := State(ctx, q.Peek()) }}` seeds from the
address without making `q` a render key (`docs/urlstate.md`, "Seeding from
the address without a render key"). Nothing shows a later change of a
peeked value unless you write it, with an `Effect` or a handler. `Peek`
stands in a `{{ }}` statement outside every block and in a function
literal; in markup and inside a block the generator refuses it. An effect
names the value it watches, and its function is not tracked. `templstack generate` rewrites `Derived`,
`Effect`, `Class` and `Style` into forms that tell the browser what to run;
plain `templ generate` leaves them unrewritten, and the render of an `Effect`,
`Class` or `Style` fails with a message that names `templstack generate`. An
unrewritten `Derived` does not fail: it renders as a constant that never
changes in the browser, which is what the generator leaves for a `Derived`
whose expression reads no state, with a warning. Errors and warnings have
the form `file.templ:line:column: message`; warnings follow `warning: `
(`cmd/templstack/generate_test.go`).

## State

```templ
{{ price := State(ctx, 2.5) }}
{{ qty := State(ctx, 4) }}
```

A signal belongs to one render. Its initial value is what the server renders;
the browser starts from the same value. A signal created by another render
(kept in a package variable or a cached component, say) cannot be used: the
render fails with `capture N is a signal created by another render; a signal
belongs to the render that created it, so create it in the template, not in a
package variable or a cached component`. This holds for `Bind`, `BindGroup`,
`Derived`, `Effect` and every reactive expression.

A navigation that changes a render key of the page renders it again and keeps
each `State` the framework can tell is the same `State`; the rest starts again
from its seed, as on a fresh load: see `docs/urlstate.md`, "The page's State
across a render key".

A page or shard answer writes the value of each signal, derived value and form
its bindings capture once, however many markers capture it: the markers refer
to it (`[0]`, a form by its name), and one comment before the body's end tag
(at the end of a shard answer), `<!--ts= TOKEN {"s":[...],"f":[...],"m":[...],"r":[...]}-->`, holds
the value each had when the render first wrote it; `m` names the code modules
the markers' expressions are in, `r` holds the results of the resources the
render's browser reads. A `Set` later in the render
shows in the text rendered after it; the browser starts from the first value
(`docs/expressions.md`, "Telling a later component while rendering").
The browser takes the comment out of the page as it binds it. Raw HTML of
your own that hides a `</body>` where only a parser quirk reads it (a bogus
comment such as `<!x </body>>`, CDATA in SVG, a script's escaped comment)
makes the page lose its table: it then binds nothing and the console says
so; escaped text cannot do this. Output rendered
through `ui.NewContext` (tests, static files) has no table: each marker carries
its captures, which the browser reads too. [`internal/render/table.go`,
`browser/signalTable.js`]

## URL state

URL state, a signal whose value lives in the page URL's query (`Query`,
`QueryFlag`), has its own page: `docs/urlstate.md`.

## Stored state

A signal whose value lives in the browser's `localStorage` or
`sessionStorage` (`LocalStorage`, `SessionStorage`) has its own page:
`docs/storedstate.md`.

## Resources

Data a server function returns, which a template reads with `res.Get(ctx,
args...)` and the browser follows as the arguments change, has its own
page: `docs/resources.md`.

## Snapshots

```templ
{{ draft := Snapshot(ctx, "draft", "") }}
<textarea { Bind(draft)... }></textarea>
```

`Snapshot(ctx, key, initial)` returns a signal like `State`, of any type the
codec carries, whose value is kept with the history entry. When the visitor
leaves the page, in place or by a document unload, its value is stored for the
entry in the tab's session storage; back or forward to that entry, shown in
place or loaded as a document, sets it again after the page is bound, as an
ordinary change (shards that take it render again, effects that watch it run:
an effect that saves a draft sends the restored value again). After a document
load the server's value shows first: the restore waits until navigation runs,
once the page list has loaded, and a value that changed meanwhile (the visitor
typed) is kept, not overwritten. Back or forward in place sets every snapshot
on screen, a layout's too, which the page left may have changed, to what a
document load of the entry would show: the record's value, or the initial
value where the record does not name the key (no record: longer than the
bound, dropped as the oldest, of another visitor, or a page a shared cache
may keep, which has no visitor to keep one for). A record names every
snapshot bound when its page was left, at its initial value too.
A link to the page, `ui.Go`, a redirect and a reload start from the server's
value; a reload drops the entry's record. So does a write of a render key
that moves the page (a button's `Set`, a picker: `docs/urlstatewrites.md`): the new
page's snapshots start from what it renders, and the entry's record becomes
that page's; a render while the visitor types keeps a snapshot only where the
new page renders it with the same value. `ui.RefreshPage` is the exception:
what the visitor entered into bound controls with an `id` stays
(`docs/refresh.md`). The stored value is the real one,
never an optimistic guess, and a write the focused field still holds back
(`Lazy`, `Debounce`) is made first; a kept element's own state and a form's
fields after a 422 answer are not stored unless bound to a snapshot signal.

Keys follow the rule of `Query`, in a key space of their own, declared once per
page, never inside a shard (pass the signal as an argument). A layout and the
pages under it share a key through one handle, `var Draft =
rx.NewSnapshotState("draft", "")` and `{{ d := Draft.Use(ctx) }}` in each: one
signal, stored and restored by its key, as a handle of URL state is
(`docs/urlstate.md`, "One key for a layout and its pages"). A snapshot the
layout holds, shared or its own, keeps its value across a navigation in place
to a new entry: the new page shows the layout's value, whether the server or
its view rendered it with the initial one; back and forward set each to the
entry's record, or to its initial value without one; a reload starts from the
server's value, layout and page alike.
A record holds the
build: a deploy, and every rebuild of the program, drops all snapshots. Records
are bounded: 65 536 characters each, 50 per tab, the oldest dropped first;
without session storage, or once it refuses a write (reported once), they
live in memory for the document's life; a page without snapshots never writes
to the storage. Records
belong to the visitor of the page that stored them: after a sign-out or a
sign-in nothing comes back (`docs/security.md`, which also covers sessions
kept by a cookie of the application's own). Never keep a password or a secret
in a snapshot (`docs/security.md`).

## Derived values

```templ
{{ total := Derived(ctx, price.Get() * float64(qty.Get())) }}
<strong class="product">{ total.Get() }</strong>
```

`Derived(ctx, expr)` returns a `Computed[T]`. Declare it as you declare a
signal, in a `{{ }}` statement of a component, with the component's `ctx`. The
expression follows the vocabulary of `docs/expressions.md`. `Get()` reads it,
and nothing can write it: an assignment is rejected. On the server the
expression runs once, where it is declared, and gives the first render: the
resources it reads are read then, whether or not anything shows the value,
and are among a page view's reads (`docs/pageviews.md`). In the browser it is computed
at most once per change of what it reads, only while something reads it, and
a result equal to the last one notifies nobody. A derived value may read other
derived values and hold a struct or a slice:

```templ
{{ count := Derived(ctx, len(todos.Get())) }}
```

An expression that reads no state never changes. It stays a constant, and the
generator warns:

```
warning: this derived value reads no state, so it never changes; it stays a constant
```

(`internal/templgen/testdata/golden/reactivity/dot.templ`:
`{{ fixed := Derived(ctx, start * 2) }}`).

## Effects

```templ
@Effect(qty.Get(), func(q int) { changes.Set(changes.Get() + 1) })
```

`@Effect(value, apply)` calls `apply` in the browser each time `value`
changes. Only `value` is tracked: a signal read inside `apply` does not make
the effect run again. `apply` does not run when the page starts, because the
server rendered the page from the same state, and never on the server. Changes
made together lead to one call with the latest value, and a value equal to the
last one calls nothing. `apply` may set signals and call procedures; while a
call waits for the server the same effect is not called again, and changes
meanwhile collapse into one more call afterwards. An effect renders nothing.

An effect runs only when its value changes. A slider that follows a stream
and lets the visitor seek: the thumb follows `pos`, which a stream sets,
unless the visitor holds it; on release the handler asks to seek, then puts
the thumb where the stream is, whatever the answer. A refused seek leaves
`pos` unchanged, so the effect would not move the thumb back, and a value
that came while the thumb was held was skipped: the last statement covers
both.

```templ
{{ pos := State(ctx, 0) }}   // set by a stream: position.Each(func(p int) { pos.Set(p) })
{{ thumb := State(ctx, 0) }}
{{ held := State(ctx, false) }}
@Effect(pos.Get(), func(p int) {
	if !held.Get() {
		thumb.Set(p)
	}
})
<input type="range" min="0" max="300" { Bind(thumb)... }
	{ on.PointerDown(func() { held.Set(true) })... }
	{ on.Change(func() { seek.Call(thumb.Get()); held.Set(false); thumb.Set(pos.Get()) })... }/>
```

Because `apply` does not run at start, a dialog that an effect opens when a
flag is set (`docs/refs.md`) stays closed when the page renders with the
flag already set: open it then with `on.Mount` on the dialog,
`on.Mount(func() { if open.Get() { dialog.ShowModal() } })`.

An effect that a render makes (a page, a shard's answer) starts from the value
that render shows and runs on later changes in the browser. It does not run
because a shard rendered again with another value. To act when the server
renders a state, put `on.Mount` on an element that exists only in that state.

The same holds for a row of a block's `for` whose data changed: the row is bound
anew, its `State` stays, and its effect starts from the value it computes now, so
the change of the data alone does not call `apply`. A signal the effect reads
that changed in the same update still calls it, once, with the new row's data.
A value that must follow the row's data is therefore not a `State` that an
effect sets: write the expression where the row shows it, with a handler that
writes the source:

```templ
<input type="radio" name={ p.ID } value="a" checked?={ choiceOf(p, picks.Get()) == "a" }
	{ on.Change(func() { picks.Set(withChoice(picks.Get(), p.ID, "a")) })... }/>
```

Do not declare that value with `Derived` in the row: each render of the block
makes a new one, so the row counts as changed and is bound anew at every
render, which restarts its `on.Interval` and `on.Visible`.

Where the call owed to a row bound anew is still lost, or made by the data
alone: a row whose element is replaced instead of kept; a conditional text
before the `@Effect` that shifts its place (put the effect first in the keyed
element); rows without keys that shift; one component called twice behind a
condition; a signal set and set back in the update that changes the row's
data.

When a keyed row that the browser renders one by one
([structure](structure.md#rows-rendered-one-by-one)) is bound anew, an `apply`
of it that is awaiting (a procedure call, a stream, `ui.CopyText`, a resource)
runs to its end, with the data it started with, as a handler does: nothing is
called or requested again for it, a stream goes on, and its `ui.After` timers,
pending or started later, run. A call owed meanwhile waits for that end, so an
open stream holds it back until the stream ends, as in an effect outside a row.
When the row is gone (removed, or its block, shard or page part released), the
`apply` stops at that await without an error report, and its stream and timers
end.

Everywhere else in a block a render that binds the effect anew stops its
`apply` in the same way: outside rows (a panel of a `switch` that closes), and
in rows without keys or whose keys repeat, also when the row stays. So it does
in a keyed row whose element is replaced, whose `@Effect` a conditional text
before it shifts, or whose markup the parser moves (a `<tr>` without its
`<tbody>`). A closed panel's stream is aborted, but a procedure call it awaits
is not: the first call of the panel shown in its place waits for that answer (30
seconds at most by default, `docs/timelimits.md`).

The rows of these loops are not rendered one by one, keyed or not, so a render
of the block stops the `apply` of each, unless the loop stands inside a keyed
row that is (below):

- a row that is not one element, or one call without children of a component
  of the package whose body is one element: two elements, text beside the
  element, an `if` around it (`{{ }}` declarations before it are fine);
- a row after which templ writes a space: an inline one (`<a>`, `<span>`,
  `<button>`) when text or something inline follows the loop, a component call
  when text follows it;
- a loop in a component that the block calls, in the children it gives to a
  call, or inside another `for`;
- a `for` that does not range over a slice: over an int, with a condition, or
  with three clauses.

Inside one keyed row an effect is still found by its place, so an `apply` may
go on for another one:

- Two branches with the same component in the same element
  (`if p.Done { @Note("a") } else { @Note("b") }`): when the branch flips, the
  closed one's timer still fires, and its open stream goes on and holds back
  the other's call. Give the branches different elements or components.
- A `for` without keys inside the keyed row: its effects belong to the outer
  row. When the first of two inner rows is removed, its `apply` goes on and the
  one of the second stops. Key the inner rows.

Within one update (`browser/reactive.js`): all texts, attributes, toggles and
fields are current before any function runs. Functions run in document order.
What a function changes is applied before the next runs, and an effect whose
function has not run yet runs once, with the latest value. A function that keeps
changing its own watched value is slowed, not stopped: after its own changes
have caused 100 runs in a row, the effect runs at most once per second and one
console message says so, until a run makes no such change. The last value is
always handled. A change is the function's own only when a write of its function
changed the watched value (a write that leaves it unchanged never counts); an
effect that writes other state (a status text around an awaited save) is never
slowed, nor is an autosave fed by typing. While an asynchronous function is under way, changes collect into one
more call with the latest value; one under way after 30 seconds is reported
once in the console (`browser/runtime.js`).

Inside `<textarea>` and `<title>`, an effect that a component renders is left
out; the server logs it once per marker, at run time, with its reference:
`rx: inside <textarea> or <title>, effect left out; it does not update` (for a
text, `reactive text written as plain text`; `rx/ref/forms.go`).

The generator refuses (test data `testdata/errors/effect`):

```
this effect can never run: its value reads no state
the function of Effect has to be a function literal, func(v T) { ... }
an effect cannot stand inside <textarea>, whose content the browser shows as text, comments included
```

## Class and style toggles

```templ
<span { Class("toggled", "on", highlight.Get())... } { Style("", "font-weight", If(highlight.Get(), "bold", ""))... }>toggled</span>
```

`{ Class(static, name, condition, ...)... }` renders the element's whole
`class` attribute: the static classes, then each name whose condition is true.
In the browser each condition adds or removes only its own name. Classes added
by other code stay. `{ Style(static, property, value, ...)... }` does the same
for `style`: static declarations, then each property with its value. A property
with an empty value is left out. More than one pair is allowed
(`testdata/golden/reactivity/dot.templ`):

```templ
<div { Class("card", "big", total.Get() > 10, "first", start == 0)... } { Style("color: red", "width", If(qty.Get() > 3, "50%", "10%"), "--fixed", "1px")... }></div>
```

A condition or value that reads no state is rendered once and never changes.
The static part and every name must be constants, because the generator checks
them. A class name may be any printable ASCII text without space, `"`, `'`,
the backtick, `\` and `<`, so Tailwind's variants and arbitrary values can be
toggled: `2xl:flex`, `data-[state=open]:block`, `bg-[#fff]`,
`w-[calc(100%-1rem)]`, `!p-4`, `*:p-2`, `@md:flex`, `[&>p]:mt-2`
(`docs/styles.md`). The generator prints:

```
the static part of Class has to be a constant of type string, such as "card"
the class name has to be a constant of type string, such as "active"
the static classes have to be distinct class names separated by single spaces; a class name is printable ASCII without space, quotes, backtick, backslash and <
"a<" is not a valid class name: a class name is printable ASCII without space, quotes, backtick, backslash and <
"active" is given twice in this Class
this value has type int; Style takes a string
Class takes its static part, then pairs of a name and a value
<p> has a class attribute of its own next to Class, which renders the whole attribute; put its content in the static part of Class
<p> has a second Class; one Class takes every class toggle of an element
static declaration "background: url(x.png)" is not name: value with a lower-case or custom (--) property name and a value of letters, digits, space and . % # + _ - ( ) , with balanced parentheses, without url(
"backgroundColor" is not a valid property name: a property name holds lower-case letters, digits and hyphens and starts with a letter; a custom property is -- then letters of either case, digits, hyphens and underscores
attribute style: a reactive style is written with Style, which checks each value
```

(`internal/templgen/testdata/errors/toggles`; `Style` has the same messages for
its own rules, such as `"width" is given twice in this Style`.) Class names are
ASCII. Property names are lower case. A custom property is `--` then ASCII
letters of either case, digits, `-` and `_`, written and set as given: custom
properties are case-sensitive, so `--cardId` and `--cardid` are two. A
vendor prefix with one hyphen (`-webkit-...`) is refused.

`Class` and `Style` work only as a direct spread on an element, `<div { Class(...)... }>`.
`Attr("class", ...)` and `Attr("style", ...)` are refused. Held in a variable,
or passed to a component, they are errors too (`testdata/errors/toggleplaces`):

```
attribute class: a reactive class is written with Class, which toggles each name and owns the attribute
Class can only be spread directly into an element, as <div { Class(...)... }>
Style can only be spread directly into an element, as <div { Style(...)... }>
```

### Limits on reactive style values

A value that follows state may be empty, or hold only letters, digits, space
and `. % # + _ -`, at most 200 bytes. A width in percent is
`Format(pct.Get()) + "%"` (`internal/transpile/testdata/api/state.go`). No parentheses, so no `url(...)`,
`rgb(...)`, `calc(...)` or `var(...)`; no quotes, semicolons, commas or
slashes. The static part may hold `( ) ,` (`rgb(1, 2, 3)`), its parentheses balanced, but never `url(`.
Why: a reactive value comes from data. A function such as `url()` could make
the browser fetch from an address someone chose, and a quote or semicolon could
end the declaration.

A value that breaks the rule is not written. The server leaves the property out
and logs its name, never the value. The browser keeps the style as it was and
reports in the console, without the value.

Warning: the rule does not make every value harmless. `0 0 0 9999px red` is a
valid simple value. A template that binds data a visitor influences to
`box-shadow`, `outline` or `border`, or to a custom property the stylesheet uses
there, lets that data cover the page. No script can be reached, but the page can
be hidden or imitated. Bind such properties only to values you choose.

### Style under a strict policy

A content security policy with `style-src 'self'` and no `style-src-attr
'unsafe-inline'` makes the browser ignore every `style` attribute of the
markup, and blocks a script's `setAttribute("style", ...)`; writes through
the element's style object (`el.style`) stay allowed. `Style` works under it
this way:

- The server still writes the whole `style` attribute, in its own form
  (`name:value;` per declaration, static ones first): the first paint where
  the policy allows it, and the page without JavaScript.
- The runtime uses the style object only for an element with a `Style`
  marker of the page's token, that is a `Style` with at least one pair: when
  the page binds and that object holds nothing (the browser ignored the
  attribute), each declaration of the attribute is set with `setProperty`,
  static ones included. Text that is not in the server's form is left alone.
  Where the browser applied the attribute nothing is written at bind.
- A change sets its property; a value that becomes empty removes it and
  brings back the static declaration of that property or its shorthand, so
  the element shows what the server would render for the same state
  (`Style("color: red", "color", c.Get())` is red while `c` is empty). A
  value the browser reads back in another form (`#ff0000` as `rgb(255, 0,
  0)`) is written again on each change, with the same result.
- Under the policy the element is unstyled from the first paint until the
  page is bound: keep what must hold at first paint (`position`, sizes) in a
  class of your stylesheet. A `Style` without pairs writes no marker: its
  attribute stays blocked, as any static `style` attribute.
- A `style` attribute of your own beside `Style` is still refused by the
  generator.
- A shard answer that changes the `style` of a kept element with a `Style`
  marker sets its declarations through the style object, and the attribute
  keeps its old text; any other kept element gets the attribute written,
  which the policy blocks, as on a first load.

The same holds where the browser renders the markup: the rows of a block
(`docs/structure.md`) carry `Style` markers of the page's token, so their
`Style` elements get their declarations at bind and through the style object
after; a style attribute of a row's own is blocked. Across a page swap
(`docs/layouts.md`) a layout's `Style` element keeps its binding, the new
region's elements bind with the answer's token, and a layout's shard brought
in line with the new page takes its style through the style object too.

The browser reports one violation per `style` attribute it ignores while it
parses the page (`style-src-attr`, from the document) or the markup of a
block, `Style` elements' included, and one for each attribute the runtime
writes on an element without a marker; a `Style` element's writes report
none. The server writes no `style` attribute for a `Style` without static
declarations whose values are all empty, so such an element reports nothing at
parse, and neither does the value a handler or an `Effect` sets later. For a
page under a strict policy that counts violations, write the form "empty at
render, set by a handler or an `Effect`": a value already at render costs one
violation per element, as every `style` attribute does. The policy itself is tested in Chrome only
(`browser/e2e/callsthree_e2e_test.go`, `blockpolicy_e2e_test.go`); the Node
tests use a fake that empties the style object
(`runtime.blockstyle.test.mjs`, `navigate.regionStyle.test.mjs`).

## Two-way bindings

`{ Bind(signal)... }` binds a text input, textarea, select, checkbox, number or
range input to a signal, `BindGroup` a radio button, `BindAt(rows, key,
"Field")` a field of the row of a slice signal that has the key, and
`BindField(s, "Field")` a field of the struct a signal holds. A component
generic over the row, `RowField[R any](rows Signal[[]R], key int, field
string)`, binds rows of any type, checked at each call. See "Form
fields" in `docs/bindings.md`; on a select the binding marks the option that
holds the value, and an empty textarea gets the value as its content ("A
bound select or textarea" there).

## Procedure state

```templ
<button class="ask" { on.Click(func() { answer.Set(ask.Call(qty.Get())) })... } disabled?={ ask.Pending() }>Ask the server</button>
<span class="failed">{ ask.Failed() }</span>
```

`ask.Pending()` is true in the browser while a call is under way, and
`ask.Failed()` is a short text for the most recent failed call (`docs/server.md`).
On the server they are `false` and empty. They may be read in any reactive
expression, also outside a handler.

A procedure declared with a policy (`ui.Drop`, `ui.Latest`, `ui.Queue`;
`docs/server.md`) keeps `Pending()` true while a call is under way or waiting
in its queue, and through a replacement under `ui.Latest`. A handler whose
call is dropped or replaced stops at the `Call` without an error report,
which a disabled button would otherwise need: `disabled?={ pay.Pending() }`
still shows the state, and `ui.Drop` also covers the second click that comes
before the page updates. The statements before the `Call` have run all
the same: a handler that sets the row to save and then calls a `ui.Drop`
procedure leaves the second click's row in the signals while the first call
goes on. Write such state after the call, or skip the handler with `if
!save.Pending() { ... }` around it.

A shard variable has the same two methods for its requests:
`results.Pending()` while a render of it is queued or under way, and
`results.Failed()` for the last failed one, shared by every instance of the
shard on the page (`docs/shards.md`). Like procedure state, both count as state:
a plain `if results.Pending()` follows them in the browser (`docs/structure.md`).

## Optimistic values

```go
var toggle = ui.NewProc1("todos.toggle", toggleFn, ui.Queue) // toggles reach the server in order
```

```templ
<input type="checkbox" checked?={ item.Done.Get() } { on.Click(func() {
	item.Done.SetOptimistic(!item.Done.Get())
	item.Done.Set(toggle.Call(item.ID))
})... }/>
```

`x.SetOptimistic(v)` shows `v` for `x` at once, as a layer over the signal's
value, which it does not change. Every reader in the browser sees the layer:
texts, attributes, toggles, derived values, effects, two-way bindings, `Get`
in handlers (two quick clicks of `n.SetOptimistic(n.Get() + 1)` show two
more) and the leave guard. Shard requests never do (`docs/shards.md`).

The layer belongs to that run of the handler: one invocation of an event
handler or a trigger, one execution of an `Effect` function. It ends when the
run has ended and the shard requests pending at that moment have ended; then
the signal's value shows: the result the handler wrote with `Set`, the value a
shard render brought, or, after a failed call, the value it had before. So
the page goes from the guess to the answer, and to the shards a call
refreshed, without showing the old value in between. The requests of the
shards a procedure declares with `ui.Refreshes` ride with the call and are
pending too: the layer ends once the content its answer carried is shown
(`docs/singleflight.md`). A `Set` during a layer
writes the value under it, shown when the layers end.

- The run ends when the handler returns, or stops at a call that failed, was
  redirected (after the destination is shown), or was dropped or replaced by
  its policy: a dropped click's guess goes, the run whose call goes on keeps
  its own. A run that reads a stream ends when `Each` returns; values the
  stream writes to the layered signal show only then. A handler whose shard
  renders again while its call waits goes on (`docs/shardstate.md`, Updated in
  place): its layer ends after the answer it writes, so the page goes from
  the guess to the answer; an `Effect` function's run stops at the call
  there, and the value from before shows.
- The shard requests of that moment include a debounced shard waiting for its
  delay; a lazy shard that has not loaded is never waited for, nor is a
  request queued after the run ended. The wait lasts at most 30 seconds: a
  shard request that never answers does not keep the guess for ever, and a
  call that never answers fails at its [time limit](timelimits.md).
- Overlapping runs each keep their own layer; the newest shows, and a run that
  ends removes only its own.
- Under the default policy `ui.Overlap` two calls are under way at once and
  their answers may arrive in either order: the handler that writes last wins,
  which may be the older answer, and the page then ends on a state the server
  no longer has. A toggle wants `ui.Queue`: each click flips what the one
  before it left, so every call must run, in order, and each answer arrives
  after the previous one. `ui.Latest` fits a call that sets a value (a
  rename, a filter), where the last click alone matters; for a toggle it
  aborts calls the server may already have run, and their flips still
  count.
- The visitor typing into a field bound to the signal ends its layers; with
  `Lazy` or `Debounce`, when the field writes the signal. A click on a bound
  checkbox or radio ends them once it is not cancelled; a cancelled click
  changes nothing.
- An effect that saves the signal to the server sees the guess: do not layer a
  signal such an effect saves. Likewise `Get` in a handler returns the guess,
  so `done.Get()` passed to a call after `SetOptimistic` sends it; pass the
  value you computed.
- Layers end with their page, also when it is shown again from the
  back-forward cache.

`SetOptimistic` is a statement of the handler's or `Effect` function's own
function literal, not of a nested one; elsewhere the generator refuses it. On
the server it panics.

## Structs and slices in state

```templ
{{ todos := State(ctx, []todo{{Title: "write", Done: true}}) }}
<button class="add" { on.Click(func() { todos.Set(Append(todos.Get(), todo{Title: "test", Done: false})) })... }>Add a todo</button>
```

(`todo` is a struct with exported fields, in `reactivity.go`.) A value is never
changed in place: `s[0] = x` and `append` are rejected. `Append(s, v...)`,
`With(s, i, v)` and `Without(s, i)` return a new slice that shares nothing with
the old one, and `Set` stores it. A struct field is changed in a copy:
`p := person.Get(); p.Name = "x"; person.Set(p)`. Go code on the server keeps
the rule too: change a value with `Set`, never the slice a signal holds in
place, since the page's table carries the value as its first use captured it.
Structs and slices compare by
content, so `Set` of an equal value wakes nobody. `docs/expressions.md` has the
rules.

## Events, handlers and streams

Window and document events, handler options, shared handler functions,
triggers, element references, streams and the events of the application:
`docs/handlers.md`. The page's state while developing (`@debug.Signals()`):
`docs/dev.md`.

## Structure that follows state

`if`, `for` and `switch` whose header reads state are rendered again in the
browser whenever that state changes, with no request (`docs/structure.md`):

```templ
if open.Get() {
	<section>...</section>
}
```

A structure whose body the browser cannot render (a shard placed in it, a
`<script>`, `style={ ... }`) is rendered once on the server, and the generator
warns at its header with the construct that stops it (`golden/plainstate`):

```
warning: reads state but is rendered once on the server; the browser cannot render it again because its body writes style={ ... }, which is removed: write { Style("STATIC", "property", value)... } (reactive or not), a constant style="…", or a class (at state.templ:11:6); to render it again when the state changes, make the component a shard with ui.NewShard1 (or NewShard0 to NewShard3) and pass the signal as its argument
```

Inside a shard, structure that reads a signal argument is current after every
render again; reading state created inside the shard, a derived value or
procedure state makes a block too (`docs/shards.md`). Outside a block,
`class={ ... }` and `style={ ... }` that read state warn:

```
warning: reads state but is rendered once on the server; class does not follow state, write it with { Class(static, name, condition)... }
```

`//templstack:static` before a structure keeps it rendered once
(`docs/structure.md`, Opt-out).

A `{{ x := … }}` outside every block runs once per render, so a value it
declares from state (`{{ n := count.Get() }}`, `{{ label := If(open.Get(), "a",
"b") }}`, or `{{ m := n + 1 }}` after it) is the first render's. Read in markup
rendered once, or given to a component there, that is how to keep the first
value. Read in a block or a binding the browser renders again, it would show
the first value beside the current state, so the generator warns at the
declaration (`internal/templgen/testdata/staledecl`). It is not said for a page
marked `csr=false`, nor for an unexported component only such pages show: the
browser renders nothing again there.

```
warning: n is declared from count.Get(), which is state: where the browser renders n again it keeps the first render's value and does not follow count.Get(); read count.Get() where n is used, or declare n inside the block that uses it
```

Either form follows the state: read it where it is used, `if open.Get() { <p>{
count.Get() }</p> }`, or declare the value inside the block, which computes it
again at each render, `if open.Get() { {{ n := count.Get() }} <p>{ n }</p> }`.
A signal or a derived value declared outside (`{{ d := Derived(ctx,
count.Get()*2) }}`) is state itself and follows wherever it is read. Nothing
warns where the value only seeds a signal, `{{ s := State(ctx, n) }}`, also
through a component of the module that does nothing else with the parameter,
nor in a block that stops, which renders on the server alone: a block that
calls a component of another module, or a method, stops, so nothing is stale
there.

What a block keeps of what a script of yours set when it renders again
(`Keep`), and the event that tells a script that content appeared or changed
(`templstack:content`): `docs/scripts.md`.
