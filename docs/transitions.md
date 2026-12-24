# View transitions

The runtime runs a navigation in place and a shard's update inside
`document.startViewTransition` when the page opts in with
`data-templstack-transition`; CSS names and animates. One page to run:
`examples/transitions`.

## Navigations

A navigation in place can be animated from CSS alone. Opt in with
`data-templstack-transition`:

```templ
<html lang="en" data-templstack-transition>
```

```css
html:active-view-transition-type(forward)::view-transition-new(root) { animation: 250ms both from-right; }
html:active-view-transition-type(back)::view-transition-new(root) { animation: 250ms both from-left; }
@keyframes from-right { from { transform: translateX(2rem); opacity: 0; } }
@keyframes from-left { from { transform: translateX(-2rem); opacity: 0; } }
```

- What navigates: also a link or a GET form that changes a render key of the
  page on screen (a pager, a search), so a mark on `html` animates it. One
  that changes only URL state the browser follows (no render key) is no
  navigation and animates nothing (`docs/urlstate.md`, `docs/navigation.md`,
  "URL state"), and neither does a write (`Set`, a bound field) of a render
  key, which renders the page again, nor `ui.RefreshPage`: the render itself
  is not animated. A redirect answer is a navigation, and is animated: that
  of a refresh always, that of a write when it leads to another page (one
  back to the page's own path is followed as part of the render). To keep one
  link or form from animating, put `data-templstack-transition="off"` on it.
- Who decides: a navigation started by a link or a GET form, the link (form)
  and its ancestors, `html` included; one without (back, forward, `ui.Go`,
  `ui.Replace`, `ui.Back`, a redirect), the `html` element. Any value but
  `off` turns it on; `off` on the element or an ancestor wins. The page being
  left decides; the destination's `html` decides its own later navigations.
- The runtime runs the swap inside `document.startViewTransition` with the
  type `back` for a traversal to an earlier entry (`ui.Back` included) and
  `forward` for any other navigation, under both drivers (the History driver
  records each entry's order in its mark). It names nothing but kept
  elements; CSS names and animates (`view-transition-name`,
  `::view-transition-*`, `:active-view-transition-type()`).
- A navigation that shows the page of the path already shown carries a second
  type, `same`, beside `forward` or `back`: `/list?page=2` to `/list?page=1`,
  `/list` to `/list`; not `/posts/1` to `/posts/2`. Paths compare as for
  `aria-current`: segments percent-decoded, a final slash left out; the query
  and the fragment do not count. A redirect compares the path finally shown
  with the one left. No element decides for back and forward or for a form's
  redirect back to its page; CSS still can, by the type. These two rules go
  after those for `forward` and `back`, whose specificity they share:

  ```css
  html:active-view-transition-type(same)::view-transition-old(root),
  html:active-view-transition-type(same)::view-transition-new(root) { animation: none; }
  ```

- Nothing is animated without the API, when the visitor prefers reduced
  motion, in a hidden tab, when the browser animated the traversal itself (a
  swipe back), for moves that keep the page (a fragment), and for every
  document load (a page of another build, a failed fetch, the reload of a
  stale page). A transition the browser does not start within 500 ms (no
  frame rendered: headless Chrome under a virtual time budget, a minimised
  window) is abandoned, and the page is shown without it.
- The leave guard asks before anything starts. Inside the transition's update
  the runtime swaps the page, binds it, ends the loading marks and scrolls, so
  the new state is captured complete. The navigation is done when the update
  ran, not when the animation ends: `templstack:navigate` fires and the next
  click may start at once, which skips the running animation.
- The new page is live during the animation; `::view-transition` takes the
  pointer's clicks meanwhile, so long animations want `::view-transition {
  pointer-events: none; }`.
- An element kept across the navigation (`data-templstack-keep`) gets a
  temporary `view-transition-name`, `templstack-keep-N`, unless it has its own:
  the browser moves it from its old place to its new one instead of fading it
  with the page.
- Browsers without transition types (Chrome 111 to 124, Safari 18.0 and
  18.1) run the transition untyped: CSS under
  `:active-view-transition-type()` does not apply and the browser's default
  cross-fade plays, on the path shown too.
- A shard's update during the animation starts its own transition, which
  cancels the navigation's animation.
- Transitions between documents (a link that loads one) are the browser's own,
  in CSS: `@view-transition { navigation: auto; }`.

## Shards

A shard's update can be animated from CSS alone: put
`data-templstack-transition` on an element around the shard.

```templ
<section data-templstack-transition>
	@results.Component(query)
</section>
```

```css
::view-transition-old(root), ::view-transition-new(root) { animation-duration: 150ms; }
html:active-view-transition-type(shard) .results { view-transition-name: results; }
```

- The runtime puts the new content in place inside
  `document.startViewTransition`, with the type `shard`; it names nothing but
  kept elements (below). CSS chooses what is named and how it moves
  (`view-transition-name`, `::view-transition-*`,
  `:active-view-transition-type(shard)`).
- Any value but `off` turns it on; `off` on the element or an ancestor wins.
  `data-templstack-transition` on the `html` element does not animate shards:
  a page-wide setting would animate every pause in a search field.
- The mark only decides whether a transition runs. The browser captures the
  whole document, so the default animation of `root` fades every element of
  the page, also outside the marked one, unless the element has its own
  `view-transition-name`. To animate the shard alone, name it (`.results`
  above) and turn off the animation of `root`
  (`::view-transition-old(root), ::view-transition-new(root) { animation: none; }`).
- Nothing is animated without the API, when the visitor prefers reduced
  motion, in a hidden tab, and when the answer is the content the shard
  already got (a poll that brings the same rows); a deferred or lazy part's
  first load is animated.
- Focus and the caret are put back inside the update, before the new state is
  captured: typing in a shard is not interrupted. The new content is bound and
  live while the animation runs; `::view-transition` takes the pointer's
  clicks meanwhile, so long animations want `::view-transition {
  pointer-events: none; }`.
- A whole kept element in the shard gets a temporary `view-transition-name`,
  `templstack-keep-N`, for the transition, unless it has one of its own: it is
  captured on its own and not faded with the rest (a playing video would
  stutter). Give it your own name to animate it otherwise.
- An answer that arrives while an animation runs starts a new transition,
  which skips the running one's animation. A shard's update also cancels a
  navigation's animation still running.
- A poll whose content changes animates on every tick. Put
  `data-templstack-transition="off"` on an element nearer the shard (or
  around the poll's shard alone) to update it without one.
- Browsers without transition types (Chrome 111 to 124, Safari 18.0 and
  18.1) run the transition untyped: CSS under
  `:active-view-transition-type(shard)` does not apply and the browser's
  default cross-fade of the whole page plays.
