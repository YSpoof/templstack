# Proposal

## Why

- An endpoint that upgrades a `GET` (a WebSocket, an event stream) gets no
  cross-origin check from the framework, which refuses unsafe methods only;
  the docs told authors to check `Origin` themselves, with no function to do
  it by the framework's own rules. A terminal over a WebSocket needs it.
- A page data request sent ahead of a navigation is a prefetch in the page's
  chain, but each read runs behind its resource's chain with the request the
  endpoint would get, a new `POST` that is no data request, so
  `ui.IsPrefetch` was false there: a resource's middleware that skips a side
  effect for a prefetch did it anyway, and since the prefetched answer is
  reused, the click did not run it again either.
- In a wrapper around a tree's `Handler()` the data request of an
  `ssr=false` page under the default `ServerNavigation(true)` is no
  prefetch, and a prefetch declined while a flash waits runs the page's chain
  first: neither was written down.
- `HoldState` and `SeedKeys` grew a render's lists on every page render
  though member `k`, their only reader, is never written while
  `render.KeepState` is off.

## What Changes

- `routing` ADDED "An endpoint that upgrades a GET checks its origin":
  `ui.SameOrigin(r)` reports what the cross-origin check of a protected
  endpoint answers for an unsafe request with `r`'s headers, whatever `r`'s
  method; a request with neither `Sec-Fetch-Site` nor `Origin` passes.
- `routing` MODIFIED "A middleware tells a request sent ahead of a
  navigation": the page data request fetched ahead, a view navigation's
  included, is a prefetch, in the page's chain and in the chain of each
  resource it reads; in a wrapper around `Handler()` a data request is one
  only while `ServerNavigation(false)` is set; the decline while a flash waits
  comes after the page's chain, whose cookies go with the `204`.
- No requirement changes for the KeepState guard: what a render writes is the
  same; only what it keeps in memory while the switch is off.

## Impact

`ui/sameorigin.go`, `ui/navrequest.go`, `ui/pagedata.go`,
`internal/render/table.go`, `docs/routing.md`, `docs/security.md`,
`docs/packages.md`, `docs/middlewareruns.md`, `docs/navigation.md`,
`docs/sessions.md`.
