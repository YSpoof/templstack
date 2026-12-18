# Proposal

## Why

The late-write rule (`resource-middleware-writes-after-the-read`) counted a read
as answered as soon as its function returned, in a page data request, a view
navigation and a rider. A read that ended its request (its context ended, a
deadline passed) wrote into a middleware's buffer that is never sent, yet
counted as answered: the chain's own answer, a `http.TimeoutHandler`'s 503, was
dropped as a late write and the request answered with the read's emptiness.

## What Changes

- A read counts as answered only when it has items that go out after every
  chain returned, or once what it wrote itself (the endpoint's items, a
  redirect, a 503) went through the chain's writer.
- A read that ended its request has not answered: the chain's own answer goes
  out, whichever of the two comes first, at the endpoint, in a page data request
  and in a view navigation.

## Impact

`ui/resourceserve.go` (`serveResourceChain`, whose function reports whether
items are pending), `ui/pagedata.go`, `ui/resourceride.go`. No generated file
changes. Modified: `A resource's middleware writes nothing after its read
answered`.
