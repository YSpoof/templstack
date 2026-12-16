# Tasks

## 1. File sets

- [x] 1.1 `ui/files.go`: `Files`, `URL`, `ServeHTTP`, the hash pass, the type table; verified by `PKGS=./ui/... scripts/test.sh -race -count=1 -run Files`
- [x] 1.2 `ui/files_test.go`: every answer of the spec, path attacks, gzip and its ETag, a range, HEAD, 304, the hash, escaped names, development mode, concurrent first use, a large binary file not read whole; passes under `-race`

## 2. Example

- [x] 2.1 `examples/files`: an `assets` package embedding `static/` (a module importing `./util.js`, a stylesheet with `url(...)` to an image, the image), an outer mux in `main.go`, generated with `templstack generate`; `examples/files/files_test.go` checks hashed addresses answer `immutable`, the plain one `no-cache`, and the relative import resolves
- [x] 2.2 `examples/files/files_e2e_test.go`: headless Chrome shows the module ran and the image loaded; passes three times with `scripts/e2e.sh -run TestFilesInTheBrowser`
- [x] 2.3 `examples/files/README.md` and the row in `examples/README.md`

## 3. Documentation

- [x] 3.1 `docs/files.md` (under 150 lines) and `docs/serviceworker.md` (`PublicFiles` with `URL`)
- [x] 3.2 Edits of shared documents written to `.templstack/hotfile-edits.md` for the integrator

## 4. Verification

- [x] 4.1 `openspec validate --all --strict` and `scripts/test.sh -count=1` over the whole repository pass

## 5. Audit fixes

- [x] 5.1 One spelling per address, the browsers' one; raw bytes refused (`TestFilesSpelling`)
- [x] 5.2 A failed hash pass answers 500, logs once, `URL` panics with its error (`TestFilesBrokenSet`)
- [x] 5.3 Named pipes skipped without opening (`TestFilesSkipsPipes`)
- [x] 5.4 Development mode serves only names of the listing, not below a link to a directory (`TestFilesDevelopmentAsStrict`, `fileAttacks` in both modes)
- [x] 5.5 Text files above 4 MiB streamed (`TestFilesLargeTextStreamed`); files must seek (`TestFilesMustSeek`)
- [x] 5.6 Docs and spec: uploads, CSP sources, `ui.Hosts`/`ui.Rules`, rolling updates
