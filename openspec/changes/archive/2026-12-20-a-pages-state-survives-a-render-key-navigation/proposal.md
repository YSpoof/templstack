# Proposal

## Why

Three branches merged with no change of their own:

- A navigation that changes a render key and stays on the page reset every
  `State` of the page: a counter, an open panel or a typed note was lost to a
  pager link, though a visitor would call it the same page. The page's `State`
  now survives, where it is the same one.
- `Peek` got stricter: a function literal that markup or a block runs could
  hide a peek the browser does not follow, a peeked receiver's own reads were
  taken as not followed, and the render keys note repeated on every rebuild of
  `templstack dev` and was written for packages a failed run left unwritten.
- A pure move of code (`orch/split5/build`) changed no behaviour and needs no
  requirement.

## What Changes

- `url-state` ADDED "A navigation that changes a render key keeps the page's
  State": when a `State` is the same one (site, unconditional path, type), the
  seed classes (constant kept, keyed kept unless its key changed, unknown and
  without a wire type started again), member `k` of the signal table and
  `$.seed` in a view, the development note when the lists differ, what is kept
  besides (open dialogs and popovers, focus, selection by `id`, not the scroll)
  and what is not (unbound field text, refs, effects, `on.Mount`, the `State`
  of shards inside the page), a shard whose argument is kept asks once, a `Set`
  followed by a link is compared with the address as written.
- `url-state` MODIFIED "Render keys" (what the navigation keeps and resets;
  only the signal `Peek` is called on is not followed), "A navigation that
  changes a render key shows the page" (a fresh load but for the kept `State`),
  "The generator warns of a field bound to a render key" (the line number of the
  scenario), "Peek reads a value without following it" (the receiver's reads, a
  literal that markup or a block runs is refused with the use that runs it) and
  "The generator notes the render keys of a package" (in `templstack dev` on
  the first generation and when a package's render keys changed; after the
  write phase, for a package the run wrote; once under `-mark`).
- `reactive-expressions` "Signals": only the signal `Peek` is called on is read
  untracked; its receiver is evaluated as any expression.
- `client-reactivity` "Derived value that reads no state": a `Derived` that
  reads state only through `Peek` warns that it never changes, with its own
  text.

## Impact

`internal/templgen/statekeys.go`, `internal/templgen/renderkeyrewrite.go`,
`internal/templgen/renderkeys.go`, `internal/templgen/reactivity.go`,
`internal/templgen/staledecl.go`, `rx/ref/seedkeys.go`,
`internal/render/table.go`, `internal/render/tableread.go`,
`internal/render/context.go`, `browser/regionState.js`, `browser/wire.js`,
`browser/signalTable.js`, `browser/region.js`, `browser/navigatePage.js`,
`browser/runtime.js`, `browser/expr.js`, `cmd/templstack/dev.go`,
`cmd/templstack/renderkeys.go`, `cmd/templstack/run.go`, `docs/urlstate.md`,
`docs/reactivity.md`. No other change to the code: this change only writes
down what is built.
