# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks follow the decided questions of `design.md`.
Groups 1, 2 and 3 touch disjoint files and can be built in parallel; group
1 starts after the browser group of `add-redirects` is merged, since both
edit the drivers. Group 4 needs 1 to 3.

## 1. Browser: navigation marks

- [x] 1.1 Add `data-templstack-pending` and `data-templstack-current` to `attributes` in `browser/testdata/protocol.json`; verify the Go and node tests that read the table pass with the new names
- [x] 1.2 Add `begin(link)` and `end()` to `createPages`: link mark at once, document mark after 200 ms, latest wins, marks set only on elements without the attribute and recorded in a `WeakSet`, removal only of recorded marks still holding the written value, removal on `pageshow` with `persisted`; exclude `data-templstack-pending` in `copiesAttribute` (`browser/navigatePage.js`); verify with `node --test` cases using a fake clock for each scenario of "Link mark during a navigation", "Document mark during a navigation", "The application's attributes are left alone" and "Attributes of the html element"
- [x] 1.3 Call `begin` and `end` from both drivers and from `go` of `add-redirects`: before every `location.assign`, `location.replace` and `location.reload`, after `show` and before `templstack:navigate`, on a stop without a newer navigation (`browser/navigateHistory.js`, `browser/navigateApi.js`, `browser/navigatePage.js`); verify with `node --test` cases run under each driver (`browser/navigate.api.test.mjs`, `browser/navigate.test.mjs`) for each scenario of "Marks are removed when a navigation ends" and "Both drivers"
- [x] 1.4 Document the marks in `docs/navigation.md` (names, timing, removal, a loading-bar and a link-spinner style, the 200 ms delay and how CSS lengthens it, no JavaScript, both drivers) and `docs/reference.md`; verify the text against the specs scenario by scenario

## 2. Browser: current links

- [x] 2.1 Add the table `browser/testdata/current.json` (href, location, mode, current: exact, prefix by segments, root in prefix mode, query ignored, fragment refused, other origin, `mailto:`, encoded and decoded paths, empty segments) and `browser/current.js` with the rule and `data-templstack-current` lookup (`off` above wins, unknown value is `off`); verify with a `node --test` case that gives the table's verdict for every entry and cases for each scenario of "Which links are current" and "Choosing how links match"
- [x] 2.2 Mark links in `walk` when the page has its token and re-check a link after a reactive `href` write (`browser/runtime.js`, `browser/bind.js`); verify with `node --test` cases for each scenario of "Links to the page on screen" (load, page shown in place, shard content, reactive `href`, no token) and the `aria-current` scenarios of "The application's attributes are left alone"
- [x] 2.3 Document current links in `docs/navigation.md` (rule, attribute values, a navigation style, limits: links added by script, `pushState` to another path); verify the text against the specs

## 3. Shard state

- [x] 3.1 Add `Pending()` and `Failed()` to `ui.Shard0` to `ui.Shard3` and the hook `render.ShardOf` that writes a shard capture as its name (`ui/shard.go`, `internal/render/payload.go`, `rx/ref/captures.go`); verify with Go unit tests (server values, payload entry, capture check)
- [x] 3.2 Translate `x.Pending()` and `x.Failed()` on a shard and describe the capture as `h` (`internal/transpile/proc.go`, `internal/transpile/types.go`, `internal/transpile/expr.go`; the grammar comment on `JS.Types` in `internal/transpile/transpile.go` still lacks `h`); verify with translator golden output in `internal/transpile/testdata/api/state.go` and a coherence case beside `internal/coherence/testdata/procs`
- [x] 3.3 Count shard state as state in the generator's checks and warnings, inside and outside shards (`internal/templgen/implicit.go`); verify with golden cases in `internal/templgen/testdata/golden/statewarnings` and `internal/templgen/testdata/errors/implicitstate`
- [x] 3.4 Parse the descriptor `h` and give a shard capture its page state; count queued and running requests per instance and name, set and clear the failure text, `too large` for a request not sent (`browser/wire.js`, `browser/runtime.js`); verify with `node --test` cases in `browser/runtime.shardstate.test.mjs` with a fake `fetch` for each scenario of "Request state of a shard", "Failure state of a shard" and "Shard state per page"
- [x] 3.5 Document shard state in `docs/shards.md` and `docs/reactivity.md` (per name, shared by instances, texts) and `docs/reference.md`; verify the text against the specs

## 4. Example and end-to-end

- [x] 4.1 Add to `examples/hello` a loading bar and a link spinner in CSS only, a navigation with `aria-current` styles and a prefix section, and a spinner and failure text on the search shard; verify with the example's server test that the HTML holds no mark (new pages `/loading`, `/loading/slow` and `/searching` with the slow shard `hello.slowSearch`, so `examples/hello/search.templ` stays as it is; `hello_test.go` lists the new pages in `TestPageList`)
- [x] 4.2 Extend the headless Chrome tests, once with each driver (`browser/navigate_e2e_test.go`, `browser/navigateE2e.js`, `browser/reactiveE2e.js`): a slow page shows both marks and removes them, a fast page never marks the document, a non-HTML destination leaves no mark after going back, current links after a navigation, the search shard's state while a slow render runs; verify `scripts/e2e.sh` passes for both drivers. As built: the marks, current links and shard state run against the example in `examples/hello/pending_e2e_test.go` (`pendingE2e.js`), and the document load in `browser/navigateE2e.js`; the 200 ms document mark is not observable there, since Chrome's virtual time stands still while a request is under way, so the node tests with a fake clock pin it

## 5. Integration

- [x] 5.1 Walk each scenario of the five delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-pending-state --strict` passes. Map: navigation marks in `browser/navigate.pending.test.mjs` (every scenario, both drivers, with and without precommit) and `examples/hello/pending_e2e_test.go`; current links in `browser/current.test.mjs` and `testdata/current.json`; no marks from the server in `examples/hello/pending_test.go`; shard state in `browser/runtime.shardstate.test.mjs`, `ui/shardstate_test.go`, the translator's `state.go` cases, the coherence case `shardState` and the generator's `statewarnings`, `implicitstate` and `shards` cases
