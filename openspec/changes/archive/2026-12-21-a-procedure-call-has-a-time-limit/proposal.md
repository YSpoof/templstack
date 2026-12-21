# Proposal

## Why

A branch was built without a change of its own. A procedure call whose
server never answered waited for ever: `Pending()` stayed true, a `ui.Drop`
procedure took no more calls, a `ui.Queue` procedure sent nothing behind it,
and an optimistic value stayed shown. A call now has a time limit in the
browser, `ui.TimeLimit` changes it per procedure, and past it the call fails
with a new reason, `timeout`.

## What Changes

- `browser-runtime` ADDED "A procedure call has a time limit": 30 seconds by
  default, from the request's send until its answer's body is read whole; a
  call waiting in a `ui.Queue` has no timer until its turn sends it, and each
  call has its own; an entry's limit sets another, `-1` lifts it (no timer).
- `browser-runtime` ADDED "A call past its time limit fails with timeout": the
  request is aborted and the call fails as for `network` in every other
  respect (`Failed()`, `templstack:error`, the handler stops, optimistic
  values end, `ui.Drop` accepts calls again, `ui.Queue` sends the next call,
  `Pending()` goes false); the outcome is unknown.
- `browser-runtime` ADDED "An abort by the runtime stays silent past the
  limit": a release or `ui.Latest` replacing the call, also at the limit's own
  moment, tell nothing and no timer outlives its request.
- `browser-runtime` ADDED "A leave handler's call has the time limit".
- `browser-runtime` MODIFIED "Procedure entries are checked": the entry may end
  with the time limit, a whole number of milliseconds from 1 to 2^31-1 or `-1`,
  and a binding that gives a procedure another limit than an earlier entry of
  the page is skipped.
- `procedures` ADDED "A procedure declares its time limit": `ui.TimeLimit(d)`
  at the declaration, `ui.NoLimit` lifts it; a duration out of range and a
  second `ui.TimeLimit` panic at start-up, naming the procedure.
- `procedures` ADDED "The time limit reaches the browser in the payload": last
  in the entry, whole milliseconds rounded down, `-1` for none, nothing for the
  default; `browser/testdata/procedures.json` pins it.
- `client-reactivity` MODIFIED "Failure texts": `timeout` joins the texts of
  `Failed()`.

Streams keep their own `StreamLimits`. Shard requests, resource reads and
submissions in place have no time limit yet: a note, not a requirement.

## Impact

`ui/timelimit.go` (`TimeLimit`, `LimitOption`, `millis`, `limitMillis`),
`ui/proc.go`, `internal/render/payload.go` (`ProcTimeLimit`),
`browser/policy.js` (`timeLimit`, `withTimeLimit`, `procedureEntry`),
`browser/procedure.js` (`callAnswer`), `browser/testdata/procedures.json`,
`docs/timelimits.md`, `docs/server.md`, `docs/reference.md`,
`docs/expressions.md`. Specification only: no code is changed here.
