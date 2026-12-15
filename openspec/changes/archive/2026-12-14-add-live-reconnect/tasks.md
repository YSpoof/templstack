# Tasks

## 1. Server: the option and the open frame

- [x] 1.1 Add `ui.Reconnect(d)` in `ui/live.go` (1 s to 30 s after rounding to milliseconds, panics outside), make `ui.Live` panic on a repeat and carry the bound, record it per shard name when the shard registers (`optionWords`); verify `ui/livereconnect_test.go` (range, twice) through `PKGS=./ui scripts/test.sh -run 'LiveReconnect'`
- [x] 1.2 Write `["open", KEPT, MS]` in `serveFrames` when a kept shard has a bound, MS the smallest; verify a test with two shards of 5 s and 10 s and one without (`["open",[...],5000]`, plain frame without) through `PKGS=./ui scripts/test.sh -run 'LiveReconnect'`

## 2. Browser: the schedule

- [x] 2.1 In `browser/live.js` read the optional bound of the open frame (1000 to 30000, else lost), keep it as the cap of the wait after a loss, keep waits at or under it with the random part subtracted at the cap; verify `browser/test/live.reconnect.test.mjs` (default cap 30 s, `5000` gives no wait above 5 s with random 0.99, a malformed bound is lost) through `scripts/capped.sh nice -n 19 node --test browser/test/`
- [x] 2.2 Add early attempts (`online`, visible, `pageshow`, a framework's 2xx answer through `stale.js` `onServerAnswer`/`serverAnswered`, a page answer in `navigatePage.js`), one per second, not for `capped`, a failure continuing the backoff; verify the same test file (each cause once, rate limit, capped untouched, failed early attempt keeps the backoff, `staleFetch` tells on 2xx and not on 5xx or a network error)
- [x] 2.3 Write the failing test first: a network loss to the same process, the first attempt fails (each shard `Failed()` = `network`), a connection opens without frames: each live instance asks again; then push instances whose `Failed()` is set when an open frame is accepted; verify in `browser/test/runtime.live.test.mjs`
- [x] 2.4 Regenerate the imports table if a module's imports changed: `UPDATE_GOLDEN=1 scripts/capped.sh nice -n 19 go test ./ui -run TestPreloadImportsTable -count=1`

## 3. Example, end-to-end, docs

- [x] 3.1 `examples/live`: `ui.Live(ui.Reconnect(2*time.Second))` on its shard with a comment line; regenerate if templates change; verify `PKGS=./examples/live scripts/test.sh`
- [x] 3.2 Chrome test: the server stops and starts again; with `Reconnect(2s)` the page shows the new state within 5 s of the server answering, measured; verify `scripts/e2e.sh -run <name> ./examples/live/`
- [x] 3.3 Docs: `docs/liveshards.md` "Causes and retries" (schedule, what shortens a wait, the option, `capped`, server-load note), the limits table, `data-templstack-live` with a CSS line; `docs/reference.md` live lines; `wc -l` of every touched file under 800

## 4. Acceptance

- [x] 4.1 `openspec validate --all --strict`, `nice -n 19 ionice -c3 scripts/test.sh -count=1`, the live end-to-end tests through `scripts/e2e.sh`
