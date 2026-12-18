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

Reads are explicit (`Get()`), as in Solid. An effect names the value it
watches, and its function is not tracked. `templstack generate` rewrites `Derived`,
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

A page or shard answer writes the value of each signal, derived value and form
its bindings capture once, however many markers capture it: the markers refer
to it (`[0]`, a form by its name), and one comment before the body's end tag
(at the end of a shard answer), `<!--ts= TOKEN {"s":[...],"f":[...],"m":[...],"r":[...]}-->`, holds
the value each had when the render first wrote it; `m` names the code modules
the markers' expressions are in, `r` holds the results of the resources the
render's browser reads. A `Set` later in the render
shows in the text rendered after it; the browser starts from the first value.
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
typed) is kept, not overwritten.
A link to the page, `ui.Go`, a redirect and a reload start from the server's
value; a reload drops the entry's record. `ui.RefreshPage` is the exception:
what the visitor entered into bound controls with an `id` stays
(`docs/refresh.md`). The stored value is the real one,
never an optimistic guess, and a write the focused field still holds back
(`Lazy`, `Debounce`) is made first; a kept element's own state and a form's
fields after a 422 answer are not stored unless bound to a snapshot signal.

Keys follow the rule of `Query`, in a key space of their own, declared once per
page, never inside a shard (pass the signal as an argument). A record holds the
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
`BindField(s, "Field")` a field of the struct a signal holds. See "Form
fields" in `docs/templates.md`.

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
  renders again while its call waits goes on (`docs/shards.md`, Updated in
  place): its layer ends after the answer it writes, so the page goes from
  the guess to the answer; an `Effect` function's run stops at the call
  there, and the value from before shows.
- The shard requests of that moment include a debounced shard waiting for its
  delay; a lazy shard that has not loaded is never waited for, nor is a
  request queued after the run ended. The wait lasts at most 30 seconds: a
  shard request that never answers does not keep the guess for ever.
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
`p := person.Get(); p.Name = "x"; person.Set(p)`. Structs and slices compare by
content, so `Set` of an equal value wakes nobody. `docs/expressions.md` has the
rules.

## Window and document events

```templ
<div { on.Window(on.KeyDown(func(e Event) { last.Set(e.Key()) }))... } { on.Window(on.PopState(func() { n.Set(0) }))... }>
	{ last.Get() }
</div>
<p { on.Document(on.VisibilityChange(func() { n.Set(n.Get() + 1) }))... } { on.Document(on.Click(func() { n.Set(0) }))... }></p>
```

(`internal/templgen/testdata/golden/windowevents`.) `on.Window(h)` and
`on.Document(h)` wrap one handler of package `on`, written inside the call,
and bind it to the window or the document instead of the element. Spread the
wrapper on any element: the listener lives exactly as long as that element's
part of the page. Navigation in place, a shard rendered again or a disposed
page removes it; the new content adds its own. Nothing leaks from one page to
the next. `on.Window(on.Event("app:refresh", h))` binds a custom event.

The events that fire only on the window or the document have functions too,
which work only inside the wrapper of their target:

| Target | Functions |
| --- | --- |
| `on.Window` | `AfterPrint`, `BeforePrint`, `HashChange`, `LanguageChange`, `Message`, `MessageError`, `Offline`, `Online`, `PageHide`, `PageReveal`, `PageShow`, `PageSwap`, `PopState`, `RejectionHandled`, `Storage`, `UnhandledRejection`, `Unload` |
| `on.Document` | `VisibilityChange`, `PrerenderingChange` |

An element event that bubbles (`on.KeyDown`, `on.Click`, `on.Scroll`, ...)
works in both wrappers. `on.Resize`, `on.Blur`, `on.Focus`, `on.Load` and
`on.Error` reach the window only, `on.SelectionChange` the document only. The
media events, `on.Invalid`, `on.Toggle`, `on.BeforeToggle`, `on.Close`, `on.Command`, `on.CueChange`, `on.ContextLost`,
`on.ContextRestored`, `on.Encrypted`, `on.WaitingForKey`,
`on.ContentVisibilityAutoStateChange`, `on.MouseEnter`, `on.MouseLeave`,
`on.PointerEnter` and `on.PointerLeave` do not bubble and reach neither. With
`on.Capture` every element event reaches both, in the capture phase on its
way down: `on.Document(on.Focus(f, on.Capture))` sees the focus of any
element. An event that
fires once while the page loads (`load`, `pageshow`, `pagereveal`) may have
fired before the handlers were bound, and navigation in place does not fire
it. Prefer `PageHide` to `Unload`, which browsers are phasing out.

In such a handler, `e.Key()` reads the event as for elements. `e.Value()` and
`e.Checked()` read the element a handler is on; a window or document handler
has none, so the generator refuses them. It refuses too (test data
`testdata/errors/windowevents`):

```
on.PopState binds popstate, which fires on the window, not on an element: write { on.Window(on.PopState(func() { ... }))... }
visibilitychange fires on the document, not on the window: write on.Document(on.VisibilityChange(func() { ... }))
resize fires on the window, not on the document: write on.Window(on.Resize(func() { ... }))
on.Play binds play, which fires only on elements and does not bubble, so it never reaches the window: spread { on.Play(func() { ... })... } on the element
on.Window takes one handler of package on, written inside it, as on.Window(on.KeyDown(func(e Event) { ... }))
e.Value() reads the element a handler is on, but a handler of on.Window listens on the window, which has no element to read; keep what it needs in state
event "popstate" is a standard event: use on.PopState
```

`beforeunload`, `DOMContentLoaded` and `readystatechange` have no handler
form. Unsaved input is guarded with `ConfirmLeave` instead, which also asks
before navigations in place (`docs/navigation.md`). The other two fire while the document loads,
before handlers are bound, and never after navigation in place:

```
event "beforeunload" has no handler form: its handler must act synchronously on the event object (preventDefault, returnValue), which a handler cannot reach; to keep unsaved input, spread { ConfirmLeave(dirty.Get(), "Discard your changes?")... } on the form instead
event "DOMContentLoaded" has no handler form: it fires once while the document loads, before handlers are bound, and never on a page reached by navigation in place, so a handler would not run; render the page's starting state on the server
```

## Handler options

Options after a handler's function (`on.Prevent`, `on.Keys`, `on.Outside`,
`on.NotEditable`, `on.Debounce`, ...), the options of `Bind`, and
`e.PreventDefault()` for a handler that prevents only sometimes:
`docs/handleroptions.md`.

## Shared handler functions

Two controls that do the same thing, such as a button and Enter in a field,
share one function of their component: a local variable set once to a
function literal (`examples/handler_options/app.templ`):

```templ
{{ draft := State(ctx, "") }}
{{ choice := State(ctx, "") }}
{{ choose := func() { choice.Set(draft.Get()); draft.Set("") } }}
<form class="share" action="/picked">
	<input type="text" class="draft" placeholder="Type, then Enter or Choose (shared function)" { Bind(draft)... } { on.KeyDown(choose, on.Keys("enter"), on.Prevent)... }/>
	<button type="button" class="choose" { on.Click(choose)... }>Choose</button>
	<span class="choice">{ choice.Get() }</span>
</form>
<ul class="rows">
	for _, id := range []string{"1", "2", "3"} {
		{{ pick := func() { choice.Set(id) } }}
		<li><button type="button" class="row" { on.Click(pick)... }>{ id }</button></li>
	}
</ul>
```

A handler gives the function by name, `on.Click(choose)`, with its own event
and options, or calls it in its own body, with logic of its own:
`on.KeyDown(func(e Event) { if e.Key() == "Enter" { e.PreventDefault(); choose() } })`.
`{{ var choose = func() { ... } }}` works the same. Handlers in a children
block (`@Card() { <button { on.Click(choose)... }> }`) may use the
functions of their component. A shared function may call package functions
and shared functions declared before it, and take and return values:
`{{ add := func(n int) int { ... } }}`, `last.Set(add(5))`.

Each handler that reaches a shared function carries its own copy of it,
translated under the handler's rules (`docs/expressions.md`, "Shared handler
functions"). What it reads from outside is read where each handler is
written, as for a literal written in place: in a loop, each pass declares
its own `pick` with its own `id`, and a variable assigned between two
handlers passes the value it has at each one. A name that means another
variable at the handler, declared again in a block between the function and
the handler, is refused: `in function choose: choice names another variable
at this handler; rename one of them`.

A shared function that calls a procedure or reads a stream waits, and so
does each call of it: `e.PreventDefault()` after such a call, or in a loop
that holds one, is refused, as after a procedure call. A nested function
literal of a handler may not call one that waits or sets an optimistic
value. A shared function that takes an `Event` is only given as a handler,
`on.KeyDown(submit)`; a call `submit(e)` is refused.

`Effect` functions may call shared functions too:
`@Effect(chosen.Get(), func(c string) { markSeen() })`. A value cannot:
`Text`, `Attr`, `Derived`, `Class`, `Style` and an `Effect`'s watched value
refuse a shared function (`label is a shared handler function: only handlers
may use it; a reactive value may call a package function instead`); they
call a package function with the values. Plain text `{ label() }` whose
function reads state renders once on the server, with a warning.

The function must keep its value: a component parameter, a call result, a
package variable, a variable assigned again, redeclared, assigned by `range`
or whose address is taken is refused at the handler's use. A handler marker
is not a value either: `on.Click(choose)` binds an element, and only a
spread on that element can bind it.

## Triggers

`on.Visible`, `on.SizeChange`, `on.Interval`, `on.Leave`, `on.Mount`,
`on.Flash` and `on.Failure` run a handler for something that is not an event
of the element, spread like handlers: `docs/triggers.md`.

## Element references

A handler acts on an element through `Ref(ctx)`, or on one of another shard
through `ElementByID(id)`: `docs/refs.md`.

## Seeing the page's state

```templ
import "github.com/yspoof/templstack/rx/debug"

@debug.Signals()
```

In development mode (`TEMPLSTACK_DEV=1`, as `templstack dev` runs the
application) `@debug.Signals()` renders
`<pre class="templstack-debug">`, which the browser fills with one line per
signal and derived value the page holds, in identity order, kept up to
date:

```
0 i = 2
1 t = "<b>x</b>"
1:0 [{Title:t,Done:b}] = [{Title: "write", Done: true}]
4 derived = 10
```

`ID TYPE = VALUE`: the identity (`INSTANCE:N` inside a shard), the type as
the wire writes it (`i`, `f`, `t`, `b`, `[...]`, `{...}`) or `derived`, and
the value as text, never as HTML, cut after 500 characters. A shard's new
signals, and values it redefines, appear within a second. Style it through the class. A page
signal that no binding captures never reaches the browser and is not listed;
every `State` made inside a shard reaches it, captured or not, and is listed.

Outside development mode it renders nothing, and the browser's code for it
(`debug.js`) is loaded only by a page that announces development mode, so
leaving `@debug.Signals()` in a template costs a production page nothing.

## Streams

`s.Each(args..., func(v V) { ... })` in a handler or an `Effect` function
reads a stream (`docs/server.md`): its function runs once per value, in order,
and the statements after `Each` run when the stream has ended. The function
is a function literal; like any nested literal it may not call a procedure
or a stream. `s.Pending()` and `s.Failed()` read its state like a
procedure's. A stream of a released page part, or one its policy replaces,
stops without a report.

## Events of the application

`Dispatch(name)` and `Dispatch(name, detail)` in a handler dispatch a custom
event that bubbles from the handler's element (from the window or the
document for a handler bound there). An element around it, or a window
handler, listens with `on.Event` and reads the detail with `e.Detail()`:

```templ
<ul { on.Event("todo:saved", func(e Event) { last.Set(e.Detail()) })... }>
	<li><button { on.Click(func() { Dispatch("todo:saved", t.Title) })... }>Save</button></li>
</ul>
```

The listeners have run when the handler's next statement runs. The name is a
constant holding `-`, `:` or `.`, not starting with `templstack:`, checked by
the generator; the detail is one
text of at most 256 bytes (more makes the handler fail there, reported in
the console: `templstack: handler REF failed Error: rx.Dispatch of NAME: a
detail over 256 bytes`). In an `on.Visible`, `on.Interval`, `on.Mount` or
`on.SizeChange` handler it dispatches from the trigger's element. In the
function of an `Effect` it dispatches from the element the `@Effect` stands
in, so a script of the page follows a value a stream sets without a
`data-*` attribute and a `MutationObserver`:

```templ
<main>
	@Effect(track.Get(), func(t string) { Dispatch("player:track", t) })
</main>
```

A page script listens with `document.addEventListener("player:track", ...)`:
the event bubbles to the document and the window. An effect whose event
makes a handler change the value it watches calls itself again: within one
update the run limit stops it after 100 runs with a console message. An
effect that waits (a procedure call) before it dispatches is not bounded at
all: each round comes in a later update, and the change is the handler's,
not the effect's own, so the slowdown of an effect that changes its own
value does not see it either. Two effects that wait and feed each other are
the same case. Compare in the handler before it sets. A procedure sends events with `cx.Emit` (`docs/server.md`).

`on.Event` takes the name as a literal, so components that listen to one name
all react to it: five dialogs sharing `app:close` all close. Give each component
its own name, or send a payload that the handler compares (`if e.Detail() ==
"orders" { ... }`).

`on.Event` also takes a server event declared with `ui.NewEvent`, which the
server sends from any goroutine over the page's live connection
(`docs/serverevents.md`). It arrives on the window only:
`on.Window(on.Event(toast, func(e Event) { msg.Set(e.Detail()) }))`; the
generator refuses it on an element or the document.

`e.Detail()` is the event's detail when it is a text, and the empty string
for an event without one and for any other detail: a custom event of another
script may carry an object, which never reaches a handler. The text is data:
`{ msg.Get() }` shows it escaped, never as markup.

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
declaration (`internal/templgen/testdata/staledecl`):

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
