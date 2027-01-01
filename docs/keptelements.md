# Kept elements

For someone who has read `docs/navigation.md`.

`Keep()`, the mark that keeps an element through a shard's
update (`docs/shardstate.md`), also keeps it across a navigation in place
(`browser/keepPage.js`; isolated: `examples/keep_nav/`). The classic case, a
player in the layout that keeps playing from page to page:

```templ
<audio id="radio" src="/radio.mp3" controls { Keep()... }></audio>
```

The rule: an element with a key (`data-templstack-key`, else `id`) marked
with `Keep()` stays the same node, untouched and never bound,
when the destination has an element with the same key and name marked the
same way. The node moves to the destination element's place, which may be
elsewhere in the page (a panel beside the content on one page, below it on the
next); the destination's own element is dropped without ever being connected,
so its frame never loads and its media never plays. A destination that drops
the element or the mark wins. A mark counts only with the token of its
render: on the page left, as it was bound; on the destination, the token it
announces. A `data-templstack-keep` that user HTML writes, or one written by
hand, keeps nothing.

- Matching is by key anywhere in the body (in a region swap, in the two page
  regions alone). A key that any element repeats in
  either body, marked or not, keeps nothing; neither does an empty key, an
  element of another name or namespace, or the attribute on `body` or `html`.
  A kept element inside another kept element goes with the outer one.
- The list form works too: `<details id="menu" { Keep("open")... }>`
  on the destination takes the listed values (or their absence) from the
  element with that key on the page left, which must be marked with `Keep`
  too (either form); the element itself is the
  destination's, bound as usual. The same names as in a shard are kept
  (`class`, `hidden`, `open`, `aria-*` but `aria-current`, `data-*` but the
  framework's); others are refused by `templstack generate`.
- Nothing inside a kept element is bound, before or after the move: no
  handler, signal, effect, procedure, trigger, element reference, block or
  shard runs there (development mode says so once per document), links inside it get no `aria-current` and are not fetched ahead when
  visible (they still are on hover, and are still followed in place). The
  author's own scripts and custom elements keep working: their listeners and
  properties live on the nodes. Data the element needs from the server comes
  from a shard outside it.
- Every kind of navigation in place keeps: links, back and forward, `ui.Go`,
  `ui.Replace`, redirect answers (against the final destination) and error
  pages shown in place. Nothing is kept when the destination loads as a
  document (another head or build, not a page, an HTTP redirect, a network
  failure), on a reload, or by a navigation superseded before its swap. A
  page restored from the back-forward cache is the whole old document anyway.
  An element is also not carried into a page rendered for another visitor than
  the page left is of by now (a sign-in or sign-out shown in place), nor into the
  first page after a sign-in that stayed on the page (`docs/visitorcheck.md`): that page shows its own element, which
  starts again.
- An element kept inside a shard's content is kept when the shard is placed
  with `Component`. The server writes that content into its page, so a
  server navigation finds the element there. A navigation the browser
  renders (`docs/pageviews.md`) writes the shard empty and loads its
  content after the swap: the kept elements of the page left that the new
  page does not hold yet wait, out of the document, until every `Component`
  shard the view placed has loaded or failed; each shard's first answer
  keeps those its content holds, and the rest are dropped then. An element
  that waited was out of the document meanwhile, for longer than one task:
  its own scroll offsets are written back, a frame in it reloads
  (development mode says so) and the offsets of containers inside it
  reset; whether a media element in it goes on playing is not measured.
  The content of a `Defer` or `Lazy` shard is no part of the page a
  navigation shows, the server's or the browser's: an element inside it is
  not kept across a navigation, and a later answer of the shard keeps it
  only as a shard's update does (`docs/shardstate.md`). `templstack generate`
  cannot see into a shard's content, so it does not refuse such a page: put
  an element that must survive navigations in a `Component` shard or
  outside the shards.
- Back and forward show the kept element as it is now, not as it was when
  that entry was left: it is the visitor's element, not the entry's.
- Ids inside a kept element travel with it. When the destination renders an
  element with the same `id` outside its kept element, the kept one comes
  first in tree order wherever it stands before it: the fragment of the
  address (`#comments`) scrolls to it and `getElementById` finds it, not the
  destination's own. On the next navigation those keys repeat in the page and
  nothing is kept for them, silently in production (development mode says
  so). Give elements inside a kept element ids the rest of the site does not
  use.
- Focus inside a kept element does not survive a navigation, under either
  driver: focus starts anew, as on any new page, and the next Tab starts from
  the top of the page. The page's scroll rules do
  not change. The kept element's own `scrollTop` and `scrollLeft` are written
  back after the move.

What survives depends on `Element.moveBefore` (Chrome and Edge 133, Firefox
144; not Safari as of December 2026). Without it the runtime removes and
inserts the node in the same task. Measured in headless Chrome
(`browser/e2e/keepnav_e2e_test.go`) for the first rows; the rest as the browsers
document `moveBefore`:

| State | With `moveBefore` | Without |
| --- | --- | --- |
| the node, its attributes, children, properties, listeners | kept | kept |
| typed text and other form control state | kept | kept |
| a media element's position (and playback) | kept | kept |
| the kept element's own scroll offsets | kept | kept (written back) |
| scroll offsets of containers inside it | kept | reset |
| an `iframe`'s document | kept | reloaded |
| focus inside it | reset by the navigation | reset |
| CSS animations, open popover or modal dialog, fullscreen | kept | restarted or closed |
| custom elements | `connectedMoveCallback` if defined, else disconnected and connected | disconnected and connected |

In development mode the console says, once per document, when a kept element
holding an `iframe`, `object` or `embed` was moved without `moveBefore`, and
once per navigation for each reason why an element was not kept. Script that
must react (seek an embedded player again) tests
`"moveBefore" in Element.prototype` itself.

During a body swap, within one task, the document briefly holds the new body
before the old one: a `MutationObserver` sees the new body added before the
old one is removed, and `document.body` is already the new body while kept
nodes move (a custom element's callbacks then see the page that stays).
Nothing paints in between. A region swap keeps the body. With view transitions, give a
kept element its own `view-transition-name` so it moves from its old place to
its new one instead of fading with the page.

Data shown in a page can carry the attribute too: see `docs/security.md`
(Kept elements) before keeping an element on a page that shows user HTML.
