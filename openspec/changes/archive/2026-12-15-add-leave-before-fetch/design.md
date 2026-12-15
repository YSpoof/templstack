# Design

## Context

See proposal.md for the motivation. Today `begin` (browser/navigatePage.js)
queues the leave (event and handlers, browser/leave.js) in a microtask, and
`prepare` requests the destination synchronously; the swap waits for the
handlers, at most `leaveLimit` (2 s). Under the History driver and for a
`navigation.navigate()` started by a script, the fetch is therefore requested
before the event fires. A hover prefetch stores the page in the cache of
fetched pages (browser/prefetch.js), which `prepare` takes.

The caches that can answer a page fetch in place: the cache of fetched pages
of browser/prefetch.js (prefetches, at most 8 for 30 s, one use each). The
drivers' entry maps hold addresses, not pages. The built-in service worker
answers only its build's files; page fetches go to the network. The browser's
HTTP cache follows the page's own `Cache-Control` (a page that read the
session is `private, no-store`); the runtime does not bypass it.

## Goals / Non-Goals

**Goals:** an opt-in from a template (`on.BeforeFetch`) and from a page
script (`detail.hold`) that orders leave work before the destination's
fetch; today's fetch timing for every page that does not opt in.

**Non-Goals:** document loads and `ui.RefreshPage` (no leave work there);
undoing leave work of a navigation that is stopped; any other new API.

## Decisions

1. **The event first, the handlers where they were.** `begin` creates the
   leave and queues its start in a microtask, as before the option existed;
   `prepare` dispatches `templstack:leave` synchronously if that microtask
   has not run yet, since a hold can only be known after the dispatch (the
   alternative, fetch then abort and refetch when held, sends a request the
   server renders for nothing). When nothing was held and no bound handler
   has `beforeFetch`, the copy is taken or the fetch requested as before,
   and the handlers start in begin's microtask, exactly as before: after the
   fetch, and after the code that navigated (`ui.Go("/x"); n.Set(1)`)
   returned. Only on the opt-in path does `prepare` start them before the
   fetch. The one difference without the option: the event is dispatched
   before the fetch is requested instead of a microtask after it.
2. **Two waits.** Both steps of the leave return `{ before, all }`:
   `before` settles once the handlers with `on.BeforeFetch` and the held
   promises settled or `leaveLimit` passed (null when the fetch does not
   wait), `all` the same for every handler and held promise. `prepare`
   awaits `before` (or the abort) first, then fetches while `all` holds the
   swap. Both timers start when the handlers start.
3. **A navigation that started inside the leave** (a listener or handler
   that navigates while the event is dispatched or the handlers start) gets
   a `before` that ends once that start is over, also on a page without the
   opt-in: it waits and fetches afresh.
4. **No copy after the wait.** When `before` is not null, `prepare` forgets
   every page fetched ahead (`forgetPages`) once the wait ended: the
   destination, its redirect destinations and any later navigation request
   their pages again. `take`, `follow` and `preparePage` are unchanged. A
   prefetch still running is in the cache from its start, so it is
   forgotten too; its answer is never used.
5. **Shared hold contract.** `shardHold.js` exports `holding(...)`: it
   dispatches through a callback with `hold`, returns the thenables held
   during the dispatch, and reports a late call once per document and event
   in development. `holdShard` and the leave event both use it.
6. **The option.** `on.BeforeFetch = Option{"beforeFetch"}`; the trigger
   option table of internal/render (shared by the generator and the marker
   check) and of browser/options.js gains `leave: ["beforeFetch"]`. The
   generator maps an option variable to its marker text by lowering the
   first letter (`BeforeFetch` → `beforeFetch`; every existing option is one
   word, so unchanged), and refuses `beforeFetch` on event handlers.

## Risks / Trade-offs

- [The event moves before the fetch where it came after it] → listeners see
  the same page and detail; only the order relative to the request changes,
  which the existing spec ("fired once already, before the fetch") states.
- [Handlers started before the fetch change pages that did not opt in: a
  handler's procedure call forgets the copy fetched ahead (a second GET),
  and handlers run inside `ui.Go`, before the rest of the handler that
  navigated] → without the opt-in they start in begin's microtask as before;
  tests pin both under both drivers.
- [A navigation started from the leave (a listener's or handler's `ui.Go`)
  waits for the handlers' start and refetches also without the opt-in] →
  kept on purpose: it cannot know yet whether the leave holds; the cost is
  a few microtasks and no prefetched copy; documented and pinned by a test.
- [Under the Navigation API a real click starts the leave handlers before
  the intercepted navigation fetches, as before this change: a plain leave
  handler's procedure call forgets the copy fetched ahead] → unchanged
  behaviour of the default path, pinned by the Chrome test.
- [A save slower than 2 s] → the destination is fetched at the limit and may
  miss the draft; documented, same limit as the swap.
- [Opt-in costs a round trip] → documented: only pages whose destination
  reads what the leave saves should use it.
