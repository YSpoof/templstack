# Design

## Context

The rewrite turns `on.Click(fn)` into `templstackref.OnRef(ctx, event, ref,
fn, captures...)`, a `templ.Attributer` holding one attribute
`data-ts-<ref>`, where `ref` is unique per expression site. The browser orders
an element's markers by rank and then as written, so a marker does not depend
on the element it lands on. The only reason a handler, a trigger or a ref's
`Attr()` must be a direct spread is the generator's placement check
(`r.spread(call)`), which also refuses them as component arguments.

## Goals / Non-Goals

**Goals:** accept those three as a component argument, directly or through
`Join`; keep every other place refused; same marker as a direct spread.

**Non-Goals:** forwarding `Bind*`, form attributes, `ConfirmLeave`, `Keep`,
`Class`, `Style`; any change to the browser runtime or to templ.

## Decisions

- **Where the generator looks.** A map from each call argument (without
  parentheses) to its call is built once per file. A marker call is forwarded
  when its call is a component call: a call whose template position is the
  start of an `@` expression (the walk of the tree records those positions,
  `f.texts`) and that is not itself a marker (`@Text`, `@Effect`). Through
  `Join` it is forwarded when the `Join` call is a direct spread or such a
  component argument. Alternative: a type check that the call returns a
  `templ.Component`; the position already says it is the `@` expression.
- **The combining function is new: `rx.Join`.** `rx.Attrs` is the marker of
  reactive attribute pairs, and templ has no function that joins attribute
  lists. `Join(parts ...templ.Attributer) templ.Attributer` mirrors
  `templ.Join` for components. It is a plain function, not a marker: the
  generator leaves it in place. It skips nil parts and panics on two
  `data-ts-ref` attributes, which HTML would reduce to the first.
- **Parameter type: `templ.Attributer`.** The rewritten forms return
  `templ.Attributer`, and the calls of package `on` and `Attr()` are typed so;
  `templ.Attributes` (a map) cannot take them.
- **Bind refused as an argument, with a new message.** Today the generator
  does not refuse `Bind`, `BindGroup`, `BindAt` or `BindField` outside a
  spread: it writes the value form, which is wrong on a `select`, a
  `textarea` or an input with its own value. As a component argument (also
  through `Join`) it is refused, since that element is never seen; a binding
  kept in a variable keeps today's behaviour, out of this change's scope.
- **Class and Style stay refused.** The generator merges them with the
  element's own class or style only when it sees the element; a forwarded one
  would stand beside the component's static `class`, and HTML keeps the first
  attribute. Their message already says so.

- **A handler's or trigger's marker is built at the spread.** `OnRef`,
  `HandlerRef` and `TriggerRef` check their reference and captures (a
  signal of another render among them) when the value is made, and encode
  the captures, which records them in the page's signal table, when templ
  calls `Items()` to render the spread; `Join` reads its parts there too. A
  component that never spreads its parameter (`if admin { <button { attrs...
  }> }`) then writes neither the marker nor the signals it captures.
  Alternative: build at the call, as before; a page for a visitor the
  component hides the element from would still carry those signals' values.
  A ref's `Attr()` records nothing in the table and stays built at the call.

- **A warning for a ref beside a value.** `<dialog { own.Attr()... } {
  attrs... }>` gives two `data-ts-ref` when `attrs` carries the caller's ref,
  and HTML keeps the first: the caller's `dlg.ShowModal()` would do nothing.
  The generator warns on an element that spreads a ref's `Attr()` next to a
  spread that is no marker call (a parameter or a variable), as
  `foreignSpreads` does for `Class` and `Style`, and names `Join`, which fails
  the render on two refs. A warning, not an error: the value may carry no
  ref. Alternative: a check in the browser; it would come after the page
  shipped.

## Risks / Trade-offs

- [Two refs on one element through two separate spreads, the caller's and the
  component's own, stay silent: HTML keeps the first `data-ts-ref`, and
  neither the server nor the browser sees the element's attributes together]
  → `Join` panics on two refs; the generator warns on a ref spread beside a
  value; the docs tell a component that has its own ref to spread
  `Join(own.Attr(), attrs)`.
- [A nil `templ.Attributer` spread fails in templ's runtime (it calls
  `Items()` on it)] → the docs tell a caller with nothing to forward to pass
  `Join()`; `Join` skips nil parts.
- [A component that spreads its parameter on two elements writes the same
  markers twice] → as for a direct spread inside a loop; the docs say one
  element.
