# Proposal

## Why

The browser could render a page's head blocks, URL state, storage signals,
snapshots and islands, pinned by views written by hand
(`forms-and-head-runtime`); the generator did not write them, so a page that
called `ui.Head`, declared `Query` or placed a shard still stopped its view
and navigated through the server. For the universal template (a page renders
alike on the server and in the browser) the generator has to write them.

## What Changes

- A page that calls `ui.Head` at page level has a view: each call's child
  elements are written with the builder's writers into one list of
  `[KEY, HTML]`, handed to the render context with `b.headBlock`. The key is
  computed at generation as the server's, so the attributes that decide it
  and whether an element counts toward the head digest must be constants;
  anything the server refuses at render stops the view with the server's
  reason. A read in a call's children is a page-level read.
- `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage` and `Snapshot` at
  page level are written as page state with their binding (`$.query`,
  `$.queryFlag`, `b.stored`, `b.snapshot`); the view's reads take the URL's
  query (`$q`) and start URL state from it.
- A shard placed with `Component`, `Defer` or `Lazy` at page level is written
  as `b.island(KIND, HANDLE, ARGS, FALLBACK)`: the handle is the shard's
  name and the words its declaration gives, the fallback a call of a
  component or nil. Children of a placement are an error in any template.
- Inside a block, which renders again in the browser, `ui.Head`, a placement
  and a declaration of URL state, storage or snapshot stop the page.
- The coherence suite compares the head region and the islands of the case
  pages `/head`, `/headtitle`, `/query`, `/storage` and `/islands`.

## Capabilities

### Modified Capabilities

- `page-views`: "The page check"; added requirements for `ui.Head`, the
  reads in its children, URL state and storage, and shard placements in a view.

## Out of scope

The browser's side of each (`forms-and-head-runtime`), a conditional or
spread attribute or an `@`-call among the children of `ui.Head` (a stop), a
shard whose declaration the generator cannot read (a stop), and a view for a
page that calls `ui.Head` or places a shard inside a block.
