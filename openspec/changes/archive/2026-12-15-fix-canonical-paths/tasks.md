# Tasks

## 1. Tests from the report

- [x] 1.1 `internal/routes/handlertest/canonical_test.go`: raw request targets (another spelling of a page, an endpoint, a parameter page, lower-case hex, `/%2F`, `/a%2Fb` against a literal route and a root parameter, the browser files in three spellings, a call and the live endpoint, unclean and another spelling at once, POST, a query); status, `Location` and `Serves`; `RawPath` as a server sets it; a real server with raw request lines, a malformed escape included; a guarded directory
- [x] 1.2 `ui/assets_test.go`: `ui.Assets()` alone answers another spelling with 404; `ui/rules_test.go`: a path in another spelling goes to the handler untouched
- [x] 1.3 Run them before the fix: they fail

## 2. Generated handler

- [x] 2.1 `internal/routes/emit.go`: `templstackCanonical` (RFC 3986 normal form per segment, escaped dot segments kept escaped, then cleaned) replaces `templstackClean`; `Handler` redirects a non-canonical path; `templstackAsset` reads the canonical escaped path; `templstackFound` refuses a `%2F` segment; `Serves` answers for the canonical spelling, its comment says so
- [x] 2.2 `internal/routes/emit_links.go`: `templstackText` refuses `/`; `templstackAssets` tests the escaped path on segments
- [x] 2.3 Update the tests whose expectations change (`TestParameterFirstHandler`, `TestEscapedPaths`, `TestRulesLeaveFrameworkPaths`, `TestLinkPanics`, `TestLinkOKs`, `TestLinks`)

## 3. ui entry points

- [x] 3.1 `ui/rules.go`: `ruled` compares `canonicalPath`
- [x] 3.3 Rows for reserved characters raw and escaped (200, same value), lower-case escapes and `%7E` (307); `TestMainInTheBrowser` alone fails with `url.PathEscape` as the rule
- [x] 3.2 `ui/assets.go`: a path with an escape names nothing

## 4. Regenerated files

- [x] 4.1 `UPDATE_GOLDEN=1` for `internal/routes` goldens and the `statuses*` trees; `templstack generate` for examples, integration and the uitest fixtures

## 5. Documentation

- [x] 5.1 `docs/routing.md` Requests, rules order, typed links; `docs/securityanswers.md` Path parameters and Path rules; `docs/security.md` Middleware; `docs/reference.md` paths below `/_templstack/`; every touched file at most 800 lines

## 6. Verification

- [x] 6.1 `openspec validate --all --strict`
- [x] 6.2 `scripts/test.sh -count=1` on the whole repository; `-race` on `./internal/routes/...`; `scripts/e2e.sh -count=1`

## 7. Audit

- [x] 7.1 `ui.Rules` redirects a path not in its canonical spelling itself, so a handler beside the tree gets no other spelling (`TestRulesBesideOtherHandlers`)
- [x] 7.2 The `ServiceWorker` wrapper serves its files under their plain spelling only (`TestServiceWorkerSpellings`)
- [x] 7.3 Header rules apply to a path holding `%2F`, `%5C`, `%00` or an escaped dot segment, matched on segments; redirect rules stay skipped (`TestRulesOrder`)
- [x] 7.4 A redirect rule's destination path in another spelling panics at `Rules`; `loop` follows destinations in their canonical spelling (`TestRulesRefused`)
- [x] 7.5 Header rules apply to a path with a segment that is `%2F` alone; a request without a path goes to `h` untouched (`TestRulesBesideAFileServer`, `TestRulesWithoutPath`)
