# Proposal

## Why

A failed page render, procedure call or shard render goes to the log
(`slog`, level error) and nowhere else. An application that wants failures in
an error tracker, a metric or an alert has to parse its own log, or wrap the
response writer to see a 500 without the error that caused it. The middleware
design (`add-middleware`, decision 7) split this off: middleware sees the
status, only the framework holds the error, the panic value and the stack.

The same request asked for work after the answer (`ui.After`). Go servers do
not freeze after an answer, as the serverless runtimes that motivate such a
function elsewhere do; what it would add over `go func()` is a recover, a
bound and a drain, which an application writes in fifteen lines with its own
policy. This change leaves it out and documents the pattern (design, decision
8).

## What Changes

- `ui.OnError(func(r *http.Request, f ui.Failure))` registers the one error
  hook of the program. A second registration panics, as a duplicate
  procedure name does; a nil function panics.
- `ui.Failure` holds `Kind` (`"page"`, `"error page"`, `"procedure"`,
  `"shard"`, `"stream"`, `"middleware"`), `Name` (the procedure's, shard's or
  stream's name, empty otherwise),
  `Status` (the status answered), `Err` (the error as logged), `Panic` (the
  recovered value, nil for an error) and `Stack` (a panic's stack as the log
  writes it: function and file:line, no argument values).
- The hook is told of exactly what the framework logs at level error: a
  page, error page, procedure, shard or stream that errs or panics, a
  refused redirect destination (of a page, an endpoint, a middleware's
  redirect or a path rule), a status outside 400 to 599, refused emitted
  events, a stream that breaks a limit or outlives it, and a middleware
  that hands a request on twice or with a context not derived from its own.
  Not told: a redirect, a status chosen with `ui.Fail` or `cx.Fail`,
  `ui.NotFound`, a refused request (400, 403, 404, 405, 413, 415), a client
  that went away, a panic in a middleware (net/http's, not the framework's).
- The hook runs after the answer is written, in the request's goroutine,
  once per failure, in the order the log has them. It has no response writer
  and cannot change the answer. A panicking hook is recovered and logged and
  is not told of itself. The answer and the log are the same with and
  without a hook.
- The log line of a panic stays as it is; the panic value and the stack are
  now also kept apart for the hook.

Not in this change: `ui.After` (left out, see design), failures of
endpoints and middleware themselves (they are the application's handlers), the
browser's failures, a list of hooks, sampling or rate limits.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: the error hook, its registration, when it runs and what
  a failure holds; failed pages and error pages reach it.
- `procedures`: failed calls reach the hook; chosen statuses and refused
  requests do not.
- `shards`: failed renders again reach the hook; chosen statuses and refused
  requests do not.
- `procedures` (streams): failed streams reach the hook, also after their
  first frame; a client that went away does not.
- `routing`: middleware misuse and a path rule's refused destination reach
  the hook.

## Impact

- Code: new `ui/failure.go` (`Failure`, `OnError`, the panic error, the
  per-request list and its report); one line at each error log site
  (`ui/render.go`, `ui/call.go`, `ui/emit.go`, `ui/shardserve.go`,
  `ui/streamserve.go`, `ui/redirect.go`, `ui/middleware.go`); the report
  deferred at the framework's entries (`Assets`, `servePage`, `behind`, a
  rule's redirect); `recoverPanic` builds the panic error.
- Docs: `docs/server.md` (a section "When something fails", the pattern for
  work after the answer), `docs/security.md` (what the hook receives),
  `docs/reference.md`.
- Builds after `add-status-flow`, `add-redirects`, `add-middleware`,
  `add-streams`, `add-sessions` and `add-path-rules` (all built).
- Compatibility: additive; nothing changes for a program that registers no
  hook.
