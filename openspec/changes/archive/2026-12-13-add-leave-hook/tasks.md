# Tasks

## 1. Generation and markers

- [x] 1.1 `on.Leave(handler func(), options ...Option)` in `on/triggers.go`. Verify: `scripts/test.sh` with `PKGS=./on/...` passes.
- [x] 1.2 Trigger `leave` with no options in `internal/render/options.go` and `browser/options.js`; rows in `browser/testdata/markers.json`. Verify: `internal/render` shared-table test and `browser/shared.test.mjs` pass.
- [x] 1.3 `Leave` in the generator's trigger table with its message (`internal/templgen/triggers.go`). Verify: new golden `leavehook`, errors `leavehook` and `leavehookevent`; no other golden tree changes (`git status`).

## 2. Runtime

- [x] 2.1 `browser/leave.js`: registry per document, `leaveLimit`, `leavePage` (event, then handlers, wait). Verify: `browser/navigate.leave.test.mjs`; `browser/leave.js` embedded (`browser/embed.go`, `embed.test.mjs`).
- [x] 2.2 `leave` trigger bound under a lasting child owner (`browser/bind.js`, `browser/triggers.js`). Verify: `browser/navigate.leave.test.mjs` (removed element and kept element do not run, failure reported).
- [x] 2.3 Lasting calls: not aborted with the page, `keepalive` up to 64 KiB (`browser/procedure.js`). Verify: `browser/navigate.leave.test.mjs`: the leave call survives `page.dispose()` and carries `keepalive`; a click handler's call is aborted and has none.
- [x] 2.4 `begin(link, url)` dispatches and starts once per leave; `prepare` waits; `end` clears (`browser/navigatePage.js`, both drivers). Verify: node navigation tests for both drivers: order, once per leave, no event for state-only and fragment moves, guard kept, fallback order, limit.
- [x] 2.5 End-to-end in headless Chrome (`browser/leave_e2e_test.go`). Verify: `scripts/e2e.sh -run TestLeaveHookInTheBrowser` passes with both drivers, and fails without the wait or with the page's abort signal on leave calls.

## 3. Docs and example

- [x] 3.1 `docs/navigation.md` (Leaving a page), `docs/reactivity.md` (trigger), `docs/reference.md` (event and trigger). Verify: messages quoted match `testdata/errors/leavehook/errors` and `leavehookevent/errors`.
- [x] 3.2 `examples/leave` with its test and `examples/README.md` row. Verify: `PKGS=./examples/leave/... scripts/test.sh` passes.
- [x] 3.3 Whole suite. Verify: `scripts/test.sh -count=1` passes.

## 4. Review fixes

- [x] 4.1 Rebase onto main (busy mark, runtime events); a leave call's busy count is handed over to the navigation and ends with its page. Verify: `navigate.leave.more.test.mjs` (busy, no `templstack:error` after release).
- [x] 4.2 A redirect answer to a leave call is not followed. Verify: `navigate.leave.more.test.mjs`, fails without the fix.
- [x] 4.3 Second real click under the Navigation API. Verify: `scripts/e2e.sh -run TestLeaveOnceOnSecondClickInTheBrowser`: one leave, one save (finding not reproduced).
- [x] 4.4 Keepalive refused: one retry without keepalive; a body over 64 KiB goes without. Verify: `navigate.leave.more.test.mjs`.
- [x] 4.5 The wait races the abort signal. Verify: Stop test, fails without the race.
- [x] 4.6 Policies and the own-submit redirect documented; `examples/leave` skips the draft while publishing. Verify: `TestPublish`.
- [x] 4.7 Tests: navigations from a listener and a handler, shard render, precommit and non-precommit paths, URL state and reload link, the answer after release; end-to-end margins of 10 seconds with polling. Verify: `scripts/e2e.sh -run TestLeaveHookInTheBrowser -count=2`.
