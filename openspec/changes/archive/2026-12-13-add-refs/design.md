# Design

## Context

A handler's body is Go translated to JavaScript; its captures travel in the
marker's payload, typed by descriptors (`s`, `p`, scalars, structs,
slices). Signals have identities numbered per render and per shard
instance (`N`, `"INSTANCE:N"`). Markers carry the render's token. Nothing
lets a handler reach an element.

## Goals / Non-Goals

**Goals:** the DOM acts that have no state equivalent, from handlers and
effect functions, with no hand-written JavaScript and no access to the
element beyond a fixed list.

**Non-Goals:** reading from an element (size, scroll position, selection);
methods with arguments computed at run time; refs to elements of another
render or passed to shards.

## Decisions

### 1. `Ref(ctx)` returns an `ElementRef`, beside `State`

A ref is a value of the render like a signal: `{{ box := Ref(ctx) }}`. A Go
function and a type cannot share a name, so the type is `ElementRef`;
`Ref` reads like `State`. Two names in package `rx`, pinned by
`rx/exported_test.go`. Rejected: a package `ref` of its own (`rx/ref` is the
generated forms' package) and a method on a signal.

### 2. Identity: the signal numbering

`Ref` takes its identity from `render.NextID`, so it is unique in the page,
scoped to the shard instance it is created in (`"2:0"`), and the same on a
render again of the shard. It is not state: a shard request does not carry
it back.

### 3. The element: `box.Attr()`

`<input { box.Attr()... }/>` writes `data-ts-ref="TOKEN ID"`. It renders
directly (the ref holds its render, so it needs no rewrite and no ctx). A
second element with the same ref fails the render with
`rx.Ref: ref N is already on an element; a ref names one element`; the
generator refuses two `Attr()` spreads of one ref in a template (also in
the two branches of an `if`, which keeps the rule simple), an `Attr()` that
is not a direct spread, and an `Attr()` inside a loop that does not declare
the ref: a page tested with one item would fail with two.

### 4. Methods: a fixed list, each one DOM call

| Go | DOM |
| --- | --- |
| `Focus()` | `focus()` |
| `Blur()` | `blur()` |
| `Select()` | `select()` (text fields) |
| `ScrollIntoView()` | `scrollIntoView({ block: "nearest", inline: "nearest" })` |
| `Click()` | `click()` |
| `ShowModal()`, `Show()`, `Close()` | the `<dialog>` methods |
| `ShowPopover()`, `HidePopover()` | the popover methods |
| `Reset()`, `RequestSubmit()` | the `<form>` methods |

`ScrollIntoView` scrolls as little as needed: a list that shows a new item
should not jump it to the top. Rejected: `TogglePopover` (state decides),
`setSelectionRange` and `scrollTo` (they need arguments). On the server
the methods do nothing; they are called only from handlers and effect
functions (the translator refuses them in a reactive value, which would run
on each change).

### 5. In the browser

The capture type `r` decodes to an object with one function per method.
`browser/refs.js` keeps, per page, the element each identity names:
binding `data-ts-ref` registers it under the element's owner; disposing the
owner removes it, only if it still names that element of that owner (a
shard morphed in place keeps the element and binds it again before the old
owner goes). A method looks the element up when it runs: absent or not
connected, it does nothing; an element without the method does nothing, and
development mode logs `templstack: ref N: <div> has no method showModal`
once per ref and method. A method that throws because of the element's
state (`showPopover` without `popover`, `showModal` on an open dialog) does
nothing too, so the rest of the handler runs; development mode logs
`templstack: ref N: showModal failed: InvalidStateError` once. The registry is per page, keyed by the page's
signals map, which its shards share. When two elements announce one ref
the latest binding wins: a shard rendered again binds its new content
before the old content's owner is disposed, so refusing the second would
refuse the new content. The server never renders two (decision 3), and a
forged marker lacks the token.

### 6. Protocol and the hook in wire.js

The payload entry of a ref is its identity, as for signals (`3`, `"2:0"`).
The descriptor grammar gains `r` at the top of a capture's type. Decoding a
capture lives in `browser/wire.js`, which another unit owns now: the hook is
three lines, a case in `parseAt` and one in `decodeCaptures` that calls
`decodeRef` of `refs.js`. Reported for the merge.

### 7. Focus trap: not built, a follow-up

`{ Trap(open.Get())... }` would keep the focus inside an element while the
condition holds. Doing it correctly means finding the focusable elements as
browsers do (disabled controls, `inert`, `hidden`, `details` closed, shadow
roots, iframes, radio groups that take one tab stop), handling Tab and
shift+Tab at both ends, focus moving in by a click, and an element without
anything focusable. That is not small. `<dialog>` with `ShowModal()` traps
the focus natively and is in this change, and `inert` on the rest of the
page covers custom menus. Written down as a follow-up.

## Risks / Trade-offs

- [A hook in an off-limits file] → three lines, no reformatting; the merge
  takes them with the other unit's changes.
- [A ref read by a reactive value] → refused by the translator: a ref has no
  value.

## Open Questions

- `Trap` (decision 7): recommend a later change, after `inert` and
  `<dialog>` have been tried in the examples.
- Methods with constant arguments (`ScrollIntoView` with a block position,
  `Focus` without scrolling): recommend waiting for a need.
