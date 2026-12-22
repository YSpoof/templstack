## Why

A test of a flow that ends in a redirect (a sign-up that lands on a welcome
page, a guard that sends a visitor to sign in) had to read `Redirect()` and
send the next request by hand, picking the helper the browser or the runtime
would have used and keeping the cookies in mind. The client follows no
redirect on its own, which stays right: a test asserts on the redirect itself.

## What Changes

- `Client.Follow(a)` sends the one request that comes next for the redirecting
  answer `a`, as the browser (a document redirect: `Get`) or the runtime (a 204
  with a destination: `Navigate`) sends it, with the client's cookies, and
  returns its answer; no hop limit, a chain is walked one call a hop.
- `Client.FollowFrom(from, a)` sends the runtime's redirect as
  `NavigateFrom` sends it, with the head digest of the page on screen.
- Both fail the test, naming the helper, for a nil answer, no redirect, a 3xx a
  browser does not follow or without `Location`, a 307 or 308 of a request that
  was not a `GET`, an address of another origin, a destination the runtime
  refuses and an address that does not parse; `FollowFrom` also for a nil
  `from` and a document redirect.
- `Answer` remembers the method and request target of the request it answers.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `test-helpers`: ADDED "Following a redirect"; MODIFIED "What each request
  carries" (the headers `Follow` and `FollowFrom` send).

"A client is one visitor of one handler" says the client serves "without
following redirects": still true, the client follows none by itself, and its
scenario "Redirect not followed" stays.

## Impact

`ui/uitest/follow.go`, `ui/uitest/answer.go`, `ui/uitest/client.go`
(`serveTo`), `docs/testing.md` ("Following a redirect" and the `Accept`
table). Specification only: no code is changed here.
