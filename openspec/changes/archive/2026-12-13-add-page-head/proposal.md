# Proposal

## Why

The document's `<head>` is written by the root layout, which renders before
the page inside it, so a page cannot set its own title or description: every
page of a layout has the layout's title, in search results, tabs, history and
link previews. In-place navigation then copies only the `title`, so a
descriptive `meta` stays that of the first page loaded.

## What Changes

- A page, or any layout, sets its head metadata with one component placed
  anywhere in it: `@ui.Head() { <title>{ post.Title }</title> <meta
  name="description" content={ post.Summary }/> }`. The children render into
  memory during the render and are placed in the document's head after the
  whole page has rendered, where `finishHead` already rewrites the head once.
- `ui.Head` may hold only `title`, descriptive `meta` and `link` elements that
  load no stylesheet: what does not count toward the head digest, so pages
  keep being shown in place. Anything else (a stylesheet, a script, a `base`,
  a behavior `meta`, text, another element, a reactive value) fails the render
  with a message that names it. Comments in it are dropped.
- Precedence: one `title` per document, the last one rendered wins; a later
  `ui.Head` replaces every earlier element with the same key (`meta` name,
  property or itemprop; `link` rel) and keeps its own repeats (`og:image`
  lists). A layout's defaults go in a `ui.Head` before `{ children... }`; the
  page's own come later and win. A `title` or descriptive `meta` written
  directly in the head counts as the earliest default.
- The server collects the head's title and descriptive `meta` elements and
  the `ui.Head` output into one region at the end of the head, between two
  marker comments that carry the render's token. In-place navigation replaces
  that region with the destination's; without a region on both sides it copies
  the title, as today.
- `ui.Head` in a shard, outside a page render, nested in another `ui.Head`, or
  in a page whose document has no head element fails the render. An error
  page sets its own head; the failed page's is discarded.
- The marker comment's kind is added to the shared protocol table.

Not in this change: a title that follows a signal (the generator already
refuses reactive text inside `title`), a generate-time check of `ui.Head`
content, head metadata changed by a shard or by browser code.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: `ui.Head`, what it may hold, precedence, the head region,
  where `ui.Head` is refused, error pages.
- `client-navigation`: an in-place navigation replaces the head region with
  the destination's, besides the body.

## Impact

- Code: `ui` (new `pagehead.go`; `head.go` scanner reports element spans and
  the head's end; `render.go` `renderPage` takes an error from the head
  step), `internal/render/scope.go` (whether a context is inside a shard),
  `browser/navigatePage.js` (`swapPage`), the shared table
  `browser/testdata/protocol.json`, and `examples/hello` (posts set their
  title and description).
- Docs: `docs/navigation.md`, `docs/routing.md`, `docs/templates.md`,
  `docs/reference.md`.
- Compatibility: no new dependency, no generated route changes. Pages that
  render `ui.Scripts` now hold the region: a layout's `title` and descriptive
  `meta` move to the end of the head, between two comments. Their text and
  the head digest are unchanged, so pages swap with each other as before.
  An open page of the older build loads pages of the new build as documents
  (the build value differs).
