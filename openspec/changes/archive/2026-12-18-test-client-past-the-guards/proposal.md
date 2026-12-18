# Proposal

## Why

A declaration behind a guarded directory checks twice: the directory's
middleware and the check inside its function. With the plain client the guard
answers first for every visitor the function's check would refuse, so no test
could reach the function's own `cx.Fail(404)`. And `Resources()` found the
tree by a panic, which an application's recovery middleware caught.

## What Changes

- `uitest.Client.PastGuards(stand)` returns a copy of the client whose requests
  run a stand-in the test writes instead of the tree's directory chains, wherever
  a request would run behind one: a page, a navigation, a page data request, a
  resource, a procedure, a form, a shard. The stand-in counts as the chain that
  ran. Origin checks, decoding and bounds stay real.
- The stand-in travels in the request's context under an internal key, so no
  request from the network turns it on. The original client and its copies are
  unaffected; a nil stand-in fails the test.
- After the merge of the error-page change, `runChain` (`ui/middleware.go`)
  honours the stand-in for a route's chain too.
- `Resources()` and `ResourceByName` find the tree through a recovery
  middleware without a panic reaching it.

## Capabilities

### Modified Capabilities

- `test-helpers`

## Impact

`ui/uitest/client.go`, `ui/uitest/pastguards.go`, `ui/middleware.go`,
`ui/internal/link/link.go`; `docs/testing.md`; the fixture
`ui/uitest/internal/owned`.
