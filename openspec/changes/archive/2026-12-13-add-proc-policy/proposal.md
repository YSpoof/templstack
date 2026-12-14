# Proposal

## Why

A procedure called while a call of it is still under way starts a second,
overlapping call; every answer reaches its own handler. That is right for a
counter, wrong for three other common cases: a pay button clicked twice sends
two payments, a search box typed fast shows whichever answer arrives last, and
a list of edits saved one by one can reach the server out of order.
`Pending()` lets a template disable a button, but not every caller is a
button, and a disabled button is still clicked twice before the page updates.

## What Changes

- A procedure takes an optional call policy where it is declared:
  `ui.NewProc1("pay", fn, ui.Drop)`. The policies are `ui.Overlap` (today's
  behaviour, the default), `ui.Drop` (a call while one is under way does
  nothing), `ui.Latest` (a new call aborts the earlier one in the browser,
  whose result is ignored) and `ui.Queue` (calls run one after another, in
  order).
- The policy is per procedure and page, not per arguments.
- A call that is dropped, or replaced by a later one, stops its handler at
  the `Call` without an error report and without changing `Failed()`, as a
  redirected call does.
- The policy reaches the browser in the procedure's payload entry: the name
  alone for `ui.Overlap`, so pages of existing procedures do not change, and
  `[name, policy]` otherwise. A new shared table,
  `browser/testdata/procedures.json`, pins the policy names on both sides.
- The policy is a browser behaviour. The server does not enforce it: another
  tab, a reload or a script can still call twice, and a call the browser
  replaced may still run to its end on the server. The documentation says so.

Not in this change: per-argument policies, debouncing, server-side
de-duplication.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `procedures`: declaring a procedure with a policy; what the server does
  (nothing new) and what it does not guarantee.
- `browser-runtime`: the four policies, the payload entry, what a dropped or
  replaced call does to its handler, `Pending()` and `Failed()`.

## Impact

- `ui/policy.go` (new), `ui/proc.go` (`NewProc0..3` take the policy;
  `registerProc` records it), `internal/render/payload.go` (the payload
  entry), `browser/policy.js` (new), `browser/wire.js` (`sharedProcedure`,
  `procedure`, the procedure branch of `decodeCaptures`),
  `browser/testdata/procedures.json` (new), `browser/embed.go` (the embed
  list), tests, `docs/server.md`, `docs/reactivity.md`, `docs/security.md`,
  `docs/reference.md`.
- Source compatible: the policy is a variadic last argument.
