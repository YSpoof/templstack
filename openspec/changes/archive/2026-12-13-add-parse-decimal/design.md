# Design

## Context

See `proposal.md` for the motivation. Current state:

- `rx.ParseInt` (`rx/parse.go`) wraps `strconv.ParseInt(s, 10, 64)` and
  returns `ParsedInt{Value int; OK bool}`. The translator maps the call to
  a runtime helper by package path and name (`stdCalls` in
  `internal/transpile/stdcall.go`: `{rxPath, "ParseInt"}: "parseInteger"`),
  emitted as `$.parseInteger(...)`; the helper is in `browser/expr.js`
  (pattern first, then `BigInt`, then the 64-bit range check). The mapped
  `strings` and `strconv` calls are added the same way.
- `int` is 64 bits on both sides: a `BigInt` in the browser, kept in the
  signed 64-bit range, arithmetic wrapped with `BigInt.asIntN(64, ...)`
  (`browser/expr.js`, `wrap`). So the result's range is Go's `int64`, not
  2^53.
- The form decoding of a `float64` field (`setScalar` in
  `internal/render/formvalues.go`) trims `" \t\n\f\r"` at both ends,
  leaves the field 0 without an error for an empty text, and otherwise
  requires the pattern `htmlFloat`,
  `^-?([0-9]+(\.[0-9]+)?|\.[0-9]+)([eE][-+]?[0-9]+)?$` (an HTML valid
  floating-point number), then `strconv.ParseFloat` without a range error.
  Shape by shape: sign `-` yes, `+` no; empty whole part (`.5`) yes;
  trailing dot (`5.`) no; exponent yes, with an optional sign; surrounding
  ASCII space yes (trimmed), other space (U+00A0) no; `Inf`, `NaN`,
  hexadecimal, underscores, other digits no; a magnitude above the
  `float64` range (`1e400`) no.
- A number input submits its value only in that shape or empty: the
  browser sanitizes any other text to `""`.
- `examples/formrows/order.go` has `cents` (25 lines with its comment),
  which refuses the exponent form; the function's own check runs
  `cents(rx.Format(it.Price))`. `examples/money` reads a localized text
  (`1.234,56`, groups of thousands, a comma before the decimals) and
  rounds past the places: a different grammar.
- Coherence: `internal/coherence/cases/parse.go` holds the `ParseInt` cases,
  run in Go and translated in Node, and compared; string inputs come from
  `boundaries` in `internal/coherence/inputs_test.go`.

## Goals / Non-Goals

**Goals:**

- One function whose accepted texts are a subset of the form decoding's,
  with the same number meant, so the live total and the saved total agree.
- Exact integer results on both sides, no float arithmetic.

**Non-Goals:**

- Localized texts (`1.234,56`), rounding, grouping: application code, as in
  `examples/money`.
- A formatting twin (decision 5).
- Changing `ParseInt` (it keeps accepting `+`).

## Decisions

1. **Signature `ParseDecimal(s string, places int) ParsedInt`.** It reuses
   `ParsedInt` (`Value`, `OK`), so a template reads it as it reads
   `ParseInt`: `ParseDecimal(price, 2).Value` counts 0 for a text that is
   not a number. Refused: a new result type (a second shape for the same
   idea); a fixed two places (`ParseCents`), since quantities in
   thousandths (`examples/money`) need 3.

2. **Grammar: the form decoding's, after the same trim.** One rule for
   both paths; every text a number input can submit is in it. The empty
   text is `OK` false with `Value` 0: the decoding leaves the field 0, so
   `Value` agrees, and `OK` tells the template the field is empty, as
   `ParseInt("")` does. Refused: accepting `+` as `ParseInt` does (the
   decoding refuses it, and the live total would count a text the save
   refuses); no trim (a text input or a crafted body would then disagree
   with the decoding, which trims).

3. **Places by value.** With exponents, "decimal places" can only mean the
   value: `1.500` is 150 cents and `1050e-3` 105, while `1.005` and
   `1e-3` are refused. Refused: counting the digits after the point
   (`1.500` refused, `15e-1` accepted: incoherent).

4. **Bounds.** The result must fit `int` (signed 64 bits) on both sides.
   `places` from 0 to 18 (10^18 is the largest power of ten in `int64`);
   outside, `OK` false. The text is at most 64 bytes before the trim: a
   result has at most 19 significant digits, so 64 leaves room for leading
   zeros, a fraction of zeros and an exponent, and bounds the work and the
   pattern match. Never a panic: a reactive expression must not fail.

   The parse, the same in Go and JavaScript:

   - check the length and `places`; trim; match the grammar into sign,
     whole digits `W`, fraction digits `F`, exponent `E`;
   - `D` is `W + F` without leading zeros; an empty `D` is 0, `OK`,
     whatever `E` is;
   - `E` with more than 4 significant digits is out of range for a
     non-zero `D` (refused); otherwise `shift = places + E - len(F)`;
   - `shift >= 0`: refused when `len(D) + shift > 19`, else `D` followed
     by `shift` zeros;
   - `shift < 0`: refused unless the last `-shift` digits of `D` are
     zeros (with `-shift <= len(D)`), else `D` without them;
   - apply the sign and check the signed 64-bit range (`-9223372036854775808`
     fits, as `ParseInt` reads it).

   Go writes it with a byte scanner (no `regexp`, linear); JavaScript with
   the pattern `^-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:[eE][-+]?[0-9]+)?$`
   after its own trim of exactly those five characters (`String.trim`
   removes more), then string slicing and one `BigInt`. The pattern has no
   nested quantifier, and the input is at most 64 bytes.

5. **No `FormatDecimal`.** `money` in `examples/formrows` is 13 lines of
   integer arithmetic and `strconv.Itoa`, already translated; a framework
   function would save those lines in one example only, and
   `examples/money` needs grouping and a currency sign anyway. Refused:
   `FormatDecimal(n, places)`, until a second user needs it.

6. **One shared table.** `browser/testdata/decimals.json` lists
   `{text, places, value, ok}` for every shape above and the bounds. Go
   (`rx/parse_test.go`) and Node (`browser/test/expr.test.mjs`) check their
   implementation against it; `rx/parse_test.go` also checks every row
   against the form decoding (decision 7); the coherence cases call the
   translated function on both sides over a literal table of the same
   texts, which is how a reactive expression reaches it.

7. **Agreement test.** For each row, decode `Price=<text>` into a struct
   with a `float64` field through `render.DecodeForm`: when the row is
   `OK`, the decoding has no error and gives
   `strconv.ParseFloat(<Value with the point inserted>, 64)`, the nearest
   `float64`; when the decoding has a field error, the row is not `OK`.
   `rx` already imports `internal/render`, so the test lives in
   `rx/parse_test.go`.

8. **The example.** `examples/formrows` replaces `cents(a.Price)` with
   `rx.ParseDecimal(a.Price, 2)` in `lineCents` and in the function's check
   (`!rx.ParseDecimal(rx.Format(it.Price), 2).OK`). `order.go` goes from
   282 to 255 lines (`cents` and its comment: 27 lines); with
   `add-keyed-bind` the rest of the hand-written total shrinks too (its
   `design.md`). `examples/money` keeps its parser: its grammar is not the
   number input's.

## Risks / Trade-offs

- [`rx.Format` of a large price writes an exponent (`1e+21`), which is out
  of range in cents] → the example's check refuses it with its message on
  decimals; no realistic price gets there.
- [A browser that lets a number input hold `5.` while typing] → the value
  is `""` or `5.`; either is refused or counts 0 until the next key, as
  the form would submit it.
- [`ParseInt` accepts `+` and `ParseDecimal` refuses it] → documented
  beside each other; changing `ParseInt` is out of scope.

## Migration Plan

Additive: a package with its own top-level `ParseDecimal` that imports
`rx` with a dot no longer compiles, as for every name of the vocabulary;
rename it. No rollback concern.
