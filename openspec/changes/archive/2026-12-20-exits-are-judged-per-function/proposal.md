# Proposal

## Why

A review of "The page's State is kept across a navigation that changes a
render key" against the generator (`internal/templgen/statekeys.go`,
`statevary.go`) found the exits rule worded more broadly than the code: exits
are judged per function, and the wrapping a `defer` or a `go` writes covers
less for a goroutine than for a deferred render.

## What Changes

- `url-state` MODIFIED "The page's State is kept across a navigation that
  changes a render key", whole: rule (9) says a `return` counts for its own
  function (a `return` in a component's children ends the children alone; one
  in the same `{{ }}` block after a one-line `if … { return nil }` starts
  again), and a template or a children block that holds a `goto`, a label, a
  `defer` or a `go` is conditional as a whole; the deferred renders run inside
  the wrapping, a goroutine is covered only while its function runs and one
  that renders later is outside every rule; a function that jumps wraps a
  `{ children... }` render too (`Repeated`).

## Impact

- Specs: `url-state`. Code: none.
