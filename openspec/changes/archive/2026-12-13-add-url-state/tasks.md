# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks assume the recommended answers to the open
questions of `design.md`. Group 1 (tables) comes first; groups 2 (Go) and 3
(browser values) then run in parallel; group 4 edits the drivers and starts
after `add-navigation-hooks` group 3 (GET forms, the click and submit paths)
is merged; group 5 needs 2 to 4. `add-snapshots` builds on groups 1 and 3.

## 1. Shared tables

- [x] 1.1 Add `stateKeys` to `browser/testdata/names.json` (valid and refused keys: leading `_`, digit first, 33 bytes, `.`, `-`, non-ASCII), `signalBindings` (`q`, `s`; refused others) to `browser/testdata/markers.json`, `queryValueBytes: 1024` to `browser/testdata/limits.json`; verify the existing table readers in Go and node still pass
- [x] 1.2 Add `browser/testdata/query.json`: parse cases (raw query, key, type, initial, expected value: `+`, `%20`, malformed escapes, invalid UTF-8, `;`, repeated keys, missing `=`, every non-canonical int and float form, `NaN`, `-0`, bool spellings, the length limit) and write cases (type, value, text); verify it is valid JSON read by a stub test on each side

## 2. Go: declaration and initial value

- [x] 2.1 Parse and write by the table (`internal/render/query.go`); verify with `internal/render/shared_test.go` reading every case of `query.json`
- [x] 2.2 Carry the request URL in the render context for page renders, not for shard renders (`internal/render/context.go`, `ui/render.go`); add `Query` (`rx/query.go`): key rule, scalar types, panics for a repeated key and for a declaration inside a shard, initial value without a request; write the fourth member `["q", KEY, INITIAL]` in every entry of the signal (`internal/render/payload.go`); verify with Go unit tests for each scenario of "Declaring URL state", "Keys of URL state", "Initial value from the request" and "Where URL state is declared", and a golden page with the fourth member
- [x] 2.3 Generator checks: constant key by the rule, scalar type, refusal inside shard components (`internal/templgen/check.go`, `internal/templgen/shards.go`); verify with cases in `internal/templgen/testdata/errors/query` and a golden case in `internal/templgen/testdata/golden/query`

## 3. Browser: values and writing

- [x] 3.1 Add `browser/urlState.js` with the parse and write rules of the table, `onlyUrlState(destination, current, keys)`, and the table `browser/testdata/urlstate.json` (same path, fragment, other pairs and their order, undeclared keys, exact equality); verify with `node --test browser/urlState.test.mjs` reading `query.json` and `urlstate.json` entirely
- [x] 3.2 Let `decodeSignal` take the fourth member and hand it to `browser/urlState.js` (`browser/wire.js`, nothing more there), which checks it strictly (one key space per kind, one binding per signal) and registers it in a table per document released with the page's owner (`ctx.page`); verify with `node --test` cases in `browser/runtime.urlstate.test.mjs` for each scenario of "URL state in the page is checked strictly"
- [x] 3.3 Schedule writes (300 ms after the last change, set or append or remove, other pairs kept, limit reported once, no write when equal) through an injected `replaceAddress`; flush and drop hooks; verify with `node --test` cases with a fake clock for "Changes are written back" and "Pending writes and navigation"

## 4. Browser: drivers

- [x] 4.1 Add `replaceAddress(url)` to both drivers, keeping the entry the runtime's (`remark`, `shownUrl`, notes; entry map before `history.replaceState`), make "the page on screen" in every driver comparison the URL without fragment and without the page's URL-state keys, and call flush at each navigation start and drop on traversal (`browser/navigateHistory.js`, `browser/navigateApi.js`, `browser/navigatePage.js`); verify with `node --test` cases under both fakes that a written entry stays the runtime's across back and forward
- [x] 4.2 Links, GET forms, replacing links and GET forms started with `navigation.navigate`, `ui.Go`/`ui.Replace` and traversals that change only URL state, by one `onlyUrlState` check that replaces the stub in `navigatePage.js`: set signals, push or replace, keep or restore scroll, no fetch, no prefetch, no leave guard, no pending marks, `templstack:navigate`, `go` resolving as for a navigation shown (`browser/navigateApi.js`, `browser/navigateHistory.js`, `browser/navigatePage.js`); verify with `node --test browser/navigate.urlstate.test.mjs` under both fakes for "Back and forward between URL states", "Links that change only URL state" and the modified "Back and forward fetch again"

## 5. Docs, example, end-to-end

- [x] 5.1 Document `Query` (form, keys, types and text forms, initial value, writes and the delay a `Debounce` binding adds before them, back and forward, links, `ui.Go`, shards, no JavaScript, the leave guard not asked) in `docs/reactivity.md`, and the navigation rules in `docs/navigation.md`, `docs/shards.md`, `docs/reference.md`; verify the text against the specs
- [x] 5.2 Add `examples/urlstate` after the pattern of `examples/README.md`: a search page with `q` (bound field) and `page` (pager links) passed to a results shard, its line in the index; verify with its server test on `Handler()` (`?q=a&page=2` renders that state; `?page=x` renders page 1 with 200)
- [x] 5.3 Add a headless Chrome test of its own, once per driver (`browser/urlstate_e2e_test.go`, `browser/urlStateE2e.js`): typing updates the address after the delay without new entries, reload keeps the term, a pager link fetches no page, back and forward set the values; verify `scripts/e2e.sh` passes for both drivers

## 6. Integration

- [x] 6.1 Walk each scenario of both delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-url-state --strict` passes
