# Proposal

## Why

The page of `examples/triggers` counts the seconds it has been open with an
interval trigger and writes the count. The differential test captures a page
about a quarter of a second after its last change, in real time, so a run
that stalls for the better part of a second captures the count after its
first tick while the other run captures it before: the row would fail with a
difference that is no defect. The row had no entry in the list of known
differences. Six measured runs captured the same count in both runs; the
difference needs a stall, which a loaded machine gives.

## What Changes

- `differential-test` MODIFIED "The known differences": `triggers /{$}` joins
  the list as a time-driven entry that reads the count of the `ticks` span
  and nothing else; the list holds eight pages, four of them time-driven.

## Impact

`internal/differ/known.go` (one entry) and its tests. No page, no runtime
and no generated file changes.
