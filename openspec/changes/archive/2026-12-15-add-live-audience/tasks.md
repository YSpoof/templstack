# Tasks

## 1. Hub: audiences, generations, bound, rate

- [x] 1.1 Write the hub tests first (`ui/liveaudience_test.go`): `invalidateFor` marks only that audience's connections; `invalidate` marks all and clears the entries; a connection registered after an `invalidateFor` with the old generation is marked, one of another audience not; rate per audience (busy A does not delay B, A's trailing frame comes); the bound (lowered through `liveMaxAudiences`): the name's generation moves, no frame to others, the audience's listeners marked; `release` empties the entries; two drawn generations are not sequential; run under `-race`. Verify they fail before 1.2.
- [x] 1.2 Build the entries in `ui/livehub.go` (design decisions 1, 2, 4, 5); verify with 1.1 and the existing hub tests.

## 2. API, connect, placement, misuse

- [x] 2.1 Write the tests first: `InvalidateFor` over a connection (frames for one audience only, open frame unchanged), every misuse (no `Audience`, empty, over 256 bytes, the option twice, nil function), a panic and an oversized audience at connect, the marker at placement follows `fn(ctx)` and fails the render when oversized, the development warning with and without `Audience`. Verify they fail.
- [x] 2.2 Add `ui.Audience`, `ui.InvalidateFor` (`ui/live.go`), the option's transport (`ui/shardoptions.go`, `ui/shard.go`), the audience at connect (`ui/liveserve.go`), `placedWords(ctx, name)`; verify with 2.1 and `PKGS=./ui/... scripts/test.sh -race`.

## 3. Session change header and the browser

- [x] 3.1 Test first: `X-Templstack-Live: reconnect` after `StartSession` and `EndSession` on a page, a form answer and a procedure; none for `EndSession` without a carried session; Node tests for `browser/live.js`: instances that differ send 0, that agree send theirs; the header closes and reopens the connection once with the same names. Verify they fail.
- [x] 3.2 Set the header in `ui/cookie.go`, add it to `browser/testdata/protocol.json`; pass the response to the answer listener in `browser/stale.js`, act on it and change the generation rule in `browser/live.js`; verify with 3.1.

## 4. Example, end-to-end, docs

- [x] 4.1 Extend `examples/live` with a per-account inbox (a sign-in form that starts a session, a shard with `ui.Audience`, buttons that invalidate for one account), its README and its server test; regenerate with the command of its `main.go`.
- [x] 4.2 Chrome test `examples/live/audience_e2e_test.go`: two accounts in two browser contexts and one anonymous; `InvalidateFor` reaches one only (server log); a hidden page shows the change when shown; a sign-in by a form in place gets the new account's frames. Verify 5 runs in a row.
- [x] 4.3 Docs: `docs/liveshards.md` (audiences, generations, limits, later), `docs/shards.md`; the hot-file edits in `.templstack/hotfile-edits.md`; verify `wc -l` under 800 and `openspec validate --all --strict`.
- [x] 4.4 Run the whole repository's tests and the live browser tests.

## 5. Audit fixes

- [x] 5.1 Every generation random (crypto/rand) and the bound counted per shard, so the bound of one shard moves no other and two hits give unrelated generations; verify with `TestLiveAudienceBoundUncountable`, `TestLiveAudienceOwned`, `TestLiveAudienceBound` and the existing hub tests.
- [x] 5.2 A frame for everyone starts each audience's interval; verify with `TestLiveAudienceRateAfterAll`.
- [x] 5.3 The header read on every answer, a page fetched in place included (`navigatePage.js`), not acted on for the live connection's own answer, and `data-templstack-live` kept by a navigation in place; verify with `browser/test/live.audience.test.mjs` and the Chrome test's sign-out.
- [x] 5.4 `ui.Live` and `ui.Audience` panic as `ui.Reconnect` does; verify with `TestLiveAudienceOptions`.
- [x] 5.5 Docs and design brought up to date (generations, the bound's signal, the gaps of a changed session); verify `openspec validate --all --strict`.
