# Proposal

## Why

`uitest.Client.Refresh` sends the signals of the shard's own scope empty, so
content that reads its own state renders from initial values. A render that
depends on page state (which step a wizard shows, set by the page from a
query parameter) cannot be tested through the handler: applications test the
pure function and the browser instead.

## What Changes

- `Answer.Shard(shard, n)` keeps, in the `Placement`, the signal entries the
  answer's signal table holds for the placed instance's scope: its own and
  those of shards nested in it, the set a browser sends for it
  (`scopedSignals`, `browser/shardRequest.js`). Derived entries are left
  out, as the browser leaves them out.
- `Refresh(p, args...)` sends them as `signals`, as a browser does on its
  first refresh. A placement read from a shard's answer uses that answer's
  table.
- A signal no marker captures is not in the table and is not sent, as in a
  browser. An answer rendered without a table (`ui.NewContext`) sends none.
- No new public API; a test cannot set a state value directly.
- Documentation: the shard part of `docs/testing.md` and its "Known gaps"
  line.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `test-helpers`: what `Refresh` sends for the instance's scope.

## Impact

- Code: `ui/uitest/shard.go`, `ui/testwire.go`, `ui/internal/link/link.go`,
  `internal/render/markerparse.go`, `internal/render/tableread.go`, their
  tests, the fixture of `ui/uitest`.
- Public API: none.
- Docs: `docs/testing.md`.
- No dependency change.
