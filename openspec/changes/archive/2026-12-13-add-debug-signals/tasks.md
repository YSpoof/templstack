# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Server

- [x] 1.1 Add `rx/debug` with `Signals()`; verify with a Go test of both modes (exact bytes in development, nothing otherwise)

## 2. Runtime

- [x] 2.1 Add `browser/debug.js` and the marker in `bind.js`, loaded on demand in development only; verify with node tests (list, update, value as text, identities added later, not loaded without development mode or token)
- [x] 2.2 Verify in headless Chrome that a development page lists and updates its signals

## 3. Documentation

- [x] 3.1 Add "Seeing the page's state" to `docs/reactivity.md`, the package to `docs/reference.md`

## 4. Integration

- [x] 4.1 Run `scripts/test.sh -count=1` and `scripts/e2e.sh`; verify both pass

## 5. Example

- [x] 5.1 Add `@debug.Signals()` to `/reactivity` in `examples/hello`; verify with `TestDebugListOnlyInDevelopment` (present in development, no trace otherwise) and the Chrome step that finds no list in production
