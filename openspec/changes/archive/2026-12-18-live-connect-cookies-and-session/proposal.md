# Proposal

## Why

A live connection ran the chain of each item it lists on a copy of the
request and dropped what each run set: a middleware that refreshed an access
token ran once per item, the later runs failed on the revoked refresh token,
and the cookies of the first run never reached the browser. The connection was
the one request whose middleware runs did not share a record or send their
cookies, against `How often a middleware runs`.

## What Changes

- Every chain run of a connect shares the connection's request record
  (`ui.Cookie`, `ui.Session`, `ui.OncePerRequest`); the cookies they set, a
  refusing run's included, go out with the connection's header.
- Of the `Set-Cookie` lines a run adds to its writer only the last per name,
  path and domain is kept, so the header stays bounded.
- A run that panics, whose audience fails or whose chain answers 500 or above
  sends none of its own cookies, but a session's deletion and those set inside
  a kept `OncePerRequest` function, which stay with the kept value.
- The connection belongs to the session its answer leaves the browser with:
  one a chain started, none for one it ended.
- An update of a connection's names whose checks start or end a session is
  answered 409 with the session cookie and leaves the connection unchanged;
  its answer otherwise carries the cookies of its checks.
- What a chain hands on after its run ended is ignored.
- Modified: `The connection sets no cookie` (renamed), `A connection bound to
  its session`, `What a later run of a request's middleware sees`, `A value
  kept for one HTTP request`.

## Impact

`ui/liveserve.go` (`keptNames`, `handsOn`, `lastCookieLines`,
`discardWriter`), `ui/livenames.go` (`serveNames`), `ui/once.go`,
`internal/render/request.go` (cookies kept by `Once`). Documented in
`docs/liveshards.md` and `docs/middleware.md`. No generated file changes.
