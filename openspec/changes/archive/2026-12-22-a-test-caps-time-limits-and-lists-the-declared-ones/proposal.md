# Proposal

## Why

A branch was built without a change of its own. A test of an application that
reaches a time limit in a browser (a procedure that never answers, a resource
that stalls) had to wait the browser's 30 seconds, or the application's
declared limit of minutes, and a test could not tell which declarations wait
long. Two helpers of `ui/uitest` now exist, `CapTimeLimits` and
`DeclaredTimeLimits`, with the page's option and the runtime's cap behind the
first. No spec names them yet.

## What Changes

- `test-helpers` ADDED "A test caps the time limits of its pages"
  (`uitest.CapTimeLimits(t, d)`: whole milliseconds rounded down, 1 ms to
  2^31-1 ms else the test fails, the cleanup restores the cap it found, the
  cap is part of the head digest so a navigation in place between pages served
  under different caps loads the document) and "A test lists the declared time
  limits" (`uitest.DeclaredTimeLimits()`: procedures, forms, resources and
  shards declared with `ui.TimeLimit`, sorted by kind then name,
  `ui.NoLimit` as declared, no declaration without a limit, no stream).
- `page-rendering` ADDED "The script element carries a test's time cap": the
  option `data-templstack-timecap="MS"` of the runtime's script element,
  written only while a cap is on, on every page including an error page and a
  page rendered for a navigation in place.
- `browser-runtime` ADDED "A test's cap shortens the limit timers" (which
  requests, `min(limit, cap)`, a declared limit below the cap stays,
  `ui.NoLimit` stays unlimited, the failure is the uncapped one's),
  "The runtime reads the cap once, and a malformed one caps nothing" and
  "A navigation, the page refresh and start-up are never capped".

## Impact

Specification only: no code, no docs are changed here.
