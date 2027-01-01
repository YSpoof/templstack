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

Every page renders inside the page region,
`<!--ts& TOKEN page-->` ... `<!--/ts& TOKEN-->` around the page's output
(`ui.PageRegion`, placed by the generated handler). A page without layouts (a
tree without a root layout, a `bare` page) renders it in the framework's
default document (`ui.Document`): the doctype, `<html lang="en-US">`, a head with the
charset, the viewport, `ui.Styles()` in a program with a stylesheet and
`ui.Scripts()`, and the region in `<body>`; no title (a page sets it with
`ui.Head`) and `lang="en-US"` unless `ui.Lang("pt-BR")` is called
(a BCP 47 tag, panics when malformed; `ui.Lang("")` restores the default; it is one setting for the process, not per tree or handler: call it before the first request, and also in a binary that builds the handler without the program's `main` (tests, tools), where an `init` of the tree's root package covers every binary; the
document never goes without a `lang`; the frame digest counts it, the head
digest does not; the field errors the framework writes are worded apart,
by `ui.ProblemText`: `docs/formfields.md`). A page or an error page never writes the document
itself: a template that writes a doctype, `<html>`, `<head>` or `<body>`, or
calls `ui.Styles` or `ui.Scripts`, itself or through a component of its
module, is an error at generation, at the call, naming the callee's place; a
Go page whose output starts with one of those elements fails at render.
`ui.Styles` and `ui.Scripts` write once per page render: a second call writes
nothing, and the default document claims both before it renders the page.
The old `//templstack:page bare` meant a page without the runtime: write
`//templstack:page csr=false`. An application that needs
a language per visitor, a stylesheet, a script or classes on the body writes a root layout.
Its script element announces the frame digest,
`data-templstack-frame`: 128 bits of SHA-256 of everything the document holds
outside the head and the region (the doctype and `html` tag, the layouts'
markup, texts, attributes and markers, the `body` tag), of the values the
layouts' signals start from and of the results of the layouts' followed resource
reads (`docs/resources.md`), each part hashed after its length, without the
render's token and nonce. On a page that names its visitor (below), a
layout's live shard (`ui.Live`) counts by its start comment without its
`live=GEN` word (name, instance, other words, arguments) and its end
comment: its generation, its content and what only its content declares,
captures or reads (state, forms, resource results, nested shards) do not
count (`ui/shard.go` `writeShard`, `internal/render/frame.go`); nor do the
values of live state where the browser follows them (Layouts fed by live
data, below), which a page that names no visitor counts. On every page the
value of URL state (`Query`, `QueryFlag`, a handle's `Use`) does not count
where a marker the browser follows renders it, a text, an attribute, a toggle
or the value of a bound input: its key and its initial value do. A block that
reads URL state counts with its body, and so does every other use of it
(`docs/urlstate.md`, "A layout and a change of its key", lists them;
`internal/render/live.go`).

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
- it was rendered for the visitor the page on screen is of now
  (`data-templstack-visitor`, the visitor's tag, or the one a renewal gave the
  page since: `docs/visitorcheck.md`): another visitor's page, and the first one
  after a sign-in that stayed on the page, replaces the body, so one visitor's
  layout state, handlers and connections never reach another's page;
- both pages hold exactly one region whose two comments are siblings, the
  start first, where any content stays.

Otherwise the body is replaced, as every navigation did before. The rule is
the same for links, `ui.Go`, `ui.Replace`, redirects of procedures and forms,
GET forms, back and forward, pages fetched ahead, and a refresh of the page
(`cx.RefreshPage()`: the layouts' state survives it too). A view transition
wraps a region swap as it wraps a body swap. `templstack:navigate` says which:
`detail.swap` is `"page"`, `"body"`, or `"none"` for a change of URL state
alone.

### Layout content read once

The frame digest covers the bytes the layouts rendered, so what a layout
reads from the request (the session's user, a value the page function
passed) makes the frame differ as soon as it changes: the change comes with a
request (a form's redirect, a sign-in), whose answer replaces the body. A
change of URL state alone fetches nothing (`docs/urlstate.md`) and keeps the
layouts as they are, which shows what a fresh load shows for all of that. One
of a render key asks for the page, and keeps the layouts too unless they read
the key where the frame counts it.

The flash is the exception: `ui.Flashed` reads it once, so the next render of
the same address shows none. A page whose render got a flash, in a layout or
in the page, announces `data-templstack-flashed` on the framework's script
element; while it is on screen no navigation changes URL state alone: each,
back and forward included (to an entry of the same address, or of another
fragment, too), is fetched (or, with `ui.ServerNavigation(false)`, asks the
server, which answers the page, as the frames differ), and what showed the
flash is replaced: the body for a layout's, whose frame differs, the page
region for the page's. A link to a fragment of the page moves within it and
keeps it. A page without a flash is not affected. Nothing to write in the
layout.

A `ui.Form` in a layout keeps the layouts across a navigation. Without
`ui.Action` its `action` holds the page's address; the frame leaves that
address out and the runtime writes it for the page shown, after a swap of the
region and after a change of URL state, so a submit the browser makes itself
(a button with `formtarget`) posts to the page on screen too. That the form
has an `action`, its other attributes, its fields and its content count. A
form with `ui.Action` has one address on every page (`docs/forms.md`, "Where a
form posts").

The framework's own sessions (`ui.StartSession`, `ui.EndSession`) change the
visitor's tag at sign-in and sign-out, so a change of visitor replaces the
body. Your job, for an application that keeps its own session cookie: it gets
no tag, and two pages of no tag count as one visitor, so a layout whose bytes
are the same for every visitor stays on screen across a sign-out and a
sign-in, with its signals and what its handlers loaded into them. Call
`ui.SnapshotVisitor(ctx, id)` in the tree's middleware
(`//templstack:middleware`), on every request that renders a page, with the session's id (random, new at each sign-in, never a
user id or an email: `docs/securitystorage.md`, "Snapshots"), so that a change of
visitor replaces the body. In a plain wrapper around `Handler()` it panics, because the request has no record yet ("ui.SnapshotVisitor: the context belongs to no request the framework serves"). Without it, a layout that holds visitor data in
signals clears it at sign-out, or the sign-out leaves the frame by a document
load: a redirect to a path another handler serves (an HTTP 3xx of another
handler loads as a document, `docs/redirects.md`).

A page names its visitor when it carries a tag of the framework's session
or of `ui.SnapshotVisitor`, and is not one a shared cache may keep (its tag
is then `?`, every visitor's). Only such a page's frame leaves out what may be
one visitor's: its layouts' live shards and live state (URL state, which is the
address's, every page's leaves out). A page that
names no visitor counts them as rendered, as two such pages count as one
visitor's: a layout's live shard that shows "signed in as A" makes the frame
differ for B, and the body is replaced.

The name must differ for every visitor and change at every sign-in and
sign-out: `ui.SnapshotVisitor`'s name replaces the framework's session as
the visitor, so with one name for two visitors a layout's live shards,
live state and signals stay on screen across a sign-in or a sign-out on a
shared browser. With the framework's sessions (`ui.StartSession`) call
nothing: the session names the visitor. An application that keeps
sessions by a cookie of its own passes its session's id, random and new at
each sign-in. A constant, `ui.SnapshotVisitor(r.Context(), "everyone")` in
the middleware, is right only for an application with no accounts at all:
it has no visitor data to keep apart, and its snapshots are kept per tab
as before. In development mode a render with both a name and the
framework's session is reported once.

The same name decides whether an open page may still act, so give one same name
on every chain of the tree. An application that renews its sessions, also with
`ui.RenewSession`, gives a random value made at sign-in and kept across the
renewal, or its other open tabs are refused after it (`docs/visitorcheck.md`).

A layout that renders differently in any way (another nav item, a text read
from the session, an `aria-current` it computed from the path, a signal's
initial value) gives another digest, and the body is replaced with the
server's new layout: correct by construction, no directive. URL state a marker
renders is no such difference: the browser sets it from the address after the
swap. Two exceptions,
on a page that names its visitor, are your declaration that the browser
keeps something current: a layout's live shard, whose content does not
count, and live state (`LiveState`), whose value does not count where the
browser follows it. A live shard in a layout must depend only on its
arguments, the visitor and data whose change invalidates it: content that
reads the page's path or query, a role changed in the store, or data a
mutation changed without `ui.Invalidate`, `ui.InvalidateFor` or
`cx.Refresh` stays on screen as it was until the next invalidation; a
mutation of what it shows invalidates it. Live state that nothing keeps
current (no stream, server event or timer sets it) shows the value of the
first render of the layout for as long as the layout stays. Let the runtime
mark the current link (`docs/currentlinks.md`):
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
them, and a key of either is declared once in a page and its layouts: one a
layout and a page under it both declare exactly once fails generation
(`docs/urlstate.md`), unless both declare it through one handle
(`rx.NewQueryState`, `NewQueryFlagState`, `NewSnapshotState`, and its
`Use(ctx)` in each): the way a layout's search box and a page's list share
`?q=`. Every `Use` of the handle is then one signal, which outlives the region
while the layout holds it (`docs/urlstate.md`, "One key for a layout and its
pages"). Generation does not see a declaration that may not run,
a key declared through a component of another package, pages and layouts
written as Go functions, or a tree generated one directory at a time without
its root:
the render decides there. A layout's call or form whose redirect is shown by a region swap
dispatches its events, as when the page is replaced.

## A layout's shards

The digest covers what the server rendered, not what a layout's shard shows
since. A layout's shard whose content was replaced since its frame was
rendered (a deferred or lazy load that landed, a refresh, a poll, a live
update, a mutation's rider), or whose request is under way at the swap,
catches up on a region swap:

- When the destination holds the same instance rendered (not a live one),
  its content is put in place as the instance's own answer would be,
  without a request, and
  scripts hear `templstack:shard` as for an answer. A request under way is
  cancelled: its older answer never lands over it. The values the visitor
  gave the shard's signals (a search box in the menu) stay; where they
  differ from the server's, one request follows.
- When the destination holds its placeholder (a deferred or lazy shard; a
  live one only on a page that names no visitor), the instance asks again
  at once, which aborts a request under way. While
  it loads the visitor sees the old content; if the request fails or is
  refused, the destination's placeholder replaces it, as a body swap would
  have shown. The placeholder is not shown first: that would flicker on
  every navigation.
- A live shard, deferred or not, on a page that names its visitor, and one
  placed with `Component` whose content was not replaced since its frame
  was rendered on a page that names no visitor, asks again, the same way,
  only when the destination names another generation than the one the
  instance holds (an invalidation its live connection missed: hidden,
  reconnecting, refused) or its last request failed; it then holds the
  destination's generation. Otherwise its content is the latest, or a
  refresh frame's request under way brings newer content: nothing is
  asked. On a page that names no visitor, a live shard whose content was
  replaced since (a procedure's `cx.Refresh` after a sign-in) asks again
  as any replaced shard does: that frame counted its content as rendered,
  and the same tag stands for every visitor. A destination that holds the
  instance with other arguments, or not at all, has another frame and
  replaces the body.

A shard not replaced since and without a request under way is left alone.
The cost: a deferred shard in a layout is requested again on each navigation
in place, as it was when every navigation replaced the body. So a deferred
account menu in the layout shows the signed-out menu after a sign-out form
in the page redirects.

## Layouts fed by live data

A player bar, a notification count, a presence list: a layout whose values
something on the page keeps current (a restarting stream, a server event, a
timer) renders them differently on every request, yet the browser's are
newer than any new render's. Three things leave them out of the frame, on a
page that names its visitor (The rule):

- A layout's live shard (`ui.Live`): its content and generation (A layout's
  shards, above).
- A live resource read in a layout where the browser follows it
  (`docs/resources.md`, "Live"): its value counts by name and arguments
  only; a destination of another generation makes the page ask again.
- Live state, `{{ pos := LiveState(ctx, liveAt(ctx)) }}`: `State` whose
  value something keeps current. It starts from the server's value, so the
  first paint is right; in the frame its table entry counts by identity and
  type, and every place the browser follows it counts without the value it
  renders: a reactive text, an attribute's value (`Attr`, `{ x.Get() }` in
  an attribute), a `Class` toggle and a `Style` property (the static
  classes and declarations count), a `Bind`'s value, checked or open, a
  block's body (an `if`, `for` or `switch` over it, with the state its
  body declares) and a `Derived` the generator rewrote. The expression, its
  marker and every other value it captures count: a block over live state
  and a role flag is rendered again when the role differs. A component
  placed twice over the same live state (a seek slider in the bar and in a
  full player) writes the same markers twice: each is left out wherever the
  frame holds exactly as many copies as places that rendered it. In a page,
  and inside any shard (a layout's too, whose content is the server's),
  `LiveState` is `State`.

What still makes the frame differ, so the body is replaced:

- Live state read where the browser does not follow it: in Go
  (`{{ x := pos.Get() }}`), as a component's argument (`@Bar(pos.Get())`;
  pass `pos` itself), in an attribute that is not reactive, as a bound
  textarea's text, in an `if`, `for` or `switch` that is no block (one that
  stopped, or `//templstack:static`), as a shard's argument (its content is
  the server's), or through a `Derived` the generator did not rewrite.
  `templstack generate` warns at each such read in a component that is not
  a page, an error page or a shard: "LiveState pos is rendered here where
  the browser does not follow it: in a layout, this value makes the layout
  be rendered again on every navigation; read it in a reactive text or
  attribute, or pass the signal instead of its value". It follows the
  signal into a component of the same file it is passed to, one level: a
  component of another file or package that takes it (`@player.Bar(pos)`)
  is not checked.
- A copy of such a marker that no place rendered: one attribute value made
  once and spread on two elements, or a reactive text written beside a
  block over the same live state and again in its body. The frame then
  holds more copies than places, and counts them all. Copies inside the
  page region do not count as places: a layout's `LiveState` handed to a
  `//templstack:server` page (through `ctx`) and bound there keeps the layout's own copy in the
  comparison.
- `State` and anything else the server renders differently: declare with
  `LiveState` only what the page keeps current. Live state that nothing
  sets shows the first render's value for as long as the layout stays.
- A block over live state whose body declares state moves the identities
  of the state the layout declares after it: declare that state first.
- A stream whose argument is per page (What an application sees, below).

In development mode the framework's script element also announces the
frame's parts (`data-templstack-frameparts`, `ui/frameparts.go`; never in
production): when a navigation between two pages of one visitor replaces
the body because their frames differ, the console names the first part
that differs, as "templstack: the layouts were replaced: their frame
differs first at ts$ 51004be0.1; ...": the marker's kind and the
reference of its expression, which the generated `_templ.go` holds beside
the template's code (or `table 3`, the entry of state 3). No table maps a
reference to its template line.

The browser keeps a kept layout's live state with its own value: the
destination's table never declares it again, and its bindings do not run
with the server's value (`browser/test/navigate.regionLiveState.test.mjs`).
A page marked `//templstack:server` reaches a layout's signal through the
context the layout sets before `{ children... }`
(`{{ ctx = context.WithValue(ctx, key, pos) }}`). In a universal page any use
of `ctx` other than as the first argument of a framework call stops it (class
`ctxRead`). To share a value with a universal page, declare a handle once at
package level, `var Playing = rx.NewMemoryState("playing", "")`, and use it in
the layout and in the page, `{{ playing := Playing.Use(ctx) }}`, for client-only
state such as the track that plays (one signal per key for the document, kept
across navigations until the document loads again, stored nowhere; the server
renders the constant initial value; `docs/storedstate.md`); declare it with
`rx.NewLocalState` or `rx.NewSessionState` when the value must persist;
let the page read a (live) resource when the server holds the truth.
Declaring `LiveState` again in the page builds but is another signal. For such a page: a reactive text, attribute or block of the new page region over a layout's
signal, live or plain `State`, whose browser value differs from the one
the destination declares runs on its first bind and shows the browser's
value at once (`browser/region.js` `startRegion`, `wire.js` `readsKept`).
`examples/live_layout` is a player bar whose position a restarting stream
keeps current, with a live shard and the page's scroll container in the
layout, and the same bar under `State` for contrast.

## A guard written in a layout

A layout that refuses (`ui.Redirect`, `ui.Fail`, a branch that renders no page)
decides what the server renders for that request, nothing else. The page's view
module holds the markup of every branch of the page's template, also of one a
visitor the layout refuses would not get, and is public code: a visitor loads
it whenever views are served (once the application calls
`ui.ServerNavigation(false)`, for a page with `ssr=false`), unless the page's
package sits behind guarded middleware, which then serves it only to requests
that passed it (`docs/pageviews.md`, "What a view publishes"). A page that
refuses in its own template is the same. Put what only some visitors may read in
a resource that checks the visitor, or the directory behind middleware
(`examples/statuses/staff` and `TestStaffRoomMarkupIsPublicCode`).

## Leave work and guards

A leave handler (`on.Leave`) and a leave guard (`rx.ConfirmLeave`) of the
page run on every navigation that replaces it; a layout's run only when the
layout is replaced. When they run:

| Navigation | Region's guards | Layouts' guards and leave work |
| --- | --- | --- |
| link, GET form, `ui.Go`, `ui.Replace` | first, before the fetch | once the answer shows a body swap, or before a fallback to a document load (an HTTP redirect, another head, another build, a network failure) |
| `ui.Go`, `ui.Replace` to an address that loads as a document (no page of the tree, the address on screen without its fragment) | first, before the load | asked with the region's, before the load; no leave work, as the document goes away |
| back, forward (Navigation API) | first, when the browser makes the event cancelable | asked first too: the browser cannot wait for the answer to decide; leave work once a body swap is known |
| back, forward (History driver) | never asked, as before | never asked; leave work once a body swap is known |
| redirect of a procedure, a shard or a form | never asked | never asked; leave work once a body swap is known |

A visitor who stays at a layout's question keeps the page: the navigation
ends as refused. The page's leave work has run by then. Once accepted, a
second navigation during the same leave asks nothing again.

## A page that is not an HTML document

A layout marked `//templstack:layout bare` has no layout above it and no
default document around it: `templ Layout() { { children... } }` in a
directory serves its pages' output as written. Mark such a page
`//templstack:page csr=false`: without it the page region's comments
surround the output (an XML declaration is then not the first thing of the
answer). The answer's Content-Type is always `text/html; charset=utf-8`,
and a page cannot change it: a page always answers HTML. Serve a feed, a
sitemap or plain text from a `//templstack:handler GET` in the tree, or an
`http.Handler` beside it, which writes its own header.

## What an application sees

Compared with every navigation replacing the body: layout signals keep their
values within a frame; a layout's `on.Mount`, `on.Leave` and `ConfirmLeave`
run only when the layout is replaced; a layout's guard may ask after the
answer of a navigation in place arrived rather than before the fetch; the page's signals and shards
are `"0:N"` and `0.N` in the rendered HTML (`docs/shards.md`); a support
package of its own provides `PageRegion` (`docs/routing.md`).

A layout whose bytes differ per render is rendered again on every
navigation: one that writes the time or a random id; one that holds a form
with direct uploads showing a stored file, whose sealed token carries its
expiry (`ui/formdirect.go`). Render such values in the page. On a page
that names its visitor, a layout's live shards never make the frame
differ: after a `ui.Invalidate` the layouts stay, and the swap asks a kept
live shard again only when the destination names another generation (A
layout's shards, above). Its content changes for the visitor only through
an invalidation: one that reads the page's path or query, or data changed
without one, is wrong in a layout (The rule, above).

A handler whose procedure call is answered with a redirect stops at the call
(`docs/serveranswers.md`): in a layout that stays, a dialog whose confirm button
makes that call stays open over the destination. Close it before the call,
or on `templstack:navigate` (`on.Document(on.Event("templstack:navigate",
...))`).

A stream in a layout whose argument is the page's path (or anything else
per page) writes that argument into the layout's markup: the frame differs
on every navigation, and the body is replaced. Such a stream belongs in the
page: the region starts it with the page and stops it at the swap.

The page's own scroll container in a layout, `<main class="overflow-y-auto">{
children... }</main>`, scrolls as the window does: every element around the
region (up to the `body`) whose computed `overflow-y` or `overflow-x` is
`auto`, `scroll` or `overlay` goes to the top on a navigation forward, keeps
its position with `data-templstack-noscroll` and on a refresh of the page,
and comes back on back and forward to where it was when the entry was left
(kept in memory: after a document load it is at the top; the browser
restores no element's position by itself); a fragment link scrolls its
target into view (`browser/regionScroll.js`). A layout's scrollers beside
the region (a sidebar's list) keep their position.

Tested in Chrome: count, open `<details>`, typed text, focus, interval,
current marks, under both drivers (`examples/layouts/layouts_e2e_test.go`); an
open modal dialog, a shown popover, a playing muted clip, a list's scroll and
a view transition around a region swap, with the contrast of a body swap
(`browser/e2e/regionkept_e2e_test.go`), the deferred menu
after a sign-out (`browser/e2e/regionshard_e2e_test.go`), a layout's
restarting stream (`browser/e2e/regionstream_e2e_test.go`), a layout's live
shard invalidated with and without its connection
(`browser/e2e/regionlive_e2e_test.go`), another visitor's layout live shard
(`browser/e2e/regionvisitor_e2e_test.go`), the page's scroll container in a
layout under both drivers (`TestRegionScroller`), a page's blocks after a
page swap and back (`examples/structure`) and a player bar fed by a stream,
its slider placed twice, under both drivers (`examples/live_layout`).
