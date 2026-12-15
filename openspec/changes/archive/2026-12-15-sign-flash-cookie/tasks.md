# Tasks

## 1. Sealed flash cookie

- [x] 1.1 Tests in `ui/flashseal_test.go`: unsealed, wrong-key, wrong-name, truncated, altered, trailing and doubled values are not shown, are deleted and decline no prefetch; a sealed redirect flash is shown once; worst-case size 3163; plain name behind `ui.PlainHTTP`, secure name behind `ui.Hosts`; test readers. Verify: they fail to build or fail before 1.2.
- [x] 1.2 `ui/flash.go`: `flashKey()`, `sealFlash`, `openFlash`, `flashTag`; `sendFlash` seals, `Flashed` and `declinePrefetch` open. Verify: `PKGS=./ui/... scripts/test.sh -race -count=1` passes.
- [x] 1.3 Existing `ui/` tests that compared the raw cookie value or planted an unsealed flash use sealed values. Verify: same command passes.

## 2. Test helpers

- [x] 2.1 `ui/testread.go`: `readFlash` opens the redirect's cookie, `testCookie` seals a planted flash, `Client.Cookie` reads it back. Verify: `ui/uitest` tests and `examples/forms` `TestFlashShownOnce`, `TestFlashEscaped` pass.

## 3. Docs

- [x] 3.1 `docs/sessions.md` "Flash messages" (what the cookie holds, the per-process key) and "Security" (flash sealed; `ui.SetCookie` cookies not authenticated); `docs/listeners.md` (trees share the key). Verify: each file under 800 lines.

## 4. Verification

- [x] 4.0 Applied the tests' change to `examples/forms/forms_test.go`, `examples/forms/forms_e2e_test.go` and `examples/forms/testdata/e2eDriver.js`: they compare the raw flash cookie or plant an unsealed one; outside this preparation's files, so left to the owner. Verify: `PKGS=./examples/forms/... scripts/test.sh -count=1` and the e2e run below pass.
- [x] 4.1 `scripts/test.sh -count=1` (whole repository), `scripts/e2e.sh -run 'Flash|Toast|Form|SignIn|Session|PlainHTTP|Listener'`, `openspec validate --all --strict`. Verify: all pass.

## 5. Security audit follow-up

- [x] 5.1 Expiry inside the seal: value `ENCODED|EXP|TAG`, the tag over `wire=ENCODED|EXP`; the reader splits at the last `|`, checks the tag, then `EXP` (1 to 12 digits, not passed). Tests in `ui/flashseal_test.go`: shown at 60 s of fake time, not shown, deleted and no prefetch declined at 61 s, a carrying redirect sets no cookie; altered, removed, empty, non-numeric, negative, `+`, spaced, `_`, 13- and 30-digit, past expiries and the two-part value refused; worst case 3174; tests that compare a written seal run in a `synctest` bubble. Verify: they fail before the change, pass after.
- [x] 5.2 Test reader as strict as the server: `link.DecodeCookie(wire, raw)`; for the flash's names only `openFlash(wire, raw)`. Tests: `ui/uitest/flashcookie_test.go`, `TestFlashTestReaders`. Verify: they fail before the change.
- [x] 5.3 A value over `maxCookieSize` refused before hashing. Test: `TestFlashOverTheBoundNotHashed` (no allocation). Verify: it fails before the change.
- [x] 5.4 `docs/sessions.md`: the value's shape; "Security" says the seal stops forging, not a replay within 60 seconds; one host name per listener. Verify: under 800 lines.
- [x] 5.5 `scripts/test.sh -count=1`, `PKGS=./ui/... scripts/test.sh -race -count=1`, `scripts/e2e.sh -count=1`, `openspec validate --all --strict`. Verify: all pass.
