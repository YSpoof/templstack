# Stored state

A signal whose value lives in the browser's storage: `LocalStorage` for
`localStorage`, which lasts until the visitor clears it, `SessionStorage` for
the tab's `sessionStorage`, which lasts as long as the tab; and `Memory`,
which keeps it in no storage, only until the document loads again (State a
layout and its pages share). Signals in general
are in `docs/reactivity.md`; the other signal whose truth is in the browser is
URL state (`docs/urlstate.md`). The example is `examples/stored`.

```templ
templ Heart(id string) {
	{{ favs := LocalStorage(ctx, "favorites", []string{}) }}
	<button { on.Click(func() { favs.Set(toggle(favs.Get(), id)) })... } { Class("heart", "on", has(favs.Get(), id))... }>♥</button>
}
```

`LocalStorage(ctx, key, initial)` and `SessionStorage(ctx, key, initial)`
return a `Signal[T]`, used like one of `State`, of any type the codec carries.

## What it is for

State of the browser, not of an account: favourites of visitors who have not
signed in, a cart before checkout, a dismissed banner, a choice for the tab.
It costs the server nothing: the value never travels with a page request, and
pages that use it stay cacheable.

What it is not for:

- **Secrets.** Any script of the origin reads and writes storage, an injected
  one included: never a password, a token or a session.
- **Trusted data.** The value is the visitor's input wherever the server
  receives it (a shard or procedure argument). The framework guarantees the
  type and the size limits only: check that ids exist, each once, no more than
  the application allows. Never take a price or a permission from it.
- **Keys from the request.** A key built from a path or query parameter lets
  a link choose which key of the visitor's storage the page reads and writes.
  Build keys from data the server looked up (the id of a post it loaded), or
  check the parameter first.
- **The account's data.** Storage belongs to the browser profile, not to the
  person: the next person at a shared computer sees it. `SessionStorage` ends
  with the tab, which shortens that; scripts read it all the same. To clear a
  key at sign-out, set the signal to its initial value in the handler that
  signs out (`favs.Set([]string{})`); a sign-out by plain link or form cannot.

## How the page shows it

The server never knows the stored value: it renders `initial`. The browser
reads storage when the first binding that reads the signal is bound, before
deferred shards load, so every reactive text, attribute, class and
style toggle and bound field that reads the signal shows the stored value
when the page becomes interactive; effects do not run for it, and `on.Mount`
handlers see it. Between the first paint and the bind the server's state
shows. Once the page is bound, the runtime sets `data-templstack-stored` on
`<html>`, on every page, also one without storage signals; a navigation in
place removes it and sets it again in the same task. Hide what would flash
until then:

```css
@media (scripting: enabled) {
  html:not([data-templstack-stored]) .heart { visibility: hidden; }
}
```

Structure (`if`, `for`, `switch`) that reads the value is a block
(`docs/structure.md`): the server renders it with `initial`, and the browser
renders it again with the stored value on its first run, in the bind's task,
before `data-templstack-stored` is set, with no request; the style above hides
the moment before. A deferred shard is no longer needed for it.

A navigation in place and `ui.RefreshPage` bind the new page in the same task
as the swap, reading storage again: no flash there. A page shown again from
the back-forward cache reads every key again.

## One signal per key

Every declaration of one area and key in a page is one signal in the browser:
100 hearts that each declare `LocalStorage(ctx, "favorites", []string{})` show
and change one list. The declarations must agree on the type and the initial
value: within one render a disagreement fails the render, naming the key; a
shard answer that disagrees is reported once in the console and that copy
works in memory from its initial value. A shard rendered again that declares
its key with another initial (`LocalStorage(ctx, "draft:"+post.ID, post.Body)`
after the body changed) is such an answer: the page's signal and storage keep
their value, the shard asks once, and its copy shows the new initial. Its
changes are not stored until the page is loaded again, and the first
declaration's initial decides when the key is removed: keep `initial` the same
across renders. Declare a key anywhere: a page, a layout, a component, a
shard's content.

The key is an ASCII letter, then ASCII letters, digits, `.`, `_`, `-` and
`:`, at most 64 bytes, not starting with `templstack` in any case (the
runtime's own keys). It is used in storage exactly as written, so a key
another script already uses (`te2:favorites`) reads that script's data. A
constant key is checked at generation. A key may also be computed at render
from what the server knows, such as an id of the page's own data: a marker
per item, `SessionStorage(ctx, "lead:sent:"+post.ID, false)`; one that breaks
the rule fails the render, naming the function and the key. Every
declaration that computes the same key is the same signal. Never build it
from a request parameter unchecked (What it is not for).

## State a layout and its pages share

Declare shared state once, at package level, with a handle, and use it in
the layout, its pages and their components (URL state and snapshots have
handles too, `rx.NewQueryState` and `rx.NewSnapshotState`, for a key a layout
and its pages share: `docs/urlstate.md`, "One key for a layout and its
pages"):

```go
package player // the state of the player bar

import "github.com/yspoof/templstack/rx"

var Playing = rx.NewMemoryState("playing", "") // the track that plays, "" for none
```

```templ
templ Layout() {
	{{ playing := player.Playing.Use(ctx) }}
	<p class="player">Playing: { playing.Get() }</p>
	{ children... }
}

//templstack:page
templ Track(id string) {
	{{ playing := player.Playing.Use(ctx) }}
	<button { on.Click(func() { playing.Set(id) })... }>Play</button>
}
```

`rx.NewMemoryState(key, initial)`, `rx.NewLocalState` and
`rx.NewSessionState` return a handle for `Memory`, `LocalStorage` and
`SessionStorage`; they panic when the package starts for a key outside the key
rule and an initial value outside the types above. The constructors' result
type is `rx.StoredHandle[T]`, rarely written: the constructor infers it. `Use(ctx)` is the direct call, `Memory(ctx, "playing", "")`
here, at the place of a declaration: everything below holds for it, and a
direct call of the same kind and key that agrees is the same signal. A page's
view writes the initial value from the handle's declaration, so it is a
constant or a literal built of constants (`""`, `0`, `false`,
`[]string{"a"}`, a constant of the declaring package); a value computed at
start-up, a function call or a variable is an error at the use: set it in an
event handler or an `Effect` instead. Use it at page level, as the direct
call; the handle itself is no value a template reads. `templstack generate`
reports two handles of one kind and key in a package and the packages of its
module it imports, and a declaration of a handle's key, a handle's or a
direct call's with constants, whose type or initial value differs from the
handle's in any page of the module.

The direct calls declare the same signal where the state belongs to one
template. `Memory(ctx, key, initial)` has the call, the key rule, the types,
the limits and the handlers of the two others, and keeps its value in no
storage: in the browser's memory, for the document. Every declaration of its
key in a layout, a page or a component is one signal until the document loads
again: a navigation the browser renders, one the server answers in place, and
a body swap after the layout changed keep it; a reload or a new tab starts
from `initial`. Nothing is written to `localStorage` or `sessionStorage`, and
other tabs never see it. Its keys are its own: `Memory(ctx, "playing", "")`
and `SessionStorage(ctx, "playing", "")` are two signals. It is for
client-only state that a layout holds and its pages read, such as the track
that plays or a sidebar's open flag.

The server renders `initial`, and only the browser sets it (a `Set` during a
render is refused: Writing); no answer of the server sets it. A page that the
browser renders shows the current value from its first paint: the view renders
`initial`, as the server does, and the bind writes the current value in the
swap's task; so does a page that the server answers in place. A document load
starts from `initial`, so nothing flashes and `data-templstack-stored` needs
no style for it. The value belongs to the document, not to the page: one
that only a page declares is still there when the visitor navigates away
and back within the document. A shard takes it as an argument only when placed with `Defer`
or `Lazy`, as the storage signals (Shards). Without JavaScript it shows
`initial`; a page marked `csr=false` cannot declare it.

One key has one type and one initial value across the pages of a document.
The server checks the declarations of one render only, and the generator
compares two direct calls of different pages only through a handle: declare
the state with a handle, so it has one key, type and initial value.

Where two pages still disagree, the browser keeps them apart by type: the
value carries the type of the declaration that set it, a page that declares
another type reads its own `initial`, and its first `Set` replaces the value.
Of two initial values the current value wins once set: it is kept also when
it equals the setting page's `initial`, so the other page shows it, not its
own `initial`.

The document keeps every key set until it loads again, with no cap, as a cap
would drop state silently: a computed key (`"lead:sent:" + id`) adds one entry
for each value set, so keep computed keys for sets that stay small, and a
bigger one in one key (a slice).

## Writing

A change is written at once. Only the browser writes: set the signal in an event
handler or an `Effect`. `templstack generate` refuses a `Set` that runs while a
template renders, also through a component or a Go function that sets its
parameter; what it cannot follow (`docs/expressions.md`, "Statements in
templates") panics on the server, which has no store. To show another value
from the render on, set a `State` instead. One made from the signal,
`State(ctx, favs.Get())`, starts from the signal's `initial`, not from what the
browser stored.

A value equal to `initial` (by its encoded text) removes the key, so "absent"
and "stored empty" are one state (`Memory` keeps it: State a layout and its
pages share); an unchanged
value writes nothing; an optimistic value (`SetOptimistic`) is never written,
only the signal's value. A `storage` event, which the browser sends to every
other tab of the origin when one writes `localStorage`, sets the signal
without writing it back; a removed key or a cleared storage sets `initial`.
`sessionStorage` belongs to one tab and gets no such events.

## Shards

A shard that takes a storage signal as an argument is placed with `Defer` or
`Lazy`: its first request is sent once the page is bound, with the stored
value.

```templ
{{ favs := LocalStorage(ctx, "favorites", []string{}) }}
@grid.Defer(favs, GridLoading())
```

`grid.Component(favs)` fails the render, naming the fix: the server would
render the grid for `initial`. A storage signal declared inside a shard
cannot be passed on to another shard either (in that shard's render again
`Defer` renders like `Component`): declare it outside every shard and pass it
in. A storage signal is never sent back with a shard request as the shard's
state, and a value a request carries for one is not taken.

## The format

The value is stored as the JSON text of its wire encoding, so other scripts
and older data interoperate:

- a `string` and a `bool` as plain JSON; a slice as an array; a slice of
  strings is a plain array of strings, which other code may have written;
- an `int` and a `float64` as strings: `"5"`, `"1.5"`, `"NaN"`, `"-0"`;
- a struct as an object holding exactly its fields, under their Go names.

Reading also takes a bare JSON number that another script wrote, at any depth:
for an `int` a safe integer (`1`, not `1.5` or `9007199254740993`), for a
`float64` any finite number; for a pointer to one the same. Writing always uses the strings above: after the
first write the other script reads `"2"`, not `2`.

Decoding is otherwise strict: text that is not JSON, not of the type, or of a
struct with another set of fields reads as `initial`, and the key stays as it
is until a value other than `initial` is set. Adding a field to a stored
struct therefore resets every stored value to `initial`.

## Limits

- 65 536 characters of JSON text per key: longer text reads as `initial`, a
  longer value is not written (reported once) and stays in the signal; an
  `initial` that long fails the render. The two storage areas only: `Memory`
  keeps a value of any length, as any signal's.
- When it reaches the server, the request limits apply: 1 MiB per body,
  100 000 elements per value, 8 levels, 64 fields per struct.
- Storage that the browser blocks (a privacy setting, an opaque origin) or
  that refuses a write (its quota) is reported once per area; the refused
  keys then live in memory for the window: a navigation in place keeps them,
  a reload shows what storage holds (`initial` where it is blocked). A write
  by another tab to such a key takes it back from memory.
