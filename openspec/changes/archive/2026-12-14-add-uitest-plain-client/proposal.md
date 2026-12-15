# Proposal

## Why

`uitest.Client` always sends HTTPS requests to `localhost` with
`Sec-Fetch-Site`. A handler behind `ui.PlainHTTP` therefore answers it with
the cookies of the secure form, and the cross-origin check never takes the
path a real browser on `http://192.168.1.5:8080` takes: such a browser sends
no `Sec-Fetch-*` header, because the origin is not trustworthy, and the check
compares `Origin` with `Host`. An application cannot test its plain cookies,
its session over plain HTTP, or that fallback; nor that a handler served over
plain HTTP by mistake with `ui.Hosts` keeps no framework cookie.

## What Changes

- New `uitest.NewPlain(t, h, host)`: a client whose origin is `http://host`,
  as a browser on a plain HTTP page outside localhost. `host` is checked
  with the rules of an entry of `ui.Hosts`.
- Its requests: no TLS, `Host: host`, scheme `http`, no `Sec-Fetch-Site`,
  `Sec-Fetch-Mode`, `Sec-Fetch-Dest` or `Sec-Fetch-User`; `Origin:
  http://host` where the HTTPS client sends `Origin`. The runtime's headers
  are unchanged.
- Its jar stores no cookie with `Secure` or a `__Host-` or `__Secure-` name,
  as a browser on that origin; `Cookie`, `SetCookie` and `Answer.Flash` use
  the plain names.
- `With` keeps the origin; `Do` sends to the client's origin.
- The HTTPS client does not change.
- Documentation: "Plain HTTP" in `docs/testing.md`, two recipes (a shard
  requested signed out, a cookie of the application's own name), and
  `NewPlain` in `docs/reference.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `test-helpers`: a client of a plain HTTP page; what its requests carry;
  `Do` to the client's origin.

## Impact

- Code: `ui/uitest/client.go`, `ui/uitest/submit.go`, `ui/testread.go`,
  `ui/testwire.go`, `ui/internal/link/link.go`, their tests.
- Public API: one new function, `uitest.NewPlain`.
- Docs: `docs/testing.md`, `docs/reference.md`.
- No dependency change.
