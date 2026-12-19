# Proposal

## Why

The runtime fetches a page before the visitor follows the link (on press,
hover, focus, touch, viewport) and the browser prefetches or prerenders a link
by itself. A middleware or page could not tell that GET from a navigation, so
a counter, a "mark as read" or a first-run step ran for a page nobody opened,
and was skipped at the click that then showed the prefetched answer.

## What Changes

- `ui.IsPrefetch(r)` is true for a `GET` or `HEAD` the runtime sent ahead of a
  navigation (`X-Templstack-Navigate: 1` with `X-Templstack-Prefetch: 1`),
  which is also `IsNavigation`, and for the browser's own prefetch or
  prerender (`Sec-Purpose: prefetch`, with or without `;prerender`), which is
  a document load. The older `Purpose` header is not read.
- A view navigation and a request that is not a `GET` or `HEAD` are never a
  prefetch, whatever headers they carry.
- `IsNavigation` is unchanged and true for the runtime's prefetch: the
  requirement says so.

## Capabilities

### Modified Capabilities

- `routing`: "A middleware tells a navigation in place" modified (its prefetch
  is named); "A middleware tells a request sent ahead of a navigation" added.

## Impact

`ui/navrequest.go`; `docs/middleware.md` (the table of the four predicates),
`docs/navigation.md`. The requirement "A middleware names the request it
serves" states `IsDataRequest` and `IsViewNavigation` and is unchanged: no
requirement states the three predicates together, `IsNavigation` has its own.

## Untested

Built, with no test: the runtime's development check of a view navigation is
sent as a prefetch (`X-Templstack-Navigate` and `X-Templstack-Prefetch`)
and so reads as `IsPrefetch` (`browser/test/navigate.viewCheck.test.mjs`
proves the headers it sends; no Go test sends them to a page's chain).
