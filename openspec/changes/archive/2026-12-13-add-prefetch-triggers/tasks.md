# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks assume the recommended answers to the open
questions of `design.md`. This change is built first of the five navigation
changes: group 1 shortens `browser/navigatePage.js`, which the other four
edit. Group 1 needs only the merged `add-redirects` browser group (the cache
keeps redirect answers). Group 2 follows group 1; its call to `begin` comes
with `add-pending-state` group 1 and its `onlyUrlState` check with
`add-url-state` group 3 (until then the check is a stub returning false).

## 1. Move prefetch into its own module

- [x] 1.1 Move `createCache`, the hover and touch triggers and `prefetch` from `browser/navigatePage.js` into `browser/prefetch.js`, unchanged in behavior; `createPages` passes `fetchPage` and keeps `take`; re-export from `browser/navigate.js`; verify the existing `node --test` suites (`browser/navigate*.test.mjs`) pass unchanged and `navigatePage.js` is under 500 lines

## 2. Triggers and limits

- [x] 2.1 Add `browser/testdata/preload.json` (ancestor chains and verdicts, values `hover`, `visible`, `off`, unknown, empty; constants 80, 200, 2, 8); verify a `node --test` case reads every entry against `preloadOf`
- [x] 2.2 Keyboard focus (`focusin`, `:focus-visible`, 80 ms) and the intent queue with concurrency 2 (`browser/prefetch.js`); verify with `node --test browser/prefetch.test.mjs` cases for "Prefetch on keyboard focus" and the hover scenario of "Prefetch limits"
- [x] 2.3 `visible`: `IntersectionObserver`, 200 ms, once per page, 8 per page, low priority, `observe` called from `walk` and released with the owner (`browser/prefetch.js`, `browser/runtime.js`); verify with a fake observer for "Prefetch of visible links" and "Prefetch limits"
- [x] 2.4 Save-data and `2g`; checks at arm and fire time (`followsInPlace`, current URL, `onlyUrlState`); queue cleared on `begin` and on show (`browser/prefetch.js`, `browser/navigatePage.js`); verify with cases for "Prefetch on slow connections", "Links never prefetched" and the modified "Prefetch"
- [x] 2.5 One hover and one `visible` case under each driver fake (`browser/navigate.api.test.mjs`, `browser/navigate.test.mjs`); verify both pass

## 3. Docs, example, end-to-end

- [x] 3.1 Document the values, triggers, limits, slow connections and server load in `docs/navigation.md` and `docs/reference.md`; verify the text against the spec
- [x] 3.2 Mark the results list of `examples/hello` `visible`; verify with the example's server test
- [x] 3.3 Extend the headless Chrome tests once per driver (`browser/navigate_e2e_test.go`, `browser/navigateE2e.js`): at most 8 requests, 2 at a time, for a long `visible` list; tabbing prefetches; a click uses the prefetched page; verify `scripts/e2e.sh` passes for both drivers

## 4. Integration

- [x] 4.1 Walk each scenario of the delta spec and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-prefetch-triggers --strict` passes
