# Stored state

A signal whose value lives in the browser's storage: `LocalStorage` for
`localStorage`, which lasts until the visitor clears it, `SessionStorage` for
the tab's `sessionStorage`, which lasts as long as the tab. Signals in general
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

The server renders structure (`if`, `for`) that reads the value, always with
`initial`, also inside a shard that declares the signal. Only a shard that
takes the signal as an argument, placed with `Defer`, renders structure for
the stored value; otherwise show and hide with attributes and class toggles.

A navigation in place and `ui.RefreshPage` bind the new page in the same task
as the swap, reading storage again: no flash there. A page shown again from the back-forward cache reads every key
again.

## One signal per key

Every declaration of one area and key in a page is one signal in the browser:
100 hearts that each declare `LocalStorage(ctx, "favorites", []string{})` show
and change one list. The declarations must agree on the type and the initial
value: within one render a disagreement fails the render, naming the key; a
shard answer that disagrees is reported once in the console and that copy
works in memory from its initial value. Declare a key anywhere: a page, a
layout, a component, a shard's content.

The key is a constant string: an ASCII letter, then ASCII letters, digits,
`.`, `_`, `-` and `:`, at most 64 bytes, not starting with `templstack` in any
case (the runtime's own keys). It is used in storage exactly as written, so a
key another script already uses (`te2:favorites`) reads that script's data.

## Writing

A change is written at once. Only the browser writes: `Set` on the server,
during a render, panics; set the signal in an event handler or an `Effect`. A
value equal to `initial` (by its encoded text) removes the key, so "absent"
and "stored empty" are one state; an unchanged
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

Decoding is strict: text that is not JSON, not of the type, or of a struct
with another set of fields reads as `initial`, and the key stays as it is
until the next write. Adding a field to a stored struct therefore resets every
stored value to `initial`.

## Limits

- 65 536 characters of JSON text per key: longer text reads as `initial`, a
  longer value is not written (reported once) and stays in the signal; an
  `initial` that long fails the render.
- When it reaches the server, the request limits apply: 1 MiB per body,
  100 000 elements per value, 8 levels, 64 fields per struct.
- Storage that the browser blocks (a privacy setting, an opaque origin) or
  that refuses a write (its quota) is reported once per area; the refused
  keys then live in memory for the window: a navigation in place keeps them,
  a reload shows what storage holds (`initial` where it is blocked). A write
  by another tab to such a key takes it back from memory.
