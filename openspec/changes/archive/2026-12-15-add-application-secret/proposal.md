# Proposal

## Why

The flash cookie is sealed with a random key each process makes at start,
so a program that runs as several replicas behind a load balancer loses a
flash whenever a redirect and its destination land on different replicas.
The program needs a way to supply one secret, the same in every replica, so
that what the framework seals in one process opens in another.

## What Changes

- New `ui.Secret(key []byte) error`: sets the program's secret. A key
  shorter than 32 bytes is an error and sets nothing. It keeps no
  reference to key; a later call replaces the earlier secret; safe for
  concurrent use. Called at start, before serving, with the same value in
  every replica.
- The framework never uses the secret itself as a key: each purpose gets a
  key derived from it, HMAC-SHA256(secret, purpose label). The flash
  cookie's key is the one for "templstack flash cookie", computed once per
  `Secret` call.
- Without a call to `Secret` nothing changes: the flash cookie is sealed
  with a random key of the process, as today.
- The cookie's format, life and checks are unchanged.
- No environment variable, key file or key rotation.

## Capabilities

### New Capabilities

### Modified Capabilities
- `flash-messages`: the flash cookie's key is derived from the program's
  secret when one is set, so a flash crosses processes that share it; the
  per-process random key stays the default.

## Impact

- Code: `ui/secret.go` (new: `Secret`, the derived keys), `ui/flash.go`
  (the flash's key).
- API: one new function, `ui.Secret`.
- Docs: `docs/sessions.md` (flash section, several instances); one line
  each in `docs/reference.md` and `docs/server.md`, applied by the
  integrator.
- Example: `examples/forms` sets the secret from an environment variable
  when it is set.
