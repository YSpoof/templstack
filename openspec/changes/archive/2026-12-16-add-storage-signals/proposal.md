# Proposal

## Why

Some state belongs to the visitor's browser, not to the server or the URL:
favourites of visitors without an account, a cart before sign-in, a dismissed
banner, a flag for the tab. Applications store it in `localStorage` today
with their own script; templstack's promise is that they write none. Clients
already installed hold plain JSON arrays of strings under keys such as
`te2:favorites`, which must be read as they are.

## What Changes

- `LocalStorage(ctx, key, initial)` and `SessionStorage(ctx, key, initial)`
  in package `rx` return an ordinary `Signal[T]` whose value lives in the
  browser's `localStorage` or `sessionStorage` under `key`, as the JSON of
  its wire encoding. The server renders `initial` and never knows the value.
- The browser reads storage when the first binding that reads the signal is
  bound, before deferred shards load; bindings that read such a signal
  write on their first run. After each page is bound the runtime sets
  `data-templstack-stored` on `<html>`, for CSS to hide what would flash.
- The server cannot write storage: `Set` on a storage signal during a
  render fails it.
- One signal per storage area and key per page: every declaration of a key
  (in a layout, a page, 100 cards) is the same signal in the browser and
  must agree on type and initial value.
- A value equal to `initial` removes the key; an optimistic value is never
  written. Text that does not decode, or is longer than 65536 characters,
  reads as `initial`. Blocked or full storage falls back to memory per
  window, reported once. A `storage` event from another tab sets the
  signal; back from the back-forward cache reads every key again.
- A shard that takes a storage signal as an argument is placed with `Defer`
  or `Lazy`; `Component` fails the render. A storage signal is never sent
  back with a shard request and never restored from one.
- Key rule: a constant; an ASCII letter, then letters, digits, `.`, `_`,
  `-`, `:`; at most 64 bytes; not starting with `templstack`, in any case.

## Capabilities

### New Capabilities

- `storage-signals`: declaring storage signals, the key rule, the storage
  format, reading at bind and the flash, writes, one signal per key, events
  from other tabs and the back-forward cache, unavailable storage, shard
  arguments.

### Modified Capabilities

- `browser-runtime`: "First run never rewrites server output" gains the
  exception of bindings that read a storage signal.

## Impact

- Code: `rx` (new `storage.go`, `newState` in `signal.go`),
  `internal/render` (new `storage.go`, a field of `Context`),
  `internal/templgen/query.go` (the generator's checks), `ui/shard.go` (the
  placement check), `browser` (new `storageState.js`; `wire.js`,
  `reactive.js`, `shardRequest.js`, `runtime.js`), shared tables
  `names.json` (`storedKeys`), `limits.json` (`storedBytes`),
  `markers.json` (`signalBindings`) if it lists the kinds.
- Example `examples/stored`, docs `docs/storedstate.md` and links.
- Compatibility: additive. `LocalStorage` and `SessionStorage` join the
  dot-imported names of `rx`, which can collide with an application's own.
