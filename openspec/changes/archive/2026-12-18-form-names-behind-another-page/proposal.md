# Proposal

## Why

A security review of `names-answer-alike` found that a declared form posted
at a page whose chain is not the form's passed the name lookup, ran that
page's middleware (a sign-in redirect, a cookie, a `Vary`) and only then
answered 404, while an unknown name answered 404 at once: the hidden form's
name showed through another page. It also found that a middleware of a call,
shard, stream or resource read the body without a bound, that a page mounted
by hand ran its page function before a form post's request checks, and that a
resource failing with 404 does not answer as an unknown name.

## What Changes

- A form or upload hook posted at a page whose chain does not include the
  chain of the form's directory is answered the unknown name's 404 before any
  middleware of that page (`behind`, which knows the page's chain);
  `formPlaced` stays the check after the chain. Generated code is unchanged.
- The body of a call, shard, stream or resource request is bounded at 1 MiB
  before the declaration's chain.
- A form post to a page mounted by hand passes the checks that read no
  declaration before the page function runs.
- The requirement on refused names excepts resources, whose set answers
  `[404]` inside a 200.

## Impact

`ui/middleware.go`, `ui/formserve.go`, `ui/endpointcall.go`,
`ui/shardserve.go`, `ui/resourceserve.go`, `ui/gen/gen.go` (a comment),
`docs/security.md`, `docs/forms.md`.
