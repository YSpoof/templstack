# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Server

- [x] 1.1 Add `rx.ElementByID` with its `Attr` panic and fix the `ElementRef` comment on absent elements; verify with `rx` tests and `rx/exported_test.go`

## 2. Translator and generator

- [x] 2.1 Translate `ElementByID(id).Method()` to `$.byID(id).method()` in handlers, effect functions and shared handler functions, refusing every other use with its message; verify with translator goldens and rejected cases
- [x] 2.2 Refuse `ElementByID` in a template's Go code outside function literals; verify with `testdata/golden/refs` and `testdata/errors/refs`

## 3. Runtime

- [x] 3.1 Add `byID` to `browser/refs.js` over the shared method table, re-exported by `browser/expr.js`; regenerate `browser/testdata/imports.json`; verify with node tests (found, absent, not connected, missing method, two elements with one id, development report once)
- [x] 3.2 Verify in headless Chrome the focus back to the opener: click then Back, Forward then Escape, the opener's shard rendered again then Escape, and an id not in the page

## 4. Example

- [x] 4.1 Extend `examples/refs` with an opener in one shard and a URL state dialog in another; regenerate; update its README and `examples/README.md`

## 5. Documentation

- [x] 5.1 Move "Element references" from `docs/reactivity.md` to `docs/refs.md` with "An element of another shard", fix the links, add the row to `docs/expressions.md` and the name to `docs/reference.md`

## 6. Integration

- [x] 6.1 Run `scripts/test.sh -count=1` and `scripts/e2e.sh -run 'TestRefsInTheBrowser|TestFocusBackByID'`; verify both pass
