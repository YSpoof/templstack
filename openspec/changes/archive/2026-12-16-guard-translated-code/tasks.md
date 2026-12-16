# Tasks

## 1. Expression tables behind their package's middleware

- [x] 1.1 Tests first (`ui/code_test.go`): grouping (one section, nested groups, package below a group, chain registered after the table moves it out of `exprs.js`); module serving (unknown and other tree's name 404 `no-store` identical, POST 405, chain runs once, 403 and 303 pass untranslated, `private, no-cache`, a middleware's `no-store` kept, gzip and ETag, 304 only after the chain); worker build lists no module; BUILD changes when only guarded code changes; digest warning with a module; verify they fail
- [x] 1.2 Attribute tables to chains (`registerScript`, `guardItem`), template file name for messages, `chainsVersion` bump in `addChain`; verify with 1.1
- [x] 1.3 `ui/code.go`: groups, names, `codeOf`, `serveCode`; `exprsOf` public part; `Assets` branch; BUILD and warning; verify 1.1 passes and `PKGS=./ui/... scripts/test.sh` passes

## 2. A render names the code it uses, and guarded code needs its middleware

- [x] 2.1 Tests first: rule (guarded component on a public page fails with the exact message; deeper page of the group passes; refusal page of a middleware may use root-group code and fails on its own group's; another section fails); table `m` (written, sorted, deduplicated, comment with only `m`, shard answer of a guarded shard lists its module, `ShownTable` includes it); preload links with nonce, none in navigation answers, equal head digests across sections; verify they fail
- [x] 2.2 `passedKey` in `compose`, the rule and `rc.UseCode` in `scriptServedHere`, `m` in `tableComment`, preload placeholder and links; verify 2.1 passes, goldens of programs without middleware unchanged
- [x] 2.3 Run every example and integration program's tests; report each program that rendered guarded code outside its chain

## 3. The runtime loads a section's code before it binds

- [x] 3.1 Node tests first (`browser/test/code.test.mjs`): names outside the pattern refused, a table with a bad `m` malformed; each name imported once; merge into the shared table; failure remembered; start-up waits and a failure reloads; navigation waits and fails to a document load; refresh waits; shard answer naming an unloaded module loads it before replace; a superseded answer after the wait is dropped; a failure is `update failed`; verify they fail
- [x] 3.2 `browser/code.js`, `codeNames` and `m` in `signalTable.js`, start-up and shard path in `runtime.js`, `parseReady` in `navigatePage.js`; regenerate the imports table; verify 3.1 and the whole Node suite pass

## 4. Guarded code: end to end and docs

- [x] 4.1 Secrecy test: a program with a public page and a guarded section; a refused visitor fetches every address it can ask for (page, error page, `exprs.js`, `pages.js`, runtime files, worker and build module, stylesheet, the module's address) and none holds a constant used only in a guarded handler; two sections with different chains and a nested group: each visitor gets only the modules of the chains they pass
- [x] 4.2 `examples/middleware` shows a guarded section whose code a refused visitor cannot fetch, with its test; Chrome tests: guarded page binds on first load (one module request, preloaded); navigation into the section binds (one request before the swap); signed out, the module URL gets the redirect; the worker does not cache the module
- [x] 4.3 Docs: `docs/middleware.md`, `docs/trees.md`, `docs/navigation.md`; hot-file edits (README, examples README, reference, security) in `.templstack/hotfile-edits.md`; verify `openspec validate --all --strict`
- [ ] 4.4 Whole suite, race run, whole browser suite

## Workflow follow-up

- Archive: `openspec archive guard-translated-code -y`, then replace a placeholder Purpose of `guarded-code`.
