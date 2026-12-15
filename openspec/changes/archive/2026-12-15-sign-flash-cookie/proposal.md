# Proposal

## Why

The flash cookie holds only the percent-encoded `kind:text`, and cookies
ignore the port: any other service on the same host name or IP (a developer
PC, a home server) can plant `flash=success%3A<text>`, and the next render
that calls `ui.Flashed` shows that text as the application's own status
line. Over HTTPS the `__Host-` prefix does not separate ports either.

## What Changes

- The flash cookie's value carries the encoded flash and a tag: HMAC-SHA256
  of the cookie's name and the encoded flash under a random key the process
  makes once at start. The tag also covers an expiry, the unix second the
  flash's 60 seconds end, so a value the process wrote is not accepted
  after it.
- `ui.Flashed` reads a cookie whose tag is missing or wrong as no flash and
  the answer deletes it, as for a value that does not decode; a prefetch is
  declined only for a cookie whose tag verifies.
- `uitest.Client.SetCookie("flash", "kind:text")` plants a sealed value, so
  tests that plant a flash keep working; `Client.Cookie("flash")` reads a
  sealed value back as `kind:text`.
- **BREAKING** (behaviour, no API): a flash written by one process is not
  shown by another, nor after a restart within its 60 seconds. Several
  instances behind a load balancer lose a flash across a redirect that lands
  on another instance. The flash header of an answer in place is unchanged.

## Capabilities

### New Capabilities

### Modified Capabilities
- `flash-messages`: the flash cookie is sealed with a key of the process;
  an unsealed or wrongly sealed cookie reads as no flash, is deleted and
  declines no prefetch.

## Impact

- Code: `ui/flash.go` (seal, open, key), `ui/testread.go` (test readers and
  planting).
- Docs: `docs/sessions.md` ("Flash messages", "Security"),
  `docs/listeners.md`.
- Tests that compared the raw value of the flash cookie, or planted an
  unsealed one, change: in `ui/` and in `examples/forms/forms_test.go`.
- No new dependency (standard library `crypto/hmac`, `crypto/sha256`,
  `crypto/rand`, `encoding/base64`). No public API.
