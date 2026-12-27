# Leaving a page in place

For someone who has read `docs/navigation.md`. What a page can do when a
navigation in place is about to leave it: ask the visitor first, with the leave
guard (`ConfirmLeave`), and run work while its elements and signals still
exist, with `on.Leave` and `templstack:leave`. Examples: `examples/leave_guard`
and `examples/leave`.

## Leave guard

`{ ConfirmLeave(dirty.Get(), "Discard your changes?")... }`, spread directly on
any element, guards the page while that element's part of the page lives and
the condition is true. The message is rendered once on the server (it can be
localized; it cannot read state). With several guards true, the first in
document order gives the message. While a page region is on screen
(`docs/layouts.md`), a link, a GET form or a go asks the region's guards
first and a layout's only once the layout is replaced: the answer shows a
body swap, or the navigation falls back to a document load; a back or
forward, and a go to an address that loads as a document, ask every guard
first.

| Navigation | Navigation API driver | History driver |
| --- | --- | --- |
| link, GET form, `ui.Go`, `ui.Replace` | `confirm(message)` first (a layout's once the answer replaces it); Cancel keeps page, address and history, unless a back or forward is still loading (below) | the same |
| back, forward, `ui.Back` | asked when the browser makes the `navigate` event cancelable, every guard at once | never asked: `popstate` comes after the address changed |
| link with `data-templstack-reload`, another origin, a reload, closing the tab | the browser's own `beforeunload` dialog | the same |
| redirect of a procedure, a shard or a form | never asked, also when it loads a document | the same |
| fragment link, a back or forward to another fragment | not asked: the page stays; a back or forward from a page that showed a flash is fetched, also to a fragment, and is asked as any back or forward | the same, but a back or forward is never asked |

The condition is read when the navigation starts: a handler that runs
`dirty.Set(false)` and then `ui.Go("/posts")` is not asked. It reads what the
signal shows, an optimistic guess included (`docs/reactivity.md`): a guess
of `true` guards the page until the guess is taken back. `ui.Go` resolves to
false when the visitor kept the page. The window has the runtime's
`beforeunload` listener only while a guard is true, since in some browsers a
page with one never enters the back-forward cache.

A redirect, or a back or forward that is not asked, that takes the place of a
link still loading asks no guard, a layout's included.

Cancel refuses only the navigation it was asked for: the next one is asked
anew, also after one the visitor accepted that never began, because a
`navigate` listener of the page cancelled it. While a back or forward
that was not asked (the browser did not let it be cancelled, or no guard was
true yet) is still loading, the address has already moved: the page it shows
then loads, in place or as a document, without another question, and the
input the guard protects is lost. A redirect still loading goes on too, but for
the Navigation API with precommit handlers, which drops it. Limits, where that
page does not load, and the address and the page differ until the next
navigation or a reload: a layout's guard, or a refused redirect, ends a link
under the History driver, or a replacing link in a browser that has the
Navigation API without precommit handlers.

What cannot be stopped: back and forward under the History driver; a traversal
the browser does not let be cancelled (a same-document back is cancelable at
most once per user activation, and some traversals across documents never are);
a document unload in a browser that shows no dialog (no user activation since
the page loaded, many mobile browsers); the page discarded by the browser. A
document load the runtime starts itself (the fallback of a navigation the
visitor accepted, a redirect, a reload because the address already moved) is
not asked again; when its answer keeps the document (a download, a 204, a
load the visitor stopped), the browser's dialog is back at the next pointer
press or key on the page, or the next navigation in place. The runtime's
callers that follow a server's redirect pass `redirect: true` to `go`
(`browser/expr.js`), which never asks.

## Leaving a page

Something can run before a page is left in place, while its elements and
signals still exist, without asking anything: keeping an unfinished form as a
draft, say (`examples/leave`). A layout's leave handler runs only when the
layout is replaced (`docs/layouts.md`). `templstack:navigate` fires after the swap,
when the form is gone, and a navigation in place unloads no document, so the
browser's `pagehide` does not fire either.

```templ
<form { on.Leave(func() { saveDraft.Call(draft.Get()) })... }>
	<textarea { Bind(draft)... }></textarea>
</form>
```

- When: a link, a GET form, `ui.Go`, `ui.Replace`, a redirect of a
  procedure, a shard or a form, back, forward and `ui.Back`, under both
  drivers; after the leave guards let the navigation go, before the swap.
  Not for a prefetch, a move that keeps the page (a fragment, a URL-state
  change, back or forward between entries of the page on screen), a visitor
  who stayed at a guard's question, nor a document that goes away. A
  redirect after the page's own submit (a procedure that calls
  `cx.Redirect`, a form that redirects) leaves the page too: a draft handler
  would keep as a draft the text just submitted, so it skips the save while
  the submit is under way (`examples/leave` layers a signal with
  `SetOptimistic` for that).
- First the runtime fires `templstack:leave` on `document`, a `CustomEvent`
  with `detail: { url, hold }` (`url` the destination; `hold`: below), that
  does not bubble and cannot be cancelled (`ConfirmLeave` is the way to keep
  a page), before the destination is requested. Then the page's `on.Leave`
  handlers start, all together, a microtask after the navigation started:
  after the destination was requested (or its copy fetched ahead taken),
  and after the handler that navigated (`ui.Go("/x"); n.Set(1)`) returned.
  Under the Navigation API a link click starts them before the request, as
  before the option existed. Under both drivers the navigation keeps the
  copy fetched ahead for its destination from the moment it starts: a
  procedure a handler calls forgets the other pages fetched ahead, not that
  copy, so the destination may show what the server rendered before the
  call (a list from before `save.Call()`, a signed-in page before a
  sign-out call). A destination that must be fetched after the handler's
  call needs `on.BeforeFetch` (below). A handler may read and write signals and call procedures;
  it takes no event, and one option, `on.BeforeFetch` (below).
- The destination is fetched at once; only the swap waits, until every leave
  handler has finished or 2 seconds have passed since the leave began,
  whatever their outcome. A navigation the visitor stops, or a newer one
  replaces, stops waiting at once. The pending marks cover the wait: a leave
  call counts toward the busy mark (`data-templstack-busy`) until the
  navigation's own mark goes on the `html` element 200 ms after it started,
  in the same task, so the two never show together and leave no gap; the
  released page's count ends at the swap at the latest, also for a call
  still under way. A failure (a
  procedure that fails, a throw) is reported in the console as for any
  handler and never stops the navigation. Since the destination may render
  before the save, show what a leave handler saves on the page the visitor
  comes back to, or ask for the save first (below).
- Once per leave: a second navigation started during the wait replaces the
  destination and runs nothing again. A navigation that ends with the page
  still on screen (Stop, a refused redirect destination, a download) ends the
  leave; the next navigation is a new one.
- A procedure call a leave handler made is not aborted when the page goes:
  the server completes it also after the limit. Once the page is released
  its answer is ignored (no events, no `templstack:error`, `Failed()`
  unchanged), and a call the handler had not sent yet (after an awaited one)
  is not sent.
- `keepalive`: such a call is sent with it when its body is at most 64 KiB,
  so it also survives a document load. Browsers give all `keepalive`
  requests under way in a document one budget of 64 KiB together: a call
  whose body does not fit what the page's leave calls under way leave of it
  is sent as an ordinary call, without `keepalive`. Keep a leave call's
  arguments small. A call is never sent twice: one the browser refuses
  because other scripts' `keepalive` requests use the budget up fails
  (`network`), as a call that got no answer does: it may have reached the
  server. A leave call that fails while its page is still the current one
  (during the wait, or when the navigation was cancelled or held) is
  reported as any failed call (`Failed()`, `templstack:error`); one that
  fails after its page was released is lost silently: no event, no console
  line. Either way it is not aborted at the release, but a document load (the
  fallback, closing the window) ends it.
- A redirect answer to a leave handler's call is not followed: the call is
  done, the handler stops there, and the navigation keeps the destination
  the visitor chose.
- Call policies: under `ui.Drop` a leave handler's call made while another
  call of the procedure is under way is dropped at once, silently; under
  `ui.Queue` one queued behind a call that follows a redirect waits out the
  limit and is then dropped. A procedure a leave handler uses takes the
  default policy and is called once.
- When the destination loads as a document (another build or head, not a
  page, a network failure), the order is: the event, the handlers, the fetch
  that fails, the wait, the document load.
- Back and forward: the address already shows the destination during the
  wait, under both drivers (with the Navigation API also for links in
  browsers without a precommit handler); the old page stays on screen until
  the swap. A page restored from the back-forward cache, or an entry loaded
  as a document, is no leave in place.
- A handler belongs to its element's part of the page: an element a shard
  render removed does not run it. An element kept whole with `Keep()` is
  never bound, so a leave handler on or inside it never runs; an element of
  the list form (`Keep("open")`) is bound on each page, and its handler runs
  when the page that bound it is left.

### Leave work before the fetch

When the destination's render reads what the leave saves (a stepped form
whose page offers "continue the kept creation?", often the same address), the
page asks for its leave work to end before the destination is fetched:

```templ
<form { on.Leave(func() { saveStep.Call(name.Get()) }, on.BeforeFetch)... }>
```

or, from a page script, holds the event with the promise of its save:

```js
document.addEventListener("templstack:leave", (event) => {
  event.detail.hold(fetch("/draft", { method: "POST", body: text(), keepalive: true }));
});
```

- The navigation then fires the event, starts every handler at once, and
  fetches the destination only once the `on.BeforeFetch` handlers and the
  held promises
  have settled (fulfilled or rejected alike) or 2 seconds have passed since
  the leave began, the same limit as the swap's. A save slower than that
  misses the destination. Handlers without the option start with the event
  as before, and the swap still waits for them.
- `hold(promise)` has the contract of `templstack:beforeshard`'s: any
  listener, any number of times, during the dispatch only; a value that is
  not a thenable is ignored; a call after the dispatch does nothing and is
  reported once in development mode.
- The cost: the navigation waits for the save before it starts fetching,
  one round trip more. Use it only where the destination reads what the
  leave saves; without it the timing is as above.
- Such a navigation never shows a copy fetched before the wait: the pages
  fetched ahead (on hover, focus, touch or in view, at most 8 for 30 s, the
  only cache of pages the runtime keeps) are forgotten when the wait ends,
  and the destination is requested again. Other pages fetched ahead are
  forgotten too. The built-in service
  worker never answers a page fetch. The browser's HTTP cache follows the
  page's `Cache-Control`; a page that read the session is `private,
  no-store` already.
- The leave guard asks first: a visitor who stays causes no leave work. The
  pending mark is on the link from the click and on `html` after 200 ms,
  through the wait. On Back and Forward, and in browsers without a precommit
  handler, the address already shows the destination during the wait. A navigation stopped or replaced during the wait fetches
  nothing for itself; the leave work already started is not undone, and the
  replacing navigation waits for the same work, which does not run again.
- A navigation started inside the dispatch of `templstack:leave` or inside
  a leave handler waits for the leave work and fetches afresh in the same
  way, also on a page that did not opt in.
- Without the option nothing changes from before it existed, except that
  `templstack:leave` is dispatched before the destination is requested
  instead of a microtask after: a listener has to be able to hold it.
- Out of scope: a document that goes away (below) waits for nothing, and
  `ui.RefreshPage` leaves no page, so it runs no leave work.

A document that goes away (a reload, closing the window, a link with
`data-templstack-reload` or to another origin) fires neither: that is the
browser's `pagehide`, where only `navigator.sendBeacon` or a `keepalive`
fetch can still send anything. A hand-written script that wants both listens
to both:

```js
const save = () => navigator.sendBeacon("/drafts", new FormData(document.querySelector("#note")));
document.addEventListener("templstack:leave", save); // left in place
addEventListener("pagehide", save); // the document goes away
```
