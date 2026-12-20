# Proposal

## Why

Three branches merged after the last specification pass, with no change of
their own:

- A page answering `Clear-Site-Data` with `"storage"` never finished loading
  under the built-in service worker: the worker answered the navigation whose
  answer stops it. `ui.Worker.Network` lists such paths, which the worker
  leaves to the network.
- A link to `/posts?page=2` was current on every page of `/posts`, because the
  query was ignored, so a pager, wizard steps and filter links all showed the
  same mark. A link with a query is now current only where the address holds
  its pairs.
- Two tests pin behaviour that requirement text already states without a
  scenario: a poll that comes due during a wait while a request rests, and
  the other slash form of a page's address behind the page's chain.

## What Changes

- `service-worker`: `Worker.Network` (exact paths, validated as `PublicFiles`
  entries, a panic at start-up naming the bad one); exported by the build
  module as `network`, in every mode and by a route tree's worker too; the
  built-in worker calls no `respondWith` for a `GET` or a navigation to a
  listed path, in both slash forms and with any query.
- `client-navigation`: a link without a query is current by its path as
  before; one with a query is current only when the address holds every pair
  of it (decoded, any order, each repeated value, also in prefix mode); a
  declared `Query` key's default counts for an address without the key; links
  are marked again after a navigation that swaps nothing; the author's own
  `aria-current`, any value, is never set or cleared across a shard's render
  on the server and a block's in the browser. Limits stated: back and forward
  within URL state and a field writing a `Query` signal mark at the next
  navigation; a default counts for links after the first element that reads
  the key.
- `shards`: scenarios for a poll due during a wait while a request rests,
  the change undone and the argument kept; text unchanged.
- `routing`: scenarios for the other slash form of a page's address behind
  the chain, in a tree guarded by value and one guarded by `ui.ErrorPage`;
  text unchanged.

## Impact

`ui/serviceworker.go`, `ui/gen/gen.go`, `ui/internal/link/link.go`,
`browser/workerCache.js`, `browser/current.js`; docs `serviceworker.md`,
`currentlinks.md`. Specs `service-worker`, `client-navigation`, `shards`,
`routing`. No code in this change.
