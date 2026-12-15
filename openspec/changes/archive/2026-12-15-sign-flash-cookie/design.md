# Design

## Context

See proposal.md, "Why". The flash cookie is written by `sendFlash` and read
by `Flashed` and `declinePrefetch` (`ui/flash.go`); the test helpers read
and plant it through `ui/testread.go`. Its value is `url.QueryEscape` of
`kind:text`, which `decodeCookie` accepts only in that exact form.

## Goals / Non-Goals

**Goals:**
- A flash cookie the running process did not write is never shown and
  never declines a prefetch.
- A flash cookie the process wrote is accepted only within the flash's
  life, 60 seconds.
- One place for the key, so a later change can let an application supply it.

**Non-Goals:**
- Authenticating the application's own cookies (`ui.SetCookie`).
- The flash header `X-Templstack-Flash`: it rides the same-origin answer.
- Serving a flash across several processes (see "Open for the owner").
- Stopping a neighbouring service from planting, within its 60 seconds, a
  flash the application wrote (see "Expiry inside the seal").

## Decisions

- **Value `ENCODED|EXP|TAG`.** `EXP` is the decimal unix second at which
  the flash's life ends: the time the cookie is written plus `flashLife`
  (60 s). `TAG` is HMAC-SHA256 over `wire=ENCODED|EXP`, where `wire` is the
  cookie's name as sent (`flash` or `__Host-flash`), written in unpadded
  base64url (43 characters). `=` is no character of a cookie name, so name
  and value cannot shift into each other; binding the name keeps a tag of
  one form from verifying for the other.
- **Separator `|`.** `decodeCookie` accepts only `url.QueryEscape`'s own
  output, whose alphabet is `A-Z a-z 0-9 - _ . ~ % +`; base64url's is
  `A-Z a-z 0-9 - _`; the expiry is digits. `|` is in none, so a valid value
  holds exactly two, and it is a cookie-octet (RFC 6265) that Go's
  `http.Cookie` writes without quoting. `.` was rejected: `QueryEscape`
  leaves it as is.
- **Reading order.** The reader refuses a value longer than
  `maxCookieSize` (no sealed flash is) before any hashing; splits at the
  last `|`; recomputes the tag over the cookie's name, `=` and everything
  before that `|`, and compares the tag strings with `hmac.Equal` (no
  base64 decoding, so a tag whose unused trailing bits differ does not
  pass); then cuts `ENCODED` and `EXP`, requires `EXP` of 1 to 12 digits
  (`strconv.ParseUint`, base 10: no sign, no `_`), refuses it when the
  current unix second is greater, and decodes the flash. A value that fails
  any step reads as no flash and is deleted. A two-part value of the
  earlier build has a verifying tag but no `EXP`, and is refused.
- **Expiry inside the seal.** Without it a sealed value stayed valid until
  the process restarted: anyone once shown a flash, or able to make the
  application flash a text of theirs (`"Welcome, "+name`), could keep the
  value and plant it in another visitor's browser from a neighbouring
  service on the same host name, at any later time. The expiry bounds that
  to the 60 seconds after the application wrote the value. Within them the
  replay still works; giving each listener its own host name stops it. The
  clock is `time.Now()`; tests move it in `testing/synctest` bubbles, and
  tests that compare a written seal with an expected one run in a bubble,
  whose clock stands still, so both carry one expiry.
- **A redirect that carries the flash does not seal it again.** It sets no
  cookie, so the browser keeps the first value and its `Max-Age=60`: a
  flash carried across several redirects that together take longer than 60
  seconds is gone, by the browser's expiry and by `EXP` alike.
- **Full 256-bit tag.** The worst case fits: kind 32 bytes, `%3A` 3, text
  1024 bytes all percent-encoded 3072, separator 1, expiry 10, separator 1,
  tag 43, name `__Host-flash` 12: 3174 bytes, under `maxCookieSize` (4000).
- **Key.** 32 bytes from `crypto/rand`, made at package initialisation into
  one unexported variable, read only through `flashKey()`. The key exists
  in every mode, development mode included.
- **Test helpers.** `uitest.Client.SetCookie("flash", "kind:text")` plants
  a sealed value (the test runs in the server's process, so it has the
  key); a raw, unsealed value goes through `Client.Do` with a `Cookie`
  header, which already bypasses the client's jar. `Client.Cookie("flash")`
  reads as the server does: `link.DecodeCookie` gets the cookie's name, and
  for the flash's names only what `openFlash` opens for that name is read;
  an unsealed value or a seal for the other name reads as `""`.

## Risks / Trade-offs

- [A flash across a redirect is lost between processes or across a
  restart] → stated in `docs/sessions.md`; see "Open for the owner".
- [A fresh flash the application wrote can be replayed into another
  visitor's browser by a neighbouring service on the same host name within
  60 seconds] → stated in `docs/sessions.md` ("Security"): give each
  listener its own host name.
- [A server clock set back or forward shifts the window] → the expiry is
  checked against the same process's clock that wrote it.

## Migration Plan

A flash cookie written by an older build, unsealed or in the two-part
sealed form, reads as no flash once and is deleted: at most one lost
message per visitor during a deploy.

## Open for the owner

The owner chose the per-process key ((a) below). Two ways to serve several
processes (instances behind a load balancer):

- **(a) Leave it.** A flash across a redirect needs sticky sessions, or is
  lost when the destination lands on another instance; the flash header of
  answers in place is unaffected. Nothing to build.
- **(b) A shared key supplied by the application**, a possible later step.
  A function such as `ui.SetFlashKey(key []byte)` in `ui/flash.go`, beside
  `flashKey()`: called once before serving, it panics for a key under 32
  bytes and when called after the first request; `flashKey()` returns it
  instead of the random one. The application reads the key from its secret
  store or environment. Rotation would need a list of keys to verify
  against; not part of (b).

Follow-up idea from the audit: bind the seal to the session cookie, so a
replayed flash fails for another visitor. Limits: a visitor without a
session gets no binding; a sign-in between redirect and render loses the flash.
