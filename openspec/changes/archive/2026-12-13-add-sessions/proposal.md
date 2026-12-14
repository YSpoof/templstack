# Proposal

## Why

There is no way to set a cookie from a page, a layout, a shard, a procedure
or a form handler: pages cannot reach the response, and procedures answer
through the framework. So there is no sign-in either. Every application would
write its own token handling, and the safe parts (random tokens, hashing,
rotation, cookie flags, cache rules) are the parts that are easy to get wrong.

## What Changes

- Cookies: `ui.Cookie(ctx, name)` reads and `ui.SetCookie(ctx, name, value,
  maxAge)` sets, from any server code the framework runs: components (their
  `ctx`), procedures and form handlers (`*ui.Cx` becomes a
  `context.Context`), shards, endpoints and middleware of a generated
  handler. A render is in memory, so cookies set during it go out with its
  answer, also with a redirect; a failed render's cookies are dropped.
- Safe defaults, not options: `Path=/`, `HttpOnly`, `SameSite=Lax`, `Secure`
  and the `__Host-` prefix. In development mode (`TEMPLSTACK_DEV=1`) neither
  `Secure` nor the prefix, so plain `http` works in every browser. Values are
  percent-encoded, so any text fits.
- Sessions, storage left to the application: `ui.StartSession(ctx, maxAge)`
  makes a new random token, sets it in the reserved cookie and returns the
  session's id, the SHA-256 of the token, which the application stores with
  its own data; `ui.Session(ctx)` gives the id of the request's session;
  `ui.EndSession(ctx)` clears the cookie. Rotation is a new `StartSession`;
  sign-out everywhere is the application deleting its rows.
- A render that read the session answers `Cache-Control: private, no-store`,
  so a browser keeps no signed-in page in its cache or back-forward cache.
- The runtime also forgets its fetched pages when the tab becomes visible
  again, so a sign-in or sign-out in another tab is not hidden by a
  prefetched page.
- A sign-in example with `add-forms`, `add-redirects` and `add-middleware`.

Not in this change: a sealed cookie carrying data (open question), sliding
expiry, a session store, flash messages, rate limiting of sign-in.

## Capabilities

### New Capabilities

- `sessions`: reading and setting cookies from server code, cookie defaults
  and development mode, when cookies reach the answer, session tokens and
  ids, rotation and end, cache rules of session-dependent renders.

### Modified Capabilities

- `client-navigation`: when fetched pages are forgotten.

## Impact

- Code: `ui` (new `cookie.go`, `session.go`; `cx.go`, `render.go`,
  `call.go`, `shardserve.go`, `formserve.go` of `add-forms`), the request
  record in `internal/render`, `ui/gen` (the generated handler installs the
  record), `internal/routes/emit.go`, `browser/navigatePage.js`,
  `examples/hello` (sign-in, sign-out, a guarded page).
- Docs: new `docs/sessions.md`; `server.md`, `security.md`, `reference.md`,
  `navigation.md`.
- Depends on `add-redirects` (cookies with a redirect answer), `add-forms`
  (the sign-in form), `add-middleware` (the guard).
- Compatibility: additive. `Cx` gains the methods of `context.Context`.
