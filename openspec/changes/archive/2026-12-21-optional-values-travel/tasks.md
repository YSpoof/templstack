# Tasks

## 1. The value travels

- [x] 1.1 Descriptors `?b ?i ?f ?t` and `?` followed by anything else refused, in the server and the browser, at any depth, from one shared table (`internal/render` `TestOptionalValuesShared`; `browser/test/wire.optionals.test.mjs`: `the descriptors of the shared table parse exactly when valid`, `the values of the shared table decode exactly when valid, and encode back`; `browser/testdata/optionals.json`)
- [x] 1.2 `null` or the scalar on the wire, nil the zero value (`internal/render` `TestOptionalValuesEncode`)
- [x] 1.3 Each decoded optional is a fresh pointer (`internal/render` `TestOptionalValuesDecodeFresh`)
- [x] 1.4 A pointer to a pointer, a struct, a slice, an interface, a `*float32` and a pointer to a sized integer have no descriptor, the last naming `use int and convert` (`internal/render` `TestOptionalValuesRefusedTypes`; `internal/transpile` `TestOptionalDescriptors`)
- [x] 1.5 A named pointer type is refused when describing, encoding and decoding (`internal/render` `TestOptionalValuesNamedPointer`)
- [x] 1.6 The browser decodes an int as a BigInt, freezes a struct with optionals, encodes `null` for nil in an argument and tells nil from `false`, `0` and `""` (`browser/test/wire.optionals.test.mjs`: `an optional int decodes to a BigInt, a struct of optionals comes out frozen`, `a procedure argument holds null for nil`, `a struct with nil fields equals one decoded anew, and nil is no false`)
- [x] 1.7 The capture types `?b`, `[?i]`, `s?f`, `?t` parse; `?`, `??t`, `?t?`, `?[t]`, `?{}`, `?s`, `?p`, `[?]` do not; `?t` decodes `null` and strings alone; a handler's `*lang` is nil, a string or skips its binding (`browser/test/wire.optional.test.mjs`: all three tests; `wire.optionals.test.mjs`: `an optional is its scalar's type behind ?, a capture or a value`; `wire.optionalHandler.test.mjs`: the three tests; `internal/render` `TestPayloadOptionalString`; `rx/ref` `TestCaptureTypeOptionalString`)

## 2. Translated code

- [x] 2.1 `== nil`, `!= nil`, `*p`, locals, parameters, results, struct fields and slice elements of the four scalars run alike in Go and Node, nil panicking as Go does (`internal/transpile` `TestOptionalRun`, `TestOptionalValuesRun`: `ChoiceRead`, `ChoiceBack`, `ChoiceZero`, `ChoiceAssign`, `ChoiceDeref`, `ChoiceDerefInt`, `ChoiceText`, `OptionalBoolPass`, `OptionalInts`, `OptionalIntsBack`, `OptionalFloats`)
- [x] 2.2 `switch p { case nil: }` in a statement runs alike (`internal/transpile` `TestOptionalValuesRun`: `ChoiceSwitch`); in a template it compares the tag with `null` (`cmd/templstack` `TestPointerSwitchCases`)
- [x] 2.3 A literal `nil` for a resource's `Get` is `null` (`internal/transpile` `TestResourceSources`: `resourceNil`)
- [x] 2.4 Captures: codes and types of optionals, of a struct, a slice and a signal, `.set(null)`, a `*int64` refused as a capture and `n` under the browser's locals (`internal/transpile` `TestOptionalValuesCaptured`, `TestOptionalStringCaptured`, `TestOptionalStringInFuncValue`)
- [x] 2.5 Refusals: two optionals compared, `==` on a struct (also nested) with one, `case q`, `&x`, `&s.F`, `new(v)`, `*p = x`, `*p++`, `*p += 1`, `**p`, a pointer-receiver call, a pointer to a struct, a named pointer type, `*float32`, `rx.Signal[*string]{}` (`internal/transpile` `TestRejected`, `testdata/rejected/optional.go`)

## 3. What a client sends

- [x] 3.1 A procedure and a resource give and take optional values; a forged one is a 400 and nothing runs (`ui` `TestCallOptionalValues`, `TestCallOptionalForged`)
- [x] 3.2 A shard's argument, signal argument and scope signal carry them; forged ones are a 400; a restored signal is nil or a fresh pointer, a forged one recorded (`ui` `TestShardOptionalValues`; `internal/render` `TestRestoredOptional`)
- [x] 3.3 A test's call gives `nil` for an optional parameter (`ui` `TestConvertArgOptionalNil`)

## 4. A form's input

- [x] 4.1 A page's view reads an input with pointer fields through `f.Values`; an input with an `int64` field, or a `*int64`, still fails generation with the pinned message (`cmd/templstack` `TestPointerFormValuesIsUniversal`; `internal/transpile` `TestRejected`, `testdata/rejected/formvalues.go`)
- [x] 4.2 A 422 page's input holds `null` for a choice not made and for a sensitive pointer field (`internal/render` `TestOutcomeMemberOptionalValues`)
- [x] 4.3 The sign-up example's `*bool` newsletter select (`examples/forms` `TestNewsletter`)

## 5. Docs

- [x] 5.1 `docs/values.md` "Optional values", `docs/formfields.md` "A choice that must be made", `docs/server.md`, `docs/resources.md` and `docs/pageviews.md` say the same: no test, read against the code
