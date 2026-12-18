# Proposal

## Why

A link's click fires on release, 50 to 150 ms after the press that began
it, and a navigation in place then waits one round trip. Fetching ahead
needed a mark (`data-templstack-preload`) on the link or an ancestor, so an
application that had not marked its links paid that round trip on every
click.

## What Changes

- A primary press (button 0, no modifier key) of a mouse or a pen on a link
  followed in place fetches its page ahead, as a prefetch (header
  `X-Templstack-Prefetch: 1`), without a mark. The click uses that page; no
  second request is sent.
- A press never fetches: with a modifier key or another button, from a
  touch (unless the link is marked `hover` or `visible`), for a link with
  `data-templstack-preload="off"` on it or an ancestor, a link that is not
  followed in place (`data-templstack-reload`, `download`, `target`, another
  origin, a route outside the page list), a link to the URL on screen, when
  the visitor asked to save data, and for a route the browser renders from a
  view (the click sends the view's request).
- A link marked `hover` or `visible` is fetched ahead on those triggers also
  on a route with a view; the click takes that answer.
- A press whose click does not come leaves one page, kept as any prefetch;
  a procedure call or shard request between press and click empties it; an
  answer the server declined makes the click fetch.
- A press, like a touch start, makes room when `visible` prefetches take
  every slot.

## Capabilities

### Modified Capabilities

- `client-navigation`: "Prefetch" (off by default no longer holds for the
  press); "Links never prefetched"; added requirements for the press.

## Out of scope

Touch (a tap cannot be told from the start of a scroll), a press fetching a
route with a view, `visible` or `hover` as the default.
