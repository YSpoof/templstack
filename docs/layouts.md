# Layouts stay on screen

A navigation in place to a page of the same layouts replaces the page alone:
the layouts stay on screen with their state, as in SvelteKit and Nuxt
(`browser/region.js`, `browser/navigatePage.js`, `ui/region.go`,
`openspec/specs/client-navigation/`). Layouts and how they nest are
`docs/routing.md`; navigation in place is `docs/navigation.md`.
`examples/layouts` shows a sidebar whose count, open group, typed search and
clock survive navigation between the root's pages, and start again on
`/posts`, a page of other layouts.

## The page region and the frame

A page with layouts renders inside the page region,
`<!--ts& TOKEN page-->` ... `<!--/ts& TOKEN-->` around the page's output
(`ui.PageRegion`, placed by the generated handler; a page without layouts has
none). Its script element announces the frame digest,
`data-templstack-frame`: 128 bits of SHA-256 of everything the document holds
outside the head and the region (the doctype and `html` tag, the layouts'
markup, texts, attributes and markers, the `body` tag), of the values the
layouts' signals start from and of the results of the layouts' followed resource
reads (`docs/resources.md`), each part hashed after its length, without the
render's token and nonce.

A layout must place `{ children... }` where any content is valid: not
directly in a `table`, `thead`, `tbody`, `tfoot`, `tr`, `colgroup` or
`select`, where the HTML parser moves the page's content out of the region.
A region found there is no region, and every navigation replaces the body;
the console says so. A layout that places its children twice or not at all
announces no frame.

## The rule

A navigation in place shows the destination by replacing the region alone
when all hold, checked after its code modules loaded and the head and build
checks passed:

- the destination announces the frame digest of the layouts on screen;
- it was rendered for the visitor the page on screen was
  (`data-templstack-visitor`, the visitor's tag): another visitor's page
  replaces the body, so one visitor's layout state, handlers and connections
  never reach another's page;
- both pages hold exactly one region whose two comments are siblings, the
  start first, where any content stays.

Otherwise the body is replaced, as every navigation did before. The rule is
the same for links, `ui.Go`, `ui.Replace`, redirects of procedures and forms,
GET forms, back and forward, pages fetched ahead, and a refresh of the page
(`cx.RefreshPage()`: the layouts' state survives it too). A view transition
wraps a region swap as it wraps a body swap. `templstack:navigate` says which:
`detail.swap` is `"page"`, `"body"`, or `"none"` for a change of URL state
alone.

The framework's own sessions (`ui.StartSession`, `ui.EndSession`) change the
visitor's tag at sign-in and sign-out, so a change of visitor replaces the
body. Your job, for an application that keeps its own session cookie: it gets
no tag, and two pages of no tag count as one visitor, so a layout whose bytes
are the same for every visitor stays on screen across a sign-out and a
sign-in, with its signals and what its handlers loaded into them. Call
`ui.SnapshotVisitor(ctx, id)` in the middleware, on every request that
renders a page, with the session's id (random, new at each sign-in, never a
user id or an email: `docs/security.md`, "Snapshots"), so that a change of
visitor replaces the body. Without it, a layout that holds visitor data in
signals clears it at sign-out, or the sign-out leaves the frame by a document
load: a redirect to a path another handler serves (an HTTP 3xx of another
handler loads as a document, `docs/redirects.md`).

A layout that renders differently in any way (another nav item, a text read
from the session, an `aria-current` it computed from the path, a signal's
initial value) gives another digest, and the body is replaced with the
server's new layout: correct by construction, no directive. Let the runtime
mark the current link (`docs/navigation.md`, Loading and current-page marks):
it marks the kept layouts' links after each region swap. A layout that
renders the page's path into itself (a stream's argument holding the path, a
current-link mark the server writes instead of the runtime's marks) differs on
every navigation to another path, so only navigations that keep the path swap
the region; that is safe, the body is replaced as before.

## What stays

The layouts keep their nodes, signals with the values the visitor gave them,
handlers, refs, timers (`ui.After`, `on.Interval`), `on.Visible`, streams,
live shards, open dialogs and popovers, playing media, scroll positions and
focus; `on.Mount` of their elements does not run again. A layout's
restarting stream rides the live connection (`docs/streams.md`): it keeps
its run across every region swap. When the two pages' regions name other
live shards or server events, the connection changes its names in place
(`docs/liveshards.md`): it stays open, its state stays `open`, and the
events of the layout's handlers keep arriving. Only when the update cannot
apply, a refusal or an answer from another process of a deploy without
session affinity, is the connection made anew, and the stream starts again
quietly. Focus in a kept layout stays; under
the Navigation API it comes back after the browser's focus reset, with a
blur and a focus event. A layout's URL state
(`rx.Query`) takes the values of the new address, which is the truth for URL
state, as the server rendered the region's.

Inside the region, `ctx.page` is the region: a handler's run started there
ends when the region is replaced: the code after a wait (a call, `ui.After`,
a browser call such as `CopyText`) does not go on, and the calls of a
procedure only the region captures are released. A procedure the layout
captures too is one object for both: its request is not aborted at the swap
and its answer still refreshes shards, emits events and flashes; only the
region's handler stops after it. A layout's run goes on across region swaps.
A layout's block (an `if`, `for` or `switch` over state, `docs/structure.md`)
keeps its rows across them; a page's block starts again with its page. Storage signals are one signal per key for the
whole page; URL state and snapshots are registered by the part that declared
them. A layout's call or form whose redirect is shown by a region swap
dispatches its events, as when the page is replaced.

## A layout's shards

The digest covers what the server rendered, not what a layout's shard shows
since. A layout's shard whose content was replaced since its frame was
rendered (a deferred or lazy load that landed, a refresh, a poll, a live
update, a mutation's rider), or whose request is under way at the swap,
catches up on a region swap:

- When the destination holds the same instance rendered, its content is put
  in place as the instance's own answer would be, without a request, and
  scripts hear `templstack:shard` as for an answer. A request under way is
  cancelled: its older answer never lands over it. The values the visitor
  gave the shard's signals (a search box in the menu) stay; where they
  differ from the server's, one request follows.
- When the destination holds its placeholder (a deferred or lazy shard), or
  the shard is live, the instance asks again at once, which aborts a
  request under way. While it loads the visitor sees the old content; if
  the request fails or is refused, the destination's placeholder replaces it,
  as a body swap would have shown. The placeholder is not shown first: that
  would flicker on every navigation.

A shard not replaced since and without a request under way is left alone.
The cost: a deferred shard in a layout is requested again on each navigation
in place, as it was when every navigation replaced the body. So a deferred
account menu in the layout shows the signed-out menu after a sign-out form
in the page redirects.

## Leave work and guards

A leave handler (`on.Leave`) and a leave guard (`rx.ConfirmLeave`) of the
page run on every navigation that replaces it; a layout's run only when the
layout is replaced. When they run:

| Navigation | Region's guards | Layouts' guards and leave work |
| --- | --- | --- |
| link, GET form, `ui.Go`, `ui.Replace` | first, before the fetch | once the answer shows a body swap, or before a fallback to a document load (an HTTP redirect, another head, another build, a network failure) |
| back, forward (Navigation API) | first, when the browser makes the event cancelable | asked first too: the browser cannot wait for the answer to decide; leave work once a body swap is known |
| back, forward (History driver) | never asked, as before | never asked; leave work once a body swap is known |
| redirect of a procedure, a shard or a form | never asked | never asked; leave work once a body swap is known |

A visitor who stays at a layout's question keeps the page: the navigation
ends as refused. The page's leave work has run by then. Once accepted, a
second navigation during the same leave asks nothing again.

## What an application sees

Compared with every navigation replacing the body: layout signals keep their
values within a frame; a layout's `on.Mount`, `on.Leave` and `ConfirmLeave`
run only when the layout is replaced; a layout's guard may ask after the
answer arrived rather than before the fetch; the page's signals and shards
are `"0:N"` and `0.N` in the rendered HTML (`docs/shards.md`); a support
package of its own provides `PageRegion` (`docs/routing.md`).

A layout whose bytes differ per render is rendered again on every
navigation: one that writes the time or a random id; one that holds a form
with direct uploads showing a stored file, whose sealed token carries its
expiry (`ui/formdirect.go`); and, after each `ui.Invalidate` of a live shard
it holds, its next navigation (the shard's `live=GEN` word). Render such
values in the page.

Tested in Chrome: count, open `<details>`, typed text, focus, interval,
current marks, under both drivers (`examples/layouts/layouts_e2e_test.go`); an
open modal dialog, a shown popover, a playing muted clip, a list's scroll and
a view transition around a region swap, with the contrast of a body swap
(`browser/e2e/regionkept_e2e_test.go`), the deferred menu
after a sign-out (`browser/e2e/regionshard_e2e_test.go`), a layout's
restarting stream (`browser/e2e/regionstream_e2e_test.go`) and a page's
blocks after a page swap and back (`examples/structure`).
