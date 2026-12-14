# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. `browser/morph.js` is edited by a review at the same
time: change only `morph`, after `pair`.

## 1. Browser runtime (owner: `browser/keep.js`, `browser/morph.js`, `browser/runtime.js`)

- [x] 1.1 Add `browser/keep.js` with the whole and the list form, call it from `morph` after pairing, and add `data-templstack-keep` to `browser/testdata/protocol.json`; verify with `browser/morph.keep.test.mjs`: each scenario of "Kept elements" and "Kept attributes", repeated keys, ignored names
- [x] 1.2 Skip a kept element in `walk` and report markers inside it in development; verify with node tests of "A kept element is not bound"

## 2. End-to-end and documentation

- [x] 2.1 Headless Chrome (`browser/shards_e2e_test.go`): a kept element survives a morph while its sibling updates; verify `scripts/e2e.sh`
- [x] 2.2 Document keep in `docs/shards.md`, the attribute in `docs/reference.md`, what content gains with it in `docs/security.md`; verify the text against the specs

As built: `browser/keep.js` exports `keyOf`, `keepsWhole`, `keptNames`,
`copyKept`, `sameName` and `keepAttribute` for `add-keep-navigation`, besides
`keepElements` (the morph) and `staticKept` (the walk); `morph.js` changes in
`morph` only. Tests: `browser/morph.keep.test.mjs`,
`browser/runtime.keep.test.mjs`, the Chrome page `/keep` of
`browser/shards_e2e_test.go`, and the example's kept panel on `/parts`
(`examples/hello/e2eMore.js`).

## 3. Review: the mark carries the render's token

- [x] 3.1 `rx.Keep` and `ref.KeepRef` write `data-templstack-keep` with the render's token and the list; `templstack generate` rewrites `Keep(...)` and refuses a name the list form does not keep, at its position; `render.KeepName` and the runtime's `keepable` follow `names.json` (`keepNames`); verify with `rx/ref/keep_test.go`, `internal/templgen/testdata/golden/keep` and `errors/keep`, and the shared-table tests on both sides
- [x] 3.2 The runtime verifies marks in the walk and on the answer's side of the morph, remembers verified elements, and ignores a mark without the token (reported once in development); every name starting with `data-ts` or `data-templstack` is the framework's; verify with `browser/morph.keep.test.mjs` and `browser/runtime.keep.test.mjs` (planted marks keep nothing)
- [x] 3.3 Examples (`examples/keep`, the page `/parts` of `examples/hello`) write `Keep()`; docs updated; verify `scripts/test.sh`, `scripts/e2e.sh`

## 4. Integration

- [x] 4.1 Walk every scenario and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-keep --strict` passes
