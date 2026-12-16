# Tasks

## 0. Navigation's swap functions in their own module

- [x] 0.1 `browser/navigateSwap.js`; existing tests unchanged; pins of the Trusted Types scan moved

## 1. Pages carry their region

- [x] 1.1 Go tests: `internal/render/region_test.go`, `ui/region_test.go`, generator expectations
- [x] 1.2 `render` region scope, `FrameTable`, comment kind `ts&`, identity forms; `ui.PageRegion`, frame digest; generated handlers
- [x] 1.3 Node tests `browser/test/region.test.mjs`; `browser/region.js`, runtime binder, `readFrame`, owner parent
- [x] 1.4 Regenerate

## 2. A navigation within a frame keeps the layout

- [x] 2.1 Node tests of the region swap, leave and guard scoping, current marks, `detail.swap`
- [x] 2.2 `navigatePage.js`, `navigateSwap.js`, `keepPage.js`, `leave.js`, `guard.js`, `current.js`, drivers
- [x] 2.3 Chrome tests and the example; measurement
- [x] 2.4 Docs; hot-file edits in `.templstack/hotfile-edits.md`

## 3. Verification

- [x] 3.1 `openspec validate --all --strict`; whole Go suite, race run, whole browser suite
