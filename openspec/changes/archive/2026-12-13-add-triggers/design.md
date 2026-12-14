# Design

## Context

Handlers of package `on` bind DOM events (add-window-events,
add-handler-options). Their listener is owned by the element's part of the
page: navigation in place, a shard rendered again or a disposed page
removes it. Triggers follow the same model for an IntersectionObserver, a
ResizeObserver and a timer.

## Goals / Non-Goals

**Goals:** the three common non-event reactions, with the lifetime and the
token of handlers, and no hand-written JavaScript.

**Non-Goals:** a visibility ratio or root margin; leaving the viewport (open
question); `requestAnimationFrame`; timers that outlive their element;
mutation observers.

## Decisions

### 1. Names and shapes in package on

`on.Visible(func(), options...)`, `on.SizeChange(func(w, h int),
options...)`, `on.Interval(d time.Duration, func())`. Plain functions beside
the generated ones, with their own handler types: `Visible` and `Interval`
take `func()` (no `Event`: there is no event to read), `SizeChange` a
`func(int, int)`. `on.Resize` already binds the `resize` event (the window's,
and a video's), so the size trigger is `SizeChange`; the names are checked
not to meet an event of the tables. Rejected: one `on.Observe(kind, f)`
(stringly typed), and the observer as an option of `on.Event` (a trigger is
not an event).

### 2. Visible: entering only, threshold zero

The handler runs each time the element goes from not intersecting the
viewport to intersecting it, by any pixel (threshold 0, the viewport as
root). An element visible when it is bound counts as entering: a page that
renders a "load more" sentinel already in view loads at once. With
`on.Once` the observer stops after the first run. Leaving the viewport has
no form: one shape, `func()`, reads simplest, and the uses found (lazy
content, infinite lists, analytics, start an animation) need entering only.
A hidden element (`display: none`) never intersects.

### 3. SizeChange: border box, whole pixels, the first observation counts

The handler gets the element's `offsetWidth` and `offsetHeight`: the border
box in whole CSS pixels, untransformed, independent of writing mode. It runs
when the observer reports a change and the pair differs from the last one
given, so sub-pixel changes that round alike do not call it. The first
observation counts: the server cannot know the size, so the handler runs
once with the size the element has when it is bound. `on.Debounce` and
`on.Throttle` apply, for a handler that should not run during a drag.
Elements without an offset size (SVG) report 0 by 0.

### 4. Interval: a timer chain, paused while hidden

`on.Interval(d, f)` runs `f` every `d`, measured from the end of the
previous run: when `f` returns a promise (it awaits a procedure), the next
run is scheduled after it settles, so runs never overlap. `d` is a constant
whole number of milliseconds from 100 ms (a minimum, so a page cannot spin)
to one hour. While `document.visibilityState` is `hidden` no run happens;
when the page shows again, a run whose time has passed happens at once and
the chain continues. The first run comes `d` after the element is bound:
the server rendered the starting state. A run still under way after 30
seconds is reported once in the console, as an effect's is: a handler that
never settles would stop the interval silently.

### 5. Protocol: kind t

`data-ts-REF="TOKEN t NAME[/OPTIONS] PAYLOAD"` with NAME `visible`, `size`
or `interval`. OPTIONS follow the grammar of handler options: `once` for
`visible`; `debounce:MS` or `throttle:MS` for `size`; `every:MS`, required,
for `interval`. The rules are `render.ValidTrigger` and
`parseTrigger` in `browser/options.js`, pinned by the new key `triggers`
of `browser/testdata/markers.json`, and `t` joins its `kinds`. Rejected:
kinds per trigger (three letters for one mechanism) and the event kind `e`
with reserved names (`visible` is a valid custom event name).

### 6. Server form

`ref.TriggerRef(ctx, name, ref, every, options, handler, captures...)`:
`every` is the interval as written in the template (zero for the others), so
the template's `time` import stays used, and `options` is `ref.Options(...)`.
The handler is typed `any`: its shape was checked by the function of `on`.

### 7. Translator

A handler of type `func(int, int)` is already in the vocabulary (int
parameters, no result); the runtime passes BigInts, as for every int. A
coherence case pins that the two parameters arrive in order.

### 8. Runtime

`browser/triggers.js` binds kind `t` with the element's owner: disposing it
disconnects the observer or clears the timer and removes the
`visibilitychange` listener. A shard rendered again binds its new content anew, kept
elements too, like handlers: `Once` and the last size are per binding, so a
kept element's `visible/once` may run once more and `size` reports again;
the new content is the server's new render, whose state starts over. A browser without the observer reports the
binding as skipped. A run is a handler run (`reportFailure`).

## Risks / Trade-offs

- [An interval on many elements makes many timers] → each element's chain
  is independent and paused while hidden; documented.
- [IntersectionObserver callbacks are asynchronous] → `Visible` may run a
  frame after the element appears; documented.

## Open Questions

- Leaving the viewport: recommend a later `on.Hidden(func())` trigger if a
  real need shows (pausing a video), rather than a `func(bool)` shape.
- Visibility ratio or root margin options: recommend waiting for a need.
