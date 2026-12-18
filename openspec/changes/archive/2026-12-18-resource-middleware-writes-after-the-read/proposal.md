# Proposal

## Why

A resource's middleware ran around a read whose answer is written inside the
chain (the endpoint) or after every chain returned (a page data request, a
view navigation, a rider). A middleware that wrote a status or bytes after
`next` changed the answer on the endpoint and was silently ignored elsewhere,
so the same chain answered differently by path.

## What Changes

- Once a resource's read answered, a status, bytes or a flush its middleware
  writes is dropped and logged once per chain run, on the endpoint, in a page
  data request, in a view navigation and for a read that rides in a mutation's
  answer.
- Header lines still go out; a chain that answers without `next` and a read
  that redirects answer as before; a middleware that buffers the endpoint's
  answer still sends the items.

## Impact

`ui/middleware.go` (`answerWriter`), `ui/resourceserve.go`
(`serveResourceChain`), `ui/pagedata.go`, `ui/resourceride.go`. No generated
file changes.
