# Tasks

## 1. Parsing in context

- [x] 1.1 Chrome test `TestShardInSvgAndForeignContent` (`browser/e2e/foreign_e2e_test.go`); Node tests `browser/test/runtime.foreignshard.test.mjs` with the fake `browser/test/fakeForeign.mjs`
- [x] 1.2 `browser/shardRequest.js` `parseHtml` parent argument; `browser/runtime.js` passes the start marker's parent; `docs/shards.md`

## 2. Verification

- [x] 2.1 `openspec validate --all --strict`, `scripts/test.sh -count=1`, `scripts/e2e.sh -run 'Shard|Svg' -count=1`
