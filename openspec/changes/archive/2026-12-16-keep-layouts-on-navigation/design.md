# Design

## Context

`.templstack/design-client-pages.md` (commits 0 to 2) designs page regions
with static frame keys and layout classes. Two decisions of the technical
lead replace parts of it for this change.

## Decisions

### A. The keep rule is a frame digest

The server computes, at render, a digest of everything the document holds
outside the head and the page region: the bytes before `<head` (doctype,
html tag), the body's markup outside the region (layouts' markup, texts,
attributes and markers), then the layouts' entries of the signal table
(`render.FrameTable`: signals and derived values by identity outside the
region's scope, forms captured outside the region; held shard state is left
out as the shard digest leaves it out). The render's token and its nonce are
left out wherever they stand, streamed into SHA-256 without a copy of the
page; the head is found by the head scan's windows. 128 bits, hex.

Why: exact by construction. A layout that reads the request, the session,
the clock or anything that changed renders differently, the digest differs
and the body is swapped; no directive, no analysis, no freshness rule. The
classes `p`/`v`/`r`, freshness and generator frame ids are not built.

Carrier: the framework's script element, `data-templstack-frame`, beside
`data-templstack-head`, written in the head attribute's own placeholder
replacement (no extra placeholder, no extra copy). Why: the browser reads
the page's announcements from that element already, on first load and in
every fetched answer, before binding; the answer text carries it, so the
pages cache and prefetch store it with no extra state; a response header
would need a second carrier for the first load and storage beside cached
answers; the region's comment would put the digest inside its own input.

### B. The region has its own identity scope

The region is a scope of `render`, instance `"0"` (`RegionInstance`):
signals and derived values `"0:N"`, shards `"0.1"`, nested `"0.1.2"`. It is
not a shard: no type check or limit on its signals, no held state, URL
state and snapshots allowed, storage signals may go to deferred shards. The
prefix is no level of shard nesting. A second placement of the region in one
render numbers on, so identities never repeat.

- Layout identities no longer depend on the page: the digest is stable
  across pages of one frame.
- A region swapped in cannot collide with the kept layouts: the layouts use
  numbers and `"N..."` instances, the region `"0..."`; the browser drops the
  old region's identities (`"0:*"`, `"0.*"`) from the registry before
  binding the new one.
- Snapshots, URL state and storage signals are keyed by their keys, not by
  identities; their registrations follow the owner that declared them
  (`ctx.page`: the region's owner inside it). Storage registries and two-way
  bindings follow the whole page (`ctx.top`). Shards in the region are
  requested as `"0.N"` and render again in that scope; a region signal sent
  as a shard argument is `"0:N"`.

### Browser

- `region.js` binds the region under an owner of its own (`ctx.page`), a
  child of the page's, with copies of the layouts' procedure and form maps
  and the shared shard map; `regionOf(document)` is the region on screen
  when the page has exactly one.
- After `parseReady` (code modules, Trusted Types, head check, stale build):
  region swap when the frame digests are equal and both documents have one
  well-formed region; otherwise the body swap.
- Guards: an in-place navigation asks the region's guards first; a layout's
  guard is asked once the answer shows a body swap (not for redirects and
  traversals, as today). Leave handlers of the region start as today; a
  layout's start once a body swap is known and hold the swap as before.
- Owners know their parent (`createOwner(signals, parent)`): scoping is a
  walk up.

## Risks

- A layout that reads per-request data swaps the body on every navigation:
  correct, but loses the benefit. Documented: render such data in the page,
  or read it through the browser.
- Per-render strings other than the token and the nonce in the layout's
  output (a random id) make every navigation a body swap.
