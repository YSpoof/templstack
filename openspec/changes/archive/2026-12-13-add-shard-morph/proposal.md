# Proposal

## Why

A shard rendered again replaces everything between its two comments. An input
inside the shard is a new element afterwards: it loses focus, caret,
selection, IME composition and its scroll position, and an unbound field loses
what the visitor typed. So a search field cannot live inside the shard that
lists its results, and a list that gains a row above the row being edited
throws the visitor out of it. The model the framework follows (Topcoat) morphs
instead of replacing.

## What Changes

- A shard's new content is applied in place: old and new nodes are compared
  and only what differs changes. Children match by position, node type and
  tag; an element with a key (`data-templstack-key`, else `id`) matches the old
  sibling with the same key, so a list that gains, loses or reorders rows keeps
  each row's element.
- The morph writes attributes, text and comments, never the live state of a
  form control (`value`, `checked`, `selected`): the browser's own rules decide
  (a field the visitor changed keeps its value, an untouched one follows its
  new default), and a bound field follows its signal as today. The focused
  element is kept when it matches; if a move made it lose focus, focus and
  selection are put back.
- Bindings: every binding of the old content is released and the morphed
  content is bound anew with the response's token, exactly as replaced
  content is today. Kept elements carry only the new render's markers.
- Always on, no switch. A failure inside the morph falls back to replacing the
  content, reported in the console.

Not in this change: keeping a handler's awaited call alive across a render
again (it is still abandoned, as today), morphing on navigation in place, a
generator warning for lists without keys, streaming.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: content is updated in place; keys; kept visitor state; fallback;
  the released-bindings rule covers kept elements.
- `browser-runtime`: bound anew after an update; kept elements hold only the
  new render's markers; focus put back.

## Impact

- Code: new `browser/morph.js`; `browser/runtime.js` (`replace` in
  `bindShard`); `browser/fakeDom.mjs` (dirty flags, focus, selection,
  `moveBefore`); `browser/testdata/protocol.json` (`data-templstack-key`);
  an example page and its end-to-end test in `examples/hello`.
- Docs: `docs/shards.md` (keys, what is kept, "the whole content is replaced"
  removed from the limits), `docs/reference.md`.
- Compatibility: a shard whose content relied on being fresh elements (an
  unbound field cleared by the server's render) now keeps what the visitor
  typed; bind the field to a signal the server resets, or change the
  element's key. No server change; no wire change.
