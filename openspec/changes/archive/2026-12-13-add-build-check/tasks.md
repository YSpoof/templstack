# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Server (owner: `ui/stale.go`, `ui/endpoint.go`, `ui/build.go`)

- [x] 1.1 Add `refuseStale` and call it from `checkPost`; add the 412 answer to `browser/testdata/protocol.json`'s failures and its readers; verify with `httptest` tests for a call, a stream and a shard request of another build (nothing run, middleware not run), without the header and of the same build
- [x] 1.2 Join a digest of the executable into the build (`programDigest`); verify with unit tests that the build changes with the digest and stays without one

## 2. Browser runtime (owner: `browser/stale.js`, `browser/runtime.js`)

- [x] 2.1 Add `browser/stale.js` (the header on runtime requests, the reload once with its loop stop) and wrap both fetches `boot` hands to `start`; verify with `browser/stale.test.mjs` and a boot test: each scenario of "Runtime requests carry the page's build" and "A stale page reloads once"

## 3. End-to-end and documentation

- [x] 3.1 Headless Chrome: a page whose build the server changes reloads once at its next call; verify `scripts/e2e.sh`
- [x] 3.2 Document the rule in `docs/shards.md`, `docs/reference.md` and `docs/security.md` (unsaved input is lost on the reload); verify against the specs

As built: the 412 answer has its own key, `stale`, in
`browser/testdata/protocol.json` (the `failures` rows are chosen failures,
which carry the page header only as error pages), read by `ui/shared_test.go`,
`ui/failshared_test.go`, `ui/stale_test.go` and `browser/shared.test.mjs`.
Middleware is not run because `serveChecked` calls `checkPost` before the
chain. The Chrome test is `browser/stale_e2e_test.go`, in real time
(`realTimeResult`), the server's build changed by a late `RegisterScript`.
`browser/wire.js` changed in a comment only: 780 lines.

## 4. Integration

- [x] 4.1 Walk every scenario; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-build-check --strict` passes
