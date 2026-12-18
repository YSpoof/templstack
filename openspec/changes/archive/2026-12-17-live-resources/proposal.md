# Proposal

## Why

A resource followed in the browser showed the data of its first render and
of the mutations of the visitor. Data that changes on the server (a queue,
an inbox, a counter) needed a live shard, which sends markup; a page whose
view the browser renders from a resource could not be told that the data
moved.

## What Changes

- `ui.Live(...)` is accepted on a resource, with the options of a live
  shard (`ui.Audience`, `ui.Reconnect`).
- `ui.Invalidate` and `ui.InvalidateFor` take a resource as well as a
  shard. A resource and a shard of one name are apart in the hub (their
  generations, their rate rule, their listeners). One that is not live
  panics in development and in tests; in production it is logged once.
- The live connection body lists `"resources": {NAME: GEN}`; the open and
  names frames carry the kept resources as a last element; the frame
  `["resource", NAME, GEN]` tells a change. A resource the visitor's
  middleware refuses is left out. The 64 names of a connection count
  shards, resources and events together.
- A page's table holds, as member `l`, the generation of each live
  resource it shows, read before the resource's first run of the render
  (also in a shard's answer and in a view navigation's frame document).
- A frame makes the page ask again for the sets it shows: one request, one
  at a time per name, quietly (`Pending()` unchanged, `Failed()` reports);
  a mutation's rider of the name never runs beside it.
- A layout that shows a live resource stays on screen across a navigation
  on a page that names its visitor: the frame digest counts the read by
  name and arguments, and a destination of another generation makes the
  browser ask again for the sets its table did not bring.

## Capabilities

### New Capabilities

- `live-resources`: live resources.

### Modified Capabilities

- `live-shards`: "The live connection request" and "Frames of a live
  connection" carry resources.

## Out of scope

Data pushed in a frame, a resource that depends on another read, a live
resource read where the browser does not follow it (a static read).
