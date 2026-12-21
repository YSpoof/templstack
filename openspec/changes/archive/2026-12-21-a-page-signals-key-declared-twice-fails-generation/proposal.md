# Proposal

## Why

Three commits (`157a2bf92`, `36b27f479`, `976430f0e`) and the tests after them
were built without a change of their own, and they change rules written into
`url-state`, `snapshots` and `page-views`.

- The server panics on the second declaration of one key of URL state (`Query`
  and `QueryFlag` share it) or of a snapshot in one render. A template that
  declared one twice never rendered, and nothing said so before the first
  request. `internal/templgen/keytwice.go` (`keysTwice`, called at the end of the
  page check in `query.go`) now refuses it at generation.
- A page's view declared a `Query`, `QueryFlag` or `Snapshot` in a loop's body or
  a component's children as it would anywhere; the server refuses its second
  evaluation, so the view now stops there (`stopDeclaredRepeated` in
  `pagestate.go`, `blockcalls.go`), as the inline form does.
- The page-views scenario "Two calls of one key" cited a test case (`Twice` of
  `testdata/inlinequery`) that the same commits removed: two inline calls of one
  key are refused at generation.

## What Changes

- `url-state` MODIFIED "Keys of URL state": the generation check, its message,
  what it follows (declared or written where used, a template of the package
  rendered there, also of another file or generic or in a cycle), what it does
  not refuse, and where the scan stops (`@ui.Fail`, `@ui.Redirect`,
  `@ui.Moved`, a template that ends so; not `@ui.NotFound`, not an end in an
  `if`).
- `snapshots` MODIFIED "Declaring snapshot state": the same check for
  `Snapshot`; one key as `Query` and as `Snapshot` is fine.
- `page-views` MODIFIED "A page signal written where it is used": two inline
  calls of one key are no longer said to get two names (refused instead); the
  stale scenario "Two calls of one key" says the refusal instead, and "Storage,
  memory and snapshot" (`Kept`) and "A component's own body" (`OwnPlace`) are added.
- `page-views` ADDED "A declared page signal that repeats stops the view": a
  declared `Query`, `QueryFlag` or `Snapshot` in a loop's body or a component's
  children stops the view; in an `if` branch or a storage signal in a loop it
  keeps it.

## Differences from the rule sentences (the code wins)

- The page-views test is `TestInlinePageSignalPositions` (not
  `TestInlinePageSignals`) over `testdata/inlinequerypos`; `Kept` and `OwnPlace`
  are `TestInlinePageSignals` cases of `testdata/inlinequery`.
- A "template nothing renders fails too" has no case of its own: every template
  of the fixture is one nothing renders, and each of those is refused.

## Notes: declarations the check misses

Not refused at generation, though the server panics when both declarations run
(`rx/query.go`, `internal/render/query.go`): a declaration outside an `if` and
another inside it, in a loop, in the children of a component rendered twice, in
a function literal, on the right of `&&` or `||` beside one on the left; a
component value rendered twice; a template given as an argument; a method
template; a callee that declares conditionally rendered with both outcomes
running. Storage signals are never an error (`rx/storage.go`: one signal per
key). These are pinned by `Sometimes`, `Operands`, `Maybe`, `Values`, `Methods`
in `testdata/keytwice`, but are not requirements.

## Untested

None found: each built behaviour has a test case.

## Impact

`internal/templgen/keytwice.go`, `query.go`, `pagestate.go`, `blockcalls.go`,
`pagestops.go`, `docs/urlstate.md`, `docs/pageviews.md`. Specification only: no
code is changed here.
