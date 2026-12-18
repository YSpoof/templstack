# Proposal

## Why

A form's input with a stored file field or a file field had no descriptor: the
outcome of a refused submission sent `null` as its input, `f.Values` of it
stopped a view, and a browser-rendered form gave none of the visitor's text
back after a 422. A `{{ x := If(...) }}` in a component stopped its page's view
with `declares If`. And a report that generating a component whose signature
changed with its callers failed on stale generated Go did not reproduce, and
was left unpinned.

## What Changes

- File and stored file fields are left out of what travels to the browser, by
  field type at any depth, for every struct: descriptor, encoding, decoding.
  The input of a 422 outcome travels with its text values.
- The translator: `f.Values` of such an input builds; a read of a left-out
  field, a literal that sets one and `==` on such a struct stop with a message.
- `If`, `Format`, `Append`, `With`, `Without`, `ParseInt` and `ParseDecimal` of
  `rx` in a `{{ }}` declare a plain value.
- Tests pin that a component's signature change with its callers generates in
  one run and that hand-written Go the change breaks still fails.
- Unchanged and pinned by an existing test: the server's `Values`, the
  sensitive fields, and a file field and a stored file field in one form still
  refused.

## Capabilities

### Modified Capabilities

- `typed-values`, `forms`, `expression-translation`, `page-views`,
  `reactive-structure`, `templ-integration`

## Impact

`internal/render/values.go`, `internal/transpile/{types,composite,path,formvalues,ints}.go`,
`internal/templgen/blockcalls.go`; `cmd/templstack/signature_test.go` (a test
only); `docs/`; the coherence pages and `browser/testdata/signaltable.json`.
