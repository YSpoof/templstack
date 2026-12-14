# Tasks

Every command runs through `scripts/test.sh` or `scripts/capped.sh`.

## 1. Translator

- [x] 1.1 Accept struct and slice value types, signals of them and composite captures; describe every capture in `JS.Types`; verify with pinned descriptors
- [x] 1.2 Translate field reads, struct and slice literals, field assignment with `$.put`, indexing, `len`, struct equality, conversions and zero values; verify with pinned sources
- [x] 1.3 Translate range loops over slices; verify with pinned sources
- [x] 1.4 Add the slice index and `rx.With`/`rx.Without` to the order rules; verify with rejected entries
- [x] 1.5 Reject every construct outside the rules, an unexported field and a variadic function literal; verify with rejected entries

## 2. Helpers

- [x] 2.1 Add `rx.Append`, `rx.With`, `rx.Without` in Go with unit tests for sharing and panic messages
- [x] 2.2 Add the JavaScript helpers to `browser/expr.js`

## 3. Harness

- [x] 3.1 Encode composite inputs and outcomes, build small composite inputs, freeze inputs in the driver; verify with harness tests for an int-versus-number mismatch, an in-place change and key order
- [x] 3.2 Add the coherence cases of every rule

## 4. Follow-up

- [x] 4.1 Accept indexes and divisions side by side; pin the order with coherence cases where both panic, and with a Go test of the measured outcomes
- [x] 4.2 Add `rx.Computed` and `rx.Derived`; accept derived values as read-only signals; add the harness parameter kind and cases
- [x] 4.3 Add `Pending` and `Failed` to the procedure types; translate them in any expression; extend the fake procedures
- [x] 4.4 Name the unexported field and the struct type in the rejection
- [x] 4.5 Simulate Go's call-first evaluation order in the order rules, from measurements; add rejected entries and boundary cases
- [x] 4.6 Add `JS.Reactive`; verify with pinned tests
- [x] 4.7 Add negative and positive zero to the float fields of struct inputs

- [x] 4.8 Accept `Format(x)` in reactive expressions and translate it to `$.text`, with the order rule of any call; verify with pinned sources, coherence cases over every scalar type and rejected entries for an index or division beside it (`internal/transpile/call.go`, `internal/transpile/transpile_test.go`, `internal/coherence/cases/format.go`, `internal/transpile/testdata/rejected/composite.go`)

## 5. Typed values

- [x] 5.1 Add descriptors, encoding and strict decoding of typed values on the server (`internal/render/values.go`); verify with `values_test.go`: descriptors, round trips, strictness, the browser's examples
- [x] 5.2 Add parsing of descriptors, strict decoding into frozen values and encoding in the browser (`browser/wire.js`); verify with `node --test` cases in `runtime.types.test.mjs`: descriptor forms, malformed descriptors, round trips, frozen values, strictness, signal entry of the wrong type
- [x] 5.3 Write page payloads with descriptors from the generator and accept composite captures there; verify with golden tests and a browser test of a struct signal on a page
- [x] 5.4 Decode procedure arguments and encode results, and decode shard signal values, by descriptors on the server (procedures in `ui/call_test.go`; shards: `internal/render/validvalue.go`, `ui/shardrender_test.go`); verify with `httptest` tests for a struct and a slice argument, a struct result and a forged value refused
