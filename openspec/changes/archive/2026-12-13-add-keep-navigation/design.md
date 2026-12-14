# Design

## Context

`swapPage` (`browser/navigatePage.js`) shows a prepared destination: it
swaps the head region (`swapHead`), copies the `html` attributes, adopts the
parsed document's `body` and puts it in place of the old one with
`replaceWith`. `show` calls it, then binds the new body inside `showing`
(`startPage`: `boot` in `browser/runtime.js` disposes the old page's owner,
which aborts its procedure calls and shard requests, and calls `start` on the
new body with the token the destination announced), and ends the pending
marks in a `finally`. The Navigation API driver calls `show` in its intercept
handler, then `event.scroll()`; the browser resets focus after the handler
(`focusReset` is left at its default). The History driver calls `show`, then
`scrollTo` or the fragment; focus falls to the body because the focused
element was removed with the old body.

`add-keep` (built, after its review) adds `data-templstack-keep` for shards.
`browser/keep.js` holds the rule and exports `keyOf` (`data-templstack-key`,
else `id`; `morph.js` imports it from there), `keepsWhole`, `keptNames`,
`copyKept`, `sameName`, `keepAttribute`, `keepElements` and `staticKept`.
`morph` leaves a whole kept element alone when the answer's element has the
same key among siblings, the same name and namespace and a mark of the whole
form too; an empty `data-templstack-key` keeps nothing. Since the review the
mark is written by `{ Keep()... }` with the render's token, and only verified
marks count (`add-keep` decision 7; `verifyKeep`, `isKept`). The
list form keeps only presentation state: `class`, `hidden`, `open`, `aria-*`
but `aria-current`, `data-*` but every name starting with `data-ts` or `data-templstack`; any
other listed name is ignored and reported once in development. `walk` skips a
whole kept element (`staticKept`): nothing on or inside it is bound, no link
inside it gets `aria-current` or is watched for a visible prefetch, so its
triggers, element references and nested shards do nothing; development mode
reports markers inside one once per document. Its decision 6 left navigation
for later; its security section in `docs/security.md` (data can carry the
attribute with a key of its choosing; the answer must carry it too; keys user
HTML cannot guess; a sanitizer drops `data-templstack-*`) is the model here.

`browser/dom.js` already wraps `moveBefore` (falls back to `insertBefore`),
which the morph uses to reorder.

Landed since this design was drafted, and taken as they are:
`add-prefetch-triggers` (prefetch lives in `browser/prefetch.js`; `show`
calls its `reset`), `add-pending-state` (`begin`/`end`; `show` ends the marks
in a `finally`), `add-navigation-hooks` (replacing and noscroll links and GET
forms go through the drivers to the same `show`; the leave guard asks before
`begin`; `loadDocument` is the one helper for document loads and suspends the
guard). In progress elsewhere: `add-url-state` (navigations that keep the
page, no swap; it edits the drivers and `navigatePage.js` now), optimistic
writes (a shown and a real value of a signal; kept elements hold no bound
signal, so nothing here meets them), `add-snapshots` (stores values before
`swapPage`, restores after `startPage`). `add-view-transitions` (not built)
wraps `show` last; the swap stays one call, `swapPage`, that such a wrapper
runs inside its update.

Browser facts this design relies on (sources at the end):

- `moveBefore(node, ref)` moves a node without the remove and insert steps.
  It keeps an `iframe`'s document, focus and `:active`, CSS animations and
  transitions, fullscreen, open popovers and modal dialogs [1][2]. Live
  ranges, so the document selection, are not kept [5]. It throws
  `HierarchyRequestError` when the node and the new parent are in different
  documents, or one is connected and the other is not [1].
- Custom elements get `connectedMoveCallback` instead of `disconnectedCallback`
  and `connectedCallback` when moved with `moveBefore` and they define it;
  otherwise both callbacks run, as on any move [1].
- Support: Chrome and Edge 133, Firefox 144; no Safari, desktop or iOS, as of
  December 2026 (WebKit bug 281223) [3][4].
- A media element removed from a document pauses only after a stable state,
  and only if it is not in a document by then; one removed and inserted in
  the same task keeps playing [6][1].
- An intercepted navigation resets focus when it finishes (to the first
  autofocus element, else the body) unless `focusReset` is `manual` or focus
  changed during the navigation [7].
- Turbo's `data-turbo-permanent` matches by `id`, needs the attribute on both
  pages, and moves the node; an `iframe` in it reloads, and custom elements in
  it are disconnected and connected on every visit [8][9][10]. htmx's
  `hx-preserve` matches by `id`, ignores the response element's type and
  attributes, and uses `moveBefore` since 2.0.3; its docs say focus and caret
  of inputs and iframes are lost without it [11][12]. Turbo's users also met
  the surprise that a permanent element shows its live state, not the state
  of the history entry, on back [13].

Status: the open questions at the end are decided as recommended (accepted by
the main agent); the design, specs and tasks are brought up to the code above.

## Goals / Non-Goals

**Goals:** an element marked by the author stays the same node across a
navigation in place, with as much of its state as the browser can keep; the
same attribute and rules as in a shard; honest about what a browser without
`moveBefore` loses; nothing for data to gain; no change for pages without the
attribute; the same result under both drivers.

**Non-Goals:** keeping elements across document loads (the browser's
back-forward cache does that for whole documents); keeping elements of the
head (everything outside the head region stays already); keeping bindings,
signals or effects alive across pages; restoring a kept element's state per
history entry; a JavaScript API.

## Decisions

### 1. One attribute, one rule

```templ
<audio id="radio" src="/radio.mp3" controls { Keep()... }></audio>
```

`Keep()` writes `data-templstack-keep="TOKEN"`, the render's token (after the
security review; `add-keep` decision 7).

The rule an author remembers, for shards and navigation alike:

> An element with a key (`data-templstack-key`, else `id`) marked with
> `Keep()` stays the same node, untouched and never bound, when the new
> content has an element with the same key and name that is marked the same
> way. If the new content drops the element or the mark, the new content
> wins. A mark counts only with the token of the render it came with.

| | Shard update (`add-keep`) | Navigation in place (this change) |
| --- | --- | --- |
| where the key is looked up | among the siblings the morph pairs | anywhere in the body |
| key must not repeat | among those siblings | in each body, counting every element with it |
| the element moves | only to reorder siblings | to the destination element's place |
| list form | listed attributes keep the visitor's values | the same, copied onto the destination's element |

Reason: the attribute already means "the visitor's element wins while the
server agrees"; a second attribute (`data-templstack-permanent`) would make
authors learn which of two near-identical words applies where.

### 2. Matching: by key, anywhere in the body

Before anything on screen changes, the runtime collects, in the body on screen
and in the destination's parsed body:

- the outermost elements with a verified mark of the whole form: on the
  page on screen, marks verified as the page (or a shard's content) was bound
  and unchanged since; on the destination, marks that carry the token the
  destination announces. One inside another kept element is part of that
  one, not matched on its own. A `data-templstack-keep` without the token is
  ignored on both sides, reported in development for the destination;
- the count of every element carrying each key (`keyOf`: `data-templstack-key`,
  else `id`), kept or not. An empty key names nothing, as in a shard.

A pair is made for a key when, in both bodies, exactly one element carries
that key, both are outermost kept elements, and both have the same local name
and namespace. Nothing else is kept. Only the body is searched:
`querySelectorAll` does not enter `template` content or shadow roots, and
`noscript` content is gone before parsing (`parsePage`).

Not kept, silently (the new content decides, as in a shard): the destination
lacks the key; the destination's element is not marked, or marked with a
list. Not kept, and reported in development (decision 11): a kept element
without a key or with an empty one; a key that repeats in either body; a pair of different names
or namespaces; `data-templstack-keep` on `body` or `html` (the body element
is always replaced; the `html` element always stays).

Alternatives:

- Same place only (the same chain of keyed ancestors, or the same parent):
  rejected as the default. A layout player sits in the same place anyway,
  but moving an element to another place is half the use (a video that goes
  from the article into a corner player; htmx's `moveBefore` demo moves one
  from a `div` into a `figure` [12]), and `moveBefore` makes it free. Left as
  open question 1.
- Uniqueness among kept elements only, as Turbo and htmx do: rejected. Data
  that plants an element with a kept element's key would then decide which of
  two elements is kept or where the node goes (decision 10). Counting every
  element with the key makes such a page keep nothing for that key: it fails
  closed.
- Ignoring the destination element's name and attributes, as htmx does [11]:
  rejected; the destination must say "keep" itself (`add-keep` decision 2),
  so a later render can end the keeping.
- Kept elements inside a shard: allowed on both sides. The page's shard
  owners are released by the navigation; the node just moves. On the
  destination the kept element may sit inside a shard, whose later morphs
  apply `add-keep` to it.
- A shard inside a kept element: its markers are never bound (decision 5), so
  it never renders again; development mode reports markers inside a kept
  element, as `add-keep` does.

### 3. The swap: connect the new body, move, then drop the old one

`moveBefore` needs the node and the new parent in the same document and both
connected [1]. The destination's body comes from `DOMParser`: it is in
another document and disconnected, so the old node cannot be moved into it
before it is on screen. `swapPage` therefore, in one task:

1. In the parsed destination (nothing on screen changes yet): match (decision
   2), copy kept attributes for the list form (decision 6), and replace each
   paired destination element with an empty comment node, its placeholder.
   The destination's own element is never connected, so its `iframe` never
   loads, its media never plays, its custom elements never connect.
2. Swap the head region and the `html` attributes as today.
3. Adopt the new body and insert it into `html` right before the old body.
   For the rest of this task the document has two `body` elements;
   `document.body` and `getElementById` already find the new one, so a kept
   custom element whose callbacks run inside the move (and append to
   `document.body`) writes into the page that stays (review finding 3).
   Nothing paints within a task.
4. For each pair, note the kept element's `scrollTop` and `scrollLeft`, move
   it before its placeholder (`moveBefore`, else `insertBefore`), remove the
   placeholder, and write the offsets back when they differ.
5. Remove the old body. Return the new one, as today.

In code, the navigation half lives in a module of its own,
`browser/keepPage.js`, so `keep.js` stays the rule and the shard's level of
it: `keptAcross(document, next, report)` is step 1 and returns the pairs;
`carryKept(pairs, report)` is step 4. `swapPage` calls `keptAcross` before
`swapHead`, inserts the adopted body before the old one instead of
`replaceWith`, and calls `carryKept` in a `try` whose `finally` removes the
old body. Without pairs the result is what `replaceWith` gave.

Alternatives:

- Keep the old `body` element and replace its children: rejected. Today the
  body element is replaced, so listeners and bindings on it go with it
  (`swapPage`'s contract); keeping it would keep listeners of the old page's
  scripts.
- Turbo's way, a clone of the kept element left in the old page and the
  original moved [8]: Turbo needs the clone for its page cache of bodies;
  this runtime has none (back and forward fetch again). Rejected.
- Move the old node into the parsed document first, then adopt: impossible
  without losing state (`moveBefore` refuses across documents; `adoptNode`
  removes the node from its document).

### 4. Without `moveBefore`: say what survives, and keep anyway

Where the browser lacks `moveBefore` (Safari, older Chrome and Firefox), step
4 uses `insertBefore`, a remove and an insert in the same task.

| State | With `moveBefore` | Without |
| --- | --- | --- |
| the node, its attributes, children, properties, listeners | kept | kept |
| typed values, checkedness, selected options of form controls | kept | kept |
| media playback (`audio`, `video`) and position | kept | kept: re-inserted before the stable state [6] |
| a `canvas`'s drawing | kept | kept |
| an `iframe`, `object`, `embed` document | kept | reloaded from its current `src` |
| focus inside it | kept, then reset by the page rule (decision 8) | lost |
| text selection | lost [5] | lost |
| CSS animations and transitions | kept | restarted |
| open popover, modal dialog, fullscreen | kept | closed or ended |
| custom elements | `connectedMoveCallback`, else disconnect and connect | disconnect and connect |
| the kept element's own scroll offsets | written back by the runtime | written back by the runtime |
| scroll offsets of scroll containers inside it | as the browser keeps them; not promised | reset |

What the runtime does: it keeps the element anyway. Every row but frames,
focus, animations and open layers is kept in all browsers, and a frame that
reloads shows what a fresh destination would show: keeping is never worse than
not keeping. How the author learns of it: in development mode, once per
document, the console says that this browser has no `moveBefore` and that the
kept element (named by key) holds a frame that reloaded; the documentation
has the table above; an author who must react (seek an embedded player again)
tests `"moveBefore" in Element.prototype` in their own script, as the
browsers' guides advise [2].

`dom.js`'s `moveBefore` returns whether it moved with `moveBefore`, so the
runtime knows which case it was in. A `moveBefore` that throws (it should not:
both nodes are connected and in one document by step 3) falls back to
`insertBefore` for that node.

Alternatives: refuse to keep without `moveBefore` (rejected: media, typed
values and widget nodes would be lost for no gain); refuse only elements that
hold a frame (rejected: the frame reloads either way, and the rest of the
element is worth keeping); report in production too (rejected: the console is
for the author, who sees it in development).

### 5. Bindings: a kept element is never bound

The three options:

- **Never bound (chosen).** `add-keep` already makes `walk` skip a whole kept
  element on every page and after every shard update. So on the page left
  nothing inside it was ever bound: there is nothing to release and nothing
  to carry. On the destination, `start` walks the new body and skips the
  moved node the same way. Markers inside it are inert: no text binding,
  handler, two-way field, effect, procedure call or shard ever runs there,
  and development mode reports markers inside a kept element (as `add-keep`
  does, once per document). The links inside it are not marked
  `aria-current` and not watched for a visible prefetch; its triggers
  (`on.Visible`, `on.SizeChange`, `on.Interval`), element references and
  nested shards (also deferred or lazy ones) do nothing, as in a shard. A
  link inside it is still followed in place (clicks are handled on the
  document) and still fetched ahead on hover, and the pending mark set on it
  is cleared by `end()` as on any link, since the node survives. `runtime.js`
  does not change: `start` walks the new body, and `staticKept` skips the
  moved node as it skips any whole kept element.
- Keep the old page's bindings alive: rejected. They belong to the old page's
  owner, which `startPage` disposes (aborting its procedure calls and shard
  requests), and to its signal registry and token; keeping a second page's
  owner alive beside the new one would need two registries, two procedure
  tables and two shard scopes, and a later dispose that nothing triggers.
- Bind again against the new page: rejected. The moved nodes carry markers of
  the old render with the old token, which the new page refuses by design
  (fail closed); binding them would need the destination's markers, that is,
  replacing the content, which is not keeping.

What the author uses instead: plain HTML elements with their own state
(media, forms, frames), their own scripts or custom elements, which keep
working because their listeners and properties live on the nodes. A kept
element that needs live server data takes it from a shard outside it, or is
not kept.

### 6. The list form across a navigation

`<nav id="menu" class="closed" { Keep("class", "aria-expanded")... }>`:
when the destination's element with that key carries a list, and the page on
screen has exactly one element with the key, of the same name and namespace,
the runtime sets each listed attribute on the destination's element to the
value it has on the page on screen, or removes it where the page on screen
lacks it, in step 1 (before the element is connected and bound), with `copyKept` and
`keptNames` of `keep.js`. The list is the destination's, and it keeps what it
keeps in a shard: `class`, `hidden`, `open`, `aria-*` but `aria-current`,
`data-*` but every name starting with `data-ts` or `data-templstack`; any other name is ignored and
reported in development (decision 11). A list-form element inside a whole
kept element of the destination is not considered: that subtree is either
dropped for a kept node or static. The element itself is the destination's:
it is new, bound as usual, its children are the server's. The page on
screen's element must be a verified kept element too, in either form, as in
a shard since the review (finding 2: otherwise user HTML with the key, no
mark needed, gave its values to the destination's element). Reason: the same attribute must not mean "keep
`class`" in a shard and nothing across a navigation (open question 3).

### 7. When nothing is kept

| Case | Kept? | Why |
| --- | --- | --- |
| link, `ui.Go`, `ui.Replace` to a page shown in place | yes | a swap |
| back and forward shown in place | yes | the same swap; the page is fetched again |
| redirect answer of the framework (204 with `X-Templstack-Redirect`) followed in place | yes, against the final destination | only the last page is swapped in |
| HTML error page of the same build shown in place | yes, when it carries the element | it is a destination like any other |
| destination with another head digest or build, not a page, a download, an HTTP redirect, a network failure | no | it loads as a document: the old document unloads |
| reload | no | a new document |
| page restored from the back-forward cache | not applicable | the browser restores the whole document as it was |
| navigation superseded before its swap | no change | nothing was moved |
| navigations that keep the page (fragment links, `add-url-state`) | not applicable | no swap |

Back and forward show the kept element as it is now, not as it was when the
entry was left: it is the visitor's element, not the entry's (Turbo's users
met this as a surprise [13]; the documentation says it).

A swap that fails part-way: everything that can fail by data (matching,
attribute copies, placeholders) happens in the parsed document before step 2.
From step 3 on, the old body is removed in a `finally`, so the document never
keeps two bodies; a pair whose move throws twice (with `moveBefore`, then
`insertBefore`) gets the destination's own element at its placeholder, as
without keeping, in one guarded attempt: when that throws too the place
stays empty, the placeholder goes, and the other pairs are carried all the
same, so `show` goes on to start the page (review finding 4). Neither throw
is seen in a browser, where both nodes are connected in one document; the
guard is for a patched DOM. A failure of `startPage` after the swap is handled as today
(`show`'s `finally` ends the marks).

### 8. Focus and scroll

- Page focus: unchanged. After a navigation in place focus is reset, as for
  any navigation: by the browser under the Navigation API (the autofocus
  element or the body [7]); under the History driver, where a replaced body
  took focus with it, `show` now also blurs a focused element that sits in a
  kept element (`leaveKept(document)`, called when `createPages` was given
  the driver `"history"`), so both drivers end alike. Under the Navigation
  API the runtime does not blur: the browser resets focus itself, and a blur
  during the navigation may count as a focus change there, which skips that
  reset (and the destination's autofocus element). The browser test checks
  that focus ends outside the kept element under both drivers. Reason: a
  navigation is a new page for assistive technology; a focused field in a kept panel at the moment of
  a navigation is rare (a link click moves focus to the link first). Kept
  focus is open question 4.
- The next Tab (review finding 6): a `blur()` can leave the sequential focus
  navigation starting point inside the kept panel under the History driver.
  Measured in headless Chrome over the DevTools protocol
  (`browser/keepfocus_e2e_test.go`, a trusted Tab key press after focus was in
  the kept panel and a link was followed in place): the first Tab reaches the
  first link of the destination under both drivers. The move collapses the
  starting point, as it does live ranges, so the code does not collapse the
  selection; the test keeps watching it.
- Page scroll: unchanged (top, fragment, or the entry's position; `noscroll`
  of `add-navigation-hooks`).
- The kept element's own `scrollTop` and `scrollLeft` are noted before and
  written back after the move (step 4), whatever the browser keeps.
  Scroll containers inside it are not tracked (open question 6).
- Ids inside a kept subtree come with it (review finding 7). An element of
  the destination with the same `id` outside its kept element comes after
  the kept one in tree order when the kept one stands before it: fragment
  scrolling and `getElementById` find the stale element, and on the next
  navigation those keys repeat, so nothing is kept for them (reported in
  development only). Documented in `docs/navigation.md`: ids inside a kept
  element should be ones the rest of the site does not use.

### 9. View transitions, snapshots and the other planned changes

- `add-view-transitions` runs `show` (or `swapPage`, the one call that changes
  the screen) inside the transition's update. The old
  state is captured with the kept element in the old body, the new state with
  it moved; nothing here changes. The runtime sets no `view-transition-name`
  (its decision 2); the documentation suggests giving a kept element its own
  `view-transition-name`, so the browser animates it from its old to its new
  place instead of fading it with the page. A superseded update changes
  nothing, so nothing is moved.
- `add-snapshots` stores signal values before `swapPage` and restores them
  after `startPage`. A kept element holds no bound signal, so there is nothing
  to store; the two changes edit `show` at different lines.
- `add-url-state` navigations keep the page: no swap, nothing to keep. It is
  edited in the drivers and in `navigatePage.js` by another unit at the same
  time, so this change touches `show` and `swapPage` with a few lines that
  call into `keepPage.js` and nothing else of that file.
- Optimistic writes (a shown and a real value of a signal): kept elements
  are never bound, so they hold neither.
- `add-navigation-hooks` (landed): replacing and noscroll links and GET forms
  reach the same `show`; nothing to change.
- `add-prefetch-triggers` (landed): prefetch only fetches; links inside a
  kept element are never watched for `visible`, as in a shard.
- `add-pending-state` (landed): the mark on a link inside a kept element is
  cleared by `end()` (decision 5) in `show`'s `finally`.

### 10. What content from user data can do with the attribute

First built with a plain attribute: data that wrote
`<aside id="player" data-templstack-keep>` on a page that did not render the
site's player was carried into the next page's place of the player, whole,
and on to every page with that key (review finding, decided: close it, for
shards and navigation alike). Now the mark carries the render's token
(`add-keep` decision 7), and a navigation counts a mark only when it was
verified: on the page on screen when the page was bound, on the destination
against the token it announces. Data cannot know either token, so it cannot
mark an element kept on either page, and no planted element is carried
anywhere. Nothing inside a kept element is bound either way.

What remains for content from user data:

- It can still carry an element with the key of a kept element (an `id` the
  sanitizer keeps): the key repeats in that body and nothing is kept for it,
  the site's element restarts on that navigation (fails closed, reported in
  development; silent in production).
- A kept element that the template renders around user HTML carries that HTML
  to the next page, as the author chose; ids inside it come before the
  destination's own in tree order (decision 8).
- The list form copies the visitor's values of the listed names from a
  verified element only; values a script of the page wrote there (or data
  rendered into those attributes by the template) travel with them. For
  `data-*` names that the application's own scripts read as addresses or code
  (`data-src`, `data-hx-*`, `data-action`) that is more than presentation: do
  not list such names.

`docs/security.md` says this in its section on kept elements; sanitizers
should still drop `data-ts-*`, `data-templstack-*` and `id`s from user HTML.

### 11. Limits and development reports

No count limit: matching is one `querySelectorAll` of keyed elements and one
of marked elements per body, linear like `walk`, which visits every node
anyway (open question 5). Development mode is read once by `createPages`
(`readDev`, the announcement `boot` reads), and `show` hands `swapPage` a
report for the navigation. It says, with `console.error`, once per navigation
for each reason and naming the key where there is one (keys of kept elements
are the author's; this is development only):

- a kept element without `data-templstack-key` or `id`, or with an empty key;
- a key that repeats in the body on screen or in the destination;
- a pair with different element names or namespaces;
- `data-templstack-keep` on `body` or `html`;
- a name the destination's list holds that the list form does not keep;
- once per document: a kept element holding an `iframe`, `object` or `embed`
  moved without `moveBefore` (decision 4).

In production these are silent; the element is simply not kept.

### 12. Example

`examples/keepnav/`, an isolated example after `examples/README.md`: two
pages, `/` and `/two`, under one layout, linked to each other. Both render
`Panel()`, the kept `aside id="panel"` with `{ Keep()... }`: a
`textarea`, a scrolling list and an `iframe` with `srcdoc` holding an input
(no script and no request). Page one renders it before its content, page two
after it, so the move is visible. The layout's `details id="menu"` with
`{ Keep("open")... }` shows the list form with no script at all: the
browser opens it, the next page keeps it open. No hand-written JavaScript; a
server test against `Handler()` checks that both pages render both elements
with the attribute, the panel the same on both and without a binding marker,
on either side of the content. The classic `audio` element is in the
documentation; the browser test below measures a media element's position.

### 13. Tests

Node, fake DOM (`browser/fakeDom.mjs` gains scroll offsets that a removal
resets, `blur` and `createComment`; its `moveBefore` already refuses a node of
another tree, which is the connected-state rule for the fake's trees):

- `browser/keepPage.test.mjs`: planted marks (none, the page left's token, a
  forged one) keep nothing on either side; matching (key, `id` fallback, empty key, name
  and namespace, outermost only, key repeated by a non-kept element,
  destination without the attribute or with a list, `body` and `html`),
  list-form copies and ignored names, placeholders, the move with and
  without `moveBefore`, offsets, a move that throws, each development report
  and silence in production.
- `browser/navigate.keep.test.mjs`, under both driver fakes: the node is the
  same object after a link, a back, `ui.Go` and a redirect answer; its typed
  value and an expando survive; nothing inside it is bound (a marker
  carrying the destination's token inside it stays inert); the destination's
  element is never connected; the old body is gone; the frame report once;
  focus inside a kept element ends outside it under the History fake; a
  fallback to a document load and a superseded navigation keep nothing.

Headless Chrome (`browser/keepnav_e2e_test.go`, driver script
`browser/keepnavE2e.js`, after `morph_e2e_test.go`), for each driver, with
and without `moveBefore` (deleted by a script before the runtime): type in
the panel's `textarea` and in the frame's input, scroll the list, set an
expando on the panel, seek a paused `audio` element (a short WAV the test
serves), focus the `textarea`, follow the link, go back, use `ui.Go`: the same
node (expando), the text, the media position, the panel's scroll offset,
focus outside the panel, the frame's input value (kept with `moveBefore`,
empty without) and the development report once without `moveBefore`.

### 14. Files, shared functions and order

| File | Function | Also edited by |
| --- | --- | --- |
| `browser/keepPage.js` (new) | `keptAcross`, `carryKept`, `leaveKept`, `keepReport` | none |
| `browser/navigatePage.js` | `swapPage` (body part, a few lines) | `add-url-state` (elsewhere in the file) |
| `browser/navigatePage.js` | `show` (report and History focus, two lines) | `add-url-state`, `add-snapshots`, `add-view-transitions` |
| `browser/dom.js` | `moveBefore` returns a boolean | none planned; `morph` ignores the result |
| `browser/fakeDom.mjs` | scroll offsets, `blur`, `createComment` | `add-keep` |

`browser/keep.js`, `browser/runtime.js`, `browser/navigateApi.js` and
`browser/navigateHistory.js` do not change.

Order: after `add-keep`, `add-prefetch-triggers`, `add-pending-state` and
`add-navigation-hooks` (all landed); beside `add-url-state` (edits of
`navigatePage.js` kept to a few lines in `show` and `swapPage`); before
`add-view-transitions` (it wraps `show` last; its tests then cover a swap
with kept elements).

## Risks / Trade-offs

- [Safari has no `moveBefore`] Frames in kept elements reload there. →
  Documented, reported in development; everything else is kept.
- [Two bodies within one task] A `MutationObserver` of the author sees the
  new body added before the old one is removed. → Same task, nothing paints;
  documented in the reference.
- [Stale content] A kept element never shows the server's changes. → It is the
  author's choice per element; the destination ends it by dropping the
  attribute or the key.
- [Planted keys] Data can claim a key that the page on screen does not render
  and carry its element into another page's layout. → No bindings, fails
  closed on repeats, sanitizer guidance, per-visitor keys (decision 10).
- [Custom elements without `connectedMoveCallback`] They disconnect and
  connect, as with Turbo. → Documented; `connectedMoveCallback` is the fix.

## Migration Plan

Additive. Rollback: remove the matching from `swapPage`; the attribute then
means only what `add-keep` gives it.

## Open Questions

All are **decided** as recommended (accepted by the main agent); the specs
follow these answers.

1. **Match by key anywhere in the body, or only at the same place?**
   Recommended: anywhere (decision 2). Affects: "How a kept element is
   matched".
2. **Count every element with the key for uniqueness, or only kept ones?**
   Recommended: every element; it makes planted keys fail closed (decision
   10). Affects: "Keys that repeat keep nothing".
3. **List form across navigations: copy the listed attributes, or only the
   whole form?** Recommended: copy (decision 6). Affects: "Kept attributes
   across a navigation in place".
4. **Focus inside a kept element: reset as for any navigation, or kept?**
   Options: reset; keep (the Navigation API driver would pass
   `focusReset: "manual"` when focus is in a kept element and run the reset
   itself when the element was not kept). Recommended: reset (decision 8).
   Affects: "Focus and scroll with kept elements".
5. **A count limit on kept elements?** Options: none; 32 per page, the rest
   refused and reported. Recommended: none (decision 11). Affects: "Refused
   keeping is reported in development".
6. **Scroll offsets: only the kept element's own, or also of scroll
   containers inside it?** Recommended: its own; tracking descendants costs a
   walk of the kept subtree per navigation. Affects: "Focus and scroll with
   kept elements".
7. **Without `moveBefore`: keep anyway with a development report, or refuse
   elements that hold a frame?** Recommended: keep (decision 4). Affects: "Kept
   elements in browsers without moveBefore".

## References

1. MDN, `Element.moveBefore()`:
   https://developer.mozilla.org/en-US/docs/Web/API/Element/moveBefore
2. Chrome for Developers, "Preserve state during DOM mutations with
   moveBefore()": https://developer.chrome.com/blog/movebefore-api
3. Web features explorer, `moveBefore()`:
   https://web-platform-dx.github.io/web-features-explorer/features/move-before
4. WebKit bug 281223, `Element.moveBefore()`:
   https://bugs.webkit.org/show_bug.cgi?id=281223
5. Blink intent to ship `moveBefore()` (live ranges and selection not kept):
   https://groups.google.com/a/chromium.org/g/blink-dev/c/YE_xLH6MkRs
6. HTML Standard, media elements, "When a media element is removed from a
   Document": https://html.spec.whatwg.org/multipage/media.html
7. HTML Standard, Navigation API, "potentially reset the focus":
   https://html.spec.whatwg.org/multipage/nav-history-apis.html#potentially-reset-the-focus
8. Turbo handbook, "Persisting elements across page loads":
   https://turbo.hotwired.dev/handbook/building#persisting-elements-across-page-loads
9. hotwired/turbo issue 50 (an `iframe` in a permanent element reloads):
   https://github.com/hotwired/turbo/issues/50
10. hotwired/turbo issue 868 (custom elements reconnect on every visit):
    https://github.com/hotwired/turbo/issues/868
11. htmx, `hx-preserve`: https://htmx.org/attributes/hx-preserve/
12. htmx, "Experimental moveBefore() Support":
    https://htmx.org/examples/move-before/
13. hotwired/turbo issue 780 (permanent elements and restoration visits):
    https://github.com/hotwired/turbo/issues/780
