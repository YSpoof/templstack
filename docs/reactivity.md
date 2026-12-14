# Reactivity

For someone who knows Svelte or Solid, and templ. The server renders every
page. The browser keeps the text, attributes, classes and styles up to date
from signals. Structure (`if`, `for`) is not rendered in the browser: see the
last section. Write the code with `import . "github.com/yspoof/templstack/rx"`; see
`docs/templates.md` for the basics (state, reactive text, attributes, event
handlers). The examples here come from `examples/counter`, `toggles`, `effects`, `lists`, `refs` and
`internal/templgen/testdata`.
One page to run: `examples/counter` (a derived value; `examples/README.md` lists the others).

| Idea | Svelte | Solid | Here |
| --- | --- | --- | --- |
| state | `$state(0)` | `createSignal(0)` | `State(ctx, 0)`, `Get()`, `Set(v)` |
| derived | `$derived(a * b)` | `createMemo(() => a() * b())` | `Derived(ctx, a.Get() * b.Get())` |
| effect | `$effect(() => ...)` | `createEffect(() => ...)` | `@Effect(value, func(v T) { ... })` |
| toggles | `class:on={c}`, `style:width` | `classList`, `style` | `Class(...)`, `Style(...)` |
| two-way | `bind:value` | none | `Bind(signal)` |

Reads are explicit (`Get()`), as in Solid. An effect names the value it
watches, and its function is not tracked. `templstack generate` rewrites `Derived`,
`Effect`, `Class` and `Style` into forms that tell the browser what to run;
plain `templ generate` leaves them unrewritten, and the render fails with a
message that names `templstack generate`. Errors and warnings have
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
(at the end of a shard answer), `<!--ts= TOKEN {"s":[...],"f":[...]}-->`, holds
the value each had when the render first wrote it. A `Set` later in the render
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

```templ
{{ q := Query(ctx, "q", "") }}
{{ page := Query(ctx, "page", 1) }}
<input type="search" { Bind(q)... }/>
@results.Component(q, page)
```

`Query(ctx, key, initial)` returns a signal like `State`, of type `int`,
`float64`, `string` or `bool`, whose value lives in the page URL's query under
`key`. The server starts it from the page request's URL when exactly one pair
carries the key and its value is in the type's text form (an `int` or a
`float64` as the browser writes it: `5`, `1.5`, `-0`, `NaN`; a `bool` as `true`
or `false`; at most 1024 bytes); anything else (absent, repeated, malformed,
`05`, `1.50`) gives `initial`, never an error page. So a reload, a shared link
and a visitor without JavaScript get the state the URL names.

A change is written back to the address bar 300 ms after the last one, and at
least a second after the previous write (browsers limit how often a page may
replace its address),
replacing the current history entry, never adding one: the key's pair is set
where it was or appended, and removed when the value equals `initial`; other
pairs and the fragment stay. A field bound with `Bind(q, Debounce(...))` writes
the signal after its own delay, and the 300 ms start then. The address gets
the signal's value, never an optimistic guess (`SetOptimistic`): a guess taken
back writes nothing. A waiting write is
made at once when a navigation starts or the page is hidden, and dropped by
back or forward; while a navigation is under way nothing is written, and a
change made meanwhile is written if the page stays. A link, a GET form, `ui.Go` or `ui.Replace` to the page on
screen that changes only its URL-state keys adds an entry (or replaces it) and
sets the signals without a fetch, a pending mark or the leave guard's question;
back and forward between such entries set them again at the entry's scroll
position (`docs/navigation.md`).

A key is an ASCII letter, then ASCII letters, digits, `-`, `_` and `.`, at most
32 bytes, a constant, declared once per page. URL state belongs to the page
render: `Query` inside a shard fails (`Query declares URL state ... inside
shard instance ...; declare it in the page and pass the signal as an
argument`); pass the signal to the shard instead, which then renders again when
it changes. Structure outside shards that reads it stays as rendered, as for
any state: a page whose title depends on the value declares it with `State`
and links normally.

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
value; a reload drops the entry's record. The stored value is the real one,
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
expression runs once and gives the first render. In the browser it is computed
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
static declaration "background: url(x.png)" is not name: value with a lower-case property name and a value of letters, digits, space and . % # + _ - ( ) , without url(
"backgroundColor" is not a valid property name: a property name holds lower-case letters, digits and hyphens, starts with a letter, and may start with -- for a custom property
attribute style: a reactive style is written with Style, which checks each value
```

(`internal/templgen/testdata/errors/toggles`; `Style` has the same messages for
its own rules, such as `"width" is given twice in this Style`.) Class names are
ASCII. Property names are lower case, with `--` for a custom property. A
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
slashes. The static part may hold `( ) ,` (`rgb(1, 2, 3)`) but never `url(`.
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

## Two-way bindings

`{ Bind(signal)... }` binds a text input, textarea, select, checkbox, number or
range input to a signal, `BindGroup` a radio button, and `BindAt(rows, key,
"Field")` a field of the row of a slice signal that has the key. See "Form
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
before the page updates.

A shard variable has the same two methods for its requests:
`results.Pending()` while a render of it is queued or under way, and
`results.Failed()` for the last failed one, shared by every instance of the
shard on the page (`docs/shards.md`). Like procedure state, both count as state
for the generator's warnings: a plain `if results.Pending()` is rendered once.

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
refreshed, without showing the old value in between. A `Set` during a layer
writes the value under it, shown when the layers end.

- The run ends when the handler returns, or stops at a call that failed, was
  redirected (after the destination is shown), or was dropped or replaced by
  its policy: a dropped click's guess goes, the run whose call goes on keeps
  its own. A run that reads a stream ends when `Each` returns; values the
  stream writes to the layered signal show only then.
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

```templ
<form { on.Submit(func() { n.Set(n.Get() + 1) }, on.Prevent)... }>
	<input type="search" { Bind(q, Debounce(wait))... } { on.KeyDown(func(e Event) { q.Set(e.Key()) }, on.Keys("enter", "shift"), on.Prevent, on.Stop)... }/>
</form>
<div { on.Click(func() { open.Set(false) }, on.Once, (on.Outside), on.Throttle(time.Second))... }></div>
<p { on.Window(on.KeyDown(func() { open.Set(false) }, on.Keys("escape"))) ... } { on.Document(on.Scroll(func() { n.Set(1) }, on.Passive, on.Debounce(100*time.Millisecond)))... }></p>
```

(`internal/templgen/testdata/golden/handleroptions`.) Options follow a
handler's function, in any order, each at most once:

| Option | Effect |
| --- | --- |
| `on.Prevent` | `preventDefault()`: a form's submit without the reload; every time (to decide in the handler, see Preventing only sometimes) |
| `on.Stop` | `stopPropagation()` |
| `on.Once` | removes the listener after the first event that passes the filters; a shard rendered again binds a kept element anew, so it listens once more after it (also `on.Visible` with `on.Once`; `on.Mount` runs once per element) |
| `on.Self` | only an event whose target is the element itself (a backdrop) |
| `on.Capture` | listens in the capture phase |
| `on.Passive` | a passive listener, for `wheel` and `touchmove` |
| `on.Outside` | an event of that type outside the element, while it is in the page and shown |
| `on.Debounce(d)` | runs `d` after the last event, with that event |
| `on.Throttle(d)` | runs at once, then at most once per `d`, with one more run with the latest event |
| `on.Keys(keys...)` | one key with exactly the modifiers listed |

When the event fires the filters come first (`Self`, `Outside`, `Keys`): an
event that fails one has no other effect, so `on.Keys("enter"), on.Prevent`
prevents Enter only. Then `Prevent` and `Stop` act at once, also on a
debounced or throttled handler; `Once` removes the listener; the handler
runs, at once or delayed. A pending run is dropped when the element's part
of the page is released. `on.Outside` listens on the document in the capture
phase; spread it on an element that holds both a dropdown and its toggle
button, or the button's click closes the dropdown before reopening it.

A duration is a constant whole number of milliseconds, from 1ms to one hour.
`on.Keys` takes lower-case names: the modifiers `ctrl`, `alt`, `shift`,
`meta`, and one key among `enter`, `escape`, `tab`, `space`, `backspace`,
`delete`, `insert`, `home`, `end`, `pageup`, `pagedown`, the four arrows
(`arrowup`, ...), `f1` to `f12`, `a` to `z` (either case) and `0` to `9`.
`on.Keys("s")` does not run for ctrl+s, and with shift a digit gives another
character, so `on.Keys("shift", "1")` never runs. The generator refuses
(`testdata/errors/handleroptions`):

```
an option of a handler is written in the handler's call: a variable of package on such as on.Prevent, or on.Debounce, on.Throttle or on.Keys with constant arguments
the duration of on.Debounce has to be a constant, such as 300*time.Millisecond
a duration is a whole number of milliseconds from 1ms to 1h, not 1.5ms
"return" is not a key name: a key is one of ctrl, alt, shift, meta, enter, escape, tab, space, ...
on.Once is given twice
on.Passive and on.Prevent cannot stand together: a passive listener cannot prevent the default action
on.Debounce and on.Throttle cannot stand together: a handler is delayed one way
on.Outside cannot stand with on.Stop, which would act on an event meant for another element
on.Outside needs an element to be outside of, but a handler of on.Window listens on the window, which has none
on.Keys filters keyboard events (keydown, keyup, keypress), not click
```

`Bind` takes one option: `Bind(q, Debounce(300*time.Millisecond))` writes the
signal once the visitor stopped typing for 300 ms, and at once on `change`;
`Bind(q, Lazy)` writes it on `change` only (leaving the field, Enter). The
field shows the typing at once; only the signal waits. A pending write is
made before a handler of the same element runs (an Enter handler reads what
was typed), before any handler while the field has the focus (a ctrl+s
shortcut on the window) and before the form's `submit` reaches any handler. When the
element's part of the page is released (a shard rendered again), a pending
write is made while the field is still in the page, so typed text is kept,
and dropped once the field is gone. They apply to text and
number inputs and textareas; a checkbox, radio button or select writes on
one act, and is refused (`a select writes its signal on each choice; Lazy and
Debounce apply to text and number fields`).

### Preventing only sometimes

`on.Prevent` prevents every event that passes the filters. When the handler
decides, it calls `e.PreventDefault()` on its event instead: in a picker,
Enter chooses the highlighted option while the list is open and submits the
form when it is closed.

```templ
<input { on.KeyDown(func(e Event) {
	if open.Get() {
		e.PreventDefault()
		picked.Set(highlighted.Get())
		open.Set(false)
	}
}, on.Keys("enter"))... }/>
```

`on.Keys("enter")` rather than `e.Key() == "Enter"`: it skips the Enter that
confirms an input method's composition, which belongs to the composition and
must not be prevented.

(`examples/handleroptions`, `internal/templgen/testdata/golden/preventdefault`.)
The browser handles the event once the handler first waits, so the call
stands in the handler's own body, also inside its `if` and `for` blocks,
before the first procedure `Call` or stream `Each` in source order, also
when the wait is in another branch, and not in a loop that holds one; a nested function literal may run later, and is refused
(`docs/expressions.md`, Events). The generator sees the call and registers
the listener not passive (the marker's option `active`, which a template
never writes), so it works for `wheel` and `touchmove` on the window too. It
refuses the options that would keep the call from acting on the event
(`testdata/errors/preventdefault`):

```
on.Prevent cannot stand with e.PreventDefault() in the handler: on.Prevent prevents every event already; keep one of them
on.Passive cannot stand with e.PreventDefault() in the handler: a passive listener cannot prevent the default action
on.Outside cannot stand with e.PreventDefault() in the handler: it would act on an event meant for another element
on.Debounce cannot stand with e.PreventDefault() in the handler: the delayed handler would run after the event was handled
on.Throttle cannot stand with e.PreventDefault() in the handler: the delayed handler would run after the event was handled
```

## Shared handler functions

Two controls that do the same thing, such as a button and Enter in a field,
share one function of their component: a local variable set once to a
function literal (`examples/handleroptions/app.templ`):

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

```templ
{{ field := Ref(ctx) }}
{{ dialog := Ref(ctx) }}
{{ open := State(ctx, false) }}
<input { field.Attr()... }/>
<button { on.Click(func() { field.Focus(); field.Select() })... }>Edit</button>
<button { on.Click(func() { open.Set(true) })... }>Open</button>
<dialog { dialog.Attr()... } { on.Close(func() { open.Set(false) })... }>
	<button { on.Click(func() { dialog.Close() })... }>Close</button>
</dialog>
@Effect(open.Get(), func(v bool) {
	if v {
		dialog.ShowModal()
	}
})
```

(`internal/templgen/testdata/golden/refs`.) Some acts have no state to set:
moving the focus, opening a `<dialog>` as a modal, showing a popover.
`Ref(ctx)` returns an `ElementRef` of the render; `{ r.Attr()... }` names the
element it is spread on; a handler or an effect function calls one of its
methods, each one DOM method:

| Method | DOM |
| --- | --- |
| `Focus`, `Blur`, `Select`, `Click` | `focus()`, `blur()`, `select()`, `click()` |
| `ScrollIntoView` | `scrollIntoView({ block: "nearest", inline: "nearest" })`: as little scrolling as needed |
| `ShowModal`, `Show`, `Close` | the `<dialog>` methods |
| `ShowPopover`, `HidePopover` | the popover methods |
| `Reset`, `RequestSubmit` | the `<form>` methods |

Nothing else of the element is reachable. A method does nothing when the
element is not in the page, has no such method, or refuses its state
(`ShowPopover` without the `popover` attribute, `ShowModal` on an open
dialog); the rest of the handler runs. Development mode logs the last two
once per ref and method: `templstack: ref 2: <p> has no method showModal`,
`templstack: ref 2: showModal failed: InvalidStateError`. In a shard rendered
again the ref names the element of the new content. A ref names one element:
a second `Attr()` in one render fails the render (`rx.Ref: ref 0 is already
on an element; a ref names one element, so create one per element`), and the
generator refuses (`testdata/errors/refs`):

```
ref field is already on an element; a ref names one element, so create one per element
ref row is declared outside this loop, so every item would spread it on another element; declare the ref inside the loop, {{ row := Ref(ctx) }}, one per item
the Attr of an element reference can only be spread directly into an element, as <input { field.Attr()... }/>
using the element reference field except to call its methods is not supported in a reactive expression
acting on an element outside a handler is not supported in a reactive expression
```

A focus trap for menus that are not a `<dialog>` is not there yet: use
`ShowModal`, which keeps the focus inside, or `inert` on the rest of the
page.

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
signals, and values it redefines, appear within a second. Style it through the class. A signal that
no binding captures never reaches the browser and is not listed.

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
text of at most 256 bytes (more makes the handler fail there). `Dispatch`
works only in a handler: an `Effect` function has no element. In an
`on.Visible`, `on.Interval` or `on.Mount` handler it dispatches from the
trigger's element. A procedure sends events with `cx.Emit` (`docs/server.md`).

`e.Detail()` is the event's detail when it is a text, and the empty string
for an event without one and for any other detail: a custom event of another
script may carry an object, which never reaches a handler. The text is data:
`{ msg.Get() }` shows it escaped, never as markup.

## What still renders only on the server

`if`, `for` and `switch` run once, on the server. When their header reads
state, the generator warns at the header (`testdata/golden/shards`):

```
warning: reads state but is rendered once on the server; to render it again when the state changes, make the component a shard with ui.NewShard1 (or NewShard0 to NewShard3) and pass the signal as its argument
```

Inside a shard, structure that reads a signal argument is current after every
render again, with no warning; reading state created inside the shard, a
derived value or procedure state warns (`docs/shards.md`):

```
warning: reads state that is not an argument of this shard, so a change of it does not render the shard again; pass the signal as an argument of the shard, or read it in a reactive text
```

A read of a derived value or procedure state (`save.Pending()`) counts as
reading state, as do `class={ ... }` and `style={ ... }` (`golden/plainstate`):

```
warning: reads state but is rendered once on the server; class does not follow state, write it with { Class(static, name, condition)... }
```

To show and hide, use `hidden?={ ... }` or a class toggle. To change which
branch or items show, use a shard (`docs/shards.md`).
