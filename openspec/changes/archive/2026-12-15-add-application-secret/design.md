# Design

## Context

`ui/flash.go` seals the flash cookie with `flashTag`: HMAC-SHA256 under
`flashKey()` of `wire=body`. Before this change `flashKey()` returned
`flashSecret`, 32 random bytes made at package initialisation. The
archived change
`sign-flash-cookie` left option (b), a shared key, as a later step; this
change is that step, with a secret the program supplies instead of a key
per purpose.

## Goals / Non-Goals

**Goals:**
- One secret per program, set once at start, from which every key the
  framework needs is derived.
- No change at all for a program that does not set it.

**Non-Goals:**
- Reading the secret from the environment or a file: the application
  decides where its secrets live.
- Rotation with several keys: a flash lives 60 seconds, so replacing the
  secret loses at most the flashes in flight.
- Other uses of the secret: none exist today.

## Decisions

- **`ui.Secret(key []byte) error`**, in a new `ui/secret.go`, in the style
  of `ui.TrustOrigin` and `ui.AllowRedirect`: an error, not a panic, for a
  key under 32 bytes, so the caller reports it like any start-up failure.
  Alternative: panic, or refuse a call after the first request; rejected,
  an error is the package's style for setters and a later call is simply a
  replacement.
- **One shape for the key.** `Secret` derives the flash's key and stores
  it in a `derivedKeys` struct, one field per use, behind an
  `atomic.Pointer`; `flashKey()` loads it. The default goes through the
  same path: the package's `init` calls `Secret` with 32 random bytes, so
  without a call of its own each process still has a random key, now
  derived like any other. The secret itself is not kept, so the caller's
  slice is never referenced. One load per tag; no lock, safe under
  `-race`.
- **Derivation**: `derivedKey(secret []byte, purpose string) []byte` is
  HMAC-SHA256(secret, purpose). HMAC with a uniformly random secret of at
  least 32 bytes is a PRF, so each label gives an independent 32-byte key,
  and a tag made with the raw secret never verifies. HKDF (`crypto/hkdf`)
  would do the same with more surface; one HMAC suffices for 32-byte keys.
  A second purpose later is one more field of `derivedKeys`, filled by one
  more `derivedKey` call in `Secret`.
- **Computed once per `Secret` call**, not per request: the per-request
  cost stays one HMAC, as today.
- **Format unchanged**: only the key changes, so with the same key the tag
  is byte for byte today's.

## Risks / Trade-offs

- [A secret that leaks lets anyone forge a flash cookie's text] → the text
  is shown escaped, and only for a visitor whose cookies the attacker can
  already set; nothing else is sealed with it. Documented.
- [Replacing the secret drops flashes in flight] → at most 60 seconds of
  flashes; documented.
- [Replicas with different secrets] → behave as today without one: a flash
  across instances is dropped silently.

## Migration Plan

None: without a call nothing changes. Setting a secret on a running
deployment drops the flashes sealed under the old key, once.
