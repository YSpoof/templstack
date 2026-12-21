# Proposal

## Why

Keeping the page's `State` across a navigation that changes a render key
(archived `2026-12-20-a-pages-state-survives-a-render-key-navigation`, then
`2026-12-20-a-value-moves-only-from-a-state-to-itself`) was put behind an
internal switch, `render.KeepState`, that was off in every released
application (archived `2026-12-20-keeping-state-is-behind-a-switch-that-is-off`),
because four review rounds each found another way for a kept value to reach
another `State`.

The feature has since passed its fifth review and its re-review. The owner
decided the default: everything keepable is kept. The switch is gone
(`orch/on1/build`): `render.KeepState`, the mark
`data-templstack-keepstate` and every "off" path are removed, and a
navigation that changes a render key keeps the page's `State` in every
application. The specification still says the switch is off, so it no longer
tells the truth of this tree.

Two more things were built after the switch and have no text yet:

- The generator's last rules (`orch/keep4/build`): what holds `ctx` renders; a
  stale package is no template; exits (`return`, `goto`, a label, `defer`,
  `go`) are judged per function.
- The documentation (`orch/docs43/build`, `docs/urlstate.md` "The page's State
  across a render key", `docs/reactivity.md`): the twelve rules, what is kept
  besides `State`, the default and its warning, the ways out.

## What Changes

- `url-state` "A navigation that changes a render key keeps the page's State"
  is REMOVED and ADDED again whole as "The page's State is kept across a
  navigation that changes a render key" (OpenSpec refuses a MODIFIED block
  that drops a scenario, and the scenario "Nothing is kept with the switch
  off" has no place any more; a name may not be in both ADDED and REMOVED, so
  the name changes): the sentence about the switch and its "off" scenario
  are gone, every "with the switch on" prefix is gone (the rules are the
  released behaviour), the three generator rules of `keep4` are added with
  scenarios naming their tests, the exits rule covers `goto`, a label, `defer`
  and `go`, and the promises of the documentation are written: the twelve
  rules, what is kept besides `State`, the default and its warning, the ways
  out, a `State` read in a `{{ }}` statement starts again.
- `url-state` MODIFIED "Render keys" and "A navigation that changes a render
  key shows the page", whole: each says again that the page's `State` is kept
  by the rules of the first requirement (by its new name), and what still starts again (the
  refs, the effects, `on.Mount`, a half-typed field that is not bound, the
  `State` of the shards inside the page, every `State` the rules do not keep);
  the `data-local` scenario compares the kept `State` again.

## Impact

- Specs: `url-state`. No other capability mentions the switch.
- Code: none; this change writes down what the tree does.
