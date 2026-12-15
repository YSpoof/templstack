# Proposal

## Why

Outside development mode every framework cookie gets `Secure` and the name
prefix `__Host-`, so a browser drops it on `http://` to a host other than
localhost: `ui.SetCookie`, `ui.StartSession` and a flash across a redirect do
nothing there. That stays the default, but an application that serves a LAN
or VPN console over plain HTTP in production has no way to keep its cookies.

## What Changes

- New `ui.PlainHTTP(next, hosts...)`: everything `ui.Hosts` does (same
  allowlist, same entry checks, same 403, panics that name `ui.PlainHTTP`),
  plus the application's declaration that the handler is served over plain
  HTTP in production.
- For a request that passed `ui.PlainHTTP` and arrived without TLS, every
  framework cookie (`ui.SetCookie`/`ui.Cookie`, the session's, the flash's)
  is written and read under its plain name, without `Secure`; `Path=/`,
  `HttpOnly`, `SameSite=Lax` and no `Domain` stay. A request with TLS through
  `ui.PlainHTTP` keeps the secure form.
- The decision is per request: a program with a TLS listener and a plain one
  keeps the secure form on the TLS one, and a cookie planted over plain HTTP
  is never read as the `__Host-` one.
- Development mode is unchanged: there `ui.PlainHTTP` behaves as `ui.Hosts`.
- New `ui.HostsFunc(next, allow)` and `ui.PlainHTTPFunc(next, allow)`:
  `ui.Hosts` and `ui.PlainHTTP` with the application's rule instead of a
  list, for hosts known only at run time or a rule that changes.
- `ui.PlainHTTP` silences the warning about plain HTTP without `ui.Hosts`.
- `ui/uitest` keeps working against a handler wrapped in
  `ui.PlainHTTP(h, "localhost")`: its requests are HTTPS, so the handler
  keeps the secure form, which the client's cookie helpers use.
- `examples/listeners` declares its LAN listener with `ui.PlainHTTP` and
  starts a session there.
- Outside development mode a session started over plain HTTP gets another
  id than the same token in the secure form, so a token read from the
  network is no session of a TLS listener sharing the store.
- Documentation: sessions, listeners, security, reference, server, testing,
  `examples/README.md`, comments of `ui/uitest/client.go`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `allowed-hosts`: `ui.PlainHTTP` as a second form of the allowlist, the
  rule forms `ui.HostsFunc` and `ui.PlainHTTPFunc`, and the warning they
  silence.
- `sessions`: cookie flags and names of a request declared plain HTTP.
- `flash-messages`: the flash's cookie over plain HTTP with `ui.PlainHTTP`,
  and its name in the prefetch rule.
- `tree-isolation`: the plain HTTP listener's cookies with `ui.PlainHTTP`.
- `test-helpers`: a client of a handler wrapped in `ui.PlainHTTP`.

## Impact

- Code: `ui/hosts.go`, `ui/cookie.go`, `ui/session.go`, `ui/flash.go`,
  `ui/testread.go`, `internal/render/request.go`, their tests; comments of
  `ui/uitest/client.go`.
- Public API: three new functions, `ui.PlainHTTP`, `ui.HostsFunc` and
  `ui.PlainHTTPFunc`. No option, no environment
  variable.
- Example: `examples/listeners`. Docs: `docs/sessions.md`,
  `docs/listeners.md`, `docs/security.md`, `docs/reference.md`,
  `docs/server.md`, `docs/testing.md`, `examples/README.md`.
- No dependency change.
