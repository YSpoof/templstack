# Tasks

## 1. Types, option and field kind

- [x] 1.1 Tests first: start-up panics for every refused combination (`ui/formdirect_test.go`), field kind of `StoredFile` and `[]StoredFile` and their decoding (`internal/render/formstored_test.go`), templgen leaves (`internal/templgen`), the marker `[NAME,0,KEY,[...]]` without enctype (`rx/ref`). Verify: they fail before 1.2.
- [x] 1.2 `render.StoredFile`, the field kind, `FormValues.Stored`, `StoredFields`, `SetStored`, the messages; `ui.StoredFile`, `FileInfo`, `Parts`, `DirectUpload`, `Direct`, the checks in `NewForm`; `render.FormDirect`; `rx/ref` marker; `internal/templgen/forms.go` leaves. Verify: `PKGS="./ui/... ./internal/render/... ./internal/templgen/... ./rx/..." scripts/test.sh -count=1` passes.

## 2. Tokens

- [x] 2.1 Tests: seal and open; wrong tag, another form, another field, begun as stored and the reverse, expired, too long; a shared `ui.Secret` opens across two key sets, a random one does not. Verify: fail before 2.2.
- [x] 2.2 `ui/secret.go` purposes; seal and open in `ui/formdirect.go`. Verify: `PKGS=./ui/ scripts/test.sh -count=1 -run Direct` passes.

## 3. Hooks

- [x] 3.1 Tests: every check of a hook request (400, 403, 404, 412, 413, 415, middleware, page 404, unknown member), begin answer checks (each 500), `Invalid` 422, `cx.Fail`, panic, sign rules, complete tag count, abort skipping and panics. Verify: fail before 3.2.
- [x] 3.2 `checkForm` branch, `serveDirect` and the four hooks in `ui/formdirecthooks.go`. Verify: same command passes.

## 4. Submission

- [x] 4.1 Tests: a stored token fills the field; empty gives zero; a file name gives `needs JavaScript to upload` (422 page, function not run); expired gives `expired: choose the file again`; the page shown again has no stored value. Verify: fail before 4.2.
- [x] 4.2 `openStored` in `serveForm`; a page shown again clears stored fields in `ui` (`render.SetStored`), leaving `render.WithoutFiles` as it is. Verify: `PKGS=./ui/... scripts/test.sh -count=1` passes.

## 5. Browser

- [x] 5.1 Node tests `browser/test/form.direct.test.mjs`: marker; slicing; pool of 4; retries per status; 403 with and without sign; missing collected header; stall; progress; reuse after 422 and not after success; cancel sends one keepalive abort; begin 422 aborts earlier tokens; `browser/testdata/direct.json`. Verify: fail before 5.2.
- [x] 5.2 `browser/formDirect.js`, the marker and hand-off in `browser/form.js`, `browser/embed.go`, the imports table regenerated. Verify: `scripts/test.sh` node step and `PKGS=./ui/ scripts/test.sh -run TestPreloadImportsTable` pass.

## 6. Test helpers

- [x] 6.1 Tests: `uitest.Direct` against an `httptest` store (multipart and single PUT, with and without `Sign`, begin 422), `uitest.Stored` alone. Verify: fail before 6.2.
- [x] 6.2 `ui/uitest/direct.go`, `ui/internal/link/direct.go`, the forms in `ui/uitest/internal/fixture/direct.go`, the API allowlists. Verify: `PKGS=./ui/... scripts/test.sh -count=1` passes.

## 7. Example, docs

- [x] 7.1 `examples/directuploads`: fake store with multipart, CORS and `ETag` on a second listener; the form; README; Go test with `uitest`; Chrome test (cross-origin parts, no file bytes to the application, progress 1, a retried part, a failed part's field error, cancel's one abort, reuse after a 422). Verify: `scripts/e2e.sh -run TestDirectUploadsInTheBrowser` passes 5 times in a row.
- [x] 7.2 Docs: `docs/directuploads.md`, `docs/forms.md` link and "Not there", `docs/testing.md`; `.templstack/hotfile-edits.md` for the hot files. Verify: every docs file under 800 lines.

## 8. Verification

- [x] 8.1 `openspec validate --all --strict`; `scripts/test.sh -count=1` (whole); `PKGS="./ui/... ./internal/render/... ./internal/templgen/..." scripts/test.sh -race -count=1`; `scripts/e2e.sh -count=1`. Verify: all pass.

## 9. Audit follow-up

- [x] 9.1 `Abort` may come for a completed upload: doc comment, docs, the example's `Abort`; the runtime aborts only files whose complete was not answered. Verify: node test "cancel aborts only the uploads whose complete was not answered".
- [x] 9.2 Abort runs once per distinct token, at most 1000 (`render.FormPairs`). Verify: `TestDirectAbort` fails before, passes after.
- [x] 9.3 Tokens bound to the instance: the tag covers `NAME + "\n" + KEY + "\n" + body`. Verify: `TestDirectTokensOfAnInstance` fails before.
- [x] 9.4 A reference twice in a submission is the field error; the example attaches in the step that accepts. Verify: `TestDirectSubmission` fails before.
- [x] 9.5 Plain HTTP as for cookies (`plainPage`). Verify: `TestDirectPlainPage` fails before; cookie tests unchanged.
- [x] 9.6 Declared file names: a base name without control characters; a begin 400 is the field's error. Verify: `TestDirectBegin` and the node test fail before.
- [x] 9.7 `X-Templstack-*` headers refused from `Begin`; parts through `loadFetch`. Verify: tests fail before.
- [x] 9.8 A redirected part fails at once (`redirected` tag of `upload.js`). Verify: node tests fail before.
- [x] 9.9 Part count without overflow; a refused `Begin` answer with a valid `Ref` is aborted. Verify: `TestDirectBeginAnswerChecked`, `TestDirectBeginRefusedIsAborted` fail before.
- [x] 9.10 Simplifications: one 422 writer, `fromRuntime`/`jsonBody`, `endpoint.logFailed`, `WithoutFiles` clears stored fields, `render.IsStored`. Verify: `scripts/test.sh` passes, endpoint and cookie tests unchanged.
- [x] 9.11 Docs, example, OpenSpec, hot-file edits. Verify: `openspec validate --all --strict`; the checks of 8.1 again.

