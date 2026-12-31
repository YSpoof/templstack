# Proposal

## Why

- Without Web Locks a tab was told that it leads at once, while the page was
  still being bound: an `Effect` on a `Leader` signal started from `true` and
  never ran, so the work of the leading tab never started there.

## What Changes

- `browser/tabLock.js` tells the lead in a later task also where no lock can
  be had, and not once it was given up: a leader signal is `false` while its
  page is bound, with locks or without.

## Impact

- On plain HTTP outside localhost, and in a sandboxed frame, a leader signal
  is `false` for one task before it turns `true`.
