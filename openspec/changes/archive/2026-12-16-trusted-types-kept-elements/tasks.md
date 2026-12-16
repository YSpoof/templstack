# Tasks

## 1. Kept elements

- [x] 1.1 Node tests `browser/test/morph.handlers.test.mjs`; Chrome `handlers` subtests of `TestRunsUnderTrustedTypes` and `TestRunsUnderPolicyWithoutNonce` (page `/handlers` of `browser/e2e/shards_e2e_test.go`)
- [x] 1.2 `browser/morph.js` `newHandler` in `sameKind`; `docs/shards.md`

## 2. The html element

- [x] 2.1 Node tests `browser/test/navigate.htmlHandlers.test.mjs`
- [x] 2.2 `browser/navigatePage.js`: `copiesAttribute` leaves `on...` out, the copy writes what differs, `parsePage` refuses other handlers

## 3. Verification

- [x] 3.1 `openspec validate --all --strict`, `scripts/test.sh -count=1`, `scripts/e2e.sh -run 'Policy|TrustedTypes|ServiceWorker|Csp|Shard|Navigat' -count=1`
