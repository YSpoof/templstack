# Tasks

## 1. Server

- [x] 1.1 `render.QueryHas` on `queryValue`; Go table test reads the new `flag` rows of `browser/testdata/query.json`
- [x] 1.2 `rx.QueryFlag` through a shared `urlState` with `Query`; tests: each address form, duplicate with `Query`, inside a shard, binding
- [x] 1.3 Generator: `QueryFlag` checked as `Query` (key rule, shard), error testdata

## 2. Browser

- [x] 2.1 `readFlag` and the flag binding (`["q", KEY, false, "flag"]`) in `browser/urlState.js`; reading in `applyUrl`, writing in `write`
- [x] 2.2 Node tests: shared flag rows, binding checks, writing true and false, `?add=1` left alone, back and forward
- [x] 2.3 Chrome end-to-end test: `/?add=` opens a dialog through an effect, closing removes the key, a link to `?add=` opens it without a load, back and forward, `/` shows none

## 3. Example and docs

- [x] 3.1 `examples/urlstate`: the dialog case; regenerate; README
- [x] 3.2 Docs: URL state section, `docs/reference.md`
