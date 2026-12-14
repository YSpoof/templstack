# Design

## Context

Layouts wrap pages through children (`Wrap(Layout(), Page(id))`); templ
renders a layout's `<head>` before `{ children... }`, so nothing a page does
can reach the head while it is written. `renderPage` renders the whole page
into a buffer, and `finishHead` rewrites it once afterwards (the head digest
replaces a placeholder on the script element). The digest leaves out comments,
`title`, descriptive `meta` and links that load no stylesheet, so two pages
that differ only in those swap in place. `swapPage` copies `document.title`
from the destination, the `html` element's attributes, and replaces the body;
the rest of the head stays. Shards render in a scope of their own, also in
the shard endpoint, where no page render exists.

Status: decided. The project owner approved the recommended answer to each
of the five questions below; the specs are written on them.

## Goals / Non-Goals

**Goals:** a page sets its title and descriptive metadata in plain templ; a
layout sets defaults the page overrides; pages keep swapping in place; the
head after an in-place navigation equals the head of a document load, for
these elements.

**Non-Goals:** a reactive title, head changes from shards or browser code,
per-page stylesheets or scripts (those change the digest and load documents,
as today), a generator check of `ui.Head` content.

## Decisions

### 1. One component, `ui.Head`, collected and spliced after the render

```templ
//templstack:layout
templ Layout() {
	<html lang="en">
		<head>
			<meta charset="utf-8"/>
			@ui.Scripts()
			@ui.Head() {
				<title>templstack example</title>
				<meta name="description" content="A templstack example"/>
			}
		</head>
		<body>{ children... }</body>
	</html>
}

//templstack:page
templ Post(id int) {
	@ui.Head() {
		<title>{ post.Title } · templstack example</title>
		<meta name="description" content={ post.Summary }/>
	}
	<article>...</article>
}
```

`ui.Head()` renders its children into its own buffer with the render's
context and writes nothing in place; each call is one block, in render order.
After the render, the head step builds the region and splices it into the
document. Reason: the page is in memory anyway and the head is already
rewritten once, so render order stops mattering and the form is plain templ.
A Go page function writes `ui.Wrap(ui.Head(), titleComponent)`.

Rejected:
- (b) `ui.Title(ctx, ...)` / `ui.Meta(ctx, name, content)` written by a
  `@ui.HeadTags()` in the layout's head: the layout's head renders before the
  page sets anything, so `HeadTags` would need the same placeholder and splice;
  it adds three names and covers only title and named meta (no `og:image` list,
  no canonical link).
- (c) both: two ways to do one thing, more names.
- Splicing at a `@ui.HeadTags()` placeholder instead of the end of the head:
  one more name for a position nobody needs to choose.

### 2. Only elements that do not count toward the digest

Accepted at the top level of a block: `title`; `meta` that the digest leaves
out (no `http-equiv`, every `name`, `property` and `itemprop` descriptive);
`link` that the digest leaves out (no stylesheet `rel`, no `as="style"`, no
event attribute). Comments and white space between elements are dropped.
Refused, at render time, the render failing like any component error (500,
error page):

- an element the digest counts: `ui.Head holds <link rel="stylesheet" ...>,
  which counts toward the head digest, so pages would load as documents; put it
  in the layout's head`;
- anything else (another element, text, an end tag without start, an unclosed
  tag or comment): `ui.Head holds <div>; it may hold only title, descriptive
  meta and link elements that load no stylesheet`;
- a reactive value (any marker carrying the render's token): `ui.Head holds a
  reactive value in <meta>, which the head does not update; pass a plain
  value`.

The check reuses the digest's tokenizer and its `counts` rule, so "may be in
`ui.Head`" and "does not count" cannot drift apart. The tokenizer decodes
character references in attribute values (`html.UnescapeString`) before it
classifies them, as the browser reads them: `rel="&#115;tylesheet"` is a
stylesheet, counted and refused. (Added after review.) Reason: everything a page
puts in the head stays outside the digest, so pages of a layout keep swapping.

Rejected: a generator check (templ content is dynamic, components and
`templ.Raw` reach it; one rule in one place). See open question 2.

### 3. Precedence and keys

Key: `title`; a `meta` by its `name`, else `property`, else `itemprop` (lower
case, trimmed); a `link` by its `rel` tokens. Rules:

- one `title` per document: the last one rendered wins;
- a block replaces every earlier element with a key it holds, and keeps its
  own repeats (`og:image`, `link rel="alternate"` per language);
- a `title` or descriptive `meta` written directly in the head is block 0, the
  earliest default; a literal `link` stays where it is and is never replaced
  (icons and preloads are not page metadata);
- a layout's `ui.Head` before `{ children... }` is a default the page
  overrides; one after `{ children... }` overrides the page (documented).

Reason: "the innermost wins" falls out of templ's order without a priority
concept; replacing per block keeps lists whole.

### 4. One region at the end of the head

The head step removes the head's literal `title` and descriptive `meta`
elements, merges them (block 0) with the blocks, and writes the survivors in
order just before the head ends (`</head>`, else the body's start tag, else
the end of the document), between `<!--ts^ TOKEN-->` and `<!--/ts^ TOKEN-->`.
It runs when the render placed `ui.Scripts` or `ui.Head`; other renders are
unchanged. Markers are comments, dropped by the digest, and the region holds
only elements the digest leaves out, so the digest is unchanged. The step
scans the document's own bytes (positions), then the digest is computed as
today from the result.

Errors: `ui.Head` used and no head element before the body: `ui.Head: the
document has no head element; render the page inside a layout that writes
<head>`. A head the scanner cannot read (an unclosed comment) and `ui.Head`
used: `ui.Head: the head cannot be read (an unclosed comment, tag or raw
text, or text in the head)`. Without `ui.Head` such pages get no region and
render as today.

A head that holds text other than white space counts as one the server
cannot read (decided while building): the digest keeps such text as written,
and removing a `title` between two runs of text would join them and change the
digest. Text in a head ends the head in the browser's parser anyway.

A `template` in the head is skipped as a whole, like raw text, nested
templates counted and comments and raw text inside it skipped: a `title` or
`meta` inside it is not the document's and stays in the template; its
content counts toward the digest as written. `ui.Head` refuses a `template`
at its start tag, so its block reader needs nothing more. (Added after
review.)

Reason: the server owns every piece of page metadata in one place, so the
browser swaps a region without knowing any rule.

### 5. Navigation in place replaces the region

`swapPage` today: `document.title = next.title`, `html` attributes, body. New:
when the live head and the destination's head each hold exactly one start
marker followed by one end marker, both direct children of `head` and
carrying the token of their own page (the live one: the token of the page on
screen; the destination: the token it announced), the live markers and every
node between them are replaced by the destination's region, adopted. The
title then follows from the region (none in it: no title, as on a document
load). In every other case (a region missing, doubled, out of `head` because
the parser left the head early, a wrong token) it copies the title as today.
The marker kind is added to `browser/testdata/protocol.json` as
`"headMarker": "ts^"`, read by `ui/shared_test.go` and
`browser/shared.test.mjs`.

Reason: the browser keeps not inspecting the head; no Go rule is copied to
JavaScript, so no further table; nodes other code added to the head stay.

Rejected: swapping every non-counting head element by a JavaScript copy of the
digest rules (a second rule and table, touches what scripts and extensions
added, re-adds icons); replacing the whole head (reloads styles and scripts).

### 6. Error pages and shards

An error page is a fresh page render with its own blocks; blocks of the
failed page go with its buffer. `ui.Head` inside a shard fails the render,
both in the page render and in the shard endpoint: `ui.Head: a shard cannot
change the head, which belongs to the page; set it in the page or a layout`.
Reason: a shard re-render has no document, so allowing it only on the first
render would make a title that never updates. `ui.Head` inside `ui.Head`
fails: `ui.Head inside ui.Head`.

### 7. Compatibility

A layout that writes `<title>` in its head keeps working: the title moves
into the region with its text unchanged and swaps on navigation. A page's
`ui.Head` title wins over it. Layouts without `ui.Scripts` and `ui.Head` are
byte-for-byte unchanged.

## Risks / Trade-offs

- [Output changes for every page with `ui.Scripts`] The title and
  descriptive `meta` move to the end of the head. → Text and digest unchanged;
  golden and example tests updated in the same group.
- [Head left early by the parser] A layout head with body content before the
  region puts the region in the body. → The browser falls back to copying the
  title; documented.
- [Cost] One more scan of the head per page, linear and bounded by the head.
- [Older runtime] An open page of the older build loads new pages as documents
  (build differs). No exposure.
- [Overlap with `add-redirects`] Both edit `ui/render.go` (`renderPage`),
  `browser/navigatePage.js` and `browser/testdata/protocol.json`. → This
  change touches `renderPage` only at the `finishHead` call and
  `navigatePage.js` only in `swapPage`; land after `add-redirects` and rebase.

## Migration Plan

Additive. No regeneration. A layout moves its defaults into `@ui.Head()` to
make the intent visible; not required. Rollback: remove `ui.Head` uses; the
runtime's fallback copies the title.

## Decided Questions

The project owner approved the recommended answer to each.

1. **Literal `title` and descriptive `meta` in the head: move them into the
   region, or leave them and copy the title?** Decided: (a) move them. The
   head after a navigation in place is exact; a layout's output changes (its
   title moves to the end of the head, text and digest unchanged). Affects:
   "Head region" in `page-rendering`.
2. **Check `ui.Head` content when generating too?** Decided: (a) render time
   only; the run-time rule is the authority. A generate-time check may come
   later. Affects: no requirement.
3. **`ui.Head` outside a page render (a component rendered in a unit test):
   fail or render nothing?** Decided: (a) it writes nothing and does not
   fail; it never writes in place. Affects: "Page head from a component".
4. **A document without a head element and `ui.Head` used: fail or drop?**
   Decided: (a) fail (500, error page); a dropped title is a bug nobody sees.
   Affects: "Page head needs a readable head".
5. **A title that follows a signal?** Decided: (a) not supported in this
   change: the generator refuses reactive text in `title`, and `ui.Head`
   refuses markers. Affects: "What page head may hold".
