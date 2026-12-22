## Why

`ui` imported Go's package `testing` for one call, `testing.Testing()`, to
tell a test binary from a program for the panics of a misuse of `Invalidate`
and `Emit`. Importing it links all of `testing` (its flags included: a program
then registers `-test.*` flags) into every application. A program should carry
nothing of the test machinery.

## What Changes

- `inTest` (`ui/live.go`) tells a test binary by `flag.Lookup("test.v") !=
  nil`: `go test` registers its flags when the test binary's main starts, so
  every test sees it; package `testing` is no longer imported by `ui`.
- `docs/testingfeatures.md` says package `uitest` imports `testing` (which is
  why `CapTimeLimitsForProcess` stays behind a build tag) and the packages a
  program imports link none of it, and how a real-browser check meets the
  console line of a capped call.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `test-helpers`: ADDED "A program links no package testing".
- `live-shards`: MODIFIED "Invalidate on a shard that is not live" (scenario "A
  test binary"). The text of that requirement, and of "Misuse of a server
  event" of `server-events`, already say "in a test binary" and stay true; the
  scenario of `server-events` needs no change.

## Impact

`ui/live.go`, `ui/nolinktesting_test.go`, `docs/testingfeatures.md`.
Specification only: no code is changed here.
