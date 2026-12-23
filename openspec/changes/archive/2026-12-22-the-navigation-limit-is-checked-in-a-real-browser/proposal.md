## Why

The 30 s limit of a navigation in place was tested against the fake window
and fake timers alone. What a real browser does when the limit passes (the
held fetch ended, the document load, Back to the page left) had no check.

## What Changes

- A Chrome case follows a link whose fetch the server holds and waits the real
  30 s, under both drivers
  (`browser/e2e/navlimit_e2e_test.go`).
- `docs/timelimits.md` names it.
- No behaviour changes: the requirement's text is as it was, with one scenario
  added.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: MODIFIED "A navigation in place has a time limit"
  (scenario "A held answer in a real browser" added; text unchanged).

## Impact

`browser/e2e/navlimit_e2e_test.go`, `docs/timelimits.md`. Specification only:
no code is changed here.
