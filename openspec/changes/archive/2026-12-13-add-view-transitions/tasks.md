# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The questions of `design.md` are decided as it
recommends. Step one (groups 1, 3, 4.1, 4.2, 4.3 for shards) needs nothing
else; step two (group 2, 4.3 for navigations) waits for `add-keep-navigation`
and `add-url-state` in `show` and the drivers.

## 1. Module and tables

- [x] 1.1 Add `data-templstack-transition` to `attributes` and `transitionTypes` (`forward`, `back`, `shard`) to `browser/testdata/protocol.json` and its strict readers; add `browser/testdata/transitions.json` (ancestor chains, `off`, shard chains reaching `html`, verdict); verify the table readers pass
- [x] 1.2 Add `browser/transition.js`: `optedIn(element, { shard })`, `canAnimate(document)` (API, reduced motion, hidden), `aroundSwap(document, swap, { type, decidedBy, kept, skip })` with the kept elements' temporary names and types where supported, returning when the swap ran; verify with `browser/transition.test.mjs` and a fake `startViewTransition`: the table, "When no view transition starts", "Kept elements in a transition"

## 2. Navigations (step two)

- [x] 2.1 Wrap the swap (`show` with what `add-keep-navigation` and `add-url-state` put in it, the end of pending marks, the scroll) in `aroundSwap` in both drivers, with the superseded re-check, the handler awaiting the swap, the kept elements the keep change computes, and nothing for moves that keep the page or load documents; verify under both fakes for "View transitions are opted in", "The new state is complete when captured" and "A navigation with a view transition ends when the page is shown"
- [x] 2.2 Direction: destination index under the Navigation API; optional `index` in the History mark (written on push, kept on replace, checked by `markOf`); verify for "Transition types" and a mark without `index`

## 3. Shards

- [x] 3.1 Run the shard's `replace` through `aroundSwap` when opted in, with the owner and latest-answer re-check inside, focus restored inside, unchanged answers not animated (a hook in `bindShard`); verify with `browser/runtime.transition.test.mjs`: "View transitions around a shard morph", "Focus inside a shard transition", "Which shard updates are animated"

## 4. Docs, example, end-to-end

- [x] 4.1 Document the attribute, types, skip cases, timing, `pointer-events` during the animation, kept elements' names and cross-document transitions in CSS in `docs/navigation.md`, `docs/shards.md` and `docs/reference.md`; verify the text against the specs
- [x] 4.2 Add the isolated example `examples/transitions` (a shard that fades and slides by its update); verify with its server test
- [x] 4.3 Headless Chrome in real time: a shard that opted in updates inside a view transition of type `shard` and keeps focus; none under emulated reduced motion; step two adds a navigation per driver and `back` on back; verify `scripts/e2e.sh`

As built (step one): `browser/transition.js` (`optedIn`, `canAnimate`,
`aroundSwap`, `wholeKept`, `shardSwap`), the hook in `bindShard` (the call
of `replace` goes through `shardSwap`, with the re-check inside), the fake
in `browser/transitionFake.mjs`, tests in `browser/transition.test.mjs`,
`browser/runtime.transition.test.mjs` and the real-time Chrome test
`TestShardTransitionInRealTime` (the update ran in a view transition of type
`shard`, the kept element was named during it and not after, focus stayed).
The shard part of 4.1 (`docs/shards.md`, `docs/reference.md`) is written; the
navigation part comes with group 2. Reduced motion is tested in node only:
the real-time harness starts Chrome with fixed flags.

As built (step two): `show(prepared, { type, decidedBy, skip, superseded },
after)` in `browser/navigatePage.js` matches the kept pairs first
(`keptAcross`), names their kept nodes, and runs the swap (`swapPage` with
those pairs), the binding, the end of the marks and `after` (the driver's
scroll) through `aroundSwap`; in a transition it returns a promise that
settles when the swap ran, which both drivers await; without one nothing is
awaited. The Navigation API driver reads the type from the destination's
index against the current entry's, at the navigate event; both drivers skip
on `hasUAVisualTransition`. The History driver's mark gains `index`
(`{ key, scroll?, index? }`, written on push, kept on replace and by every
rewrite of the mark); the entry is written by `show`'s `enter` step, at the
start of the swap. Tests: `browser/navigate.transition.test.mjs` under
both fakes (the API fake's entries gained their index), and the real-time
Chrome test `TestNavigationTransitionInRealTime` under both drivers. The
example `examples/transitions` has a second page.

## 5. Integration

- [x] 5.1 Walk each scenario of both delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-view-transitions --strict` passes
