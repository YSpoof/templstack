# Proposal

## Why

`rx` parses an `int` (`ParseInt`) but not a decimal, so a live total over
a price must carry its own parser: `examples/formrows` has a 25-line
`cents` function, and it refuses `1e3`, which the server's form decoding
accepts for the same field. The live total and the saved total then
disagree for a text a number input can send.

## What Changes

- New `rx.ParseDecimal(s string, places int) ParsedInt`: the number a
  decimal text means, times 10^places, as an `int` (cents for 2). `OK` is
  false, and `Value` 0, when the text is not a number of the form
  decoding's float grammar, when the number has a part finer than
  10^-places, when the result is outside the 64-bit range, when the text
  is over 64 bytes, and when `places` is outside 0 to 18.
- The grammar is the one the form decoding accepts for a `float64` field,
  with the same space trimmed at both ends: an optional `-`, digits with
  an optional fraction or a fraction alone, an optional exponent (`1e3`).
  No `+`, no trailing dot, no `Inf` or `NaN`, no hexadecimal, no
  underscores, no other digits.
- The browser gives the same result: a reactive expression may call it,
  translated to a helper of the runtime as `ParseInt` is. Digits are read
  as digits on both sides; no float arithmetic.
- `examples/formrows` uses it: `cents` is removed. `examples/money` keeps
  its own parser, which reads a localized text (`1.234,56`) and rounds.
- No `FormatDecimal`: writing cents back as text is a few lines of integer
  arithmetic within the language (`money` in `examples/formrows`).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `reactive-expressions`: new requirements for parsing a decimal (a name
  of the vocabulary package), its grammar, its bounds and its agreement
  with the form decoding.

## Impact

- Code: `rx/parse.go`, `browser/expr.js`, `internal/transpile/stdcall.go`.
- Tests: `rx/parse_test.go`, `rx/exported_test.go`, new shared table
  `browser/testdata/decimals.json`, `browser/test/expr.test.mjs`,
  `internal/transpile/funcs_test.go` and `testdata/api/stdcalls.go`,
  `internal/coherence/cases/parse.go`, `internal/coherence/inputs_test.go`.
- Docs: `docs/expressions.md`, `docs/reference.md`, `docs/templates.md`,
  `docs/forms.md` (the rows bullet on `cents`).
- Example: `examples/formrows` (`order.go`, `formrows_test.go`, `README.md`).
- No new dependency, no breaking change.
