# Design

## Context

Both drivers share `createPages` (`browser/navigatePage.js`): `prepare` fetches
and checks a destination, `show` swaps it in, and a failure ends in
`location.assign`, `location.replace` or `location.reload`. Latest navigation
wins: the History driver aborts its controller, the Navigation API aborts the
event's signal. `swapPage` replaces the `body` element and copies the `html`
attributes except `data-templstack` (the runtime's `ready` mark) and `data-ts-*`.
Every page shown, the loaded one, one shown in place and a shard's new
content, goes through `walk` in `browser/runtime.js`, which binds each
element. Procedure state is per page (`ctx.procedures`): a `computed` over a
call count and a `failed` signal (`browser/wire.js`); the translator turns
`p.Pending()` into `p.pending()` and captures the procedure as descriptor `p`
with its name as the payload entry (`internal/transpile/proc.go`,
`internal/render/payload.go`). A shard variable is a package-level
`ui.Shard0` to `ui.Shard3` value holding its name; one shard may be placed
several times on a page. `add-redirects`, being implemented now, adds
`go(dest, {replace})` as the one function every navigation runs through.

Status: approved. The project owner approved the recommended answers to the
five questions below, which are recorded as decided.

## Goals / Non-Goals

**Goals:** loading and active states that need only CSS; shard state with the
procedure's vocabulary; no change of anything the application wrote.

**Non-Goals:** progress values, marks for procedure calls or forms, a
JavaScript API for the state, server-rendered `aria-current`.

## Decisions

### 1. Attribute names

| Mark | Where | Value |
| --- | --- | --- |
| `data-templstack-pending` | the `a` or `area` element being followed | empty |
| `data-templstack-pending` | the `html` element, after 200 ms | empty |
| `aria-current` | links to the page on screen | `page` |
| `data-templstack-current` | written by the application on a link or ancestor | `exact`, `prefix`, `off` |

One name for both pending marks: the element tells them apart
(`html[data-templstack-pending]`, `a[data-templstack-pending]`). An ARIA
attribute exists for the current page, so it is used: screen readers announce
it, and styles key on it. Both new names join `attributes` in
`browser/testdata/protocol.json`.

Rejected: `aria-busy` on `html` or the link. Screen readers may stop reading a
busy region, and the page stays usable during a navigation.
Rejected: a class name. Classes are the application's namespace.

### 2. The link mark is immediate, the document mark waits 200 ms

The link mark answers the click, like a pressed button: immediate. The
document mark drives a page-wide bar, which should not flash on a fast
navigation: it is set only when the navigation is still under way after
200 ms. CSS can lengthen either delay (`transition-delay`) but not shorten
it, so the runtime's delay is short. Not configurable (decided question 2).

### 3. Lifetime of a navigation's marks

`createPages` gets `begin(link)`, called by each driver when it starts a
navigation in place (a link, a traversal shown in place, a redirect hop of
`add-redirects`; `link` is null without one), and `end()`, called after
`show` and before any document load. A second `begin` replaces the first
one's link mark and keeps the document timer or mark (latest wins, the
navigation is still under way). `end` clears the timer and removes both marks.
A Stop by the visitor (Navigation API, aborted without a newer navigation)
ends too. The marks are removed before `templstack:navigate` fires, so its
listeners see the final state, and before every `location.*` call, so a page
restored from the back-forward cache shows none; a `pageshow` with
`persisted` removes any left anyway. Prefetches and traversals between
entries of the page on screen are not navigations in place and mark nothing.

### 4. Never touch the application's attributes

The runtime sets a mark only when the element lacks the attribute, and
records the elements it marked in a `WeakSet`. It removes only marks it
recorded, and only while the value is still the one it wrote. An element
whose attribute the application wrote is never changed. `swapPage` neither
copies nor removes `data-templstack-pending` on `html`, as for
`data-templstack`.

### 5. Current links: one rule, marked where the runtime walks

A link is current when it is a same-origin `http(s)` `a[href]` or
`area[href]` whose URL has no fragment (no `#` at all) and whose path,
segments percent-decoded as `matchesPage` decodes them, is:

- exact (default): equal to the current path; or
- prefix: a segment-wise prefix of the current path (`/posts` covers
  `/posts/7`, not `/postsx`; `/` covers every path).

Query strings are ignored (decided question 3). The nearest
`data-templstack-current` among the link and its ancestors decides; `off` on
any of them wins, as `data-templstack-preload="off"` does, and an unknown
value counts as `off` (fail closed).

`walk` marks each link it reaches, so the loaded page, a page shown in place
and a shard's new content are marked by one call site, with the location of
that moment. A reactive `href` written by `bind.js` re-checks that element.
A document where the runtime binds nothing (no token) gets no marks. The
rule lives in `browser/current.js`; it is JavaScript only, so its table
`browser/testdata/current.json` is read by node tests only.

As built: segments compare as written after decoding, so an empty segment
counts (`/posts/` is neither `/posts` nor a prefix of `/posts/7`), and a
malformed escape compares as written. The address used while a page shown in
place is bound is the destination's (`showing` in `browser/current.js`): the
Navigation API driver without a precommit handler fixes the address bar after
a redirect only once the navigation is done. A relative `href` resolves
against that address too while the document has no `base` element with an
`href`: the document's own base is still the address before the redirect.

Rejected: a `MutationObserver`. It runs on every change of the page, also the
application's own, for a case (links the application adds by hand) the
application can mark itself.
Rejected: server-side `aria-current`. templ output is not rewritten, and a
helper such as `ui.Current(ctx, href)` is one more name for something CSS-only
code does not need.

### 6. Shard state

`Shard0` to `Shard3` get `Pending() bool` and `Failed() string`, `false` and
`""` on the server, like procedures. The translator accepts them wherever it
accepts procedure state and writes `x.pending()` and `x.failed()`. A shard
capture has the descriptor `h` and its name as the payload entry
(`render.ShardOf`, set by `ui`, beside `render.ProcOf`).

In the browser, state is per page and per shard name, shared by every
instance on the page, as procedure state is per page and name (the variable
names the shard, not an instance):

- `Pending()` is true while at least one instance has a request queued or
  under way, from the signal change that queues it until the request for the
  latest values is answered, fails, is refused, or its owner is released. A
  request that supersedes another keeps it true; a follow-up request after a
  kept value too.
- `Failed()` is set by the last request that ended: `status N` (a non-2xx
  answer, 400 and 413 included), `network`, `malformed response` (not HTML),
  `update failed` (a valid answer the browser could not put on the page),
  `too large` (not sent because it exceeds the server's limits); cleared by
  a success. A superseded request sets nothing. Starting a request does not
  clear it, as for procedures.

As built: a redirect answer keeps the instance busy until the destination is
shown or its load starts, as a procedure's `Pending()` does
(`add-redirects` decision 7), and sets no failure. A shard's own component
cannot read its state: its variable would refer to itself during package
initialization, which Go refuses.

Rejected: state per instance. No expression can name an instance.
Rejected: a page-wide "any shard pending" mark on `html`. The expression
reads exactly the shard it cares about.

### 7. Both drivers, no JavaScript

The History driver calls `begin` in `navigate` and `end` after `show` or in
the failure path; the Navigation API driver calls `begin` in the `navigate`
listener when it intercepts and `end` in the handler or before its document
load. Without JavaScript nothing is written: the server never writes any of
these marks, so the head digest and the HTML stay as today.

### 8. Tests

Node tests for both drivers with the fake DOM (`browser/fakeDom.mjs`) and a
fake clock: link mark at once, document mark after 200 ms and not before,
latest wins, removal before each `location.*` call and on `pageshow`, the
application's own attributes untouched, `html` swap. The table
`browser/testdata/current.json` (href, location, mode, current) pins the
matching rule. Go unit tests for the shard methods, the descriptor, the
payload entry and the generator warning; translator golden output;
coherence test of `Pending()` and `Failed()` on a shard; node tests of the
shard state; headless Chrome for both drivers (a slow page: link and
document marks; a fast one: no document mark; current links after a
navigation; shard state while a slow shard renders).

## Risks / Trade-offs

- [Styles keyed on `[aria-current]`] Existing styles now match links the
  runtime marks. → Proposal names it; `data-templstack-current="off"` turns
  it off for a part of the page.
- [Stale `aria-current`] The application changes the path with
  `history.pushState` or adds links by script. → Documented; such links are
  marked at the next navigation or shard render.
- [Shared state across instances] Two placements of one shard share
  `Pending()`. → Documented; a second shard name gives separate state.
- [Order with `add-redirects`] Both edit the drivers. → This change's tasks
  start after `add-redirects`' browser group is merged, and `begin` is called
  from its `go`.

## Migration Plan

Additive. No regeneration needed: generated routes do not change; a template
that reads shard state needs `templstack generate` as any template change
does. Rollback: remove the calls; nothing persists.

## Decided Questions

The project owner approved the recommended answer to each of the five
questions that were open.

1. **`aria-current` on by default.** Every link to the page on screen is
   marked; `data-templstack-current="off"` turns it off for a link or a part
   of the page. Opt-in would leave most pages without a mark that is correct
   for every such link.
2. **Document delay: fixed 200 ms.** No new name, a plain style works without
   a flash, and CSS can still lengthen it (`transition-delay`).
3. **Exact matching compares the path only.** The query is ignored: the
   application may change it without a navigation, which would leave the
   marks stale.
4. **Shard state per name.** As procedures: an instance has no name an
   expression could use.
5. **`Failed()` is `too large` for a request the browser did not send.**
   Otherwise the visitor's change silently does nothing.
