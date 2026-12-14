# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The open questions of `design.md` are decided as
recommended. `add-keep`, `add-prefetch-triggers`, `add-pending-state` and
`add-navigation-hooks` are built; `add-url-state` edits the drivers and
`browser/navigatePage.js` at the same time, so this change touches only a few
lines of `show` and `swapPage` there; it is merged before
`add-view-transitions` wraps `show`.

## 1. Rule and fakes (owner: `browser/keepPage.js`, `browser/dom.js`, `browser/fakeDom.mjs`)

- [x] 1.1 Make `moveBefore` in `browser/dom.js` return true when it moved with the browser's `moveBefore` and false when it fell back to `insertBefore`, also when `moveBefore` threw; give `browser/fakeDom.mjs` `scrollTop`/`scrollLeft` that a removal resets, `blur` and `createComment`; verify the existing suites (`browser/morph*.test.mjs`, `browser/runtime.morph.test.mjs`) pass unchanged
- [x] 1.2 Add `browser/keepPage.js`: `keptAcross(document, next, report)` (outermost whole-kept elements, key counts over every keyed element of each body, pairs by key, name and namespace, list-form copies with `keep.js`'s `keptNames` and `copyKept`, placeholders, each refused case reported), `carryKept(pairs, report)` (move, offsets, fallback to the destination's element, the frame report once per document), `leaveKept(document)` and `keepReport(dev)`; verify with `browser/keepPage.test.mjs` for "How a kept element is matched", "Keys that repeat keep nothing", "Kept attributes across a navigation in place", "A failed move does not break the page" and "Refused keeping is reported in development"

## 2. Swap (owner: `browser/navigatePage.js`, `swapPage` and `show` only)

- [x] 2.1 In `swapPage`: `keptAcross` before `swapHead`, the new body inserted after the old one, `carryKept` in a `try` whose `finally` removes the old body; in `show`: the navigation's report from `keepReport` (development mode read with `readDev` in `createPages`) and `leaveKept` under the History driver; verify with `browser/navigate.keep.test.mjs` under both driver fakes for "Kept elements across a navigation in place", "Which navigations keep elements", "Kept elements in browsers without moveBefore" (with `useMoveBefore(false)`), "Focus and scroll with kept elements", "Nothing inside a kept element is bound after a navigation" and "Navigations that keep nothing"

## 3. Example (owner: `examples/keepnav/`, its line in `examples/README.md`)

- [x] 3.1 Add `examples/keepnav/` after `examples/README.md`: a kept `aside id="panel"` (`{ Keep()... }`; a `textarea`, a scrolling list, an `iframe` with `srcdoc`) that pages `/` and `/two` place on either side of their content, a `details id="menu"` with `data-templstack-keep="open"` in the layout, no hand-written JavaScript, `README.md`, the generated code (`templstack generate examples/keepnav`), and its line in the index; verify with `keepnav_test.go` against `Handler()` (both pages render both elements with the attribute, the panel holds no binding markers)

## 4. End-to-end, docs, integration

- [x] 4.1 Add `browser/keepnav_e2e_test.go` and `browser/keepnavE2e.js`, for each driver, with and without `moveBefore`: the panel's node (expando), typed text, a paused media element's `currentTime`, the panel's scroll offset and focus outside the panel after a link, a back and a `ui.Go`; the frame's input kept with `moveBefore` and empty without, with the development report once; verify `scripts/e2e.sh` passes
- [x] 4.2 Document keeping across navigations in `docs/navigation.md` (the rule, matching, the state table with and without `moveBefore` as measured, what is never kept, focus and scroll, back shows the live element, the classic `audio` in a layout, a `view-transition-name` on a kept element, custom elements and `connectedMoveCallback`, two bodies within one task for `MutationObserver` users), a pointer in `docs/shards.md`, the attribute in `docs/reference.md`, and the planted-element case in `docs/security.md` (what the rule prevents, what it does not, what the author must do); verify the text against the specs and the browser test
- [x] 4.3 Walk each scenario of the delta spec and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-keep-navigation --strict` passes

## 5. Security review

- [x] 5.1 Marks carry the render's token (with `add-keep`): the page left's marks count when verified as it was bound, the destination's against the token it announces; planted marks keep nothing on either side; verify with `browser/keepPage.test.mjs` and `browser/navigate.keep.test.mjs` (planted marks), and the Chrome test with marks written as `Keep()` writes them
- [x] 5.2 The list form copies only from a verified kept element of the page left (finding 2); verify with `browser/keepPage.test.mjs`
- [x] 5.3 The new body is inserted before the old one (finding 3); verify with `browser/keepPage.test.mjs` and the custom element of `browser/keepnav_e2e_test.go`
- [x] 5.4 One guarded fallback per pair (finding 4); verify with `browser/keepPage.test.mjs`
- [x] 5.5 The first Tab after a kept focus, measured under both drivers (finding 6): the same, no change; `browser/keepfocus_e2e_test.go`
- [x] 5.6 Ids inside a kept subtree documented (finding 7); dead code removed (finding 8); error pages, a kept node inside a destination's shard; verify `scripts/test.sh`, `scripts/e2e.sh`, `openspec validate --all --strict`
