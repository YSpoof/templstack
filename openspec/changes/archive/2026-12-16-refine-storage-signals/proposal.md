# Proposal

## Why

An application that adopted storage signals hit two limits. A key that
another script of the application wrote with a bare JSON number (`1`) reads
as `initial` for an `int` signal, and since the signal then holds `initial`,
`Set(initial)` writes nothing: the key cannot even be removed through the
signal. And the key must be a constant, so a marker per item
(`"lead:sent:" + postID`) cannot be written.

## What Changes

- Reading storage accepts a bare JSON number where an `int` is declared (a
  safe integer only) or a `float64` (a finite number), at any depth of
  slices and structs. Anything else stays strict, and writes keep the
  wire's strings. Values between server and browser are unchanged.
- The key of `LocalStorage` and `SessionStorage` may be any string
  expression, evaluated at render. A constant key is still checked at
  generation; any key is checked at render, which fails naming the
  function and the key. One signal per area and key per page, as before.
- `Query` keeps its constant-key rule.

## Capabilities

### New Capabilities

### Modified Capabilities

- `storage-signals`: "Keys of storage signals" no longer requires a
  constant; "Storage format" says what is written; new requirements for
  keys computed at render and for numbers written by other scripts.

## Impact

- Code: `browser/storageState.js` (a pre-pass before the strict decode),
  `internal/templgen/query.go` (constant keys only checked),
  `rx/storage.go` (doc comment and a key's start only in a panic; the
  render check exists already), `browser/wire.js` (an identity a shard
  answer declares without the storage binding it had is a plain signal).
- Tests: `browser/test/storageState.test.mjs`, `rx/storage_test.go`, the
  generator's golden and error cases.
- Docs: `docs/storedstate.md`; example
  `examples/stored`.
- Compatibility: a template with a non-constant key, refused before, now
  generates. One change shows: an `int` or `float64` storage signal whose
  key already holds a bare JSON number now shows that number where it read
  `initial` before.
