# Handlers and events

For someone who has read `docs/reactivity.md`. A handler runs in the browser
when an event reaches an element, the window or the document, or when a
trigger fires: this page covers where a handler binds, the function several
handlers share, triggers, element references, the streams a handler reads and
the events of the application's own. Options after a handler's function are in
`docs/handleroptions.md`.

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
before navigations in place (`docs/leaving.md`). The other two fire while the document loads,
before handlers are bound, and never after navigation in place:

```
event "beforeunload" has no handler form: its handler must act synchronously on the event object (preventDefault, returnValue), which a handler cannot reach; to keep unsaved input, spread { ConfirmLeave(dirty.Get(), "Discard your changes?")... } on the form instead
event "DOMContentLoaded" has no handler form: it fires once while the document loads, before handlers are bound, and never on a page reached by navigation in place, so a handler would not run; render the page's starting state on the server
```

## Handler options

Options after a handler's function (`on.Prevent`, `on.Keys`, `on.Outside`,
`on.NotEditable`, `on.Debounce`, ...), the options of `Bind`, and
`e.PreventDefault()` for a handler that prevents only sometimes:
`docs/handleroptions.md`. A write that `Bind(s, Debounce(d))` or `Lazy` holds
back survives an update of its content (a shard or block rendered again): a
field bound again to the same signal (and row, field) makes it when its wait
ends, so the new content's effects see it as a change; any other write goes
to its own signal once the update is bound, never to another row's. A
debounced or throttled handler's pending run is dropped when its content is
updated: what must not be lost is a value, so bind it and act in an
`Effect`.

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
translated under the handler's rules (`docs/expressionhandlers.md`, "Shared handler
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
handler, listens with `on.Event` and reads a text with `e.Detail()`, any
other value with `DetailOf` ("Details that are not texts", below):

```templ
<ul { on.Event("todo:saved", func(e Event) { last.Set(e.Detail()) })... }>
	<li><button { on.Click(func() { Dispatch("todo:saved", t.Title) })... }>Save</button></li>
</ul>
```

The listeners have run when the handler's next statement runs. The name is a
constant holding `-`, `:` or `.`, not starting with `templstack:`, checked by
the generator; the detail is one value of at most 64 KiB of UTF-8, a text or
the JSON of any other value (more makes the handler fail there, reported in
the console: `templstack: handler REF failed Error: rx.Dispatch of NAME: a
detail over 65536 bytes`). In an `on.Visible`, `on.Interval`, `on.Mount` or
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

A handler's run belongs to the page: after an await (`ui.CopyTextOf`, a
procedure) the rest still runs, also when an update (a live shard) replaced
its element meanwhile. `Dispatch` then sends from the nearest node, on the
path the element had when the handler started, that is still in the
document (else the document): its ancestors and the page scripts hear it,
a listener of the new content does not.

UI outside a shard is reached without events through a memory signal
(`docs/storedstate.md`). Declare it in a package (`kit`), use it in the row
and in the toast:

```go
var Note = rx.NewMemoryState("note", "") // package kit
```

```templ
{{ note := kit.Note.Use(ctx) }}
<button { on.Click(func() { if ui.CopyTextOf(link) { note.Set("Copied"); ui.After(2*time.Second, func() { note.Set("") }) } })... }>Copy</button>
```

The toast elsewhere reads `note.Get()`. Setting the same text twice is no
change: clear it after a moment with `ui.After`, as here, or count.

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
for an event without one and for any other detail. The text is data:
`{ msg.Get() }` shows it escaped, never as markup.

### Details that are not texts

`DetailOf(e, fallback)` returns the detail as a value of the type of
`fallback`, or `fallback` when the detail is not one. The type is one that
travels: `bool`, `int`, `float64`, `string`, a pointer to one, a struct or a
slice of these; the generator refuses any other (`rx.DetailOf of type
map[string]int is not supported in a reactive expression`). A page whose
script pairs a phone, with `type Pairing struct { State, Peer string; LAN
bool; Code string }`:

```templ
{{ pair := State(ctx, Pairing{State: "none"}) }}
<div { on.Window(on.Event("app:state", func(e Event) { pair.Set(DetailOf(e, Pairing{State: "none"})) }))... }>
	{ pair.Get().State } { pair.Get().Peer }
</div>
```

```js
dispatchEvent(new CustomEvent("app:state", { detail: { State: "paired", Peer: "Galaxy de Ana", LAN: true, Code: "4821" } }));
```

The match is exact, and what does not match gives `fallback` whole, without a
report:

- an object's keys are the Go field names as they are (`State`, not `state`):
  every field present, no other key, in any order;
- an `int` takes a whole number up to 2^53-1 either way, or its decimal text
  (`"5"`, not `"05"`), which holds the full 64 bits; a `float64` a finite
  number or its text, never `NaN` or an infinity, nor their texts; `1.5` is no
  `int`;
- a pointer takes `null` for nil, or the value; a slice takes an array, never
  `null`;
- the detail is read through its JSON text, so a class instance reads as its
  fields and a `Date` as a text; a cycle, a `BigInt`, a getter that throws, more
  than 65,536 characters of JSON, and a value without a JSON form anywhere
  inside (`NaN`, an infinity, `undefined`, a function, a symbol) do not match,
  for a pointer either;
- an event without a detail, or with `null`, gives `fallback`, for a pointer
  type too.

`DetailOf(e, "")` is `e.Detail()`. The object is read when the handler calls
`DetailOf`: call it before the handler waits, since the script may change the
object later.

`Dispatch(name, value)` sends such a value the other way:

```templ
<button { on.Click(func() { Dispatch("app:pair", Pairing{State: "wanted", Code: code.Get()}) })... }>Pair</button>
```

```js
document.addEventListener("app:pair", (e) => connect(e.detail.Code)); // { State: "wanted", Peer: "", LAN: false, Code: "4821" }
```

`event.detail` is plain data made for this event: a struct an object keyed by
the Go field names, a slice an array, a nil pointer `null`, an `int` a number.
An `int` beyond 2^53-1, which a JavaScript number cannot hold, makes the
handler fail, never a text in its place: send such an id as a `string`.
`DetailOf` in another handler reads back what `Dispatch` sent, with three
exceptions: a detail holding `NaN` or an infinity gives the fallback, as does a
nil pointer that is the whole detail, and `-0` comes back as `0`.

The events a server sends (`cx.Emit`, `ui.Emit`) stay texts of at most 256
bytes: they share a response header or a live connection, and a value belongs
in a procedure's result or a resource.
