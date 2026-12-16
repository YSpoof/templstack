# Tasks

## 1. Declarations

- [x] 1.1 Tests first: start-up panics (none, twice, duplicate, zero value, `&shard` resolved late), payload entry, form marker, Node `procedureEntry` and form marker cases; they fail
- [x] 1.2 `ProcOption`, `FormOption` interface, `Refreshes`, payload hook, form marker hook, `policy.js`, `form.js` marker; tests pass

## 2. Shard answer as a value

- [x] 2.1 `renderShardAnswer` split out of `answerShard`; existing shard tests pass unchanged

## 3. Server

- [x] 3.1 Tests first (`ui/singleflight_test.go`): bounds, refresh rule, middleware, trees, render failures, redirect/fail/panic/refreshPage, digest, poll, flash, forms, `decodePairs`, cancelled context; they fail
- [x] 3.2 Riders, `renderInline`, call envelope, `_shards`, form stay envelope; tests pass

## 4. Browser

- [x] 4.1 Tests first (`runtime.singleflight.test.mjs`, `form.singleflight.test.mjs`); they fail
- [x] 4.2 `ride` in `runtime.js`, `shardTiming.js`, `shardRefresh.js` rides and settle, `procedure.js`, `form.js`; tests pass; common paths make one request

## 5. Test helpers

- [x] 5.1 Tests first (`ui/uitest/singleflight_test.go`); they fail
- [x] 5.2 `Showing`, `Rendered`, link readers and encoders; tests pass

## 6. Example and docs

- [x] 6.1 `examples/refresh` (`ui.Refreshes(&list)`), `examples/forms` (`addItem`); regenerated; their tests and Chrome tests count one POST
- [x] 6.2 Docs (`docs/shards.md`, `docs/server.md`, `docs/forms.md`, `docs/reactivity.md`, `docs/testing.md`); `.templstack/hotfile-edits.md` for the hot files

## 7. Verification

- [x] 7.1 Whole repository, race run, browser tests of what changed, `openspec validate --all --strict`
