## Why

A session can end without a request of its visitor: a back-channel logout of
an identity provider, an administrator who removes a member, a job that
expires sessions. The live connections it had opened stayed until their
maximum age, and the application had no call that ended them.

## What Changes

- `ui.EndSessions(ids...)` ends with `["reconnect"]` every live connection of
  this process whose session is one of the ids, those still at their checks
  included, from any goroutine, inside a request or outside. Each page
  connects again and its guards run again.
- It ends connections only: no cookie and no row of the application's store
  changes.
- Not covered: connections held by another process, so an application with
  replicas calls it in each; connections of an application with a session
  cookie of its own, which the framework knows no session of.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `live-shards`: ADDED "Connections of sessions ended from another request".

## Impact

`ui/session.go` (new `ui.EndSessions`) and `ui/livehub.go`;
`docs/securityanswers.md`, `docs/sessions.md`, `docs/liveshards.md`,
`docs/packages.md`. One new exported function.
