# Tasks

## 1. Directive and generated handler

- [x] 1.1 Read `//templstack:slash` in discovery with errors outside the root, with words and twice; verified by generation error tests in `internal/routes`.
- [x] 1.2 Emit the form step, the `templstackForms` wrapper, the slash-mode rest and segment readers, and `RouteRedirect` in the support contract (stand-in, `ui/gen`, `ui/slash.go`); verified by the golden tree `testdata/golden/slash` and the regenerated goldens (`UPDATE_GOLDEN=1`).
- [x] 1.3 Handler tests for both forms (`internal/routes/handlertest`): redirects per method with the query, navigation in place, one 307 for spelling and form, endpoints, file-like routes, rest and optional parameters, address as sent, `Serves`, unknown paths, encoded slash, neighbouring routes; `scripts/test.sh` on `./internal/routes/...`.
- [x] 1.4 Pin `http.ServeMux` behaviour the step relies on in a test.

## 2. Typed links

- [x] 2.1 Links of a slash tree end in `/` for routes that are not file-like; verified by the slash golden's links file and handler tests of links and companions.

## 3. Browser

- [x] 3.1 `matchesPage` drops one trailing slash; `pagematch.json` other-form cases; `pagematch_test.go` runs both forms; node tests and the Go test pass.
- [x] 3.2 `isCurrent` drops one trailing empty segment; `current.json` cases; node tests pass.
- [x] 3.3 Chrome end-to-end test on a slash fixture: typed link, hand-written `/about`, current marks, form submission, Back; run 3 times.

## 4. ui/uitest

- [x] 4.1 Check what the client does with a 308 of the form step and that `Navigate` returns the redirect; a uitest test on a slash fixture page submits a form whose 303 goes to the slash form.

## 5. Example, regeneration, docs

- [x] 5.1 `examples/slash` with README and test.
- [x] 5.2 Regenerate every generated file; separate commit.
- [x] 5.3 `docs/routing.md` and `docs/navigation.md` (under 800 lines); `.templstack/hotfile-edits.md` for the hot files.
- [x] 5.4 Whole repository tests, race tests, e2e suite.
