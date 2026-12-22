# Proposal

## Why

A branch was built without a change of its own. A choice that must be made
(`*bool`, `*int`, `*float64` in a form's input) could not be read by a page's
view: `f.Values` of such an input stopped the page on the server, and only a
page's `*string` parameter travelled as an optional value. A resource's result,
a procedure's argument, a shard's argument and a struct field could not hold a
pointer at all.

## What Changes

- `typed-values` ADDED "Optional values travel": `*bool`, `*int`, `*float64`
  and `*string` (unnamed) are optional values, descriptors `?b ?i ?f ?t` at any
  depth, `null` or the scalar on the wire, nil the zero value, each decoded one
  a fresh pointer, `null` refused where the type is not optional, a named
  pointer type refused on both sides when encoding and decoding, a pointer to a
  sized integer or to anything else no value. MODIFIED "Type descriptors",
  "Encoded form of values", "Strict decoding".
- `expression-translation` RENAMED "Optional strings" to "Optional values" and
  MODIFIED: all four scalars, in a struct field, a slice element, a signal and a
  capture; `nil` compare, `*p`, `switch p { case nil: }`, a literal `nil` for an
  optional argument; the refusals that keep pointer identity from showing.
  MODIFIED "Variadic functions and methods": the refused rest of pointers is
  `...**int`, `...*int` being a rest of optional values. ADDED "A resource read
  takes nil for an optional argument".
- `browser-runtime` RENAMED "The optional string on the wire" to "Optional values
  on the wire" and MODIFIED: the capture type `?` and a scalar's letter, in a
  value and in a signal's content; the browser's equality tells nil from
  `false`, `0` and `""`.
- `forms` MODIFIED "A choice that must be made": a page's view reads such an
  input through `f.Values` (it is no longer refused), an input that does not
  travel (an `int64` field, a `*int64`) still is. ADDED "A failed submission
  shows optional values alike on the server and in the browser" and "A form's
  choice in the example".
- `procedures`, `resources`, `shards`, `test-helpers`: ADDED the optional value
  as an argument and a result (a forged one is a 400 and nothing runs), a
  shard's argument and signal, a test's `nil` for an optional parameter;
  MODIFIED "Shard state of a type that does not travel" (a pointer that is no
  optional value).

## Impact

`internal/transpile/types.go`, `expr.go`, `stmt.go`, `path.go`, `funcs.go`,
`internal/templgen/blockjs.go`, `internal/render/values.go`, `validvalue.go`,
`payload.go`, `restore.go`, `browser/wire.js`, `expr.js`, `reactive.js`,
`ui/testwire.go`, `docs/values.md`, `docs/formfields.md`, `docs/server.md`,
`docs/resources.md`, `docs/pageviews.md`. Specification only: no code is
changed here.
