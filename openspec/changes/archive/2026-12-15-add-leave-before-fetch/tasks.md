# Tasks

## 1. Option

- [x] 1.1 `on.BeforeFetch` in `on/options.go`; `leave: {"beforeFetch"}` in `internal/render/options.go`; the generator's option name mapping, the `on.Leave` message and the refusal on event handlers in `internal/templgen`; `on/triggers.go` doc. Verify: `PKGS='./on/... ./internal/...' nice -n 19 ionice -c3 scripts/test.sh -count=1` passes with a new golden (`t leave/beforeFetch`) and error cases (other option on `on.Leave`, on an event handler, on another trigger, twice).
- [x] 1.2 `browser/options.js` accepts `leave/beforeFetch`; `browser/testdata/markers.json` lists it valid and `leave/beforeFetch:1` invalid. Verify: shared marker tests pass on both sides.

## 2. Runtime

- [x] 2.1 `holding` in `browser/shardHold.js`, used by `holdShard`. Verify: `runtime.shardhold.test.mjs` passes unchanged.
- [x] 2.2 `browser/leave.js`: handlers with their option, `hold` in the event detail, `{ before, all }` waits, the idempotent start; `browser/triggers.js` passes the option; `browser/navigatePage.js` starts the leave in `begin`'s microtask or `prepare`, waits for `before`, then fetches bypassing the cache; `browser/prefetch.js` `take` with a fresh fetch; `browser/testdata/imports.json` regenerated. Verify: `wc -l` under 800 for each file.
- [x] 2.3 Node tests under both drivers: default timing pinned; `on.BeforeFetch` and a held promise order the fetch after the save; the 2 s limit; a rejected promise; a prefetched copy discarded; back and forward; `ui.Go` and `ui.Replace`; a navigation superseded during the wait; the guard keeping the page; the pending mark during the wait; a late `hold`. Verify: `scripts/capped.sh nice -n 19 node --test` on the new file passes.

## 3. Browser, example, docs

- [x] 3.1 Chrome end-to-end test: type, hover, click; the destination shows the text every time over 10 repeats; the same without the option shows the race. Verify: `scripts/e2e.sh` with `-run` on it passes.
- [x] 3.2 `examples/leave`: the draft case, regenerated with the command of its `main.go`, README and `examples/README.md` line. Verify: the example's tests pass.
- [x] 3.3 `docs/navigation.md`, `docs/triggers.md`, `docs/reference.md`. Verify: `wc -l` under 800.

## 4. Verification

- [x] 4.1 `openspec validate --all --strict`, `nice -n 19 ionice -c3 scripts/test.sh -count=1`, `CAP_TIMEOUT=2400 nice -n 19 ionice -c3 scripts/e2e.sh -count=1` pass.
