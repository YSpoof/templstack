# Proposal

## Why

Handlers run on every event, always in the bubble phase, and never act on
the event itself. Common needs have no form: a form's `submit` without the
page reload (`preventDefault`), a key shortcut for `ctrl+s` only, a search
field that asks the server once the visitor stops typing, a dropdown that
closes on a click elsewhere, a `wheel` or `touchmove` listener that does not
block scrolling. Each forces hand-written JavaScript today, which a handler
cannot hold. Two-way bindings write the signal on every keystroke, so a
signal that feeds a procedure call or an expensive derived value runs it per
character.

## What Changes

- Handlers of package `on` take options after the function:
  `on.KeyDown(func(e Event) { ... }, on.Keys("ctrl", "s"), on.Prevent)`.
  Ten options: `on.Prevent`, `on.Stop`, `on.Once`, `on.Self`, `on.Capture`,
  `on.Passive`, `on.Outside`, `on.Debounce(d)`, `on.Throttle(d)`,
  `on.Keys(keys...)`. They are values of one type, `on.Option`, written in
  the call; the generator reads them and refuses one it cannot read, an
  option twice, and combinations that make no sense (`on.Passive` with
  `on.Prevent`, `on.Outside` inside `on.Window`, `on.Keys` on a mouse
  event, ...).
- `Bind` takes options: `Bind(q, Debounce(300*time.Millisecond))` and
  `Bind(q, Lazy)`. The field shows what the visitor types at once; only the
  write to the signal waits. A pending write is flushed before a handler of
  the same element runs and before its form is submitted, and dropped when
  the element's part of the page is released.
- Protocol: the options travel in the marker, in a canonical form the server
  writes and the runtime checks strictly: `data-ts-REF="TOKEN e keydown/prevent,keys:ctrl+s PAYLOAD"`
  and `data-ts-model="TOKEN [SIGNAL] debounce:300"`. A marker with unknown or
  malformed options binds nothing. Markers without options stay
  byte-identical. A shared table pins the forms on both sides.
- New names: in package `on` the type `Option`, the variables `Prevent`,
  `Stop`, `Once`, `Self`, `Capture`, `Passive`, `Outside` and the functions
  `Debounce`, `Throttle`, `Keys`; in package `rx` the type `BindOption`, the
  variable `Lazy` and the function `Debounce`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: handler options and their checks; `Bind` options.
- `browser-runtime`: what each option does when the event fires; the marker
  forms; the pending write of a bound field.
- `client-reactivity`: the field shows typing at once while the signal
  waits.

## Impact

`on/` (option type and values, regenerated `events_gen.go`),
`internal/render` (the option rules, shared with the runtime),
`internal/templgen` (checks, the generated form with options, goldens and
expected errors), `rx` (`BindOption`, `Lazy`, `Debounce`), `rx/ref`
(`HandlerRef`, `Options`, `BindRef` options), `browser/` (handlers and
two-way bindings move out of `bind.js` into `handlers.js` and `model.js`,
which carry the options), `browser/testdata/markers.json`, node and Chrome
tests, `docs/`.
