# Tasks

- [x] 1.1 The event and its causes `ready`, `navigate`, `shard`, after the specific event: `browser/test/contentEvent.causes.test.mjs`
- [x] 1.2 The cause `block`: rows added or changed, the region's top-level elements, one event per flush, none for an unchanged render, no first-run report: `browser/test/contentEvent.block.test.mjs`
- [x] 1.3 A view navigation fires `navigate` alone: `contentEvent.causes.test.mjs` (the view case)
- [x] 1.4 A live resource's answers: `browser/test/contentEvent.resource.test.mjs`
- [x] 1.5 A listener that changes or throws starts no loop: `contentEvent.block.test.mjs` (the listener cases)
- [x] 1.6 The imports table lists `appEvents.js` reading `reactive.js`, `block.js` and `navigatePage.js` reading `appEvents.js`: `browser/test/imports.test.mjs`
- [x] 2.1 `docs/scripts.md`, `docs/reference.md`, `docs/shards.md`, `docs/reactivity.md`; `openspec validate --all --strict`
