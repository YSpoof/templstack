# Proposal

## Why

`examples/hello` was the one example application while the framework grew:
42 pages, 3 endpoints, 45 server test functions and 8 headless Chrome tests
whose 7 hand-written JavaScript drivers check 314 values. The examples are now
small and one per feature (`examples/<name>/`, 32 at commit 17cfeac, indexed
in `examples/README.md`), with no hand-written test drivers. The project owner
decided to remove `examples/hello`. Most of what its tests assert is asserted
again by an isolated example, by `browser/` or by `ui/`. Some of it shows only
when features meet in one application: navigation in place between pages of
different features under both navigation drivers, one layout, head digest and
build across them, sessions with middleware, shards and procedures in
generated code driven in a real browser, styles under a content security
policy. That part needs a home that is not an example.

## What Changes

- A test application at `internal/integration`: a normal package (not
  `main`) with a small route tree, 19 pages copied from `examples/hello`, its
  server tests and its headless Chrome tests with their drivers. It is not an
  example: no README for readers, and the docs do not link it.
- A test in `cmd/templstack` that fails when the committed generated Go of
  `internal/integration` or of any example differs from what
  `templstack generate` writes now. Nothing checks this today.
- Every assertion of `examples/hello` gets a home, listed in `design.md`:
  (a) already asserted by a named test, (b) moved into an isolated example's
  server test, (c) moved into the integration application, (d) dropped
  because the same assertion exists elsewhere, (d*) dropped because it tests
  the example's own data code, not the framework.
- The isolated examples that receive (b) assertions are being built by
  another unit (`redirects`, `statuses`, `shards`, `shardstate`, `morph`,
  `refresh`, `cookies`, `sessions`, `middleware`, `csp`, `shardoptions`,
  `keep`) or are planned (`forms`, `getforms`, `leaveguard`, `optimistic`,
  `errorhook`). Two existing examples gain a little: `effects` gets an effect
  that calls a procedure, and `events` gets a checkbox handled with
  `on.Change` and `e.Checked()`.
- References to `examples/hello` are retargeted: 36 lines and 17 more
  phrases or code samples in `docs/`, the README, `examples/README.md`,
  `scripts/e2e.sh`, two Go tests, three open items of active changes and one
  scenario of the `shards` spec. Archived changes stay as written, as history.
- `examples/hello` is deleted last, once a checklist shows every moved
  assertion in its new place and both test scripts pass.
- Pages coming on other branches (`/forms`, a theme form, sign-in and
  sign-out by form, `/notes` with a leave guard and a GET form) go to their
  isolated examples and, for what they do together, to the integration
  application. They are not added to `examples/hello`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: the scenario "Forged limit" names "the example search shard",
  which goes away; it names a shard that clamps its limit instead. The
  behaviour does not change.

## Impact

- Code: `internal/integration/` (new; about 40 hand-written files copied from
  `examples/hello`, plus generated ones), `cmd/templstack/current_test.go`
  (new) and a field of `command` that leaves the styles out of a run
  (`cmd/templstack/run.go`, `cmd/templstack/styles.go`).
  `examples/effects` and `examples/events` get the small additions above.
  `examples/hello/` is removed (164 files).
- Tests: `scripts/e2e.sh` also runs `./internal/integration/...`;
  `internal/templgen/templgen_test.go` walks the templates of
  `internal/integration` and `examples/` instead of `examples/hello`.
  Chrome launches go from 12 (`examples/hello`) to 11.
- Docs: `docs/navigation.md`, `reactivity.md`, `routing.md`, `security.md`,
  `server.md`, `sessions.md`, `shards.md`, `styles.md`, `templates.md`,
  `README.md`, `examples/README.md`.
- Specs: one scenario of `shards`. Active changes `add-forms`,
  `add-sessions` and `add-page-head` get their open references retargeted.
- Compatibility: nothing public changes. `go run ./examples/hello` stops
  working; the README sends readers to the index of examples.
