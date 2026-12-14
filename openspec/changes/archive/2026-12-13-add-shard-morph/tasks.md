# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks assume the recommended answers to the open
questions of `design.md`.

Build order: `add-redirects` (it edits `browser/runtime.js`, `browser/wire.js`
and `ui/shardserve.go` now), `add-pending-state` (it edits `send` in
`bindShard` and defines the shard capture), then `add-shard-morph`,
`add-shard-refresh`, `add-shard-defer`. This change does not depend on
`add-pending-state` in meaning and may be built beside it on a worktree; the
two meet only in `bindShard` (`send` there, `replace` here).
This change and `add-shard-refresh` both modify "Rendering again when a signal
changes" in `shards`: archive this one first. Files shared with the other two:
`browser/runtime.js` (`bindShard`), `browser/fakeDom.mjs`, `docs/shards.md`,
`browser/testdata/protocol.json`, `examples/hello`.

Groups 1 and 2 run in parallel; 3 needs both; 4 and 5 run in parallel after 3.

## 1. Fake DOM (owner: `browser/fakeDom.mjs`)

- [x] 1.1 Add to the fake DOM: dirty value and dirty checkedness flags (a `value` or `checked` attribute change updates the live state only while not dirty; a `textarea`'s text is its default value), `focus()`, `document.activeElement`, `selectionStart`/`selectionEnd`/`setSelectionRange`, `moveBefore` that keeps focus and a switch that removes it, and `insertBefore` of a focused node that blurs it; keep the file under 800 lines (move helpers to a sibling `fakeForms.mjs` if needed); verify the existing node suites pass unchanged and a new `fakeDom.forms.test.mjs` pins each flag. Built: `moveBefore` is switched with `useMoveBefore(on)` and counted in `moves`; `typeInto` takes a selection end. The value and checked attributes now drive an untouched input's live state, as in browsers, so `runtime.test.mjs` ("the value property is written only when it differs") counts no property write for an untouched field

## 2. Morph (owner: `browser/morph.js`, new)

- [x] 2.1 Write `morph(parent, start, end, nodes, doc)`: match by node type, tag, namespace and `input` type; keys from `data-templstack-key`, else `id`, among siblings; repeated keys fall back to position with one development report; sync attributes except `open` on `details` and `dialog`; replace `template` whole; write text and comment data when it differs; move with `moveBefore` when present, else `insertBefore`; reach the DOM only through `dom.js`; verify with `browser/morph.test.mjs` on the fake DOM: element identity kept for unchanged nodes, tag and `input` type change replaced, attributes set and removed, keyed insert above, keyed reorder, same keys in two parents, repeated key, no keys (position), `open` kept, both move paths. Built: the signature is `morph(parent, start, end, nodes, { repeatedKey })` (no document is needed); also the one-step look-ahead (removed or inserted node of another kind), `template` replaced, comments; `moveBefore` through a new uncached `dom.js` helper; `morph.js` added to the `//go:embed` line of `browser/embed.go` (the server's module list; `embed.test.mjs` fails without it)
- [x] 2.2 Add `data-templstack-key` to `browser/testdata/protocol.json`; verify `browser/shared.test.mjs` and `ui/shared_test.go` (`TestSharedProtocolNames`) pass

## 3. Runtime (owner: `browser/runtime.js`)

- [x] 3.1 Change `replace` in `bindShard`: note the active element and selection inside the shard, dispose `content`, call `morph`, fall back to replacement with one console error naming the shard when it throws, create the new owner, walk with the response token and `redeclaration`, then put focus and selection back when the kept element lost them (`preventScroll`); verify with `browser/runtime.morph.test.mjs`: each scenario of "Shard content is updated in place", "Kept nodes take the response's attributes and text", "Keys match list items", "Repeated keys", "Form controls keep their live state", "Focus, selection and scroll are kept", "Fallback to replacement", "Released bindings" (old expression not run, kept button fires once, marker removed), "Updated content holds only the new render's markers" and "An update binds as a replacement does" (nested shard, kept value and follow-up); and `browser/runtime.shard.test.mjs`, `runtime.rerender.test.mjs`, `runtime.identity.test.mjs`, `runtime.token.test.mjs`, `runtime.model.test.mjs` pass unchanged. Built: one test of `runtime.shard.test.mjs` pinned replacement (the old button did nothing after a render); it now pins "Kept button fires once"

## 4. Example and headless Chrome (owner: `examples/hello`)

- [x] 4.0 Headless Chrome in the `browser` package (`browser/morphE2e.js`, `browser/morph_e2e_test.go`, a hand-written shard endpoint, as `reactive_e2e_test.go` writes markers by hand): typing in the middle of a search field inside its own results shard (same field, focus, text, caret), a keyed row added above the focused row (focus, caret, unbound note, scroll), a reverse with the focused row; the page is run with `moveBefore` and once with it deleted before the runtime loads; verify `scripts/e2e.sh -run TestMorphInTheBrowser` passes, and fails with the runtime of `eb595c0` and, for the reverse without `moveBefore`, without the focus restore
- [x] 4.1 Add a `filter` page to `examples/hello` (a shard holding its own search field bound to its argument, a keyed list of rows each with an unbound note field, a scrollable list, a button that adds a row at the top and one that reverses the rows) and extend `examples/hello/e2e.js` and `e2e_test.go`: type in the middle of the field's text while the shard renders (focus and caret kept), add a row above the focused row (focus, caret, typed note kept), scroll kept, reverse with the focused row (focus and selection kept); run the reverse once with `Element.prototype.moveBefore` deleted; verify `scripts/e2e.sh` passes. Built: the page is `/filter` (`filter.go`, `filter.templ`, `filter_test.go`); the steps are in `examples/hello/e2eMore.js` and `e2e_more_test.go` (`TestMoreInTheBrowser`), new files beside `e2e.js` and `e2e_test.go`: the run with the Navigation API keeps `moveBefore`, the run with the History driver deletes it before the runtime loads, so every step, not only the reverse, runs without it. The middle of the field: `ea`, caret after `e`, `s` typed, `esa`

## 5. Documentation (owner: `docs/shards.md`, `docs/reference.md`)

- [x] 5.1 Document the update in place in `docs/shards.md` ("When it renders again": what is kept, keys and their rules, forcing a fresh element by changing its key, unbound fields keep typed text; "Limits today": drop "The whole content is replaced") and `data-templstack-key` in `docs/reference.md`; verify the text against the specs scenario by scenario. Done for `docs/shards.md` (section "Updated in place", limit line); `docs/reference.md` has the row after `data-templstack-preload`: `| \`data-templstack-key\` | on an element in a shard: its key among its siblings when the shard renders again (else its \`id\`); \`docs/shards.md\` |`

## 6. Integration

- [x] 6.1 Walk every scenario of the two delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-shard-morph --strict` passes
