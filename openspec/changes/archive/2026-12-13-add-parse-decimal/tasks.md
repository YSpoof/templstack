# Tasks

Every command runs from the repository root through `scripts/test.sh`
(`PKGS=...` to limit it) or `scripts/e2e.sh`, never `go test` or `node`
directly. Groups 1 and 2 build in parallel once the table of 1.1 is
committed; groups 3 to 5 follow them. No file above 800 lines.

## 1. Go function and shared table (`rx/parse.go`, `rx/parse_test.go`, `rx/exported_test.go`, new `browser/testdata/decimals.json`)

- [x] 1.1 Write `browser/testdata/decimals.json`: rows `{text, places, value, ok}` with `value` a decimal string, covering every scenario text of the `reactive-expressions` delta, places 0, 2, 3 and 18, `-1` and `19`, the 64- and 65-byte texts, `"-0"`, `"0e999999"`, `"1050e-3"`, `"1e-3"`; verify the file parses and has no duplicate `(text, places)` (a check in `rx/parse_test.go`) Built: 487 rows (282 `ok`), 494 (283 `ok`) after the audit added the texts whose kept digits exceed 19, written by a generator whose expected values come from an exact Python oracle; the scenario's `" 1"` as a refused text is the U+00A0 one (a plain space is trimmed and gives 100), both are rows
- [x] 1.2 Add `ParseDecimal` to `rx/parse.go` by design decision 4, with a byte scanner, no `regexp`, no float; doc comment naming the grammar, the bounds and the agreement; verify `PKGS=./rx scripts/test.sh -run ParseDecimal` passes a test that reads the table of 1.1
- [x] 1.3 Add the agreement test of design decision 7 to `rx/parse_test.go` through `render.DecodeForm` on a struct with a `float64` field, every row of the table; verify it passes and fails when one row's `ok` is flipped by hand (revert after) Built: also `ParseDecimal(s, 18)` OK implies the decoding accepts, and a refused text is refused for places -1 to 19
- [x] 1.4 Add `ParseDecimal` to the list in `rx/exported_test.go`; verify `PKGS=./rx scripts/test.sh` passes

## 2. JavaScript twin and translation (`browser/expr.js`, `browser/test/expr.test.mjs`, `internal/transpile/stdcall.go`, `internal/transpile/funcs_test.go`, `internal/transpile/testdata/api/stdcalls.go`)

- [x] 2.1 Add `parseDecimal(s, places)` to `browser/expr.js` beside `parseInteger`, by design decision 4 (own trim of the five characters, the pattern, string digits, one `BigInt`, `places` a `BigInt`); verify `browser/test/expr.test.mjs` checks every row of `browser/testdata/decimals.json` through `scripts/test.sh`
- [x] 2.2 Map `{rxPath, "ParseDecimal"}` to `parseDecimal` in `stdCalls`; add `rx.ParseDecimal(...).Value` and `.OK` to `testdata/api/stdcalls.go` and the case in `funcs_test.go`; verify `PKGS=./internal/transpile/... scripts/test.sh` passes and the emitted code calls `$.parseDecimal`

## 3. Coherence (`internal/coherence/cases/parse.go`, `internal/coherence/inputs_test.go`)

- [x] 3.1 Add cases `parseDecimal` (`func(s string) rx.ParsedInt { return rx.ParseDecimal(s, 2) }`), `parseDecimalTable` (a literal slice of every scenario text with places 2, mapped to `ParsedInt`), `parseDecimalPlaces` (places 0, 18, -1, 19) and `parseDecimalBounds` (largest, smallest, out of range, long text); add `"1e3"`, `".5"`, `"-0.25"` and `" 1.5 "` to the string boundaries; verify `PKGS=./internal/coherence scripts/test.sh` passes with both sides equal Built: also a dot-import case `dotDecimal` and `parseDecimal` in `testdata/dotimport` and `testdata/api` (twin keys); `append` is not translatable, so the table is a literal slice of calls

## 4. Documentation (`docs/expressions.md`, `docs/reference.md`, `docs/templates.md`)

- [x] 4.1 `docs/expressions.md`: a row for `ParseDecimal(s, places)` in the table of calls; in "Strings and parsing" a paragraph after `ParseInt`: the grammar (the form decoding's), places by value, the bounds, `""` not `OK`, `+` refused unlike `ParseInt`; drop "It is the only parser of the vocabulary"; say that `parseCents` stays the example for localized text; verify every statement matches a row of `decimals.json`
- [x] 4.2 `docs/reference.md` and `docs/templates.md`: add `ParseDecimal` to the lists of `rx` names; verify the lists match `rx/exported_test.go`

## 5. Example (`examples/formrows/order.go`, `examples/formrows/formrows_test.go`, `examples/formrows/README.md`, `docs/forms.md`)

- [x] 5.1 Replace `cents` by `rx.ParseDecimal(..., 2)` in `lineCents` and in the function's check; remove `cents`, with `lineCents` formatted over three lines by gofmt; verify `order.go` drops from 282 to 255 lines and `PKGS=./examples/formrows scripts/test.sh` passes
- [x] 5.2 In `formrows_test.go` replace the `cents` table by `lineCents` cases (one table, the e2e case is in the first subtest after the Enter save) with `1e3`, `.5`, `-0.25` and `1.005`; add an end-to-end case to `formrows_e2e_test.go`: a price typed `1e1` with quantity 2 shows the total `20.00`, and saving shows the same total; verify through `scripts/e2e.sh -run TestFormRowsInTheBrowser`
- [x] 5.3 `docs/forms.md` (rows, the bullet on the live total) and `examples/formrows/README.md`: the live total reads the price with `rx.ParseDecimal`, the exponent form counts, one arithmetic on both sides; verify no mention of `cents` is left (`grep -n cents docs/forms.md examples/formrows/README.md`)

## 6. Integration

- [x] 6.1 Verify `scripts/test.sh` and `scripts/e2e.sh -run TestFormRowsInTheBrowser` pass, no source file exceeds 800 lines, and `openspec validate add-parse-decimal --strict` passes

## Workflow follow-up

- Archive the change after review.
