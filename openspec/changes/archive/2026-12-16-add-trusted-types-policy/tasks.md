# Tasks

## 1. Policy and sinks

- [x] 1.1 Node tests: `browser/test/trusted.test.mjs` (one policy named `templstack`, no `createScript`, refused script URLs, no Trusted Types, a refused policy reported once), `trusted.sinks.test.mjs` (each sink gets the policy's object), `trusted.scan.test.mjs` (every HTML sink name of `browser/*.js` is allowlisted and calls `answerHtml`)
- [x] 1.2 `browser/trusted.js`; `parseHtml`, `parsePage` and `register` use `answerHtml` and `workerUrl`; `browser/embed.go`; imports table

## 2. Browser

- [x] 2.1 `TestRunsUnderTrustedTypes` and `TestTrustedTypesWithoutTheRuntimesPolicy` in `browser/e2e/csp_e2e_test.go`
- [x] 2.2 `examples/csp` sends the two directives; its README, `docs/security.md`, `docs/files.md`

## 3. Verification

- [x] 3.1 `openspec validate --all --strict`, `scripts/test.sh -count=1`, `scripts/e2e.sh -run 'Policy|TrustedTypes|ServiceWorker|Csp' -count=1`
