# Proposal

## Why

A navigation in place replaces the whole body. An element the visitor is
using goes with it: a playing audio player in the layout stops, an embedded
video in an `iframe` reloads, a chat widget built by a third-party script is
built again, a scrolled list jumps to the top. `add-keep` gives shards
`data-templstack-keep` and leaves navigation for later (its decision 6). This
change is that later: the same attribute, with the same rules, also keeps an
element across a navigation in place.

## What Changes

- An element with an `id` or a `data-templstack-key` that the template marks
  with `{ Keep()... }` stays the same DOM node, with its subtree and state,
  when the visitor follows a link in place (or goes back or forward in place,
  or `ui.Go` and redirects lead to a page shown in place) and the destination
  has an element with the same key, the same name and namespace, also marked
  with `Keep()`. The old node moves to the place of the
  destination's element, which is dropped.
- The match is by key anywhere in the body, not by place: a player may sit in
  a sidebar on one page and under the content on the next. A key that occurs
  more than once in either body (counting every element that carries it) is
  not kept.
- The node moves with `moveBefore` where the browser has it (Chrome and Edge
  133, Firefox 144; not Safari): frames, focus, animations, popovers, modal
  dialogs keep their state. Elsewhere it is removed and inserted in the same
  task: node, attributes, children, typed values and media playback survive;
  a frame reloads and focus, animations and open popovers are reset. In
  development mode the runtime says so once per document when a kept element
  with a frame was moved that way. The kept element's own scroll offsets are
  written back in both cases.
- Nothing in a kept element is bound, as in a shard: no handler, signal,
  effect, procedure or shard marker inside it ever runs, on the page it came
  from or on the destination. Scripts of the author and custom elements keep
  working, since they hang on the nodes.
- The list form `Keep("class", "open")` works across navigations
  too: the destination's element, rendered anew, takes the listed attributes'
  values (or absence) from the element with the same key on the page left;
  only the presentation state the list form keeps in a shard (`class`,
  `hidden`, `open`, `aria-*` but `aria-current`, `data-*` but the
  framework's), other names ignored.
- Nothing is kept when the destination loads as a document (another head,
  another build, a non-page, an HTTP redirect, a network failure), on a
  reload, or when the browser restores a page from its back-forward cache
  (there the whole document is kept anyway).
- Focus inside a kept element follows the page's rule: it is reset as for any
  navigation, under both drivers. The page's scroll rules do not change.
- Development mode reports keeping that is refused: a kept element without a
  key or with an empty one, a repeated key, a match of another element name,
  the attribute on `body` or `html`, a listed name the list form ignores.
- Marks carry the render's token (after the security review, with
  `add-keep`): the template writes `{ Keep()... }`, and only marks with the
  token of their render count, on the page left (verified when it was bound)
  and on the destination (against the token it announces). User HTML that
  writes `data-templstack-keep` is never carried into another page's layout.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: kept elements and kept attributes across a navigation
  in place; how they are matched and moved; what is never kept; focus and
  scroll; failure and development reports.

## Impact

- Code: `browser/keepPage.js` (new: the navigation half, using the rule of
  `browser/keep.js`), `browser/navigatePage.js` (a few lines in `swapPage`
  and `show`), `browser/dom.js` (`moveBefore` reports whether state was
  kept), `browser/fakeDom.mjs` (scroll offsets, `blur`, `createComment`).
- Example: `examples/keepnav/` (two pages sharing a kept panel and a kept
  `details`), its line in `examples/README.md`.
- Tests: node tests under both driver fakes; a headless Chrome test in
  `browser/` with and without `moveBefore`.
- Docs: `docs/navigation.md`, `docs/shards.md`, `docs/reference.md`,
  `docs/security.md`.
- Compatibility: additive. A page that already marks elements with `Keep()`
  for shards now keeps those elements across navigations too when the
  destination carries the same element; that is the attribute's meaning.
- Order: after `add-keep`, `add-prefetch-triggers`, `add-pending-state` and
  `add-navigation-hooks` (landed); beside `add-url-state`; before
  `add-view-transitions`, which wraps `show`.
