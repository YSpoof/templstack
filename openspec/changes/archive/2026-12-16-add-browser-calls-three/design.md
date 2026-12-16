# Design

## TargetData

`e.TargetData(selector, name)` sits beside `e.TargetMatches(selector)` and
shares its walk (`closest` from the target as the handler's element sees
it, the handler's element excluded). `e.Closest(sel).Data(name)` would add
a type of package `rx` whose only use is one method: every read of `Event`
is flat today (`e.ScrollLeft()`, `e.ClientX()`), and a value of that type
could be stored or passed, which the translator would then have to refuse.
The name is a constant of lower-case letters, digits and hyphens, so only
`data-*` is reachable, and the attribute is read with `getAttribute` from
the prototype.

## Pointer facts

`e.PointerType()`, `e.Button()`, `e.Buttons()` read the event as the
position reads do: once, on first use; "" or 0 where the event has none.
Waiting for a later `pointerup` is not offered: `on.PointerDown` that starts
`ui.After` and sets a signal, and `on.PointerUp` that clears it, make a long
press.

## Anchored popover

`showPopover({ source })` is supported by Chrome 137, Firefox 144 and
Safari 26 (fully; partly from Chrome 133, Firefox 141, Safari 18.4, without
the focus order). Older engines ignore the argument (Web IDL drops extra
arguments of a method declared without one), so the popover opens
unanchored. A browser with the option throws a `TypeError` for a source
that is not an `HTMLElement` (an SVG element): the plain call follows. The
anchor ref's element is reached through a private map of the decoded ref
objects; a ref without an element in the page gives the plain call.

## ScrollToChild options

The options of `ScrollIntoView` are translated by the same code. The block
alignment applies on the vertical axis and the same alignment on the
horizontal one (a carousel centres its slide); `AlignNearest` scrolls only
when the child is not fully visible. The position is computed from both
boxes and set with the container's own `scrollTo`, so no ancestor scrolls.

## Reduced motion

`Smooth` reads `matchMedia("(prefers-reduced-motion: reduce)")` of the
window when the call runs and passes no `behavior` when it matches, so CSS
`scroll-behavior` decides, as without `Smooth`.

## Style under a strict policy

Updates already used `setProperty`. At bind each style binding now writes
its property too when the element's style object does not hold that value
(under a strict policy the server's attribute was not applied; otherwise
the values agree and nothing is written). Before that, an element whose
style object is empty while it has a `style` attribute gets the attribute's
text through `style.cssText`, so the static declarations apply too. The
morph writes a kept element's changed `style` through `style.cssText`.

## Per-row state written after a wait

The translator reports the signals a handler sets after its first wait (a
`Set` whose call or argument comes after or contains a wait, or one in a loop
that waits). The generator warns when such a signal was declared inside a
`for` of the template. A component called per row is not followed.

## A keyed timer

`ui.AfterKeyed(key, d, fn)` keeps one timer per key and owner of the run's
timers: the page for event handlers, `on.Mount`, `on.Flash` and
`on.Failure`, so every handler of a page shares the key; the part of the
page for an `Effect` and the triggers its content runs again, as for
`ui.After`. The last call restarts it with its own function.

## Radio group in list state (not built)

`BindAtGroup(rows, key, "Field", value)` with the marker
`[SIGNAL, KEY, FIELD, VALUE]`; the radio set of a group is kept per signal,
key and field; the generator checks the field is a string field. It touches
the model runtime, the generator and `rx/ref`: not small.
