# Design

## Context

`browser/morph.js` updates a shard's content in place: it pairs the old
children with the answer's (by `data-templstack-key` or `id` among siblings,
else by position and kind), removes what has no partner, inserts what is new
and updates each kept element: attributes made equal to the answer's (except
`open` on `details` and `dialog`), children morphed the same way. The runtime
(`bindShard`, `browser/runtime.js`) releases the old content's bindings
before the morph and walks the result after it, binding every marker that
carries the answer's token.

A parallel review changes `morph.js` now: the look-ahead steps over
white-space text; a `script` is never kept; an `iframe` is replaced when
`sandbox`, `allow`, `referrerpolicy`, `credentialless`, `src` or `srcdoc`
differ; an element that hosts a shadow root is never kept; attributes are
synced with their namespace; writes of `aria-current` and
`data-templstack-pending` make `browser/current.js` forget its record. Its
concern: nothing runs or loads under a morph that plain replacement would
not run or load.

Status: the questions at the end are decided as recommended by this design
(accepted by the main agent), except the first: keeping across navigation in
place was asked for by the project owner and is split into its own change.

## Goals / Non-Goals

**Goals:** an element that survives a shard's render untouched; attributes
that keep the visitor's values; no way for content to gain bindings or run
code through the attribute; an edit of `morph.js` that stays apart from the
review's.

**Non-Goals:** keeping elements across navigation in place, which is its own
change, `add-keep-navigation` (planned by another unit); keeping elements of
the head; keeping text nodes. This change fixes what that one reuses
unchanged: the attribute `data-templstack-keep` and its two forms, the rule
that the new content must carry it too on the same element (same key or
`id`, same name), and that a whole kept element holds no bindings (decision
3), so a kept subtree carries nothing bound to the page it came from.

## Decisions

### 1. Two forms of one attribute

```templ
<video id="intro" src="/intro.mp4" { Keep()... }></video>
<div data-templstack-key={ widget.ID } { Keep()... }></div>
<nav id="menu" class="closed" { Keep("class", "aria-expanded")... }>...</nav>
```

The author writes the mark through the vocabulary (decision 7, after the
security review); it renders `data-templstack-keep="TOKEN"` and
`data-templstack-keep="TOKEN class aria-expanded"`.

- `Keep()`, a mark with no names: the whole element. When the
  answer has the element with the same key (or `id`), the same name and
  namespace, and also `Keep()`, the old element and its
  subtree stay exactly as they are: no attribute is written, no child moved,
  the answer's version is dropped.
- A list of attribute names separated by white space: the element is morphed
  as usual, but each listed attribute keeps the visitor's element's value, or
  its absence. Only presentation state is kept: `class`, `hidden`, `open`,
  `aria-*` but `aria-current`, `data-*` but every name starting with
  `data-ts` or `data-templstack`. Any other name is ignored and reported once per shard
  in development mode (review finding, decided): otherwise markup injected in
  one render could give its `href`, `src`, `action` or `on*` to the server's
  element in the next, and copying an absence would strip what the server
  added (`rel="noopener"`, `integrity`). Every allowed name is lower-case in
  HTML and SVG, so the list is read lower-cased.
- Reason for one attribute: the two cases are one idea (the visitor's state
  wins), and the list form reads as what it keeps. Rejected: a separate
  `data-templstack-keep-attributes` (two names to learn), a helper in `rx`
  (the attribute is plain HTML and needs no state).

### 2. Honoured only when the answer says so too

The answer's element must carry the mark as well, with the answer's token;
for the list form its list is used (the answer's, so the template decides).
An answer that drops the mark, or the element, wins: the element follows the answer or
is removed. A keyed match is required (unique keys among the siblings, the
morph's own rule): with repeated keys elements match by position, and keep is
not honoured.

Reason: a later render must be able to end the keeping (a widget removed, an
embed changed), and it cannot know the visitor's elements.

### 3. A kept element holds no bindings

A whole kept element is static for the runtime from the first render on:
`walk` binds nothing on it or inside it (no attribute or comment marker, no
`aria-current` marking of links inside), and in development mode reports once
per document a kept element that contains markers. Reason: kept nodes carry
the markers of the render that made them, with that render's token; after a
morph the page's content is bound with the answer's token, so they would be
dead anyway, and binding them only until the first morph would make a part of
the page that works until it does not. Enforced in the runtime, where the
rule is visible; the generator does not check it (an element written in
another component, or by `templ.Raw`, would escape a template check anyway).

The list form is not static: the element and its subtree are morphed and
bound as usual. A listed attribute that a binding writes is written again by
the binding after the morph (the binding wins); the documentation says not to
list bound attributes.

### 4. Elements the review never keeps

The review replaces a `script`, an `iframe` whose loading attributes differ,
and a shadow host, because updating them in place could run or load what
replacement would not. Keep does not contradict that concern:

- Whole keep applies to them: the old element is left untouched, so nothing
  runs (a script runs once, when first inserted; the old node is not
  re-inserted or changed) and nothing loads (no attribute of the iframe is
  written; the shadow tree is not touched). Plain replacement would insert
  the answer's element, which loads its own frame or builds its own widget:
  keep runs and loads less, never more. This is the case keep exists for: a
  playing video, an embedded player in an `iframe`, a custom-element widget
  with a shadow root.
- Keep wins over the answer's loading attributes: a kept `iframe` whose
  answer changes `src`, `srcdoc`, `sandbox` or `allow` stays as it is, and
  development mode reports it once per shard with how to apply the change
  (drop the attribute or change the key; review finding).
- The list form never overrides the review: it applies only to an element
  the morph keeps; an element the review replaces is replaced, and the
  visitor's attributes go with it.

### 5. Where the code lives

`browser/keep.js` holds the rule: `keepWhole(olds, news, kept, keyed)` gives
the pairs to leave untouched (and pairs a refused old element with its kept
partner), and copies the visitor's listed attributes onto the answer's
element before the update (the answer's node is the morph's own, discarded
after). `morph.js` changes in `morph` only, two lines after `pair`: the
review's edits are in `pair`, `sameKind` and `syncAttributes`. `runtime.js`
changes in `walk` (skip a kept element). The attribute name joins
`browser/testdata/protocol.json`.

### 6. Navigation in place: a change of its own

Keeping an element across pages (the same `id` in the destination, moved into
the new page) needs the swap to carry nodes between documents and to settle
the head, focus and scroll; it is split into `add-keep-navigation`. Its
questions about bindings are answered here already: a whole kept element is
never bound, so it carries no binding, token or owner of the old page into
the new one, and the same attribute with the same "the new content carries
it too" rule can decide it there.

### 7. The mark carries the render's token

First built as a plain attribute, which content from user data could carry
with a key of its choosing: a planted element then stood in for the server's
own element with that key (review finding, decided: close it). Every other
thing the runtime acts on carries the render's token, which data cannot
know; the mark does too:

- The template writes `{ Keep()... }` or `{ Keep("class", ...)... }`, a spread
  of package `rx` like `ConfirmLeave(...)...`. `templstack generate` rewrites
  it to `ref.KeepRef(ctx, names...)`, which writes
  `data-templstack-keep="TOKEN"` or `"TOKEN NAME ..."` with the token of the
  render (for a shard answer, the answer's own). The generator refuses, at
  its position, a name that is not a string constant the list form keeps
  (`render.KeepName`, pinned with the runtime's `keepable` by
  `browser/testdata/names.json`, `keepNames`); `KeepRef` panics on one, for Go
  code that calls it itself.
- The runtime verifies a mark where it reads one: the walk of a page and of
  a shard's new content (against that render's token), the answer's side of
  the morph (against the answer's token, which `bindShard` hands the morph),
  the parsed destination of a navigation (`add-keep-navigation`). It
  remembers each verified element with the mark's value in a `WeakMap`, which
  survives moves; an element counts as kept only while its attribute still
  holds that value. A pair is kept only when the element on the page is
  verified and the answer's mark verifies against the answer's token; the
  list form needs a verified element on the page as well.
- A `data-templstack-keep` without a valid token is ignored: the element is
  bound and updated as any other. Development mode says once per document
  (per shard instance for an answer) to write `Keep()`.

What remains for content from user data: it cannot mark an element kept. It
can still carry an element with the key (`id` or `data-templstack-key`) of a
kept element among the same siblings: the keys repeat and nothing is kept
there (it fails closed, the visitor's element follows the answer). A kept
element that the template renders around user HTML keeps that HTML too, as
the author chose. Sanitizers should still drop `data-ts-*` and
`data-templstack-*` attributes and `id`s from user HTML.

### 8. Tests

Node, fake DOM: a whole kept element survives with its subtree, attributes
and focus, also a `script`, an `iframe` with another `src` and a shadow host;
an answer without the attribute or without the element wins; repeated keys
do not keep; the list form keeps listed attributes (value and absence) and
updates the rest and the children; framework names in the list are ignored;
`walk` binds nothing inside a kept element and reports markers in
development. Headless Chrome: a kept element survives a morph (identity,
typed text, a playing state) while its sibling updates.

## Risks / Trade-offs

- [Stale content] A whole kept element never shows the server's changes. →
  It is the author's choice per element; a key change or dropping the
  attribute ends it.
- [Merge with the review's `morph.js` edit] → Two lines in `morph`, the rule in
  its own module.

## Migration Plan

Additive. Rollback: remove the attribute.

## Open Questions

1. **Navigation in place keeps elements too?** Asked for by the project
   owner; split into its own change, `add-keep-navigation` (decision 6). This
   change keeps the attribute and its rules fit for it.
2. **May a kept element be a `script`, an `iframe` or a shadow host?**
   Decided as recommended by the design: yes for the whole form, since
   nothing runs or loads; the list form never overrides the review (decision
   4).
3. **Bindings inside a kept element: bound until the first morph, or never?**
   Decided as recommended by the design: never; reported in development
   (decision 3).
4. **Must the answer carry the attribute too?** Decided as recommended by the
   design: yes (decision 2).
