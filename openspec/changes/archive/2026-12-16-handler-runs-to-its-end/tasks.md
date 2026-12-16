# Tasks

## 1. Handlers run to their end

- [x] 1.1 Node tests first (`browser/test/procedure.continue.test.mjs`, `device.test.mjs`): continuation after a render, page-level argument, second call, page left, Effect and restarting triggers stop, mount and flash continue, `ui.After` of handlers survives and of effects dies, retyped signal, error after the render, `Pending()`, queue, latest, same tick; each fails before 1.2
- [x] 1.2 `browser/bind.js`, `browser/procedure.js`, `browser/handlers.js`, `browser/triggers.js`, `browser/device.js`: a run's life; rewrite the existing tests whose expectation was the abandon (`procedure.released`, `runtime.optimistic`, single flight); Node suite green

## 2. References reach their own element or nothing

- [x] 2.1 Node tests: element kept by key acts, removed with identity moved does nothing, page ref from a shard handler as before, keyed row moved, row removed; fail before 2.2
- [x] 2.2 `browser/refs.js` pinning; Node suite green

## 3. Docs, example, Chrome

- [x] 3.1 Docs: `docs/shards.md`, `docs/server.md`, `docs/singleflight.md`, `docs/browsercalls.md`, `docs/triggers.md`, `docs/reactivity.md`, `docs/expressions.md` where they state the abandon; hot-file edits in `.templstack/hotfile-edits.md`
- [x] 3.2 `examples/live` `/plans`: a refused choice, a saved flag, a deleted row across live renders; Chrome tests; regenerate; `scripts/e2e.sh` for the touched examples
- [x] 3.3 `openspec validate --all --strict`; whole `scripts/test.sh`

## Workflow follow-up

- `openspec archive handler-runs-to-its-end -y`
