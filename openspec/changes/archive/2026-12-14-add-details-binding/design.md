# Design

## Context

`Bind` is spread on form controls; the generator picks its form by element
(`BindRef`, or `BindContentRef` where the element writes its own state), the
server writes `value` or, for a bool, `checked`, and `browser/model.js` binds
by element kind. The morph keeps a kept `<details>`'s live `open`
(`liveAttributes` in `browser/morph.js`), as it keeps a control's `checked`,
and the runtime binds the content again after an update.

## Goals / Non-Goals

Goals: `<details>` bound to a bool in both directions through the bool path
of `Bind`, `BindField` and `BindAt`. Non-goals: `<dialog>`, no new function
in package `rx`.

## Decisions

- **Server: `ref.OpenRef(a)` wraps the bool form.** An attribute set cannot
  see the element it is spread on, so on `<details>` the generator writes
  `ref.OpenRef(ref.BindRef(ctx, s))` (or of `BindFieldRef`, `BindAtRef`):
  the same attributes with `checked` renamed `open`. One small function
  shares the checkbox path of all three bindings instead of three new forms.
  It panics when the binding carries no `checked` (a non-bool reached it
  from a helper). A `<details>` that writes its own `open` gets the content
  form (marker alone), as a checkbox with its own `checked`.
- **Generator refusals.** On `<details>` a signal or a constant field that is
  not a bool is refused with "Bind on <details> takes a bool signal: its
  open state" (BindField, BindAt named in their message); options are
  refused as on a select, at the marker. A field named by a variable is
  checked at render by `OpenRef`.
- **Browser: `detailsModel`.** It follows the signal into `el.open` (the
  shared `follow`) and listens to `toggle`, which fires a task after any
  change of the open state, also the runtime's own write. The handler reads
  `el.open` at event time and writes the signal only when it differs from
  what the signal shows, so the runtime's own write and an optimistic guess
  shown in the element write nothing (a write would end the guess's layers).
  `waits` already refuses options on anything but a text field.
- **Shard update.** The rule of a bound checkbox: the morph keeps the live
  `open`; the new binding then shows the signal, which holds the visitor's
  state (sent with the request) unless the server rendered another value
  for a signal the visitor left alone since the request.

## Risks / Trade-offs

- `toggle` is asynchronous and coalesced: two writes in one task give one
  event with the last state, which reading `el.open` at event time handles.
