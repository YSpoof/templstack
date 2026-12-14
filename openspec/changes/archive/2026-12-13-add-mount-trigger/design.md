# Design

## Context

A shard rendered again disposes its content's bindings, morphs the answer
into the old nodes and binds the result anew in one task, then restores
focus (`browser/runtime.js`, `replace`). The morph keeps an element as the
same node. A navigation in place replaces the body; an element kept whole
with `Keep()` is never bound.

## Decisions

### When the handler runs: a microtask after the binding pass

The mount trigger queues its run with `queueMicrotask` when it is bound.
The run comes after the whole synchronous pass: element references and
sibling bindings of that pass exist, and the focus a shard's update
restores is already back, so a focus the handler moves is not undone. It
runs before the next paint, so no frame shows the old focus.

Alternative: an animation frame. Browsers pause frames in a hidden tab, so a
row added while the tab is hidden would wait, and another render could
replace the row first; it adds a frame of delay for no gain.

At run time the handler runs only when its part of the page still lives
and the element is in the document: a part released (the row replaced by
another render) or an element removed before the microtask runs nothing.

### A kept element is told from a new one by remembering it

A module-level `WeakMap` maps each element to the references of the mount
handlers that ran on it. A binding of an element whose reference is there
queues nothing, and the run checks again (two passes in one task). The
entry is written when the handler runs, not when it is bound, so an element
bound by a pass that was released before the run still runs it when bound
again. Keyed by reference, two mount handlers on one element each run once.
The morph is unchanged; weak keys let removed elements be collected.

## Risks / Trade-offs

- A kept element whose mount handler changes reference (another template
  position renders it) runs the new handler once. → Documented as once per
  element and handler.
- The mount follows the node, not the item: without unique keys rows match
  by position, so a row added at the top takes the old first node and the
  mount runs on the last row. → Documented: rows need a unique
  `data-templstack-key`.
- Order against `templstack:shard` and `templstack:navigate` depends on a
  view transition and the driver. → Documented as not to be relied on.
- Focus after a navigation in place: observed in Chrome
  (`browser/e2e/mountnav_e2e_test.go`) under both drivers, a focus a mount moves
  stays. The Navigation API skips its focus reset when focus moved during
  the navigation, and the mount's microtask runs inside the intercept
  handler. No holding of mounts is needed.
