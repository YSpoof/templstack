# Proposal

## Why

A page left open across a deploy keeps sending procedure calls, stream reads
and shard requests to the new server. The server reads them by the new
build's rules: a shard's scope signals are restored by identity and type, so
when the new code creates its signals in another order a value the visitor
typed can land on another signal; a call can reach a procedure whose
arguments changed meaning. Navigation in place already refuses a page of
another build (`X-Templstack-Page`) and loads it as a document; the runtime's
own requests carry no build at all. And the build hashes only what the
browser loads (runtime modules, `exprs.js`, `pages.js`), so a deploy that
changes only Go code, such as the order of `State` calls, keeps it.

## What Changes

- Every request the runtime makes with `X-Templstack-Request: 1` (procedure
  calls, stream reads, shard requests, loads and polls, and later form posts)
  carries `X-Templstack-Page: BUILD`, the build the page was rendered by.
- The server answers such a request of another build with `412 Precondition
  Failed`, `X-Templstack-Page` naming its own build and no render; a request
  without the header is served as before (curl, tests, older pages).
- The runtime answers a 412 of another build by reloading the document once:
  the waiting handler, stream or shard stays pending until the page goes; a
  second 412 for the same server build after that reload is reported and
  fails the request normally (no loop).
- The build also covers the program: a SHA-256 of the running executable
  joins the hash, so any deploy of a new binary is a new build.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: the build on the runtime's requests and the reload of a
  stale page.
- `procedures`: a call of another build is answered 412.
- `shards`: a shard request of another build is answered 412.

## Impact

- Code: `ui/endpoint.go` (`checkPost`), `ui/build.go` (the executable's
  digest in the build), new `ui/stale.go`; new `browser/stale.js`;
  `browser/runtime.js` (`boot` wraps its fetch); `browser/wire.js` (a
  comment only); `browser/testdata/protocol.json` (a failure row).
- Docs: `docs/security.md`, `docs/server.md` is not this change's: the rule is
  documented in `docs/shards.md`, `docs/reference.md` and `docs/security.md`.
- Compatibility: a page rendered before this change sends no header and is
  served as before; every deploy now reloads open pages at their next
  request, once.
