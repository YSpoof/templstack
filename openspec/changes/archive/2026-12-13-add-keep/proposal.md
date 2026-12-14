# Proposal

## Why

A shard's answer is morphed into the page: an element that matches stays the
same element, but takes the answer's attributes and children. Some elements
must not follow the answer at all: a playing video, a third-party widget that
built its own subtree, a map the visitor panned. Others should follow it
except for one or two attributes the visitor changed (`open` on an element
other than `details` and `dialog`, a `class` a script toggles). Today the
only way out is to keep such elements outside every shard.

## What Changes

- `data-templstack-keep` (written by `Keep()`) on an element with an `id` or a
  `data-templstack-key`: when a shard's answer has the same element (same key,
  same name, also marked with `Keep()`), the morph leaves the old
  element and everything inside it as it is; the answer's version is dropped.
  Such an element is static for the runtime: no binding inside it, or on it,
  is bound, and development mode reports one that has markers.
- `Keep("open", "class")`: the element is morphed as usual, but
  the listed attributes keep the values (or the absence) the visitor's
  element has.
- Keep is honoured only where the answer's element carries the attribute
  too: an answer that drops it, or drops the element, wins.
- Not in this change: keeping elements across navigation in place, split into
  `add-keep-navigation`, which reuses this attribute and its rules.
- After the security review: the author writes the mark through the
  vocabulary, `{ Keep()... }` and `{ Keep("class", "open")... }` (package
  `rx`), which writes `data-templstack-keep` with the render's token; the
  runtime counts a mark only with the token of its render, so user HTML that
  writes the attribute keeps nothing. The names of the list form are checked
  when templates are generated.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: kept elements and kept attributes in the update in place.
- `browser-runtime`: a kept element is not bound.

## Impact

- Code: `browser/keep.js` (new), `browser/morph.js` (`morph` calls it after
  pairing; two lines), `browser/runtime.js` (`walk` skips a kept element;
  `bindShard` hands the morph the answer's token), `rx/keep.go`,
  `rx/ref/keep.go`, `internal/templgen/keep.go`, `internal/render/keep.go`
  (the mark and the names), `browser/testdata/names.json` (`keepNames`),
  `browser/testdata/protocol.json` (the attribute), `browser/fakeDom.mjs`.
- Docs: `docs/shards.md`, `docs/reference.md`, `docs/security.md`.
- Compatibility: additive; the attribute had no meaning before.
