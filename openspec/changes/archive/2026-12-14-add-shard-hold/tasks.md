# Tasks

## 1. Runtime

- [x] 1.1 Add `browser/shardHold.js` (`holdShard`, `holdLimit`), export `sameAsShown` from `browser/transition.js`, call it in `send()` of `browser/runtime.js` before `shardSwap`; add the module to `browser/embed.go` and regenerate `browser/testdata/imports.json` (`UPDATE_GOLDEN=1 scripts/capped.sh nice -n 19 go test ./ui -run TestPreloadImportsTable -count=1`). Verify: `wc -l` of each file under 800.
- [x] 1.2 Node tests in `browser/test/runtime.shardhold.test.mjs`: no listener keeps the same task and order; one hold; two holds; a rejected promise; the 5 s bound with fake timers; a newer answer replaces a held one; an unchanged answer fires nothing; the instance released while held; a late `hold`; a table of every cause. Verify: `scripts/capped.sh nice -n 19 node --test browser/test/runtime.shardhold.test.mjs` passes.

## 2. Browser

- [x] 2.1 A Chrome end-to-end test: a real pointer held on a button inside a polled shard, a `MutationObserver` records no change while held, the click reaches its handler and the update is applied after release. Verify: `scripts/e2e.sh` with `-run` on it passes.

## 3. Example and docs

- [x] 3.1 `examples/runtimeevents`: the recipe script and markup, a README paragraph with what it does not do and the moved-control guard. Verify: the example's tests pass.
- [x] 3.2 `docs/reference.md` Events: the new event, `hold`, the 5 s bound, what is and is not delayed, the recipe's place. Verify: `wc -l` under 800.

## 4. Verification

- [x] 4.1 `openspec validate --all --strict`, `nice -n 19 ionice -c3 scripts/test.sh -count=1`, and the shard, live, transition and events end-to-end tests pass.
