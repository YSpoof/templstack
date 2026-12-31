# Stored state

A signal whose value lives in the browser's storage: `LocalStorage` for
`localStorage`, which lasts until the visitor clears it, `SessionStorage` for
the tab's `sessionStorage`, which lasts as long as the tab; and `Memory`,
which keeps it in no storage, only until the document loads again (State a
layout and its pages share). Two more live in the browser and in no storage:
`Broadcast`, one value for every open tab of the origin (State every tab
shares), and `Leader`, which is true in one tab for each name (One tab leads).
"Storage signal" means all five; a rule for some of them names them. Signals in
general are in `docs/reactivity.md`; the other signal whose truth is in the browser is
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
  The kinds in no storage outlive a sign-out too. Signing out does not clear a
  `Broadcast`: while a tab that holds it stays open, the next account in this
  browser gets the value. A `Memory` stays in its own tab until the document
  loads again, which a sign-out shown in place does not do. Set both back to
  their initial value in the same handler.

## How the page shows it

The server never knows the stored value: it renders `initial`. The browser
reads storage when the first binding that reads the signal is bound, before
deferred shards load, so every reactive text, attribute, class and
style toggle and bound field that reads the signal shows the stored value
when the page becomes interactive; effects do not run for it, and `on.Mount`
handlers see it. Between the first paint and the bind the server's state
shows. Once the page is bound, the runtime sets `data-templstack-stored` on
`<html>`, on every page, also one without storage signals; a navigation in
place removes it and sets it again in the same task. It does not wait for a
`Broadcast` value that another tab holds, nor for the lead of a `Leader`: both
come later, and a style that waits for the mark cannot hide that change. Hide
what would flash until then:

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
the back-forward cache reads every key again, and asks the other tabs (State every
tab shares, One tab leads).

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

`rx.NewMemoryState(key, initial)`, `rx.NewLocalState`, `rx.NewSessionState`
and `rx.NewBroadcastState` return a handle for `Memory`, `LocalStorage`,
`SessionStorage` and `Broadcast`; they panic when the package starts for a key outside the key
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
the limits and the handlers of `LocalStorage` and `SessionStorage`, and keeps its value in no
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

## State every tab shares

`Broadcast(ctx, key, initial)` is `Memory` shared by every open tab of the
origin that has declared it: a handler sets it in one tab, and the others show
the new value. Like `LocalStorage` it reaches the other tabs; unlike it, nothing
is stored, so the value ends with the last tab that holds it. The page `/tabs`
of `examples/stored` shares a note this way.

```templ
templ CartBadge() {
	{{ cart := Broadcast(ctx, "cart", 0) }}
	<p>In the cart: { cart.Get() }</p>
	<button { on.Click(func() { cart.Set(cart.Get() + 1) })... }>Add</button>
}
```

The key rule, the types, the agreement of the declarations and the places
where it may be declared are those above; its keys are its own, so
`Broadcast(ctx, "cart", 0)` and `Memory(ctx, "cart", 0)` are two signals. A
layout and its pages share one through a handle,
`var Cart = rx.NewBroadcastState("cart", 0)`. The server renders `initial`, and
only the browser sets it, in an event handler or an `Effect` (Writing). A page
marked `csr=false` cannot declare it.

- **A tab opened later** asks the open tabs and takes the value they hold. It
  shows `initial` first, until an answer arrives, which is after
  `data-templstack-stored` is set. A set made in it before the answer may lose
  to the value the others hold.
- **A value from another tab** is a change like any other: the Effects that
  watch the signal run in every tab, and a shard that takes it asks again in
  every tab, so a deferred one may ask twice at load.
- **How long it lasts**: while a tab that holds it is open. A navigation in
  place keeps it, also on a page that does not declare the key; a reload of the
  only tab starts from `initial`. Use `LocalStorage` for a value that must
  survive that.
- **Sets in two tabs at the same moment**: one of them wins, the same one in
  every tab, and not always the later. The other is lost: two tabs that each
  run `cart.Set(cart.Get() + 1)` at once may add one, not two. Keep a count
  that must be right on the server.
- **An optimistic value** (`SetOptimistic`) stays in its tab; the other tabs
  see what `Set` writes.
- **A page in the back-forward cache** misses the changes made meanwhile, as the
  runtime closes its channel. Shown again, it asks the open tabs and sends them
  every value it holds: a tab opened meanwhile gets the value from it.
- **Another type**: a value sent by a tab whose declaration has another type,
  such as a page from before a deploy, is ignored.
- **Without `BroadcastChannel`**, or where the browser refuses it (an opaque
  origin), it is a `Memory` signal of its tab, which the console says once in
  development.

Any script of the origin reads and writes what the tabs send each other: no
secret goes in it (`docs/securitystorage.md`, "Storage signals").

## One tab leads

`Leader(ctx, name)` returns a `Signal[bool]` that is true in one open tab of
the origin for each name, for what only one tab should do, such as playing a
sound. One tab is the aim, not a guarantee: without Web Locks, after a stolen
lock or beside a frozen tab it does not hold (below). The page `/tabs` of
`examples/stored` shows which tab leads.

```templ
templ Player() {
	{{ track := Broadcast(ctx, "track", "") }} // the address of the file, "" for none
	{{ lead := Leader(ctx, "player") }}
	<button { on.Click(func() { track.Set("/radio.mp3") })... }>Play</button>
	<p>Playing: { track.Get() }</p>
	if lead.Get() && track.Get() != "" {
		<audio src={ track.Get() } autoplay controls></audio>
	}
}
```

Every tab shows the track and may choose it; the leading tab alone has the
`audio` element. The browser's own rules still hold there: it may refuse to
start sound in a tab the visitor has not touched.

The name follows the key rule and names nothing but a leader: `Leader(ctx,
"cart")` and `Broadcast(ctx, "cart", 0)` have nothing to do with each other.
There is no initial value and no handle; every declaration of one name in a
page is one signal, so a layout and its pages write the same call. It is
declared where the others are, and a page marked `csr=false` cannot declare it.

**When it is true.** It is false on the server, and in the browser until the
browser grants this tab the lead, so the block above is never in the server's
markup. A tab holds the lead, or its place in the queue, while the layout or
the page on screen declares the name. A navigation in place to a page that does
not declare it gives the lead up, and a return asks again, behind the tabs that
wait: declare it in a layout to keep it across pages. (A shard's declaration
counts for its whole page, also after the shard's new content drops it.) The
lead also ends when the tab closes, loads another document or enters the
back-forward cache; a page shown again from that cache asks again. The next
tab to lead is the one that has waited longest.

**An `Effect` on it** runs when the lead comes: the signal is false when the
page is bound, with or without Web Locks, and turns true in a later task. But
after a navigation in place between two pages that both declare the name, the
new page starts with the lead the tab already has, and an `Effect` there does
not run for it, as for any signal a navigation keeps. Render the work in a block
(`if lead.Get() { … }`), which shows the current value, rather than start it
from an `Effect` alone.

**It is read-only.** `templstack generate` refuses a `Set`, a `SetOptimistic`, a
`Bind` or a `BindGroup` of one, in a handler and an `Effect` too:

```
page.templ:17:30: leads.Set writes a leader signal, the key "sync", which is read-only: the browser sets it when this tab leads; set a State instead
```

It does not follow the signal into a component that takes a `Signal[bool]` and
sets or binds it. In the browser such a write is refused and reported once in
the console, the value stays, and a bound checkbox or `<details>` goes back to
it. On the server, while a page renders, `Set` and `SetOptimistic` panic.

**A hidden tab may lead.** Leading does not depend on which tab the visitor
looks at, so `Leader` is not for work that must go on while the leading tab is
out of sight. What stops in a hidden page stops in a hidden leader:
`on.Interval` (`docs/triggers.md`), a stream with `ui.Restart`
(`docs/streams.md`), a shard's poll and the live connection. Do not put these
behind `lead.Get()`: while the leader is hidden none would run, also not for
the tab on screen. They need no leader, since hidden tabs already leave them
to the visible ones.

**Without Web Locks every tab leads.** The lead is a lock of the browser's Web
Locks, which exist only over HTTPS and on `localhost`. A page served over plain
HTTP at another address, such as `http://192.168.1.20:8080` on a local network,
has none, and neither has an old browser or an opaque origin: there
`lead.Get()` turns true in every tab that declares the name, which the console
says in development. On such an origin two tabs play at the same time.

**Not a guarantee.** Also with Web Locks, a tab the browser froze in the
background may keep the lead and do nothing until it wakes or closes, and
another script of the origin can take the lock away. Use `Leader` to save work,
and make sure that the work done twice, or late, does no harm; what must happen
exactly once is decided on the server.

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
pages share; so does `Broadcast`); an unchanged
value writes nothing; an optimistic value (`SetOptimistic`) is never written,
only the signal's value. A `storage` event, which the browser sends to every
other tab of the origin when one writes `localStorage`, sets the signal
without writing it back; a removed key or a cleared storage sets `initial`.
`sessionStorage` belongs to one tab and gets no such events. A `Leader` is
never set by code (One tab leads).

## Shards

A shard that takes a storage signal as an argument is placed with `Defer` or
`Lazy`: its first request is sent once the page is bound, with the stored
value; for a `Memory` or a `Broadcast` with the value this tab holds, for a
`Leader` with whether it leads. A later change asks again, as for any
argument, also one that another tab made.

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
  `initial` that long fails the render, whatever the kind. `Memory` keeps a
  value of any length once set, as any signal's; a longer value of a
  `Broadcast` stays in its tab and is not sent to the others (reported once),
  until a later set replaces it (from a tab that missed this tab's last set,
  maybe only its second).
- When it reaches the server, the request limits apply: 1 MiB per body,
  100 000 elements per value, 8 levels, 64 fields per struct.
- Storage that the browser blocks (a privacy setting, an opaque origin) or
  that refuses a write (its quota) is reported once per area; the refused
  keys then live in memory for the window: a navigation in place keeps them,
  a reload shows what storage holds (`initial` where it is blocked). A write
  by another tab to such a key takes it back from memory.
