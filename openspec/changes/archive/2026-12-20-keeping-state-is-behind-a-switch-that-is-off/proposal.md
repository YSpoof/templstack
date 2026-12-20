# Proposal

## Why

Keeping the page's `State` across a navigation that changes a render key
(archived `2026-12-20-a-pages-state-survives-a-render-key-navigation`, then
`2026-12-20-a-value-moves-only-from-a-state-to-itself`) is not safe to ship.
It failed four review rounds for the same class of defect: a kept value
reaching another `State` (a note's text in a search, a draft saved onto
another record, a row's open flag on another row). Each round's fixes closed
the cases found and the next round found another. The third round added the
prefix rule, the unknown component values and calls and the `return` rule; the
fourth, decisive round blocked, and the rule set for it was: if it blocks, the
release ships with the feature OFF.

Open findings of the fourth review (not fixed in this tree; the follow-up
`keep3` prepares the fixes):

- A component written in Go that loops (a `kit.Feed()` that renders `Card(p)`
  in a Go loop) keeps each row's `State`: no `VaryIn` is written in Go code and
  the call has no arguments, so it is not wrapped. Card 2 of page 2 showed
  expanded.
- A tagless `switch` (`default` first) and a `for` without a condition are not
  seen as structures on the server, though the view wraps them.
- A `Derived` given whole to a component counts as "given whole" and is kept,
  where the docs say it starts again; only `State` and `Query` signals should
  count.
- The default for bound text: a `State` seeded with a constant and bound to a
  text control keeps its draft across a record change (worst case: saved onto
  another record). The owner decides whether a string `State` bound to a text
  control should start again by default and bool and number `State` be kept.
- Notes: the arguments of `ui.*` component calls are not checked; mutable
  package-level values count as render-invariant; a component without arguments
  that reads the record itself keeps its `State`.

So the feature is behind an internal switch, `render.KeepState`
(`internal/render/keepstate.go`), that is off. A released application keeps
nothing: the behaviour before the feature. Only this repository's tests turn
it on. Branch `orch/off1/build` made the switch; the requirement of the earlier
changes said kept `State` as a fact and no longer tells the truth of this tree.

Three units built on the way had no change of their own; one needs no new text:

- Forms (`orch/form2/build`, second round): the textarea's first line break,
  `ui.Again` showing a sent zero and the password field written twice are
  already specified, with scenarios, by the archived
  `2026-12-20-a-value-moves-only-from-a-state-to-itself` (`forms` "Values
  written by Field", "Values written by Field after Again", "A password field
  is written as no other control that shows what was sent"; `client-reactivity`
  "Initial content of text areas and selects"). Nothing is written for them.
- The prefix rule and the unknown component values and calls
  (`orch/keep2/build`, last round) and the switch (`orch/off1/build`) are
  written here.

## What Changes

- `url-state` MODIFIED "A navigation that changes a render key keeps the page's
  State", whole: its first statement is that keeping is behind an internal
  switch that is off (a released application writes no member `k` and no
  `data-templstack-keepstate` mark, the runtime keeps nothing, and the `State`,
  refs, dialogs and focus start again as on a fresh load); then, "with the
  switch on", the rules as built, each scenario prefixed so that none reads as
  released behaviour:
  - THE PREFIX RULE replaces "each position is judged alone": keeping stops at
    the first position where the old and the new entry differ in identity, site,
    type or keepable-ness, or where the old list ends; nothing at or after it is
    kept;
  - what a component VALUE renders (`@c`) is unknown;
  - a component CALL is unknown territory unless every argument is
    render-invariant or a signal given whole; the children of a call are judged
    where they are written;
  - a `State` after a `return` written in a statement of its template is
    unknown;
  - the development note names the first `State` that differs.
- `url-state` MODIFIED "Render keys" and "A navigation that changes a render key
  shows the page", whole, where they said that the page's `State` is kept: it
  starts again, and the exception for `data-local` elements is the switch on.
- No other requirement states kept `State` as a fact (`client-navigation` and
  `reactive-expressions` checked): "A navigation within a frame keeps the
  layouts" is about layouts, not the page's `State`.

## Impact

`internal/render/keepstate.go`, `internal/render/table.go`, `ui/head.go`,
`browser/bind.js` (`readKeepState`), `browser/regionState.js`,
`internal/templgen/statekeys.go`, `docs/urlstate.md` ("Render keys": the page's
`State` starts again). No other change to the code: this change only writes down
what is built.
