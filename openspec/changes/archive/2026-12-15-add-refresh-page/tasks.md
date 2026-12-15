# Tasks

## 1. Server

- [x] 1.1 `ui.RefreshPage` (browser-only panic) and `Cx.RefreshPage`; the header written by `writeRefresh`; `X-Templstack-Refresh-Page` in browser/testdata/protocol.json; Go tests: header on a procedure success and a runtime stay, absent with a redirect, on a form without a stay and on a document submission
- [x] 1.2 `uitest.Answer.RefreshesPage()` through `link.ReadRefreshPage`; test in ui/uitest
- [x] 1.3 Translation of `ui.RefreshPage()` to `$.refreshPage()` in internal/transpile (nav.go), tests in a handler and an Effect, refusal outside a handler; a new templgen golden and error case

## 2. Runtime

- [x] 2.1 wire.js records the initial encoded value; carry.js: changed values, carry by identity and type, focus note and restore
- [x] 2.2 navigatePage.js `refresh`, both drivers' `navigateWith`, navigateDocument.js, expr.js `refreshPage`, runtime.js `startPage` with refresh
- [x] 2.3 procedure.js and form.js act on the header
- [x] 2.4 Node tests under both drivers (browser/test/navigate.refresh.test.mjs): kept and new values, type changed, identity gone, shard scope, head change, redirect, prefetch bypassed and cleared, no entry, guard or leave, navigate event, focus and selection, Lazy flush, lang and title; procedure and form answers

## 3. Example and documentation

- [x] 3.1 examples/language with README, Go test and a Chrome end-to-end test; examples/README.md
- [x] 3.2 docs/navigation.md "Refreshing the page"; docs/reactivity.md; docs/reference.md; every touched file at most 800 lines
- [x] 3.3 `openspec validate --all --strict`; `scripts/test.sh -count=1`; `scripts/e2e.sh -count=1`

## 4. The carry rule after the audit

- [x] 4.1 Tests first (carry.test.mjs, navigate.refresh.test.mjs): each kind kept by id, no id, other kind or type, three-way check, list that lost a row, handler state, shard echo, Lazy write during the fetch, brake, guarded reload, focus by id only, no unhandled rejection; each fails on the first rule
- [x] 4.2 model.js keeps each page's two-way bindings; carry.js collects and applies by id with the three-way check; wire.js keeps the server's value of a signal, not an echo; focus by id only
- [x] 4.3 navigatePage.js: begin(null, null), the brake, the guarded reload; navigateDocument.js reloads; expr.js reports a failed refresh; runtime.js collect, dispose, start, apply
- [x] 4.4 examples/language: ids on every bound control, tasks by key, a greeting the server changes; Chrome test of both; docs and spec for the new rule
- [x] 4.5 `openspec validate --all --strict`; `scripts/test.sh -count=1`; `scripts/e2e.sh -count=1`

## 5. Re-audit

- [x] 5.1 Tests first: repeated id, locked control, select without the option, the brake's text, a failure after the swap; each fails on the previous rule
- [x] 5.2 carry.js: ids unique on both pages, locked controls and missing options skipped, server values decoded once per root; refreshBrake.js; reload without asking after the swap; model.js and navigatePage.js simplified
- [x] 5.3 Docs and spec; `openspec validate --all --strict`; `scripts/test.sh -count=1`; `scripts/e2e.sh -count=1`
